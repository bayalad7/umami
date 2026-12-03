package httpapi

import (
	"errors"   // errors.Is con los errores de auth.
	"net/http" // Handlers.
	"time"     // Fechas.

	"uuid" // Ids.

	"github.com/bayalad7/umami/backend/internal/auth"
)

// Rutas de las autorizaciones del administrador (CU-024, ADR-0026 §11). Traducen; las reglas están en
// auth.ApprovalService.

type approvalSubjectJSON struct {
	Type string    `json:"type"`
	ID   uuid.UUID `json:"id"`
}

type approvalRequestJSON struct {
	Action      string               `json:"action"`
	Subject     *approvalSubjectJSON `json:"subject"`
	AmountCents *int64               `json:"amount_cents"`
	Reason      string               `json:"reason"`
	Mode        string               `json:"mode"`
	ApproverID  uuid.UUID            `json:"approver_id"`
	PIN         string               `json:"pin"`
}

type personRefJSON struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

// approvalJSON es Approval del contrato (todas las llaves siempre presentes; null si no aplica).
type approvalJSON struct {
	ID          uuid.UUID            `json:"id"`
	BranchID    uuid.UUID            `json:"branch_id"`
	Action      string               `json:"action"`
	Subject     *approvalSubjectJSON `json:"subject"`
	AmountCents *int64               `json:"amount_cents"`
	Status      string               `json:"status"`
	RequestedBy personRefJSON        `json:"requested_by"`
	DecidedBy   *personRefJSON       `json:"decided_by"`
	Reason      *string              `json:"reason"`
	CreatedAt   time.Time            `json:"created_at"`
	ExpiresAt   *time.Time           `json:"expires_at"`
	DecidedAt   *time.Time           `json:"decided_at"`
	UsedAt      *time.Time           `json:"used_at"`
}

type approvalGrantedJSON struct {
	Approval       approvalJSON `json:"approval"`
	ApprovalToken  string       `json:"approval_token"`
	TokenExpiresAt time.Time    `json:"token_expires_at"`
}

func toApprovalJSON(a auth.Approval) approvalJSON {
	out := approvalJSON{ID: a.ID, BranchID: a.BranchID, Action: string(a.Action), AmountCents: a.AmountCents, Status: a.Status,
		RequestedBy: personRefJSON{ID: a.RequestedBy.ID, Name: a.RequestedBy.Name}, Reason: a.Reason, CreatedAt: a.CreatedAt.UTC(),
		ExpiresAt: utcPtr(a.ExpiresAt), DecidedAt: utcPtr(a.DecidedAt), UsedAt: utcPtr(a.UsedAt)}
	if a.Subject != nil {
		out.Subject = &approvalSubjectJSON{Type: a.Subject.Type, ID: a.Subject.ID}
	}
	if a.DecidedBy != nil {
		out.DecidedBy = &personRefJSON{ID: a.DecidedBy.ID, Name: a.DecidedBy.Name}
	}
	return out
}

// approvalError traduce los errores de las autorizaciones; los demás (PIN, validación), a deviceError.
func (h *handlers) approvalError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, auth.ErrNotAnApprover):
		writeProblem(w, r, h.logger, Problem{Status: http.StatusForbidden, Code: CodeForbidden, Title: "No puede autorizar",
			Detail: "Esa persona no puede autorizar en esta sucursal. Elige a un administrador."})
	case errors.Is(err, auth.ErrRemoteNotAvailable):
		h.badRequest(w, r, FieldError{Pointer: "/mode", Code: CodeValidationFailed,
			Message: "Pedir la autorización desde otro dispositivo todavía no está disponible: pide al administrador que escriba su PIN aquí."})
	case errors.Is(err, auth.ErrApprovalInvalid):
		writeProblem(w, r, h.logger, Problem{Status: http.StatusForbidden, Code: CodeApprovalInvalid, Title: "Autorización inválida",
			Detail: "La autorización no sirve para esta acción, ya se usó o venció. Pídela otra vez."})
	default:
		h.deviceError(w, r, err)
	}
}

// requestApproval es POST /v1/branches/{branch_id}/approvals.
func (h *handlers) requestApproval(w http.ResponseWriter, r *http.Request) {
	var body approvalRequestJSON
	if !h.decodeJSON(w, r, &body) {
		return
	}
	if body.Mode != "local" && body.Mode != "remote" {
		h.badRequest(w, r, FieldError{Pointer: "/mode", Code: CodeValidationFailed, Message: "Usa «local» o «remote»."})
		return
	}
	req := auth.ApprovalRequest{Action: auth.ApprovalAction(body.Action), AmountCents: body.AmountCents, Reason: body.Reason,
		Remote: body.Mode == "remote", ApproverID: body.ApproverID, PIN: body.PIN}
	if body.Subject != nil {
		req.Subject = &auth.ApprovalSubject{Type: body.Subject.Type, ID: body.Subject.ID}
	}
	p, _ := principalFrom(r.Context())
	branchID, _ := h.pathUUID(w, r, "branch_id")
	approval, token, expires, err := h.approvals.RequestLocal(r.Context(), p, branchID, req, requestInfo(r))
	if err != nil {
		h.approvalError(w, r, err)
		return
	}
	writeJSON(w, h.logger, http.StatusCreated, approvalGrantedJSON{Approval: toApprovalJSON(approval), ApprovalToken: token,
		TokenExpiresAt: expires.UTC()})
}

// approvalStatuses son los estados que acepta ?status= (ApprovalStatus del contrato).
var approvalStatuses = map[string]bool{"pending": true, "granted": true, "denied": true, "expired": true, "used": true}

// listApprovals es GET /v1/branches/{branch_id}/approvals.
func (h *handlers) listApprovals(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	if status != "" && !approvalStatuses[status] {
		h.badRequest(w, r, FieldError{Pointer: "status", Code: CodeValidationFailed, Message: "Usa pending, granted, denied, expired o used."})
		return
	}
	p, _ := principalFrom(r.Context())
	branchID, _ := h.pathUUID(w, r, "branch_id")
	list, err := h.approvals.List(r.Context(), p, branchID, status)
	if err != nil {
		h.approvalError(w, r, err)
		return
	}
	items := make([]approvalJSON, 0, len(list))
	for _, a := range list {
		items = append(items, toApprovalJSON(a))
	}
	if page, ok := paginate(h, w, r, items); ok {
		writeJSON(w, h.logger, http.StatusOK, page)
	}
}
