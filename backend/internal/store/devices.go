package store

import (
	"context" // Cancelación de cada consulta.
	"fmt"     // Errores con contexto.
	"time"    // Instantes.

	"github.com/jackc/pgx/v5"        // pgx.Tx y CollectRows.
	"github.com/jackc/pgx/v5/pgtype" // Fechas que pueden ser nulas.

	"uuid" // Ids.

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/events"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
)

// Este archivo cumple auth.DeviceRepository (migración 00008, ADR-0026 §5). Lo que se usa antes de saber la empresa
// (el token del dispositivo, el código de emparejamiento) y todo lo que toca el PIN va por las funciones de auth, a
// mano con pgx como en auth.go; lo demás, con sqlc dentro de InCompany.

// Falla al compilar si *Store deja de cumplir la interfaz.
var _ auth.DeviceRepository = (*Store)(nil)

// timePtr convierte una fecha de PostgreSQL que puede ser nula en *time.Time (nil si es nula).
func timePtr(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time
	return &v
}

// deviceFrom arma un auth.Device con las columnas que comparten las consultas de dispositivos.
func deviceFrom(id, branchID uuid.UUID, name, kind string, paired bool, lastSeen, archived, created pgtype.Timestamptz) auth.Device {
	return auth.Device{ID: id, BranchID: branchID, Name: name, Kind: auth.DeviceKind(kind), Paired: paired,
		LastSeenAt: timePtr(lastSeen), ArchivedAt: timePtr(archived), CreatedAt: created.Time}
}

// CreateDevice cumple auth.DeviceRepository.
func (s *Store) CreateDevice(ctx context.Context, companyID, branchID uuid.UUID, name string, kind auth.DeviceKind, createdBy uuid.UUID) (auth.Device, error) {
	var d auth.Device
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		row, err := q.CreateDevice(ctx, sqlcgen.CreateDeviceParams{CompanyID: companyID, BranchID: branchID, Name: name,
			Kind: string(kind), CreatedBy: &createdBy})
		if err != nil {
			return err
		}
		d = deviceFrom(row.ID, row.BranchID, row.Name, row.Kind, row.TokenHash.Valid, row.LastSeenAt, row.ArchivedAt, row.CreatedAt)
		return nil
	})
	if err != nil {
		return auth.Device{}, fmt.Errorf("store: no se pudo registrar el dispositivo: %w", err)
	}
	return d, nil
}

// ListDevices cumple auth.DeviceRepository.
func (s *Store) ListDevices(ctx context.Context, companyID, branchID uuid.UUID) ([]auth.Device, error) {
	out := []auth.Device{}
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		rows, err := q.ListBranchDevices(ctx, sqlcgen.ListBranchDevicesParams{CompanyID: companyID, BranchID: branchID})
		if err != nil {
			return err
		}
		for _, r := range rows {
			out = append(out, deviceFrom(r.ID, r.BranchID, r.Name, r.Kind, r.Paired, r.LastSeenAt, r.ArchivedAt, r.CreatedAt))
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("store: no se pudieron leer los dispositivos: %w", err)
	}
	return out, nil
}

// GetDevice cumple auth.DeviceRepository.
func (s *Store) GetDevice(ctx context.Context, companyID, branchID, deviceID uuid.UUID) (auth.Device, bool, error) {
	var d auth.Device
	found := false
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		r, err := q.GetBranchDevice(ctx, sqlcgen.GetBranchDeviceParams{CompanyID: companyID, BranchID: branchID, ID: deviceID})
		if found, err = foundOrErr(err, "leer el dispositivo"); err != nil || !found {
			return err
		}
		d = deviceFrom(r.ID, r.BranchID, r.Name, r.Kind, r.Paired, r.LastSeenAt, r.ArchivedAt, r.CreatedAt)
		return nil
	})
	return d, found, err
}

// ArchiveDevice cumple auth.DeviceRepository.
func (s *Store) ArchiveDevice(ctx context.Context, companyID, branchID, deviceID uuid.UUID, now time.Time) (bool, error) {
	var n int64
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		var err error
		n, err = q.ArchiveDevice(ctx, sqlcgen.ArchiveDeviceParams{Now: pgtype.Timestamptz{Time: now, Valid: true},
			CompanyID: companyID, BranchID: branchID, ID: deviceID})
		return err
	})
	if err != nil {
		return false, fmt.Errorf("store: no se pudo dar de baja el dispositivo: %w", err)
	}
	return n == 1, nil
}

// DeviceDetails cumple auth.DeviceRepository.
func (s *Store) DeviceDetails(ctx context.Context, companyID, deviceID uuid.UUID) (auth.DeviceDetails, bool, error) {
	var out auth.DeviceDetails
	found := false
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		r, err := q.GetDeviceDetails(ctx, sqlcgen.GetDeviceDetailsParams{CompanyID: companyID, ID: deviceID})
		if found, err = foundOrErr(err, "leer el dispositivo"); err != nil || !found {
			return err
		}
		out = auth.DeviceDetails{
			Device:     deviceFrom(r.ID, r.BranchID, r.Name, r.Kind, r.Paired, r.LastSeenAt, r.ArchivedAt, r.CreatedAt),
			BranchName: r.BranchName, CompanyID: r.CompanyID, CompanyName: r.CompanyName, PausedUntil: timePtr(r.PausedUntil),
		}
		return nil
	})
	return out, found, err
}

// CreatePairingCode cumple auth.DeviceRepository.
func (s *Store) CreatePairingCode(ctx context.Context, companyID, branchID, deviceID uuid.UUID, codeHash string, expiresAt, now time.Time) error {
	_, err := s.pool.Exec(ctx, `SELECT auth.create_pairing_code($1, $2, $3, $4, $5, $6)`, companyID, branchID, deviceID, codeHash, expiresAt, now)
	if err != nil {
		return fmt.Errorf("store: no se pudo guardar el código de emparejamiento: %w", err)
	}
	return nil
}

// RedeemPairingCode cumple auth.DeviceRepository. Emparejar de nuevo cierra las sesiones que tenía el dispositivo: se avisa,
// para que sus conexiones abiertas terminen ya. Si el código no sirve no hay fila, y tampoco aviso.
func (s *Store) RedeemPairingCode(ctx context.Context, codeHash, tokenHash string, now time.Time) (uuid.UUID, uuid.UUID, bool, error) {
	var deviceID, companyID, branchID uuid.UUID
	err := s.pool.QueryRow(ctx, `SELECT device_id, company_id, branch_id, pg_notify('umami_sessions', $4 || device_id::text)
		FROM auth.redeem_pairing_code($1, $2, $3)`, codeHash, tokenHash, now, string(events.NoticeDevice)+":").
		Scan(&deviceID, &companyID, &branchID, nil) // nil: pg_notify no devuelve nada que leer.
	found, err := foundOrErr(err, "canjear el código de emparejamiento")
	return deviceID, companyID, found, err
}

// DeviceByToken cumple auth.DeviceRepository.
func (s *Store) DeviceByToken(ctx context.Context, tokenHash string) (auth.StoredDevice, bool, error) {
	var d auth.StoredDevice
	var kind string
	err := s.pool.QueryRow(ctx, `
		SELECT id, company_id, branch_id, name, kind, last_seen_at, archived_at, paused_until
		FROM auth.device_by_token($1)`, tokenHash).
		Scan(&d.ID, &d.CompanyID, &d.BranchID, &d.Name, &kind, &d.LastSeenAt, &d.ArchivedAt, &d.PausedUntil)
	d.Kind = auth.DeviceKind(kind)
	found, err := foundOrErr(err, "reconocer el dispositivo")
	return d, found, err
}

// TouchDevice cumple auth.DeviceRepository.
func (s *Store) TouchDevice(ctx context.Context, deviceID uuid.UUID, now time.Time) error {
	if _, err := s.pool.Exec(ctx, `SELECT auth.touch_device($1, $2)`, deviceID, now); err != nil {
		return fmt.Errorf("store: no se pudo registrar la conexión del dispositivo: %w", err)
	}
	return nil
}

// RevokeDeviceSessions cumple auth.DeviceRepository.
func (s *Store) RevokeDeviceSessions(ctx context.Context, deviceID uuid.UUID, reason auth.RevokeReason, except *uuid.UUID, now time.Time) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, `SELECT auth.revoke_device_sessions($1, $2, $3, $4), pg_notify('umami_sessions', $5)`, deviceID, string(reason), except, now,
		deviceNotice(deviceID)).Scan(&n, nil)
	if err != nil {
		return 0, fmt.Errorf("store: no se pudieron cerrar las sesiones del dispositivo: %w", err)
	}
	return n, nil
}

// RevokeUserPINSessions cumple auth.DeviceRepository (función auth.revoke_user_pin_sessions, migración 00010).
func (s *Store) RevokeUserPINSessions(ctx context.Context, companyID, userID uuid.UUID, reason auth.RevokeReason, now time.Time) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, `SELECT auth.revoke_user_pin_sessions($1, $2, $3, $4), pg_notify('umami_sessions', $5)`, companyID, userID, string(reason), now,
		userNotice(userID)).Scan(&n, nil)
	if err != nil {
		return 0, fmt.Errorf("store: no se pudieron cerrar las sesiones de PIN de la persona: %w", err)
	}
	return n, nil
}

// RecordDevicePINFailure cumple auth.DeviceRepository.
func (s *Store) RecordDevicePINFailure(ctx context.Context, deviceID uuid.UUID, window time.Duration, now time.Time) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, `SELECT auth.record_device_pin_failure($1, $2, $3)`, deviceID, durationToInterval(window), now).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("store: no se pudo contar el PIN fallido del dispositivo: %w", err)
	}
	return n, nil
}

// PauseDevice cumple auth.DeviceRepository.
func (s *Store) PauseDevice(ctx context.Context, deviceID uuid.UUID, until time.Time) error {
	if _, err := s.pool.Exec(ctx, `SELECT auth.pause_device($1, $2)`, deviceID, until); err != nil {
		return fmt.Errorf("store: no se pudo pausar el dispositivo: %w", err)
	}
	return nil
}

// DeviceStaff cumple auth.DeviceRepository.
func (s *Store) DeviceStaff(ctx context.Context, companyID, branchID uuid.UUID) ([]auth.StaffMember, error) {
	out := []auth.StaffMember{}
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		rows, err := q.ListDeviceStaff(ctx, sqlcgen.ListDeviceStaffParams{CompanyID: companyID, BranchID: branchID})
		if err != nil {
			return err
		}
		for _, r := range rows {
			out = append(out, auth.StaffMember{UserID: r.UserID, Name: r.Name, Roles: r.Roles, CanTakeOrders: r.CanTakeOrders,
				PINIsTemporary: r.IsTemporary, LockedUntil: timePtr(r.LockedUntil), PINDisabled: r.PinDisabled})
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("store: no se pudo leer el personal del dispositivo: %w", err)
	}
	return out, nil
}

// IsActiveMember cumple auth.DeviceRepository.
func (s *Store) IsActiveMember(ctx context.Context, companyID, branchID, userID uuid.UUID) (bool, error) {
	var active bool
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		var err error
		active, err = q.IsActiveMember(ctx, sqlcgen.IsActiveMemberParams{CompanyID: companyID, BranchID: branchID, UserID: userID})
		return err
	})
	if err != nil {
		return false, fmt.Errorf("store: no se pudo revisar la asignación: %w", err)
	}
	return active, nil
}

// CreateStaff cumple auth.DeviceRepository: la persona (sin correo), su asignación, sus roles y su PIN temporal, en
// UNA transacción de la empresa. Si algo falla, no queda nada (ni una persona sin PIN).
func (s *Store) CreateStaff(ctx context.Context, n auth.NewStaff) (uuid.UUID, error) {
	userID := uuid.NewV7() // El id lo genera Go: la fila no se puede leer hasta tener su asignación (1.1.2).
	err := s.inCompanyTx(ctx, n.CompanyID, func(tx pgx.Tx, q *sqlcgen.Queries) error {
		if err := q.CreateUser(ctx, sqlcgen.CreateUserParams{ID: userID, Name: n.Name}); err != nil {
			return err
		}
		m, err := q.CreateMembership(ctx, sqlcgen.CreateMembershipParams{CompanyID: n.CompanyID, BranchID: n.BranchID,
			UserID: userID, CanTakeOrders: n.CanTakeOrders, CreatedBy: &n.CreatedBy})
		if err != nil {
			return err
		}
		for _, role := range n.Roles {
			if err := q.GrantRole(ctx, sqlcgen.GrantRoleParams{CompanyID: n.CompanyID, BranchID: n.BranchID, MembershipID: m.ID,
				Role: role, CreatedBy: &n.CreatedBy}); err != nil {
				return err
			}
		}
		_, err = tx.Exec(ctx, `SELECT auth.set_pin($1, $2, $3, true, $4)`, n.CompanyID, userID, n.PINHash, n.Now)
		return err
	})
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("store: no se pudo dar de alta a la persona: %w", err)
	}
	return userID, nil
}

// PINState cumple auth.DeviceRepository.
func (s *Store) PINState(ctx context.Context, companyID, userID uuid.UUID) (auth.PINState, bool, error) {
	var p auth.PINState
	err := s.pool.QueryRow(ctx, `
		SELECT pin_hash, is_temporary, failed_count, locked_until, disabled_at FROM auth.pin_state($1, $2)`, companyID, userID).
		Scan(&p.Hash, &p.IsTemporary, &p.FailedCount, &p.LockedUntil, &p.DisabledAt)
	found, err := foundOrErr(err, "leer el PIN")
	return p, found, err
}

// SetPIN cumple auth.DeviceRepository.
func (s *Store) SetPIN(ctx context.Context, companyID, userID uuid.UUID, hash string, temporary bool, now time.Time) error {
	if _, err := s.pool.Exec(ctx, `SELECT auth.set_pin($1, $2, $3, $4, $5)`, companyID, userID, hash, temporary, now); err != nil {
		return fmt.Errorf("store: no se pudo guardar el PIN: %w", err)
	}
	return nil
}

// RecordPINFailure cumple auth.DeviceRepository.
func (s *Store) RecordPINFailure(ctx context.Context, companyID, userID uuid.UUID, now time.Time) (int, error) {
	var n int
	if err := s.pool.QueryRow(ctx, `SELECT auth.record_pin_failure($1, $2, $3)`, companyID, userID, now).Scan(&n); err != nil {
		return 0, fmt.Errorf("store: no se pudo contar el PIN fallido: %w", err)
	}
	return n, nil
}

// LockPIN cumple auth.DeviceRepository.
func (s *Store) LockPIN(ctx context.Context, companyID, userID uuid.UUID, until, now time.Time) error {
	if _, err := s.pool.Exec(ctx, `SELECT auth.lock_pin($1, $2, $3, $4)`, companyID, userID, until, now); err != nil {
		return fmt.Errorf("store: no se pudo bloquear el PIN: %w", err)
	}
	return nil
}

// DisablePIN cumple auth.DeviceRepository.
func (s *Store) DisablePIN(ctx context.Context, companyID, userID uuid.UUID, now time.Time) error {
	if _, err := s.pool.Exec(ctx, `SELECT auth.disable_pin($1, $2, $3)`, companyID, userID, now); err != nil {
		return fmt.Errorf("store: no se pudo deshabilitar el PIN: %w", err)
	}
	return nil
}

// ResetPINFailures cumple auth.DeviceRepository.
func (s *Store) ResetPINFailures(ctx context.Context, companyID, userID uuid.UUID, now time.Time) error {
	if _, err := s.pool.Exec(ctx, `SELECT auth.reset_pin_failures($1, $2, $3)`, companyID, userID, now); err != nil {
		return fmt.Errorf("store: no se pudieron poner en cero los PIN fallidos: %w", err)
	}
	return nil
}
