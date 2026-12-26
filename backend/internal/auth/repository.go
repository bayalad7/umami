// Package auth es el dominio de la autenticación: contraseñas, tokens, sesiones y límites de intentos
// (ADR-0026).
//
// No importa HTTP ni el store (CLAUDE.md, «Reglas de Go»): las reglas viven aquí y los datos se piden por la
// interfaz Repository, que en producción cumple *store.Store (con las funciones del esquema auth de
// PostgreSQL) y en las pruebas un repositorio en memoria.
package auth

import (
	"context"   // Cancelación y tiempo máximo de cada llamada al repositorio.
	"net/netip" // netip.Addr: una dirección IP como valor (sin asignar memoria), la de la petición.
	"time"      // Instantes y duraciones de las sesiones.

	"uuid" // Ids de personas, empresas y sesiones (UUIDv7, ADR-0013).
)

// SessionKind dice cómo se inició una sesión (sessions.kind y SessionKind del contrato).
type SessionKind string

// Los tipos de sesión. PIN llega en la 1.2.3 y Customer con el código del cliente (P-062).
const (
	KindPassword SessionKind = "password"
	KindPIN      SessionKind = "pin"
	KindCustomer SessionKind = "customer"
)

// RevokeReason dice por qué se cerró una sesión (sessions.revoked_reason).
type RevokeReason string

// Los motivos de cierre. Son los del CHECK de sessions.revoked_reason; una prueba del store lo vigila.
const (
	ReasonLoggedOut           RevokeReason = "logged_out"
	ReasonLoggedOutEverywhere RevokeReason = "logged_out_everywhere"
	ReasonPasswordChanged     RevokeReason = "password_changed"
	ReasonCompanyChanged      RevokeReason = "company_changed"
	ReasonAccessRemoved       RevokeReason = "access_removed"
	// Desde la 1.2.3 (dispositivos y PIN).
	ReasonDeviceRevoked    RevokeReason = "device_revoked"     // Se dio de baja o se volvió a emparejar el dispositivo.
	ReasonReplacedOnDevice RevokeReason = "replaced_on_device" // Otra persona entró en el mismo dispositivo.
	ReasonPINChanged       RevokeReason = "pin_changed"        // Se cambió el PIN: se emitió otra sesión.
)

// EventKind es el tipo de un evento del registro de accesos (auth_events.kind).
type EventKind string

// Los eventos del registro de accesos (ADR-0026 §10). Son los del CHECK de auth_events.kind.
const (
	EventLoginSucceeded       EventKind = "login_succeeded"
	EventLoginFailed          EventKind = "login_failed"
	EventLoginLocked          EventKind = "login_locked"
	EventLoggedOut            EventKind = "logged_out"
	EventLoggedOutEverywhere  EventKind = "logged_out_everywhere"
	EventCompanySelected      EventKind = "company_selected"
	EventPasswordChanged      EventKind = "password_changed"
	EventPasswordResetByAdmin EventKind = "password_reset_by_admin"
	// Desde la 1.2.3 (dispositivos y PIN).
	EventPINSucceeded    EventKind = "pin_succeeded"
	EventPINFailed       EventKind = "pin_failed"
	EventPINLocked       EventKind = "pin_locked"
	EventPINDisabled     EventKind = "pin_disabled"
	EventPINChanged      EventKind = "pin_changed"
	EventPINResetByAdmin EventKind = "pin_reset_by_admin"
	EventDevicePaired    EventKind = "device_paired"
	EventDeviceRevoked   EventKind = "device_revoked"
	EventStaffCreated    EventKind = "staff_created"
	EventApprovalGranted EventKind = "approval_granted"
	// Desde la 1.3.4 (invitaciones por correo, CU-040).
	EventInvitationCreated  EventKind = "invitation_created"  // UserID es quien invitó.
	EventInvitationAccepted EventKind = "invitation_accepted" // UserID es quien aceptó.
)

// LoginRecord es lo que devuelve buscar a una persona por su correo: su id y el hash de su contraseña.
type LoginRecord struct {
	UserID       uuid.UUID
	PasswordHash string
}

// UserInfo es el nombre y el correo de una persona, para la respuesta de la sesión.
type UserInfo struct {
	ID   uuid.UUID
	Name string
	// Email es nil para quien solo entra con PIN.
	Email *string
}

// CompanyRef es una empresa con lo mínimo para mostrarla (CompanyRef del contrato).
type CompanyRef struct {
	ID   uuid.UUID
	Name string
}

// NewSession son los datos de una sesión por guardar. El token NO va aquí: solo su huella.
type NewSession struct {
	TokenHash string
	Kind      SessionKind
	UserID    uuid.UUID
	// CompanyID es nil mientras la persona, con asignaciones en varias empresas, no elige una.
	CompanyID *uuid.UUID
	// DeviceID es el dispositivo de una sesión pin; nil en las demás.
	DeviceID *uuid.UUID
	// MustChangePIN marca una sesión pin abierta con un PIN temporal.
	MustChangePIN bool
	// IdleTimeout es el tiempo sin uso tras el cual vence; 0 si no vence por inactividad.
	IdleTimeout time.Duration
	ExpiresAt   time.Time
	Now         time.Time
	// IP es la dirección de la petición; el valor cero (IP.IsValid() == false) se guarda como nulo.
	IP        netip.Addr
	UserAgent string
}

// StoredSession es una sesión como está guardada, abierta o no. Valid decide si todavía sirve.
type StoredSession struct {
	ID          uuid.UUID
	Kind        SessionKind
	UserID      uuid.UUID
	CompanyID   *uuid.UUID
	CreatedAt   time.Time
	LastUsedAt  time.Time
	IdleTimeout time.Duration // 0 = no vence por inactividad.
	ExpiresAt   time.Time
	RevokedAt   *time.Time
	// RevokedReason es por qué se cerró. Solo la trae SessionByID; vacía si sigue abierta.
	RevokedReason RevokeReason
	UserArchived  bool
	// DeviceID, DeviceBranchID y DeviceArchived son de las sesiones pin: su dispositivo, la sucursal de ese
	// dispositivo y si se dio de baja.
	DeviceID       *uuid.UUID
	DeviceBranchID *uuid.UUID
	DeviceArchived bool
	// MustChangePIN marca una sesión abierta con un PIN temporal.
	MustChangePIN bool
}

// LoginState son los intentos fallidos seguidos de un correo y su bloqueo.
type LoginState struct {
	FailedCount int
	// LockedUntil es nil si el correo no está bloqueado.
	LockedUntil *time.Time
}

// Event es una línea del registro de accesos. Nunca lleva contraseñas, PIN ni tokens.
type Event struct {
	Kind      EventKind
	UserID    *uuid.UUID
	CompanyID *uuid.UUID
	// DeviceID es el dispositivo donde pasó; nil si no fue en uno emparejado.
	DeviceID *uuid.UUID
	// EmailHash es la huella del correo en los intentos de inicio de sesión; "" si no aplica.
	EmailHash string
	IP        netip.Addr
	UserAgent string
	Now       time.Time
}

// Repository es lo que la autenticación necesita guardar y leer. *store.Store la cumple con las funciones del
// esquema auth de PostgreSQL (migración 00007); las pruebas de este paquete usan uno en memoria.
//
// Los métodos con «found bool» devuelven false (y error nil) cuando no hay fila: no encontrar a alguien no es
// una falla, es un resultado.
type Repository interface {
	// FindLogin busca a la persona activa con ese correo y con contraseña.
	FindLogin(ctx context.Context, email string) (rec LoginRecord, found bool, err error)
	// UserInfo devuelve el nombre y el correo de una persona activa.
	UserInfo(ctx context.Context, userID uuid.UUID) (info UserInfo, found bool, err error)
	// UserCompanies devuelve las empresas activas donde la persona tiene una asignación activa, por nombre.
	UserCompanies(ctx context.Context, userID uuid.UUID) ([]CompanyRef, error)
	// CreateSession guarda una sesión y devuelve su id.
	CreateSession(ctx context.Context, s NewSession) (uuid.UUID, error)
	// SessionByToken busca la sesión por la huella de su token (abierta o no).
	SessionByToken(ctx context.Context, tokenHash string) (s StoredSession, found bool, err error)
	// TouchSession registra el uso de una sesión abierta.
	TouchSession(ctx context.Context, sessionID uuid.UUID, now time.Time) error
	// RevokeSession cierra una sesión; devuelve si estaba abierta.
	RevokeSession(ctx context.Context, sessionID uuid.UUID, reason RevokeReason, now time.Time) (bool, error)
	// RevokeUserSessions cierra las sesiones abiertas de una persona salvo except (nil = todas); devuelve cuántas.
	RevokeUserSessions(ctx context.Context, userID uuid.UUID, reason RevokeReason, except *uuid.UUID, now time.Time) (int, error)
	// LoginState devuelve los fallidos seguidos y el bloqueo de un correo (por su huella).
	LoginState(ctx context.Context, emailHash string) (LoginState, error)
	// RecordLoginFailure suma un fallido y devuelve el total seguido.
	RecordLoginFailure(ctx context.Context, emailHash string, now time.Time) (int, error)
	// LockLogin bloquea los intentos de un correo hasta until.
	LockLogin(ctx context.Context, emailHash string, until, now time.Time) error
	// ResetLoginFailures pone en cero los fallidos de un correo y quita su bloqueo.
	ResetLoginFailures(ctx context.Context, emailHash string, now time.Time) error
	// PasswordHash devuelve el hash de la contraseña de una persona activa; found es false si no tiene.
	PasswordHash(ctx context.Context, userID uuid.UUID) (hash string, found bool, err error)
	// SetPassword pone o cambia el hash de la contraseña de una persona.
	SetPassword(ctx context.Context, userID uuid.UUID, hash string, now time.Time) error
	// UserIDByEmail busca el id de una persona activa por su correo, tenga o no contraseña (solo cmd/admin).
	UserIDByEmail(ctx context.Context, email string) (id uuid.UUID, found bool, err error)
	// RecordEvent agrega una línea al registro de accesos.
	RecordEvent(ctx context.Context, e Event) error
}
