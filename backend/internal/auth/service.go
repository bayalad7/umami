package auth

import (
	"context"   // Cancelación de cada operación.
	"errors"    // Errores con nombre y errors.Is.
	"fmt"       // Errores con contexto.
	"io"        // io.Discard: un logger que no escribe nada si no se da uno.
	"log/slog"  // Registrar cuando falla el registro de accesos.
	"net/netip" // La IP de la petición.
	"slices"    // slices.ContainsFunc para buscar la empresa elegida.
	"time"      // Instantes y duraciones.

	"uuid" // Ids.
)

// Los errores del dominio. httpapi los traduce a los códigos del contrato; nunca se compara su texto.
var (
	// ErrInvalidCredentials: el correo no existe, la contraseña no coincide, o la persona está archivada o no tiene
	// contraseña. Son el mismo error a propósito (ADR-0026 §3): no se revela si un correo está registrado.
	ErrInvalidCredentials = errors.New("auth: el correo o la contraseña no son correctos")
	// ErrUnauthenticated: no hay sesión, o venció, se cerró o su persona se archivó.
	ErrUnauthenticated = errors.New("auth: no hay una sesión válida")
	// ErrCompanyNotFound: la persona no tiene asignación activa en esa empresa (o la empresa no existe; igual).
	ErrCompanyNotFound = errors.New("auth: no tienes acceso a esa empresa")
	// ErrWrongSessionKind: la acción pide otro tipo de sesión (cambiar la contraseña desde una sesión de PIN).
	ErrWrongSessionKind = errors.New("auth: esta acción no se puede hacer con este tipo de sesión")
)

// LockedError dice que los intentos de un correo están bloqueados y hasta cuándo esperar.
type LockedError struct {
	RetryAfter time.Duration
}

// Error cumple la interfaz error.
func (e *LockedError) Error() string {
	return fmt.Sprintf("auth: demasiados intentos; espera %s", e.RetryAfter.Round(time.Second))
}

// RequestInfo son los datos de la petición que se guardan con la sesión y en el registro de accesos.
type RequestInfo struct {
	IP        netip.Addr
	UserAgent string
}

// Principal es quién hace la petición: lo que el middleware de httpapi pone en el contexto.
type Principal struct {
	SessionID uuid.UUID
	Kind      SessionKind
	UserID    uuid.UUID
	// CompanyID es nil si la persona todavía no elige empresa.
	CompanyID *uuid.UUID
	ExpiresAt time.Time
	// IdleExpiresAt es cuándo vence por inactividad si no se usa; nil si no vence así.
	IdleExpiresAt *time.Time
	// DeviceID es el dispositivo de una sesión pin; nil en las demás.
	DeviceID *uuid.UUID
	// BranchID, en una sesión pin, es la sucursal de su dispositivo: la sesión solo sirve ahí (ADR-0026 §5). Nil en
	// las demás, que sirven en todas las sucursales donde la persona trabaja.
	BranchID *uuid.UUID
	// MustChangePIN es verdadero en una sesión pin abierta con un PIN temporal: solo puede cambiarlo, ver su sesión
	// o salir (PIN_CHANGE_REQUIRED).
	MustChangePIN bool
}

// Issued es una sesión recién emitida: el Principal y el token, que se entrega UNA sola vez.
type Issued struct {
	Principal Principal
	Token     string
}

// SessionBranch es una sucursal de la empresa de la sesión con los roles de la persona (SessionBranch del
// contrato). Los roles son texto para no acoplar auth con identity; son las claves de identity.Role.
type SessionBranch struct {
	ID            uuid.UUID
	Name          string
	Roles         []string
	CanTakeOrders bool
}

// BranchSource da las sucursales y roles de una persona en una empresa. Lo cumple *store.Store (con InCompany);
// está aparte de Repository porque sí se lee con la empresa declarada.
type BranchSource interface {
	SessionBranches(ctx context.Context, companyID, userID uuid.UUID) ([]SessionBranch, error)
}

// SessionView es todo lo que responde GET /v1/auth/session (Session del contrato, sin el token).
type SessionView struct {
	Principal Principal
	User      UserInfo
	Company   *CompanyRef
	Companies []CompanyRef
	Branches  []SessionBranch
}

// PasswordHasher calcula y verifica hashes de contraseñas. *Hasher la cumple; es una interfaz para que las
// pruebas puedan contar cuántas veces se calcula (que un correo desconocido también pague el hash de relleno).
type PasswordHasher interface {
	Hash(ctx context.Context, password string) (string, error)
	Verify(ctx context.Context, password, encoded string) (ok, needsRehash bool, err error)
}

// Service es la autenticación con contraseña y las sesiones (ADR-0026 §1 a §3 y §9 a §10).
type Service struct {
	repo     Repository
	branches BranchSource
	hasher   PasswordHasher
	policy   Policy
	now      func() time.Time
	logger   *slog.Logger
	// dummyHash es el hash contra el que se compara cuando el correo no existe: así un correo desconocido tarda
	// lo mismo que uno registrado y el tiempo de respuesta no revela cuál es cuál (ADR-0026 §3).
	dummyHash string
}

// NewService crea el servicio. now es el reloj (time.Now en producción; uno fijo en las pruebas). logger es donde
// se avisa si falla el registro de accesos; con nil no se registra nada (pruebas).
//
// Calcula una vez el hash de relleno, con los mismos parámetros que los hashes reales.
func NewService(ctx context.Context, repo Repository, branches BranchSource, hasher PasswordHasher, policy Policy, now func() time.Time, logger *slog.Logger) (*Service, error) {
	dummy, err := hasher.Hash(ctx, "contraseña de relleno para igualar los tiempos")
	if err != nil {
		return nil, fmt.Errorf("auth: no se pudo preparar el hash de relleno: %w", err)
	}
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	return &Service{repo: repo, branches: branches, hasher: hasher, policy: policy, now: now, logger: logger, dummyHash: dummy}, nil
}

// Login inicia sesión con correo y contraseña.
//
// Cómo funciona:
//  1. Cuenta el intento ANTES de revisar la contraseña (startAttempt). Si el correo está bloqueado, o si el intento
//     ya pasa del límite (llegaron varios a la vez), responde LockedError sin revisarla.
//  2. Busca a la persona. Si no existe, compara contra el hash de relleno (mismo tiempo).
//  3. Si falla, bloquea si toca. Responde ErrInvalidCredentials en todos los casos.
//  4. Si acierta: pone el contador en cero, recalcula el hash si sus parámetros son viejos, elige la empresa si
//     solo tiene una y crea la sesión con un token nuevo.
func (s *Service) Login(ctx context.Context, email, password string, req RequestInfo) (Issued, error) {
	now := s.now()
	emailHash := EmailHash(email)

	if err := s.startAttempt(ctx, emailHash, req, now); err != nil {
		return Issued{}, err
	}

	rec, found, err := s.repo.FindLogin(ctx, email)
	if err != nil {
		return Issued{}, err
	}
	hash := s.dummyHash
	if found {
		hash = rec.PasswordHash
	}
	ok, needsRehash, err := s.hasher.Verify(ctx, password, hash)
	if err != nil {
		return Issued{}, err
	}
	if !found || !ok {
		var userID *uuid.UUID
		if found {
			userID = &rec.UserID
		}
		return Issued{}, s.attemptFailed(ctx, emailHash, userID, req, now)
	}

	if err := s.repo.ResetLoginFailures(ctx, emailHash, now); err != nil {
		return Issued{}, err
	}
	if needsRehash {
		if err := s.rehash(ctx, rec.UserID, password, now); err != nil {
			return Issued{}, err
		}
	}
	companies, err := s.repo.UserCompanies(ctx, rec.UserID)
	if err != nil {
		return Issued{}, err
	}
	var company *uuid.UUID
	if len(companies) == 1 {
		company = &companies[0].ID
	}
	issued, err := s.issue(ctx, KindPassword, rec.UserID, company, now.Add(s.policy.PasswordAbsolute), req, now)
	if err != nil {
		return Issued{}, err
	}
	s.record(ctx, Event{Kind: EventLoginSucceeded, UserID: &rec.UserID, CompanyID: company, IP: req.IP, UserAgent: req.UserAgent, Now: now})
	return issued, nil
}

// startAttempt cuenta un intento con ese correo antes de revisar la contraseña; devuelve nil si se puede revisar.
//
// Cómo funciona:
//  1. Lee el estado; si el correo está bloqueado, responde LockedError.
//  2. Suma el intento. Es atómico en la base: dos intentos a la vez reciben números distintos.
//  3. Solo deja revisar la contraseña si el número está dentro del límite (los primeros 5), o si ya hubo un bloqueo
//     que venció y este es el primer intento después (el número que sigue al que había). Los demás se bloquean sin
//     revisarla.
//  4. Si con este intento se llega al límite, escribe el bloqueo ANTES de revisar la contraseña: así los intentos
//     que lleguen mientras se calcula argon2id ya lo ven. Si la contraseña era correcta, el acierto lo quita.
//
// Por qué así (revisión de seguridad de la 1.2.2): si el intento se contara y el bloqueo se escribiera DESPUÉS de
// revisar, 20 peticiones simultáneas pasarían todas la revisión antes de que la quinta escribiera el bloqueo: 20
// contraseñas probadas en vez de 5. TestParallelAttemptsCheckAtMostFivePasswords lo vigila.
func (s *Service) startAttempt(ctx context.Context, emailHash string, req RequestInfo, now time.Time) error {
	state, err := s.repo.LoginState(ctx, emailHash)
	if err != nil {
		return err
	}
	if state.LockedUntil != nil && now.Before(*state.LockedUntil) {
		s.record(ctx, Event{Kind: EventLoginLocked, EmailHash: emailHash, IP: req.IP, UserAgent: req.UserAgent, Now: now})
		return &LockedError{RetryAfter: state.LockedUntil.Sub(now)}
	}
	failed, err := s.repo.RecordLoginFailure(ctx, emailHash, now)
	if err != nil {
		return err
	}
	afterExpiredLock := state.LockedUntil != nil && failed == state.FailedCount+1
	lock := s.policy.lockFor(failed)
	if lock > 0 {
		// Se bloquea ya, antes de revisar la contraseña (paso 4); el bloqueo crece con cada intento.
		if err := s.repo.LockLogin(ctx, emailHash, now.Add(lock), now); err != nil {
			return err
		}
	}
	if failed <= s.policy.LockAfter || afterExpiredLock {
		return nil
	}
	// Llegó de más junto con otros: se rechaza sin revisar la contraseña.
	s.record(ctx, Event{Kind: EventLoginLocked, EmailHash: emailHash, IP: req.IP, UserAgent: req.UserAgent, Now: now})
	return &LockedError{RetryAfter: lock}
}

// attemptFailed registra un intento fallido y devuelve ErrInvalidCredentials. El intento ya se contó y, si tocaba,
// el bloqueo ya se escribió en startAttempt.
func (s *Service) attemptFailed(ctx context.Context, emailHash string, userID *uuid.UUID, req RequestInfo, now time.Time) error {
	s.record(ctx, Event{Kind: EventLoginFailed, UserID: userID, EmailHash: emailHash, IP: req.IP, UserAgent: req.UserAgent, Now: now})
	return ErrInvalidCredentials
}

// rehash guarda un hash nuevo con los parámetros de hoy (la contraseña acaba de comprobarse).
func (s *Service) rehash(ctx context.Context, userID uuid.UUID, password string, now time.Time) error {
	hash, err := s.hasher.Hash(ctx, password)
	if err != nil {
		return err
	}
	return s.repo.SetPassword(ctx, userID, hash, now)
}

// issue crea una sesión con contraseña con un token nuevo.
func (s *Service) issue(ctx context.Context, kind SessionKind, userID uuid.UUID, company *uuid.UUID, expiresAt time.Time, req RequestInfo, now time.Time) (Issued, error) {
	return s.issueSession(ctx, sessionSpec{kind: kind, userID: userID, companyID: company, idle: s.policy.PasswordIdle,
		expiresAt: expiresAt}, req, now)
}

// sessionSpec son los datos de una sesión por emitir; cada tipo de sesión pone los suyos.
type sessionSpec struct {
	kind          SessionKind
	userID        uuid.UUID
	companyID     *uuid.UUID
	deviceID      *uuid.UUID
	branchID      *uuid.UUID // La sucursal del dispositivo, en las pin.
	mustChangePIN bool
	idle          time.Duration // 0 = no vence por inactividad (pantalla de cocina).
	expiresAt     time.Time
}

// issueSession guarda una sesión con un token nuevo y devuelve el Principal y el token (que se entrega una sola vez).
func (s *Service) issueSession(ctx context.Context, spec sessionSpec, req RequestInfo, now time.Time) (Issued, error) {
	token, hash := NewToken(PrefixSession)
	id, err := s.repo.CreateSession(ctx, NewSession{
		TokenHash: hash, Kind: spec.kind, UserID: spec.userID, CompanyID: spec.companyID, DeviceID: spec.deviceID,
		MustChangePIN: spec.mustChangePIN, IdleTimeout: spec.idle, ExpiresAt: spec.expiresAt, Now: now, IP: req.IP,
		UserAgent: req.UserAgent,
	})
	if err != nil {
		return Issued{}, err
	}
	p := Principal{SessionID: id, Kind: spec.kind, UserID: spec.userID, CompanyID: spec.companyID, ExpiresAt: spec.expiresAt,
		DeviceID: spec.deviceID, BranchID: spec.branchID, MustChangePIN: spec.mustChangePIN}
	if spec.idle > 0 {
		idle := now.Add(spec.idle)
		p.IdleExpiresAt = &idle
	}
	return Issued{Principal: p, Token: token}, nil
}

// Authenticate reconoce el token de una petición y devuelve quién es. Es lo que llama el middleware en cada
// petición con sesión.
//
// Cómo funciona: revisa el formato sin tocar la base; busca la sesión por la huella; la rechaza si está cerrada,
// venció (absoluta o por inactividad) o su persona se archivó; y registra el uso como mucho una vez por minuto.
func (s *Service) Authenticate(ctx context.Context, token string) (Principal, error) {
	if !WellFormed(PrefixSession, token) {
		return Principal{}, ErrUnauthenticated
	}
	stored, found, err := s.repo.SessionByToken(ctx, HashToken(token))
	if err != nil {
		return Principal{}, err
	}
	now := s.now()
	if !found || !stored.usable(now) {
		return Principal{}, ErrUnauthenticated
	}
	lastUsed := stored.LastUsedAt
	if now.Sub(lastUsed) >= s.policy.TouchEvery {
		if err := s.repo.TouchSession(ctx, stored.ID, now); err != nil {
			return Principal{}, err
		}
		lastUsed = now
	}
	stored.LastUsedAt = lastUsed
	return stored.principal(), nil
}

// usable dice si una sesión guardada todavía sirve: no se cerró, no venció (absoluta o por inactividad) y ni su persona ni su
// dispositivo se dieron de baja.
func (ss StoredSession) usable(now time.Time) bool {
	idle := ss.IdleTimeout > 0 && !now.Before(ss.LastUsedAt.Add(ss.IdleTimeout))
	return ss.RevokedAt == nil && !ss.UserArchived && !ss.DeviceArchived && now.Before(ss.ExpiresAt) && !idle
}

// principal arma quién es el dueño de una sesión guardada.
func (ss StoredSession) principal() Principal {
	p := Principal{SessionID: ss.ID, Kind: ss.Kind, UserID: ss.UserID, CompanyID: ss.CompanyID, ExpiresAt: ss.ExpiresAt,
		DeviceID: ss.DeviceID, BranchID: ss.DeviceBranchID, MustChangePIN: ss.MustChangePIN}
	if ss.IdleTimeout > 0 {
		idle := ss.LastUsedAt.Add(ss.IdleTimeout)
		p.IdleExpiresAt = &idle
	}
	return p
}

// Logout cierra la sesión de la petición.
func (s *Service) Logout(ctx context.Context, p Principal, req RequestInfo) error {
	now := s.now()
	if _, err := s.repo.RevokeSession(ctx, p.SessionID, ReasonLoggedOut, now); err != nil {
		return err
	}
	s.record(ctx, Event{Kind: EventLoggedOut, UserID: &p.UserID, CompanyID: p.CompanyID, IP: req.IP, UserAgent: req.UserAgent, Now: now})
	return nil
}

// LogoutAll cierra todas las sesiones de la persona, incluida la de la petición.
func (s *Service) LogoutAll(ctx context.Context, p Principal, req RequestInfo) error {
	now := s.now()
	if _, err := s.repo.RevokeUserSessions(ctx, p.UserID, ReasonLoggedOutEverywhere, nil, now); err != nil {
		return err
	}
	s.record(ctx, Event{Kind: EventLoggedOutEverywhere, UserID: &p.UserID, CompanyID: p.CompanyID, IP: req.IP, UserAgent: req.UserAgent, Now: now})
	return nil
}

// SelectCompany cambia la empresa de la sesión: emite una sesión nueva (token nuevo) con la misma caducidad
// absoluta y cierra la anterior (ADR-0026 §1: renovar al cambiar de privilegios).
func (s *Service) SelectCompany(ctx context.Context, p Principal, companyID uuid.UUID, req RequestInfo) (Issued, error) {
	if p.Kind != KindPassword {
		return Issued{}, ErrWrongSessionKind // Una sesión de PIN está atada a la empresa de su dispositivo.
	}
	companies, err := s.repo.UserCompanies(ctx, p.UserID)
	if err != nil {
		return Issued{}, err
	}
	// ContainsFunc recorre la lista y devuelve true si la función da true para algún elemento.
	if !slices.ContainsFunc(companies, func(c CompanyRef) bool { return c.ID == companyID }) {
		return Issued{}, ErrCompanyNotFound
	}
	now := s.now()
	issued, err := s.issue(ctx, p.Kind, p.UserID, &companyID, p.ExpiresAt, req, now)
	if err != nil {
		return Issued{}, err
	}
	if _, err := s.repo.RevokeSession(ctx, p.SessionID, ReasonCompanyChanged, now); err != nil {
		return Issued{}, err
	}
	s.record(ctx, Event{Kind: EventCompanySelected, UserID: &p.UserID, CompanyID: &companyID, IP: req.IP, UserAgent: req.UserAgent, Now: now})
	return issued, nil
}

// ChangePassword cambia la contraseña: pide la actual (OWASP), cierra las demás sesiones y emite una sesión nueva
// para quien la cambió. Los intentos con una contraseña actual equivocada cuentan para el bloqueo de su correo.
func (s *Service) ChangePassword(ctx context.Context, p Principal, current, next string, req RequestInfo) (Issued, error) {
	if p.Kind != KindPassword {
		return Issued{}, ErrWrongSessionKind
	}
	if fe := ValidateNewPassword("/new_password", next); fe != nil {
		return Issued{}, &ValidationError{Fields: []FieldError{*fe}}
	}
	info, found, err := s.repo.UserInfo(ctx, p.UserID)
	if err != nil {
		return Issued{}, err
	}
	hash, hasPassword, err := s.repo.PasswordHash(ctx, p.UserID)
	if err != nil {
		return Issued{}, err
	}
	if !found || !hasPassword || info.Email == nil {
		return Issued{}, ErrUnauthenticated // La persona se archivó o ya no tiene contraseña: la sesión no sirve.
	}
	now := s.now()
	emailHash := EmailHash(*info.Email)
	if err := s.startAttempt(ctx, emailHash, req, now); err != nil {
		return Issued{}, err
	}
	ok, _, err := s.hasher.Verify(ctx, current, hash)
	if err != nil {
		return Issued{}, err
	}
	if !ok {
		return Issued{}, s.attemptFailed(ctx, emailHash, &p.UserID, req, now)
	}
	if err := s.repo.ResetLoginFailures(ctx, emailHash, now); err != nil {
		return Issued{}, err
	}
	newHash, err := s.hasher.Hash(ctx, next)
	if err != nil {
		return Issued{}, err
	}
	if err := s.repo.SetPassword(ctx, p.UserID, newHash, now); err != nil {
		return Issued{}, err
	}
	issued, err := s.issue(ctx, KindPassword, p.UserID, p.CompanyID, now.Add(s.policy.PasswordAbsolute), req, now)
	if err != nil {
		return Issued{}, err
	}
	if _, err := s.repo.RevokeUserSessions(ctx, p.UserID, ReasonPasswordChanged, &issued.Principal.SessionID, now); err != nil {
		return Issued{}, err
	}
	s.record(ctx, Event{Kind: EventPasswordChanged, UserID: &p.UserID, CompanyID: p.CompanyID, IP: req.IP, UserAgent: req.UserAgent, Now: now})
	return issued, nil
}

// ResetPassword pone una contraseña nueva a una persona por su correo y cierra todas sus sesiones. Solo lo usa
// cmd/admin, que corre en el servidor (el superadministrador, mientras no haya envío de correo: ADR-0026 §2).
func (s *Service) ResetPassword(ctx context.Context, email, password string) error {
	if fe := ValidateNewPassword("password", password); fe != nil {
		return &ValidationError{Fields: []FieldError{*fe}}
	}
	userID, found, err := s.repo.UserIDByEmail(ctx, email)
	if err != nil {
		return err
	}
	if !found {
		return fmt.Errorf("auth: no hay una persona activa con el correo %q", email)
	}
	now := s.now()
	hash, err := s.hasher.Hash(ctx, password)
	if err != nil {
		return err
	}
	if err := s.repo.SetPassword(ctx, userID, hash, now); err != nil {
		return err
	}
	if _, err := s.repo.RevokeUserSessions(ctx, userID, ReasonPasswordChanged, nil, now); err != nil {
		return err
	}
	if err := s.repo.ResetLoginFailures(ctx, EmailHash(email), now); err != nil {
		return err
	}
	return s.repo.RecordEvent(ctx, Event{Kind: EventPasswordResetByAdmin, UserID: &userID, Now: now})
}

// Session arma la vista de la sesión: la persona, sus empresas, la elegida y sus sucursales con roles. Los roles
// se leen frescos en cada llamada (ADR-0026 §1).
func (s *Service) Session(ctx context.Context, p Principal) (SessionView, error) {
	info, found, err := s.repo.UserInfo(ctx, p.UserID)
	if err != nil {
		return SessionView{}, err
	}
	if !found {
		return SessionView{}, ErrUnauthenticated
	}
	companies, err := s.repo.UserCompanies(ctx, p.UserID)
	if err != nil {
		return SessionView{}, err
	}
	view := SessionView{Principal: p, User: info, Companies: companies, Branches: []SessionBranch{}}
	if p.CompanyID == nil {
		return view, nil
	}
	// La empresa de la sesión puede ya no estar en la lista (le quitaron la asignación después de entrar): entonces
	// la sesión sigue, pero sin empresa ni sucursales, y las rutas de negocio responden COMPANY_NOT_SELECTED.
	i := slices.IndexFunc(companies, func(c CompanyRef) bool { return c.ID == *p.CompanyID })
	if i < 0 {
		view.Principal.CompanyID = nil
		return view, nil
	}
	view.Company = &companies[i]
	branches, err := s.branches.SessionBranches(ctx, *p.CompanyID, p.UserID)
	if err != nil {
		return SessionView{}, err
	}
	if p.BranchID == nil {
		view.Branches = branches
		return view, nil
	}
	// Una sesión pin está atada a la empresa y la sucursal de su dispositivo: solo se muestran esas (contrato,
	// Session: «En una sesión pin, branches tiene solo la sucursal del dispositivo»).
	view.Companies = []CompanyRef{companies[i]}
	for _, b := range branches {
		if b.ID == *p.BranchID {
			view.Branches = append(view.Branches, b)
		}
	}
	return view, nil
}

// record guarda un evento en el registro de accesos. Si falla, no se tumba el inicio de sesión (dejar sin entrar al
// cajero sería peor), pero se avisa en el registro del servidor con el tipo de evento, sin datos personales: el
// registro de accesos es un control de seguridad y su falla no puede pasar desapercibida (revisión de la 1.2.2).
func (s *Service) record(ctx context.Context, e Event) {
	if err := s.repo.RecordEvent(ctx, e); err != nil {
		s.logger.Error("no se guardó un evento del registro de accesos", "kind", string(e.Kind), "error", err)
	}
}

// Revoke cierra una sesión sin pasar por el registro de «cerró sesión». Lo usa httpapi para descartar una sesión
// recién emitida cuando no pudo entregarla (la respuesta falló): así no queda una sesión abierta que nadie tiene.
func (s *Service) Revoke(ctx context.Context, p Principal) error {
	_, err := s.repo.RevokeSession(ctx, p.SessionID, ReasonLoggedOut, s.now())
	return err
}
