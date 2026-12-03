package auth

import (
	"context"      // Cancelación de cada operación.
	"errors"       // Errores con nombre.
	"time"         // Instantes y caducidades.
	"unicode/utf8" // Contar caracteres del motivo.

	"uuid" // Ids.
)

// PrefixApproval es el prefijo del token de una autorización (X-Approval-Token, ADR-0026 §1).
const PrefixApproval = "uma_"

// approvalTokenTTL es cuánto sirve el token de una autorización (ADR-0026 §11).
const approvalTokenTTL = 2 * time.Minute

// Los errores de las autorizaciones. httpapi los traduce a los códigos del contrato.
var (
	// ErrApprovalInvalid: el token no existe, es de otra acción, objetivo, importe, sucursal o sesión, venció o ya se
	// usó. Es el mismo error en todos los casos (APPROVAL_INVALID).
	ErrApprovalInvalid = errors.New("auth: la autorización no sirve para esta acción")
	// ErrNotAnApprover: quien escribe el PIN no puede autorizar en esa sucursal (no es administrador ahí).
	ErrNotAnApprover = errors.New("auth: esa persona no puede autorizar en esta sucursal")
	// ErrRemoteNotAvailable: el modo remoto llega en la 2.2.3 (P-066).
	ErrRemoteNotAvailable = errors.New("auth: la autorización desde otro dispositivo todavía no está disponible")
)

// ApprovalAction es una acción delicada que necesita la autorización del administrador (CU-024; ApprovalAction del
// contrato y CHECK de approvals.action).
type ApprovalAction string

// ApprovalActions son las acciones válidas, en el orden del contrato.
var ApprovalActions = []ApprovalAction{
	"cancel_prepared_item", "apply_discount", "reopen_paid_check", "cash_out", "close_shift_with_difference",
	"reopen_shift", "prepare_before_transfer_confirmed", "void_failed_delivery", "move_sent_item", "refund",
}

// ApprovalSubjectTypes son los tipos de objetivo válidos (ApprovalSubject.type del contrato).
var ApprovalSubjectTypes = []string{"order", "order_item", "check", "payment", "delivery", "shift"}

// ApprovalSubject es lo que la acción va a tocar.
type ApprovalSubject struct {
	Type string
	ID   uuid.UUID
}

// PersonRef es una persona con lo mínimo para mostrarla.
type PersonRef struct {
	ID   uuid.UUID
	Name string
}

// Approval es una autorización (Approval del contrato).
type Approval struct {
	ID          uuid.UUID
	BranchID    uuid.UUID
	Action      ApprovalAction
	Subject     *ApprovalSubject
	AmountCents *int64
	Status      string
	RequestedBy PersonRef
	DecidedBy   *PersonRef
	Reason      *string
	CreatedAt   time.Time
	ExpiresAt   *time.Time // Solo las remotas pendientes.
	DecidedAt   *time.Time
	UsedAt      *time.Time
}

// ApprovalRequest es lo que pide la pantalla cuando una acción respondió AUTHORIZATION_REQUIRED.
type ApprovalRequest struct {
	Action      ApprovalAction
	Subject     *ApprovalSubject
	AmountCents *int64
	Reason      string
	Remote      bool
	ApproverID  uuid.UUID // Modo local.
	PIN         string    // Modo local.
}

// NewApproval son los datos de una autorización local por guardar.
type NewApproval struct {
	CompanyID, BranchID    uuid.UUID
	Action                 ApprovalAction
	Subject                *ApprovalSubject
	AmountCents            *int64
	Reason                 string
	RequestedBy, DecidedBy uuid.UUID
	SessionID              uuid.UUID
	TokenHash              string
	TokenExpiresAt, Now    time.Time
}

// ApprovalUse es lo que una acción delicada presenta para usar una autorización.
type ApprovalUse struct {
	CompanyID, BranchID uuid.UUID
	SessionID           uuid.UUID
	Token               string
	Action              ApprovalAction
	Subject             *ApprovalSubject
	AmountCents         *int64
}

// ApprovalRepository es lo que las autorizaciones necesitan guardar y leer. *store.Store la cumple (con la empresa
// declarada: tabla approvals con RLS por empresa, migración 00009).
type ApprovalRepository interface {
	// CanDecideApprovals dice si la persona tiene el permiso de autorizar (DecideApprovals) en la sucursal.
	CanDecideApprovals(ctx context.Context, companyID, branchID, userID uuid.UUID) (bool, error)
	// CreateGrantedApproval guarda una autorización local ya aprobada y devuelve su id.
	CreateGrantedApproval(ctx context.Context, n NewApproval) (uuid.UUID, error)
	// ConsumeApproval usa un token: lo marca usado solo si sirve para esa acción; devuelve el id de la autorización.
	ConsumeApproval(ctx context.Context, u ApprovalUse, tokenHash string, now time.Time) (uuid.UUID, bool, error)
	// ListApprovals devuelve las autorizaciones de la sucursal con ese estado, de la más antigua a la más nueva. El
	// estado vencido se calcula con now (AU5 y AU7 de estados.md).
	ListApprovals(ctx context.Context, companyID, branchID uuid.UUID, status string, now time.Time) ([]Approval, error)
}

// ApprovalService son las autorizaciones del administrador (CU-024, ADR-0026 §11). Revisa el PIN del administrador
// con las reglas del DeviceService (su PIN equivocado cuenta para su bloqueo).
type ApprovalService struct {
	devices *DeviceService
	repo    ApprovalRepository
}

// NewApprovalService crea el servicio de autorizaciones.
func NewApprovalService(devices *DeviceService, repo ApprovalRepository) *ApprovalService {
	return &ApprovalService{devices: devices, repo: repo}
}

// RequestLocal pide la autorización con el administrador presente: elige su nombre y escribe su PIN en ese
// dispositivo. Si tiene el permiso en la sucursal y el PIN es correcto, devuelve la autorización y su token, de un
// solo uso, que dura 2 minutos y solo sirve para esa acción, objetivo, importe, sucursal y la sesión que la pidió.
//
// Cómo funciona: valida la petición; revisa que el aprobador pueda autorizar ANTES de revisar su PIN (así no se usa
// esta ruta para probar el PIN de cualquiera); revisa el PIN con checkPIN; guarda la autorización aprobada con la
// huella del token y lo registra.
func (a *ApprovalService) RequestLocal(ctx context.Context, p Principal, branchID uuid.UUID, r ApprovalRequest, req RequestInfo) (Approval, string, time.Time, error) {
	if fields := validateApproval(r); len(fields) > 0 {
		return Approval{}, "", time.Time{}, &ValidationError{Fields: fields}
	}
	if r.Remote {
		return Approval{}, "", time.Time{}, ErrRemoteNotAvailable
	}
	can, err := a.repo.CanDecideApprovals(ctx, *p.CompanyID, branchID, r.ApproverID)
	if err != nil {
		return Approval{}, "", time.Time{}, err
	}
	if !can {
		return Approval{}, "", time.Time{}, ErrNotAnApprover
	}
	dp := DevicePrincipal{CompanyID: *p.CompanyID, BranchID: branchID}
	if p.DeviceID != nil {
		// Pedida desde una tablet: si el dispositivo está pausado por PIN fallidos, tampoco acepta el PIN del
		// administrador (la misma pausa que al entrar con PIN).
		var paused *time.Time
		if dp, paused, err = a.devices.sessionDevice(ctx, p); err != nil {
			return Approval{}, "", time.Time{}, err
		}
		if now := a.devices.svc.now(); paused != nil && now.Before(*paused) {
			return Approval{}, "", time.Time{}, &DevicePausedError{RetryAfter: paused.Sub(now)}
		}
	}
	if err := a.devices.checkPIN(ctx, dp, r.ApproverID, r.PIN, req); err != nil {
		return Approval{}, "", time.Time{}, err
	}
	now := a.devices.svc.now()
	token, hash := NewToken(PrefixApproval)
	expires := now.Add(approvalTokenTTL)
	id, err := a.repo.CreateGrantedApproval(ctx, NewApproval{CompanyID: *p.CompanyID, BranchID: branchID, Action: r.Action,
		Subject: r.Subject, AmountCents: r.AmountCents, Reason: r.Reason, RequestedBy: p.UserID, DecidedBy: r.ApproverID,
		SessionID: p.SessionID, TokenHash: hash, TokenExpiresAt: expires, Now: now})
	if err != nil {
		return Approval{}, "", time.Time{}, err
	}
	a.devices.event(ctx, Event{Kind: EventApprovalGranted, UserID: &r.ApproverID, CompanyID: p.CompanyID, DeviceID: devicePtr(dp),
		IP: req.IP, UserAgent: req.UserAgent, Now: now})
	requester, err := a.personRef(ctx, p.UserID)
	if err != nil {
		return Approval{}, "", time.Time{}, err
	}
	approver, err := a.personRef(ctx, r.ApproverID)
	if err != nil {
		return Approval{}, "", time.Time{}, err
	}
	out := Approval{ID: id, BranchID: branchID, Action: r.Action, Subject: r.Subject, AmountCents: r.AmountCents, Status: "granted",
		RequestedBy: requester, DecidedBy: &approver, CreatedAt: now, DecidedAt: &now}
	if r.Reason != "" {
		out.Reason = &r.Reason
	}
	return out, token, expires, nil
}

// personRef lee el nombre de una persona (por la función de auth: no depende de la empresa declarada).
func (a *ApprovalService) personRef(ctx context.Context, userID uuid.UUID) (PersonRef, error) {
	info, _, err := a.devices.svc.repo.UserInfo(ctx, userID)
	return PersonRef{ID: userID, Name: info.Name}, err
}

// Consume usa el token de una autorización para una acción delicada. Lo llamarán las rutas delicadas de la fase 2
// (cancelar un platillo preparado, descuentos, salidas de caja…) antes de hacer la acción; mientras, sus pruebas lo
// llaman directo. Ojo (P-074): hoy marca el token usado en su propia transacción; AU6 pide que sea en la misma de la
// acción, para que un token no se pierda si la acción falla. Se cambia con la primera acción delicada. Cualquier diferencia (otra acción, objetivo, más importe, otra sesión, vencido, usado) da
// ErrApprovalInvalid.
func (a *ApprovalService) Consume(ctx context.Context, u ApprovalUse) (uuid.UUID, error) {
	if !WellFormed(PrefixApproval, u.Token) {
		return uuid.UUID{}, ErrApprovalInvalid
	}
	id, found, err := a.repo.ConsumeApproval(ctx, u, HashToken(u.Token), a.devices.svc.now())
	if err != nil {
		return uuid.UUID{}, err
	}
	if !found {
		return uuid.UUID{}, ErrApprovalInvalid
	}
	return id, nil
}

// List devuelve las autorizaciones de la sucursal con ese estado (pending si viene vacío).
func (a *ApprovalService) List(ctx context.Context, p Principal, branchID uuid.UUID, status string) ([]Approval, error) {
	if status == "" {
		status = "pending"
	}
	return a.repo.ListApprovals(ctx, *p.CompanyID, branchID, status, a.devices.svc.now())
}

// validateApproval revisa la petición: acción y tipo de objetivo conocidos, importe no negativo, motivo corto y, en
// modo local, aprobador y PIN.
func validateApproval(r ApprovalRequest) []FieldError {
	var fields []FieldError
	valid := false
	for _, act := range ApprovalActions {
		valid = valid || act == r.Action
	}
	if !valid {
		fields = append(fields, FieldError{"/action", "VALIDATION_FAILED", "Esa acción no necesita autorización o no existe."})
	}
	if r.Subject != nil {
		ok := false
		for _, st := range ApprovalSubjectTypes {
			ok = ok || st == r.Subject.Type
		}
		if !ok || r.Subject.ID == uuid.Nil() {
			fields = append(fields, FieldError{"/subject", "VALIDATION_FAILED", "Indica qué se va a tocar (tipo e id)."})
		}
	}
	if r.AmountCents != nil && *r.AmountCents < 0 {
		fields = append(fields, FieldError{"/amount_cents", "VALIDATION_FAILED", "El importe no puede ser negativo."})
	}
	if utf8.RuneCountInString(r.Reason) > 200 {
		fields = append(fields, FieldError{"/reason", "VALIDATION_FAILED", "El motivo es de máximo 200 caracteres."})
	}
	if !r.Remote && r.ApproverID == uuid.Nil() {
		fields = append(fields, FieldError{"/approver_id", "VALIDATION_FAILED", "Elige al administrador que autoriza."})
	}
	return fields
}
