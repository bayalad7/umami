package auth

import (
	"context" // Cancelación de cada operación.
	"time"    // Instantes.

	"uuid" // Ids.

	"github.com/bayalad7/umami/backend/internal/text" // Limpiar y revisar los nombres que escribe una persona.
)

// DeviceService son los dispositivos emparejados, el PIN y el alta del personal con PIN (ADR-0026 §5, CU-023).
//
// Usa el Service de contraseñas para lo que comparten (emitir sesiones, el hasher, el reloj, la política y el registro
// de accesos) y un DeviceRepository para lo suyo. Sus pruebas corren contra PostgreSQL (device_service_test.go).
type DeviceService struct {
	svc  *Service
	repo DeviceRepository
}

// NewDeviceService crea el servicio de dispositivos sobre el de contraseñas.
func NewDeviceService(svc *Service, repo DeviceRepository) *DeviceService {
	return &DeviceService{svc: svc, repo: repo}
}

// event guarda un evento del registro de accesos (ver Service.record).
func (d *DeviceService) event(ctx context.Context, e Event) { d.svc.record(ctx, e) }

// ---------------------------------------------------------------------------------------------------------------
// El dispositivo que hace la petición
// ---------------------------------------------------------------------------------------------------------------

// Authenticate reconoce el token de un dispositivo emparejado. Lo rechaza si no existe, se dio de baja o pasó más de
// 30 días sin conectarse; registra la conexión como mucho una vez por minuto.
func (d *DeviceService) Authenticate(ctx context.Context, token string) (DevicePrincipal, *time.Time, error) {
	if !WellFormed(PrefixDevice, token) {
		return DevicePrincipal{}, nil, ErrUnauthenticated
	}
	dev, found, err := d.repo.DeviceByToken(ctx, HashToken(token))
	if err != nil {
		return DevicePrincipal{}, nil, err
	}
	now := d.svc.now()
	if !found || dev.ArchivedAt != nil || (dev.LastSeenAt != nil && !now.Before(dev.LastSeenAt.Add(d.svc.policy.DeviceIdleExpiry))) {
		return DevicePrincipal{}, nil, ErrUnauthenticated
	}
	if dev.LastSeenAt == nil || now.Sub(*dev.LastSeenAt) >= d.svc.policy.TouchEvery {
		if err := d.repo.TouchDevice(ctx, dev.ID, now); err != nil {
			return DevicePrincipal{}, nil, err
		}
	}
	return DevicePrincipal{DeviceID: dev.ID, CompanyID: dev.CompanyID, BranchID: dev.BranchID, Kind: dev.Kind}, dev.PausedUntil, nil
}

// Details devuelve el dispositivo con los nombres de su sucursal y empresa (GET /v1/device).
func (d *DeviceService) Details(ctx context.Context, dp DevicePrincipal) (DeviceDetails, error) {
	det, found, err := d.repo.DeviceDetails(ctx, dp.CompanyID, dp.DeviceID)
	if err != nil {
		return DeviceDetails{}, err
	}
	if !found {
		return DeviceDetails{}, ErrUnauthenticated
	}
	return det, nil
}

// Staff devuelve el personal con PIN de la sucursal del dispositivo (GET /v1/device/staff).
func (d *DeviceService) Staff(ctx context.Context, dp DevicePrincipal) ([]StaffMember, error) {
	return d.repo.DeviceStaff(ctx, dp.CompanyID, dp.BranchID)
}

// ---------------------------------------------------------------------------------------------------------------
// Registrar, emparejar y dar de baja (permiso ManageDevices; el permiso lo revisa httpapi)
// ---------------------------------------------------------------------------------------------------------------

// validDeviceKinds son los tipos que acepta el contrato.
var validDeviceKinds = map[DeviceKind]bool{DeviceTablet: true, DeviceKitchenScreen: true, DeviceRegister: true, DevicePhone: true}

// CreateDevice registra un dispositivo y devuelve su código de emparejamiento (se muestra una sola vez).
func (d *DeviceService) CreateDevice(ctx context.Context, actor Principal, branchID uuid.UUID, name string, kind DeviceKind) (Device, string, time.Time, error) {
	var fields []FieldError
	name, ok := text.CleanName(name, 60) // Sin espacios en las orillas ni caracteres de control (internal/text).
	if !ok {
		fields = append(fields, FieldError{"/name", "VALIDATION_FAILED", "Escribe un nombre de 1 a 60 caracteres («Tablet de sala»)."})
	}
	if !validDeviceKinds[kind] {
		fields = append(fields, FieldError{"/kind", "VALIDATION_FAILED", "Elige el tipo: tablet, kitchen_screen, register o phone."})
	}
	if len(fields) > 0 {
		return Device{}, "", time.Time{}, &ValidationError{Fields: fields}
	}
	dev, err := d.repo.CreateDevice(ctx, *actor.CompanyID, branchID, name, kind, actor.UserID)
	if err != nil {
		return Device{}, "", time.Time{}, err
	}
	code, expires, err := d.newCode(ctx, *actor.CompanyID, branchID, dev.ID)
	return dev, code, expires, err
}

// NewPairingCode emite un código nuevo para volver a emparejar un dispositivo (anula el anterior sin usar).
func (d *DeviceService) NewPairingCode(ctx context.Context, actor Principal, branchID, deviceID uuid.UUID) (Device, string, time.Time, error) {
	dev, found, err := d.repo.GetDevice(ctx, *actor.CompanyID, branchID, deviceID)
	switch {
	case err != nil:
		return Device{}, "", time.Time{}, err
	case !found:
		return Device{}, "", time.Time{}, ErrNotFound
	case dev.ArchivedAt != nil:
		return Device{}, "", time.Time{}, ErrDeviceArchived
	}
	code, expires, err := d.newCode(ctx, *actor.CompanyID, branchID, deviceID)
	return dev, code, expires, err
}

// newCode crea y guarda un código de emparejamiento.
func (d *DeviceService) newCode(ctx context.Context, companyID, branchID, deviceID uuid.UUID) (string, time.Time, error) {
	now := d.svc.now()
	code, hash := NewPairingCode()
	expires := now.Add(d.svc.policy.PairingCodeTTL)
	if err := d.repo.CreatePairingCode(ctx, companyID, branchID, deviceID, hash, expires, now); err != nil {
		return "", time.Time{}, err
	}
	return code, expires, nil
}

// RevokeDevice da de baja un dispositivo: su token deja de servir y se cierran sus sesiones. Repetirlo no cambia nada.
func (d *DeviceService) RevokeDevice(ctx context.Context, actor Principal, branchID, deviceID uuid.UUID, req RequestInfo) (Device, error) {
	now := d.svc.now()
	archived, err := d.repo.ArchiveDevice(ctx, *actor.CompanyID, branchID, deviceID, now)
	if err != nil {
		return Device{}, err
	}
	dev, found, err := d.repo.GetDevice(ctx, *actor.CompanyID, branchID, deviceID)
	if err != nil {
		return Device{}, err
	}
	if !found {
		return Device{}, ErrNotFound
	}
	if archived {
		if _, err := d.repo.RevokeDeviceSessions(ctx, deviceID, ReasonDeviceRevoked, nil, now); err != nil {
			return Device{}, err
		}
		d.event(ctx, Event{Kind: EventDeviceRevoked, UserID: &actor.UserID, CompanyID: actor.CompanyID, DeviceID: &deviceID,
			IP: req.IP, UserAgent: req.UserAgent, Now: now})
	}
	return dev, nil
}

// ListDevices devuelve los dispositivos de la sucursal.
func (d *DeviceService) ListDevices(ctx context.Context, actor Principal, branchID uuid.UUID) ([]Device, error) {
	return d.repo.ListDevices(ctx, *actor.CompanyID, branchID)
}

// Pair canjea un código de emparejamiento desde el equipo nuevo, sin sesión, y devuelve el dispositivo y su token
// (que se entrega una sola vez). Un código mal escrito, usado o vencido da el mismo ErrInvalidPairingCode.
func (d *DeviceService) Pair(ctx context.Context, input string, req RequestInfo) (DeviceDetails, string, error) {
	code, ok := NormalizePairingCode(input)
	if !ok {
		return DeviceDetails{}, "", ErrInvalidPairingCode
	}
	now := d.svc.now()
	token, tokenHash := NewToken(PrefixDevice)
	deviceID, companyID, found, err := d.repo.RedeemPairingCode(ctx, hashPairingCode(code), tokenHash, now)
	if err != nil {
		return DeviceDetails{}, "", err
	}
	if !found {
		return DeviceDetails{}, "", ErrInvalidPairingCode
	}
	d.event(ctx, Event{Kind: EventDevicePaired, CompanyID: &companyID, DeviceID: &deviceID, IP: req.IP, UserAgent: req.UserAgent, Now: now})
	det, found, err := d.repo.DeviceDetails(ctx, companyID, deviceID)
	if err != nil {
		return DeviceDetails{}, "", err
	}
	if !found {
		return DeviceDetails{}, "", ErrInvalidPairingCode
	}
	return det, token, nil
}

// ---------------------------------------------------------------------------------------------------------------
// Entrar con PIN y cambiarlo
// ---------------------------------------------------------------------------------------------------------------

// PINLogin entra con PIN en un dispositivo emparejado: la persona elegida y su PIN. Crea una sesión pin atada al
// dispositivo y a su sucursal, y cierra la que hubiera en el dispositivo (cambio rápido de usuario).
//
// Cómo funciona:
//  1. Si el dispositivo está pausado (20 fallidos en 15 minutos), DevicePausedError sin revisar nada.
//  2. Si la persona no trabaja en la sucursal o no tiene PIN, compara contra el hash de relleno (mismo tiempo) y
//     responde ErrInvalidPIN: no se revela quién tiene PIN.
//  3. Cuenta el intento ANTES de revisar el PIN y bloquea si toca (startPINAttempt), como en la contraseña.
//  4. Si falla: deshabilita a los 10, cuenta el fallido en el dispositivo y lo pausa a los 20.
//  5. Si acierta: pone en cero los fallidos, cierra la sesión anterior del dispositivo y emite la nueva: 15 minutos
//     sin uso (ninguno en cocina o barra), 12 horas en total, con must_change_pin si el PIN es temporal.
func (d *DeviceService) PINLogin(ctx context.Context, dp DevicePrincipal, pausedUntil *time.Time, userID uuid.UUID, pin string, req RequestInfo) (Issued, error) {
	now := d.svc.now()
	if pausedUntil != nil && now.Before(*pausedUntil) {
		return Issued{}, &DevicePausedError{RetryAfter: pausedUntil.Sub(now)}
	}
	member, err := d.repo.IsActiveMember(ctx, dp.CompanyID, dp.BranchID, userID)
	if err != nil {
		return Issued{}, err
	}
	state, hasPIN := PINState{}, false
	if member {
		if state, hasPIN, err = d.repo.PINState(ctx, dp.CompanyID, userID); err != nil {
			return Issued{}, err
		}
	}
	if !hasPIN {
		// Mismo trabajo que un PIN real, para que el tiempo no diga quién tiene PIN.
		if _, _, err := d.svc.hasher.Verify(ctx, pin, d.svc.dummyHash); err != nil {
			return Issued{}, err
		}
		return Issued{}, d.pinFailed(ctx, dp, nil, 0, true, req, now)
	}
	failed, err := d.startPINAttempt(ctx, dp, userID, state, true, req, now)
	if err != nil {
		return Issued{}, err
	}
	ok, _, err := d.svc.hasher.Verify(ctx, pin, state.Hash)
	if err != nil {
		return Issued{}, err
	}
	if !ok {
		return Issued{}, d.pinFailed(ctx, dp, &userID, failed, true, req, now)
	}
	if err := d.repo.ResetPINFailures(ctx, dp.CompanyID, userID, now); err != nil {
		return Issued{}, err
	}
	if _, err := d.repo.RevokeDeviceSessions(ctx, dp.DeviceID, ReasonReplacedOnDevice, nil, now); err != nil {
		return Issued{}, err
	}
	issued, err := d.svc.issueSession(ctx, d.pinSession(dp, userID, state.IsTemporary, now.Add(d.svc.policy.PINAbsolute)), req, now)
	if err != nil {
		return Issued{}, err
	}
	d.event(ctx, Event{Kind: EventPINSucceeded, UserID: &userID, CompanyID: &dp.CompanyID, DeviceID: devicePtr(dp), IP: req.IP, UserAgent: req.UserAgent, Now: now})
	return issued, nil
}

// pinSession arma los datos de una sesión pin en ese dispositivo.
func (d *DeviceService) pinSession(dp DevicePrincipal, userID uuid.UUID, mustChange bool, expiresAt time.Time) sessionSpec {
	idle := d.svc.policy.PINIdle
	if dp.Kind == DeviceKitchenScreen {
		idle = 0 // Nadie toca la pantalla de cocina para «mantenerla viva» con las manos ocupadas (ADR-0026 §1).
	}
	company, device, branch := dp.CompanyID, dp.DeviceID, dp.BranchID
	return sessionSpec{kind: KindPIN, userID: userID, companyID: &company, deviceID: &device, branchID: &branch,
		mustChangePIN: mustChange, idle: idle, expiresAt: expiresAt}
}

// startPINAttempt cuenta un intento de PIN antes de revisarlo; devuelve el número de fallidos seguidos con este
// intento, o el error si no se puede revisar. Es la misma regla que la contraseña (Service.startAttempt): se revisan
// los primeros 5, y después solo el primero tras vencer cada bloqueo; el bloqueo se escribe antes de revisar.
//
// canDisable dice si llegar a 10 fallidos deshabilita el PIN. Es false en la autorización del administrador: ahí quien
// escribe es otra persona (el mesero que pide la autorización), y deshabilitar el PIN del administrador dejaría a la
// sucursal sin quien autorice; en su lugar el PIN se queda bloqueado el tiempo máximo (80 minutos de fábrica).
func (d *DeviceService) startPINAttempt(ctx context.Context, dp DevicePrincipal, userID uuid.UUID, state PINState, canDisable bool, req RequestInfo, now time.Time) (int, error) {
	p := d.svc.policy
	if state.DisabledAt != nil {
		return 0, ErrPINDisabled
	}
	if state.LockedUntil != nil && now.Before(*state.LockedUntil) {
		return 0, &PINLockedError{RetryAfter: state.LockedUntil.Sub(now)}
	}
	failed, err := d.repo.RecordPINFailure(ctx, dp.CompanyID, userID, now)
	if err != nil {
		return 0, err
	}
	allowed := failed <= p.PINLockAfter || (state.LockedUntil != nil && failed == state.FailedCount+1)
	if !allowed && failed >= p.PINDisableAfter && canDisable {
		return 0, d.disablePIN(ctx, dp, userID, req, now)
	}
	// Sin deshabilitar, el bloqueo se queda en el máximo (el de 9 fallidos: 80 minutos de fábrica).
	lock := p.pinLockFor(min(failed, p.PINDisableAfter-1))
	if lock > 0 && (failed < p.PINDisableAfter || !canDisable) {
		if err := d.repo.LockPIN(ctx, dp.CompanyID, userID, now.Add(lock), now); err != nil {
			return 0, err
		}
	}
	if !allowed {
		d.event(ctx, Event{Kind: EventPINLocked, UserID: &userID, CompanyID: &dp.CompanyID, DeviceID: devicePtr(dp), IP: req.IP, UserAgent: req.UserAgent, Now: now})
		return 0, &PINLockedError{RetryAfter: lock}
	}
	return failed, nil
}

// pinFailed registra un PIN fallido: deshabilita el PIN al llegar al máximo, cuenta el fallido en el dispositivo y lo
// pausa al llegar a su máximo. userID es nil si la persona no tenía PIN en la sucursal.
func (d *DeviceService) pinFailed(ctx context.Context, dp DevicePrincipal, userID *uuid.UUID, failed int, canDisable bool, req RequestInfo, now time.Time) error {
	p := d.svc.policy
	// Sin dispositivo (una autorización pedida desde una sesión con contraseña) no hay contador del dispositivo.
	if dp.DeviceID != uuid.Nil() {
		n, err := d.repo.RecordDevicePINFailure(ctx, dp.DeviceID, p.DeviceFailureWindow, now)
		if err != nil {
			return err
		}
		if n >= p.DeviceMaxFailures {
			if err := d.repo.PauseDevice(ctx, dp.DeviceID, now.Add(p.DevicePause)); err != nil {
				return err
			}
		}
	}
	if userID != nil && failed >= p.PINDisableAfter && canDisable {
		return d.disablePIN(ctx, dp, *userID, req, now)
	}
	d.event(ctx, Event{Kind: EventPINFailed, UserID: userID, CompanyID: &dp.CompanyID, DeviceID: devicePtr(dp), IP: req.IP, UserAgent: req.UserAgent, Now: now})
	return ErrInvalidPIN
}

// disablePIN deshabilita el PIN de la persona, lo registra y devuelve ErrPINDisabled.
func (d *DeviceService) disablePIN(ctx context.Context, dp DevicePrincipal, userID uuid.UUID, req RequestInfo, now time.Time) error {
	if err := d.repo.DisablePIN(ctx, dp.CompanyID, userID, now); err != nil {
		return err
	}
	d.event(ctx, Event{Kind: EventPINDisabled, UserID: &userID, CompanyID: &dp.CompanyID, DeviceID: devicePtr(dp), IP: req.IP, UserAgent: req.UserAgent, Now: now})
	return ErrPINDisabled
}

// ChangePIN cambia el PIN desde una sesión pin: pide el actual (cuenta para el bloqueo), valida el nuevo, lo guarda
// como definitivo, cierra las sesiones de PIN de la persona en la empresa (también la actual y las de otros
// dispositivos, abiertas con el PIN anterior) y emite una sesión nueva sin must_change_pin en el mismo dispositivo.
//
// Por qué cerrar antes de emitir: si emitir falla, la persona vuelve a entrar con su PIN nuevo; al revés, una falla
// al cerrar dejaría viva una sesión del PIN anterior.
func (d *DeviceService) ChangePIN(ctx context.Context, p Principal, current, next string, req RequestInfo) (Issued, error) {
	if p.Kind != KindPIN || p.DeviceID == nil || p.CompanyID == nil || p.BranchID == nil {
		return Issued{}, ErrWrongSessionKind
	}
	if fe := ValidateNewPIN("/new_pin", next); fe != nil {
		return Issued{}, &ValidationError{Fields: []FieldError{*fe}}
	}
	if next == current {
		return Issued{}, &ValidationError{Fields: []FieldError{{"/new_pin", "PIN_TOO_SIMPLE", "Elige un PIN distinto al que tienes."}}}
	}
	now := d.svc.now()
	dp, paused, err := d.sessionDevice(ctx, p)
	if err != nil {
		return Issued{}, err
	}
	if paused != nil && now.Before(*paused) {
		return Issued{}, &DevicePausedError{RetryAfter: paused.Sub(now)}
	}
	state, found, err := d.repo.PINState(ctx, dp.CompanyID, p.UserID)
	if err != nil {
		return Issued{}, err
	}
	if !found {
		return Issued{}, ErrUnauthenticated
	}
	failed, err := d.startPINAttempt(ctx, dp, p.UserID, state, true, req, now)
	if err != nil {
		return Issued{}, err
	}
	ok, _, err := d.svc.hasher.Verify(ctx, current, state.Hash)
	if err != nil {
		return Issued{}, err
	}
	if !ok {
		return Issued{}, d.pinFailed(ctx, dp, &p.UserID, failed, true, req, now)
	}
	hash, err := d.svc.hasher.Hash(ctx, next)
	if err != nil {
		return Issued{}, err
	}
	if err := d.repo.SetPIN(ctx, dp.CompanyID, p.UserID, hash, false, now); err != nil {
		return Issued{}, err
	}
	if _, err := d.repo.RevokeUserPINSessions(ctx, dp.CompanyID, p.UserID, ReasonPINChanged, now); err != nil {
		return Issued{}, err
	}
	issued, err := d.svc.issueSession(ctx, d.pinSession(dp, p.UserID, false, p.ExpiresAt), req, now)
	if err != nil {
		return Issued{}, err
	}
	d.event(ctx, Event{Kind: EventPINChanged, UserID: &p.UserID, CompanyID: p.CompanyID, DeviceID: p.DeviceID, IP: req.IP, UserAgent: req.UserAgent, Now: now})
	return issued, nil
}

// sessionDevice lee el dispositivo de una sesión pin: su tipo (para saber si la sesión lleva inactividad) y hasta
// cuándo está pausado. Si el dispositivo ya no existe, la sesión no sirve (ErrUnauthenticated).
func (d *DeviceService) sessionDevice(ctx context.Context, p Principal) (DevicePrincipal, *time.Time, error) {
	det, found, err := d.repo.DeviceDetails(ctx, *p.CompanyID, *p.DeviceID)
	if err != nil {
		return DevicePrincipal{}, nil, err
	}
	if !found {
		return DevicePrincipal{}, nil, ErrUnauthenticated
	}
	return DevicePrincipal{DeviceID: det.Device.ID, CompanyID: det.CompanyID, BranchID: det.Device.BranchID, Kind: det.Device.Kind},
		det.PausedUntil, nil
}

// ---------------------------------------------------------------------------------------------------------------
// Personal con PIN (permiso ManageStaff; el permiso y los roles los revisa httpapi)
// ---------------------------------------------------------------------------------------------------------------

// CreateStaff da de alta a una persona que solo entra con PIN, con su asignación, sus roles y su PIN temporal.
func (d *DeviceService) CreateStaff(ctx context.Context, actor Principal, branchID uuid.UUID, name string, roles []string, canTakeOrders bool, pin string, req RequestInfo) (StaffMember, error) {
	var fields []FieldError
	name, ok := text.CleanName(name, 120) // Sin espacios en las orillas ni caracteres de control (internal/text).
	if !ok {
		fields = append(fields, FieldError{"/name", "VALIDATION_FAILED", "Escribe el nombre (1 a 120 caracteres)."})
	}
	if fe := ValidateNewPIN("/pin", pin); fe != nil {
		fields = append(fields, *fe)
	}
	if len(fields) > 0 {
		return StaffMember{}, &ValidationError{Fields: fields}
	}
	now := d.svc.now()
	hash, err := d.svc.hasher.Hash(ctx, pin)
	if err != nil {
		return StaffMember{}, err
	}
	userID, err := d.repo.CreateStaff(ctx, NewStaff{CompanyID: *actor.CompanyID, BranchID: branchID, Name: name, Roles: roles,
		CanTakeOrders: canTakeOrders, PINHash: hash, CreatedBy: actor.UserID, Now: now})
	if err != nil {
		return StaffMember{}, err
	}
	d.event(ctx, Event{Kind: EventStaffCreated, UserID: &userID, CompanyID: actor.CompanyID, IP: req.IP, UserAgent: req.UserAgent, Now: now})
	return StaffMember{UserID: userID, Name: name, Roles: roles, CanTakeOrders: canTakeOrders, PINIsTemporary: true}, nil
}

// ResetStaffPIN pone un PIN temporal nuevo a alguien de la sucursal (también habilita uno deshabilitado) y cierra sus
// sesiones de PIN en la empresa. Que quien lo hace pueda administrar a esa persona en todas sus sucursales lo revisa
// httpapi (el PIN es de la empresa, no de la sucursal).
func (d *DeviceService) ResetStaffPIN(ctx context.Context, actor Principal, branchID, userID uuid.UUID, pin string, req RequestInfo) error {
	if fe := ValidateNewPIN("/pin", pin); fe != nil {
		return &ValidationError{Fields: []FieldError{*fe}}
	}
	member, err := d.repo.IsActiveMember(ctx, *actor.CompanyID, branchID, userID)
	if err != nil {
		return err
	}
	if !member {
		return ErrNotFound
	}
	now := d.svc.now()
	hash, err := d.svc.hasher.Hash(ctx, pin)
	if err != nil {
		return err
	}
	if err := d.repo.SetPIN(ctx, *actor.CompanyID, userID, hash, true, now); err != nil {
		return err
	}
	// Si el PIN se filtró, las sesiones que se abrieron con él en cualquier tablet dejan de servir.
	if _, err := d.repo.RevokeUserPINSessions(ctx, *actor.CompanyID, userID, ReasonPINChanged, now); err != nil {
		return err
	}
	d.event(ctx, Event{Kind: EventPINResetByAdmin, UserID: &userID, CompanyID: actor.CompanyID, IP: req.IP, UserAgent: req.UserAgent, Now: now})
	return nil
}

// devicePtr es el dispositivo para el registro de accesos: nil si no hay (el valor cero del UUID).
func devicePtr(dp DevicePrincipal) *uuid.UUID {
	if dp.DeviceID == uuid.Nil() {
		return nil
	}
	id := dp.DeviceID
	return &id
}

// checkPIN revisa el PIN de una persona con las mismas reglas que entrar con PIN (contar antes de revisar, bloqueos,
// deshabilitar, relleno si no tiene PIN), sin crear sesión. Lo usa la autorización del administrador: su PIN equivocado
// cuenta para su bloqueo (ADR-0026 §11), pero nunca lo deshabilita (ver startPINAttempt). dp puede no tener
// dispositivo (sesión con contraseña).
func (d *DeviceService) checkPIN(ctx context.Context, dp DevicePrincipal, userID uuid.UUID, pin string, req RequestInfo) error {
	now := d.svc.now()
	state, hasPIN, err := d.repo.PINState(ctx, dp.CompanyID, userID)
	if err != nil {
		return err
	}
	if !hasPIN {
		if _, _, err := d.svc.hasher.Verify(ctx, pin, d.svc.dummyHash); err != nil {
			return err
		}
		return d.pinFailed(ctx, dp, nil, 0, false, req, now)
	}
	failed, err := d.startPINAttempt(ctx, dp, userID, state, false, req, now)
	if err != nil {
		return err
	}
	ok, _, err := d.svc.hasher.Verify(ctx, pin, state.Hash)
	if err != nil {
		return err
	}
	if !ok {
		return d.pinFailed(ctx, dp, &userID, failed, false, req, now)
	}
	return d.repo.ResetPINFailures(ctx, dp.CompanyID, userID, now)
}
