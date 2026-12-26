package store

import (
	"context"   // Cancelación y tiempo máximo de cada consulta.
	"errors"    // errors.Is para reconocer «no hay filas».
	"fmt"       // Mensajes de error con contexto.
	"net/netip" // La IP de la petición.
	"time"      // Instantes y duraciones.

	"github.com/jackc/pgx/v5"        // pgx.ErrNoRows: la consulta no devolvió ninguna fila.
	"github.com/jackc/pgx/v5/pgtype" // pgtype.Interval: el tipo interval de PostgreSQL.

	"uuid" // Ids (UUIDv7).

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
)

// Este archivo cumple auth.Repository con las funciones del esquema auth (migración 00007, ADR-0026).
//
// Cómo funciona: cada método llama a UNA función de auth con el pool directo, sin InCompany, porque se usan
// antes de saber la empresa (o, como cerrar una sesión, no dependen de ella). umami_app no tiene permisos sobre
// las tablas de autenticación: solo EXECUTE sobre estas funciones.
//
// Por qué a mano y no con sqlc: sqlc no sabe leer las columnas de una función que devuelve una tabla
// (RETURNS TABLE): las tipa como interface{}. Se comprobó con sqlc 1.31.1 en la sesión 1.2.2. Son pocas
// llamadas, cada una con sus columnas explícitas, y sus pruebas (auth_test.go) corren contra PostgreSQL real.

// Esta línea no genera código: hace que el compilador falle si *Store deja de cumplir auth.Repository (por
// ejemplo, si cambia la firma de un método). El _ descarta el valor; solo importa la revisión de tipos.
var _ auth.Repository = (*Store)(nil)

// Lo mismo para auth.BranchSource, que sí se lee con la empresa declarada (InCompany).
var _ auth.BranchSource = (*Store)(nil)

// SessionBranches cumple auth.BranchSource: las sucursales activas de una persona en la empresa, con su nombre,
// sus roles y el permiso «Atender pedidos». Es una consulta normal de sqlc, dentro de InCompany (RLS).
func (s *Store) SessionBranches(ctx context.Context, companyID, userID uuid.UUID) ([]auth.SessionBranch, error) {
	var out []auth.SessionBranch
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		rows, err := q.ListSessionBranches(ctx, sqlcgen.ListSessionBranchesParams{CompanyID: companyID, UserID: userID})
		if err != nil {
			return err
		}
		// make con largo 0 y capacidad len(rows): una lista vacía (no nil) que ya tiene lugar para todas.
		out = make([]auth.SessionBranch, 0, len(rows))
		for _, r := range rows {
			out = append(out, auth.SessionBranch{ID: r.ID, Name: r.Name, Roles: r.Roles, CanTakeOrders: r.CanTakeOrders})
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("store: no se pudieron leer las sucursales de la sesión: %w", err)
	}
	return out, nil
}

// FindLogin cumple auth.Repository: la persona activa con ese correo y el hash de su contraseña.
func (s *Store) FindLogin(ctx context.Context, email string) (auth.LoginRecord, bool, error) {
	var rec auth.LoginRecord
	err := s.pool.QueryRow(ctx, `SELECT user_id, password_hash FROM auth.find_login($1)`, email).
		Scan(&rec.UserID, &rec.PasswordHash)
	// Go no deja devolver el resultado de una función de dos valores junto a otro valor: primero se guardan.
	found, err := foundOrErr(err, "buscar la persona por su correo")
	return rec, found, err
}

// UserInfo cumple auth.Repository: nombre y correo de una persona activa.
func (s *Store) UserInfo(ctx context.Context, userID uuid.UUID) (auth.UserInfo, bool, error) {
	var info auth.UserInfo
	err := s.pool.QueryRow(ctx, `SELECT id, name, email FROM auth.session_user_info($1)`, userID).
		Scan(&info.ID, &info.Name, &info.Email) // Email es *string: un NULL queda en nil.
	// Go no deja devolver el resultado de una función de dos valores junto a otro valor: primero se guardan.
	found, err := foundOrErr(err, "leer el nombre de la persona")
	return info, found, err
}

// UserCompanies cumple auth.Repository: las empresas activas de una persona, por nombre.
func (s *Store) UserCompanies(ctx context.Context, userID uuid.UUID) ([]auth.CompanyRef, error) {
	rows, err := s.pool.Query(ctx, `SELECT company_id, name FROM auth.user_companies($1)`, userID)
	if err != nil {
		return nil, fmt.Errorf("store: no se pudieron leer las empresas de la persona: %w", err)
	}
	// CollectRows recorre las filas, llama a la función con cada una y cierra rows al terminar.
	// RowToStructByPos llena el struct con las columnas en orden: la primera en ID, la segunda en Name.
	companies, err := pgx.CollectRows(rows, pgx.RowToStructByPos[auth.CompanyRef])
	if err != nil {
		return nil, fmt.Errorf("store: no se pudieron leer las empresas de la persona: %w", err)
	}
	return companies, nil
}

// CreateSession cumple auth.Repository: guarda la sesión y devuelve su id.
func (s *Store) CreateSession(ctx context.Context, n auth.NewSession) (uuid.UUID, error) {
	var id uuid.UUID
	err := s.pool.QueryRow(ctx, `SELECT auth.create_session($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
		n.TokenHash, string(n.Kind), n.UserID, n.CompanyID, n.DeviceID, n.MustChangePIN,
		durationToInterval(n.IdleTimeout), n.ExpiresAt, n.Now, ipOrNil(n.IP), textOrNil(n.UserAgent),
	).Scan(&id)
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("store: no se pudo guardar la sesión: %w", err)
	}
	return id, nil
}

// SessionByToken cumple auth.Repository: la sesión con esa huella, abierta o no.
func (s *Store) SessionByToken(ctx context.Context, tokenHash string) (auth.StoredSession, bool, error) {
	return s.session(ctx, "'' FROM auth.session_by_token($1)", tokenHash)
}

// session lee una sesión con una de las dos funciones que la buscan: por la huella de su token o por su id. from es el final
// de la consulta: la última columna (por qué se cerró, que solo da la segunda) y la función. Siempre es un texto fijo de este
// paquete, nunca algo que llegó de afuera: por eso se puede pegar.
func (s *Store) session(ctx context.Context, from string, key any) (auth.StoredSession, bool, error) {
	var (
		ss     auth.StoredSession
		kind   string
		reason string
		idle   pgtype.Interval
	)
	err := s.pool.QueryRow(ctx, `
		SELECT id, kind, user_id, company_id, created_at, last_used_at, idle_timeout, expires_at, revoked_at, user_archived,
		       device_id, device_branch_id, coalesce(device_archived, false), must_change_pin, `+from, key).
		Scan(&ss.ID, &kind, &ss.UserID, &ss.CompanyID, &ss.CreatedAt, &ss.LastUsedAt, &idle, &ss.ExpiresAt,
			&ss.RevokedAt, &ss.UserArchived, &ss.DeviceID, &ss.DeviceBranchID, &ss.DeviceArchived, &ss.MustChangePIN,
			&reason)
	ss.Kind, ss.RevokedReason = auth.SessionKind(kind), auth.RevokeReason(reason)
	ss.IdleTimeout = intervalToDuration(idle)
	// Go no deja devolver el resultado de una función de dos valores junto a otro valor: primero se guardan.
	found, err := foundOrErr(err, "buscar la sesión")
	return ss, found, err
}

// TouchSession cumple auth.Repository: registra el uso de una sesión abierta.
func (s *Store) TouchSession(ctx context.Context, sessionID uuid.UUID, now time.Time) error {
	if _, err := s.pool.Exec(ctx, `SELECT auth.touch_session($1, $2)`, sessionID, now); err != nil {
		return fmt.Errorf("store: no se pudo registrar el uso de la sesión: %w", err)
	}
	return nil
}

// RevokeSession cumple auth.Repository: cierra una sesión y dice si estaba abierta.
func (s *Store) RevokeSession(ctx context.Context, sessionID uuid.UUID, reason auth.RevokeReason, now time.Time) (bool, error) {
	var wasOpen bool
	err := s.pool.QueryRow(ctx, `SELECT auth.revoke_session($1, $2, $3), pg_notify('umami_sessions', $4)`, sessionID, string(reason), now,
		sessionNotice(sessionID)).Scan(&wasOpen, nil) // nil: pg_notify no devuelve nada que leer.
	if err != nil {
		return false, fmt.Errorf("store: no se pudo cerrar la sesión: %w", err)
	}
	return wasOpen, nil
}

// RevokeUserSessions cumple auth.Repository: cierra las sesiones abiertas de una persona salvo except.
func (s *Store) RevokeUserSessions(ctx context.Context, userID uuid.UUID, reason auth.RevokeReason, except *uuid.UUID, now time.Time) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, `SELECT auth.revoke_user_sessions($1, $2, $3, $4), pg_notify('umami_sessions', $5)`, userID, string(reason), except, now,
		userNotice(userID)).Scan(&n, nil)
	if err != nil {
		return 0, fmt.Errorf("store: no se pudieron cerrar las sesiones de la persona: %w", err)
	}
	return n, nil
}

// LoginState cumple auth.Repository: fallidos seguidos y bloqueo de un correo.
func (s *Store) LoginState(ctx context.Context, emailHash string) (auth.LoginState, error) {
	var st auth.LoginState
	err := s.pool.QueryRow(ctx, `SELECT failed_count, locked_until FROM auth.login_state($1)`, emailHash).
		Scan(&st.FailedCount, &st.LockedUntil)
	if err != nil {
		return auth.LoginState{}, fmt.Errorf("store: no se pudo leer el estado de los intentos: %w", err)
	}
	return st, nil
}

// RecordLoginFailure cumple auth.Repository: suma un fallido y devuelve el total seguido.
func (s *Store) RecordLoginFailure(ctx context.Context, emailHash string, now time.Time) (int, error) {
	var n int
	if err := s.pool.QueryRow(ctx, `SELECT auth.record_login_failure($1, $2)`, emailHash, now).Scan(&n); err != nil {
		return 0, fmt.Errorf("store: no se pudo registrar el intento fallido: %w", err)
	}
	return n, nil
}

// LockLogin cumple auth.Repository: bloquea los intentos de un correo hasta until.
func (s *Store) LockLogin(ctx context.Context, emailHash string, until, now time.Time) error {
	if _, err := s.pool.Exec(ctx, `SELECT auth.lock_login($1, $2, $3)`, emailHash, until, now); err != nil {
		return fmt.Errorf("store: no se pudo bloquear el correo: %w", err)
	}
	return nil
}

// ResetLoginFailures cumple auth.Repository: pone en cero los fallidos de un correo.
func (s *Store) ResetLoginFailures(ctx context.Context, emailHash string, now time.Time) error {
	if _, err := s.pool.Exec(ctx, `SELECT auth.reset_login_failures($1, $2)`, emailHash, now); err != nil {
		return fmt.Errorf("store: no se pudieron poner en cero los intentos: %w", err)
	}
	return nil
}

// PasswordHash cumple auth.Repository: el hash de la contraseña de una persona activa.
func (s *Store) PasswordHash(ctx context.Context, userID uuid.UUID) (string, bool, error) {
	// La función devuelve un solo valor que puede ser NULL (sin contraseña): se lee en un *string.
	var hash *string
	if err := s.pool.QueryRow(ctx, `SELECT auth.password_hash($1)`, userID).Scan(&hash); err != nil {
		return "", false, fmt.Errorf("store: no se pudo leer la contraseña: %w", err)
	}
	if hash == nil {
		return "", false, nil
	}
	return *hash, true, nil
}

// SetPassword cumple auth.Repository: pone o cambia el hash de la contraseña.
func (s *Store) SetPassword(ctx context.Context, userID uuid.UUID, hash string, now time.Time) error {
	if _, err := s.pool.Exec(ctx, `SELECT auth.set_password($1, $2, $3)`, userID, hash, now); err != nil {
		return fmt.Errorf("store: no se pudo guardar la contraseña: %w", err)
	}
	return nil
}

// UserIDByEmail cumple auth.Repository: el id de una persona activa por su correo.
func (s *Store) UserIDByEmail(ctx context.Context, email string) (uuid.UUID, bool, error) {
	var id *uuid.UUID
	if err := s.pool.QueryRow(ctx, `SELECT auth.user_id_by_email($1)`, email).Scan(&id); err != nil {
		return uuid.UUID{}, false, fmt.Errorf("store: no se pudo buscar a la persona: %w", err)
	}
	if id == nil {
		return uuid.UUID{}, false, nil
	}
	return *id, true, nil
}

// RecordEvent cumple auth.Repository: agrega una línea al registro de accesos.
func (s *Store) RecordEvent(ctx context.Context, e auth.Event) error {
	_, err := s.pool.Exec(ctx, `SELECT auth.record_auth_event($1, $2, $3, $4, $5, $6, $7, $8)`,
		string(e.Kind), e.UserID, e.CompanyID, e.DeviceID, textOrNil(e.EmailHash), ipOrNil(e.IP), textOrNil(e.UserAgent), e.Now)
	if err != nil {
		return fmt.Errorf("store: no se pudo registrar el evento de acceso: %w", err)
	}
	return nil
}

// foundOrErr traduce el error de un QueryRow.Scan: nil → encontrado; sin filas → no encontrado, sin error;
// cualquier otro → error con contexto.
func foundOrErr(err error, what string) (bool, error) {
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, pgx.ErrNoRows):
		return false, nil
	default:
		return false, fmt.Errorf("store: no se pudo %s: %w", what, err)
	}
}

// durationToInterval convierte una duración de Go al interval de PostgreSQL; 0 se guarda como nulo («no vence
// por inactividad»). Valid en false es como pgtype escribe un NULL.
func durationToInterval(d time.Duration) pgtype.Interval {
	return pgtype.Interval{Microseconds: d.Microseconds(), Valid: d > 0}
}

// intervalToDuration convierte el interval leído a una duración de Go; nulo → 0. Los intervalos de las
// sesiones se guardan en microsegundos (durationToInterval), así que Days y Months valen 0; se suman por si
// alguien los escribiera a mano ('1 day').
func intervalToDuration(i pgtype.Interval) time.Duration {
	if !i.Valid {
		return 0
	}
	return time.Duration(i.Microseconds)*time.Microsecond + time.Duration(i.Days)*24*time.Hour
}

// ipOrNil devuelve la IP para guardarla, o nil (NULL) si no es válida. Una IPv4 que llega como IPv6
// (::ffff:1.2.3.4) se guarda como IPv4.
func ipOrNil(ip netip.Addr) any {
	if !ip.IsValid() {
		return nil
	}
	return ip.Unmap()
}

// textOrNil devuelve nil (NULL) para un texto vacío; así una columna opcional queda nula y no en ”.
func textOrNil(s string) any {
	if s == "" {
		return nil
	}
	return s
}
