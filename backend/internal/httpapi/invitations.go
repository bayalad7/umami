package httpapi

import (
	"errors"   // errors.Is con los errores de auth.
	"net/http" // Handlers.
	"time"     // Fechas de las respuestas.

	"uuid" // Ids en las respuestas.

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/identity"
)

// Las tres rutas de las invitaciones por correo (CU-040, ADR-0026 §4; sesión 1.3.4). Crear pide el permiso Invite (lo
// revisa requirePermission); ver y aceptar son públicas, con límite por IP, porque quien abre el enlace puede no tener
// cuenta todavía.

// withInvitations devuelve el handler solo si hay servicio de invitaciones y dirección de apps/web (para armar el
// enlace); si no, nil (la ruta no se registra).
func withInvitations(f func(h *handlers) http.HandlerFunc) func(h *handlers) http.HandlerFunc {
	return func(h *handlers) http.HandlerFunc {
		if h.invitations == nil || h.webURL == "" {
			return nil
		}
		return f(h)
	}
}

// invitePath es la pantalla de apps/web que acepta una invitación. El token va después de «#»: el fragmento no viaja
// al servidor web ni en el encabezado Referer, así que no queda en ningún registro (contrato, InvitationCreated).
const invitePath = "/invitacion#"

// ---------------------------------------------------------------------------------------------------------------
// Cuerpos (InvitationRequest, InvitationCreated, InvitationPreview e InvitationAccept del contrato)
// ---------------------------------------------------------------------------------------------------------------

type invitationRequest struct {
	Email         string   `json:"email"`
	Name          string   `json:"name"`
	Roles         []string `json:"roles"`
	CanTakeOrders bool     `json:"can_take_orders"`
}

type invitationCreatedJSON struct {
	InvitationID uuid.UUID `json:"invitation_id"`
	InviteURL    string    `json:"invite_url"`
	ExpiresAt    time.Time `json:"expires_at"`
}

// personJSON es PersonRef del contrato: una persona con lo mínimo para mostrarla.
type personJSON struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type invitationPreviewJSON struct {
	Email      string      `json:"email"`
	Company    companyJSON `json:"company"`
	BranchName string      `json:"branch_name"`
	InvitedBy  personJSON  `json:"invited_by"`
	Roles      []string    `json:"roles"`
	ExpiresAt  time.Time   `json:"expires_at"`
}

// invitationAcceptRequest es InvitationAccept. Name y Password son punteros para distinguir «no vino» de «vino
// vacío»: el contrato pide los dos o ninguno (dependentRequired).
type invitationAcceptRequest struct {
	Name     *string       `json:"name"`
	Password *string       `json:"password"`
	Delivery tokenDelivery `json:"delivery"`
}

// ---------------------------------------------------------------------------------------------------------------
// Rutas
// ---------------------------------------------------------------------------------------------------------------

// createInvitation es POST /v1/branches/{branch_id}/invitations.
func (h *handlers) createInvitation(w http.ResponseWriter, r *http.Request) {
	var req invitationRequest
	if !h.decodeJSON(w, r, &req) || !h.validRoles(w, r, req.Roles) {
		return
	}
	p, _ := principalFrom(r.Context())           // requireSession ya lo puso.
	branchID, _ := h.pathUUID(w, r, "branch_id") // requirePermission ya validó que es un UUID.
	inv, err := h.invitations.Create(r.Context(), p, branchID, req.Email, req.Name, req.Roles, req.CanTakeOrders, requestInfo(r))
	if err != nil {
		h.invitationError(w, r, err)
		return
	}
	writeJSON(w, h.logger, http.StatusCreated, invitationCreatedJSON{InvitationID: inv.ID,
		InviteURL: h.webURL + invitePath + inv.Token, ExpiresAt: inv.ExpiresAt.UTC()})
}

// getInvitation es GET /v1/invitations/{invitation_token}.
func (h *handlers) getInvitation(w http.ResponseWriter, r *http.Request) {
	inv, err := h.invitations.Preview(r.Context(), r.PathValue("invitation_token"))
	if err != nil {
		h.invitationError(w, r, err)
		return
	}
	writeJSON(w, h.logger, http.StatusOK, invitationPreviewJSON{Email: inv.Email,
		Company: companyJSON{ID: inv.CompanyID, Name: inv.CompanyName}, BranchName: inv.BranchName,
		InvitedBy: personJSON{ID: inv.InvitedBy, Name: inv.InvitedByName}, Roles: inv.Roles, ExpiresAt: inv.ExpiresAt.UTC()})
}

// acceptInvitation es POST /v1/invitations/{invitation_token}/accept.
//
// Cómo funciona: la ruta es pública, así que la sesión se busca aquí (no la pone requireSession).
//   - Con una sesión válida: se acepta con esa cuenta y el cuerpo no puede traer name ni password.
//   - Sin sesión (o con una cookie que ya no sirve, que se vence): name y password crean la cuenta; sin ellos, 401
//     UNAUTHENTICATED (hay que entrar primero con la cuenta de siempre).
//
// Las dos credenciales a la vez (cookie y Authorization) siguen siendo 400 MULTIPLE_CREDENTIALS, como en todas.
func (h *handlers) acceptInvitation(w http.ResponseWriter, r *http.Request) {
	var req invitationAcceptRequest
	if !h.decodeJSON(w, r, &req) || !h.validDelivery(w, r, &req.Delivery) {
		return
	}
	if (req.Name == nil) != (req.Password == nil) {
		missing := "/password"
		if req.Name == nil {
			missing = "/name"
		}
		h.badRequest(w, r, FieldError{Pointer: missing, Code: CodeValidationFailed,
			Message: "Para crear tu cuenta escribe tu nombre y tu contraseña."})
		return
	}
	token := r.PathValue("invitation_token")
	creating := req.Name != nil

	sessionTok, problem := sessionToken(r)
	if problem != nil && problem.Code == CodeMultipleCredentials {
		writeProblem(w, r, h.logger, *problem)
		return
	}
	var principal *auth.Principal // nil = sin sesión válida.
	if problem == nil {
		p, err := h.auth.Authenticate(r.Context(), sessionTok)
		switch {
		case errors.Is(err, auth.ErrUnauthenticated):
			clearSessionCookie(w) // Una cookie vieja no impide crear la cuenta; se vence para que no estorbe.
		case err != nil:
			h.internalError(w, r, err)
			return
		default:
			principal = &p
		}
	}

	var issued auth.Issued
	var err error
	switch {
	case principal != nil && creating:
		h.badRequest(w, r, FieldError{Pointer: "/name", Code: CodeValidationFailed,
			Message: "Ya entraste con una cuenta: acepta la invitación con ella, sin escribir nombre ni contraseña."})
		return
	case principal != nil:
		issued, err = h.invitations.AcceptWithSession(r.Context(), *principal, token, requestInfo(r))
	case creating:
		issued, err = h.invitations.AcceptNewAccount(r.Context(), token, *req.Name, *req.Password, requestInfo(r))
	default:
		writeProblem(w, r, h.logger, *unauthenticated("Entra con tu cuenta para aceptar la invitación, o crea tu contraseña."))
		return
	}
	if err != nil {
		h.invitationError(w, r, err)
		return
	}
	h.respondIssued(w, r, issued, req.Delivery)
}

// ---------------------------------------------------------------------------------------------------------------
// Ayudantes
// ---------------------------------------------------------------------------------------------------------------

// validRoles revisa los roles de una persona nueva o invitada con identity (auth no conoce los roles): al menos uno,
// válidos, sin repetir y sin SUP. Si no, responde 400 y devuelve false.
func (h *handlers) validRoles(w http.ResponseWriter, r *http.Request, roles []string) bool {
	seen := map[string]bool{}
	for _, role := range roles {
		if _, err := identity.ParseRole(role); err != nil || seen[role] {
			h.badRequest(w, r, FieldError{Pointer: "/roles", Code: CodeValidationFailed, Message: "Elige roles válidos y sin repetir (ADM, CAJ, MES, COC, BAR o REP)."})
			return false
		}
		seen[role] = true
	}
	if len(roles) == 0 {
		h.badRequest(w, r, FieldError{Pointer: "/roles", Code: CodeValidationFailed, Message: "Elige al menos un rol."})
		return false
	}
	return true
}

// invitationError traduce los errores de las invitaciones; los demás, a authError (validación, credenciales…).
func (h *handlers) invitationError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, auth.ErrInvitationNotFound):
		writeProblem(w, r, h.logger, Problem{Status: http.StatusNotFound, Code: CodeNotFound, Title: "Invitación no válida",
			Detail: "Esta invitación ya no sirve: se usó, venció o te mandaron una más nueva. Pide otra a quien te invitó."})
	case errors.Is(err, auth.ErrInvitationForAnotherAccount):
		writeProblem(w, r, h.logger, Problem{Status: http.StatusForbidden, Code: CodeForbidden, Title: "Invitación para otro correo",
			Detail: "Esta invitación es para otro correo. Sal de tu cuenta y entra con la del correo de la invitación."})
	default:
		h.authError(w, r, err)
	}
}
