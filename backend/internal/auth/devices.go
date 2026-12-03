package auth

import (
	"context" // Firma de DeviceRepository.
	"time"    // Instantes y duraciones.

	"uuid" // Ids.
)

// DeviceKind es el tipo de un dispositivo (devices.kind y DeviceKind del contrato).
type DeviceKind string

// Los tipos de dispositivo. Son los del CHECK de devices.kind; una prueba del store lo vigila.
const (
	DeviceTablet        DeviceKind = "tablet"         // Mesero.
	DeviceKitchenScreen DeviceKind = "kitchen_screen" // Cocina o barra: la sesión de PIN no vence por inactividad.
	DeviceRegister      DeviceKind = "register"       // Caja.
	DevicePhone         DeviceKind = "phone"          // Celular de la sucursal.
)

// Device es un dispositivo de la sucursal, sin su token (Device del contrato).
type Device struct {
	ID         uuid.UUID
	BranchID   uuid.UUID
	Name       string
	Kind       DeviceKind
	Paired     bool
	LastSeenAt *time.Time
	ArchivedAt *time.Time
	CreatedAt  time.Time
}

// DeviceDetails es un dispositivo con los nombres de su sucursal y su empresa (PairedDevice del contrato).
type DeviceDetails struct {
	Device      Device
	BranchName  string
	CompanyID   uuid.UUID
	CompanyName string
	// PausedUntil es hasta cuándo el dispositivo no acepta PIN (20 fallidos en 15 minutos); nil si no está pausado.
	PausedUntil *time.Time
}

// StoredDevice es un dispositivo como lo reconoce su token: lo que necesita el middleware.
type StoredDevice struct {
	ID          uuid.UUID
	CompanyID   uuid.UUID
	BranchID    uuid.UUID
	Name        string
	Kind        DeviceKind
	LastSeenAt  *time.Time
	ArchivedAt  *time.Time
	PausedUntil *time.Time
}

// DevicePrincipal es el dispositivo emparejado que hace una petición: lo que el middleware pone en el contexto.
type DevicePrincipal struct {
	DeviceID  uuid.UUID
	CompanyID uuid.UUID
	BranchID  uuid.UUID
	Kind      DeviceKind
}

// StaffMember es una persona que puede entrar con PIN (DeviceStaffMember y StaffMember del contrato).
type StaffMember struct {
	UserID         uuid.UUID
	Name           string
	Roles          []string
	CanTakeOrders  bool
	PINIsTemporary bool
	LockedUntil    *time.Time
	PINDisabled    bool
}

// PINState es el PIN de una persona en una empresa, con su hash: solo lo leen las funciones de auth.
type PINState struct {
	Hash        string
	IsTemporary bool
	FailedCount int
	LockedUntil *time.Time
	DisabledAt  *time.Time
}

// NewStaff son los datos de una persona nueva que entra con PIN (POST …/staff). El PIN ya viene como hash.
type NewStaff struct {
	CompanyID     uuid.UUID
	BranchID      uuid.UUID
	Name          string
	Roles         []string
	CanTakeOrders bool
	PINHash       string
	CreatedBy     uuid.UUID
	Now           time.Time
}

// DeviceRepository es lo que los dispositivos, el PIN y el personal necesitan guardar y leer. *store.Store la cumple:
// lo que se usa antes de saber la empresa (el token, el código, el PIN) va por las funciones de auth de las
// migraciones 00007 y 00008; lo demás, con la empresa declarada (InCompany). Sus pruebas corren contra PostgreSQL.
type DeviceRepository interface {
	// CreateDevice registra un dispositivo sin emparejar.
	CreateDevice(ctx context.Context, companyID, branchID uuid.UUID, name string, kind DeviceKind, createdBy uuid.UUID) (Device, error)
	// ListDevices devuelve los dispositivos de la sucursal, activos y dados de baja, del más nuevo al más viejo.
	ListDevices(ctx context.Context, companyID, branchID uuid.UUID) ([]Device, error)
	// GetDevice devuelve un dispositivo de la sucursal (activo o no).
	GetDevice(ctx context.Context, companyID, branchID, deviceID uuid.UUID) (Device, bool, error)
	// ArchiveDevice da de baja un dispositivo; false si no existía o ya estaba dado de baja.
	ArchiveDevice(ctx context.Context, companyID, branchID, deviceID uuid.UUID, now time.Time) (bool, error)
	// DeviceDetails devuelve el dispositivo con los nombres de su sucursal y empresa.
	DeviceDetails(ctx context.Context, companyID, deviceID uuid.UUID) (DeviceDetails, bool, error)
	// CreatePairingCode guarda la huella de un código nuevo y vence los anteriores del dispositivo.
	CreatePairingCode(ctx context.Context, companyID, branchID, deviceID uuid.UUID, codeHash string, expiresAt, now time.Time) error
	// RedeemPairingCode canjea un código vigente: le pone el token nuevo al dispositivo y cierra sus sesiones.
	RedeemPairingCode(ctx context.Context, codeHash, tokenHash string, now time.Time) (deviceID, companyID uuid.UUID, found bool, err error)
	// DeviceByToken reconoce un dispositivo por la huella de su token.
	DeviceByToken(ctx context.Context, tokenHash string) (StoredDevice, bool, error)
	// TouchDevice registra que el dispositivo se conectó.
	TouchDevice(ctx context.Context, deviceID uuid.UUID, now time.Time) error
	// RevokeDeviceSessions cierra las sesiones del dispositivo salvo except; devuelve cuántas.
	RevokeDeviceSessions(ctx context.Context, deviceID uuid.UUID, reason RevokeReason, except *uuid.UUID, now time.Time) (int, error)
	// RevokeUserPINSessions cierra las sesiones de PIN de una persona en la empresa, en todos sus dispositivos.
	RevokeUserPINSessions(ctx context.Context, companyID, userID uuid.UUID, reason RevokeReason, now time.Time) (int, error)
	// RecordDevicePINFailure suma un PIN fallido al dispositivo en su ventana y devuelve el total de la ventana.
	RecordDevicePINFailure(ctx context.Context, deviceID uuid.UUID, window time.Duration, now time.Time) (int, error)
	// PauseDevice hace que el dispositivo no acepte PIN hasta until.
	PauseDevice(ctx context.Context, deviceID uuid.UUID, until time.Time) error
	// DeviceStaff devuelve el personal con PIN de la sucursal, por nombre.
	DeviceStaff(ctx context.Context, companyID, branchID uuid.UUID) ([]StaffMember, error)
	// IsActiveMember dice si la persona tiene una asignación activa en la sucursal.
	IsActiveMember(ctx context.Context, companyID, branchID, userID uuid.UUID) (bool, error)
	// CreateStaff crea a la persona (sin correo), su asignación con roles y su PIN temporal, todo en una transacción.
	CreateStaff(ctx context.Context, n NewStaff) (uuid.UUID, error)
	// PINState devuelve el PIN de la persona en la empresa, con su hash.
	PINState(ctx context.Context, companyID, userID uuid.UUID) (PINState, bool, error)
	// SetPIN pone o cambia el PIN (temporal o no) y pone en cero intentos, bloqueo y deshabilitado.
	SetPIN(ctx context.Context, companyID, userID uuid.UUID, hash string, temporary bool, now time.Time) error
	// RecordPINFailure suma un PIN fallido seguido y devuelve el total.
	RecordPINFailure(ctx context.Context, companyID, userID uuid.UUID, now time.Time) (int, error)
	// LockPIN bloquea el PIN hasta until.
	LockPIN(ctx context.Context, companyID, userID uuid.UUID, until, now time.Time) error
	// DisablePIN deshabilita el PIN (10 fallidos seguidos).
	DisablePIN(ctx context.Context, companyID, userID uuid.UUID, now time.Time) error
	// ResetPINFailures pone en cero los fallidos y quita el bloqueo.
	ResetPINFailures(ctx context.Context, companyID, userID uuid.UUID, now time.Time) error
}
