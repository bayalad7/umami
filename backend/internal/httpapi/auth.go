package httpapi

import (
	"context"  // La persona de la sesión viaja en el contexto.
	"errors"   // errors.Is y errors.As con los errores de auth.
	"log/slog" // Registro estructurado.
	"math"     // math.Ceil: Retry-After en segundos enteros, hacia arriba.
	"net/http" // Handlers, cookies y códigos.
	"strconv"  // Retry-After como texto.
	"strings"  // Leer el encabezado Authorization.
	"time"     // Duración de la cookie.

	"uuid" // Ids en las respuestas.

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/idempotency"
	"github.com/bayalad7/umami/backend/internal/ordering"
	"github.com/bayalad7/umami/backend/internal/realtime"
)

// Los nombres de las cookies (ADR-0026 §7). El prefijo __Host- obliga al navegador a exigir Secure, Path=/ y sin
// Domain: la cookie solo vuelve al mismo origen que la puso.
const (
	sessionCookie = "__Host-umami_session"
)

// tokenDelivery dice cómo entregar el token: en una cookie (web y escritorio) o en el cuerpo (Expo).
type tokenDelivery string

const (
	deliveryCookie tokenDelivery = "cookie"
	deliveryBearer tokenDelivery = "bearer"
)

// handlers son las rutas de autenticación con lo que necesitan.
type handlers struct {
	logger    *slog.Logger
	version   string
	db        Pinger
	auth      *auth.Service
	devices   *auth.DeviceService
	approvals *auth.ApprovalService
	// invitations y webURL son las invitaciones por correo (1.3.4): el servicio y la dirección de apps/web con la que
	// se arma el enlace.
	invitations *auth.InvitationService
	webURL      string
	access      AccessLoader
	limiter     *auth.IPLimiter
	idem        idempotency.Store
	menu        MenuStore
	editor      MenuEditor
	branchMenu  BranchMenuStore
	storefront  StorefrontStore     // La página de pedidos (1.4.1, ADR-0029).
	ordering    OnlineOrderingStore // Los pedidos en línea de cada sucursal (1.4.3, ADR-0030).
	delivery    DeliveryStore       // El envío de cada sucursal (1.4.5, ADR-0032).
	orders      *ordering.Service   // Crea las órdenes en línea (1.4.3).
	staffOrders StaffOrderStore     // Ver y atender los pedidos (1.5.2, ADR-0035).
	tracking    TrackingStore       // El seguimiento de un pedido por su enlace (1.4.6, ADR-0033).
	realtime    *realtime.Hub       // Las conexiones de WebSocket (1.5.1, ADR-0034).
	tickets     *auth.TicketService // Los boletos para abrirlas.
	pedidos     *PedidosApp         // La web de pedidos compilada que sirve la API (1.4.1, ADR-0029 §4); nil sin UMAMI_PEDIDOS_DIR.
	now         func() time.Time
}

// principalKey es la llave del contexto para la persona de la sesión (ver requestIDKey en middleware.go).
type principalKey struct{}

// contextWithPrincipal devuelve el contexto de la petición con la persona de la sesión.
func contextWithPrincipal(r *http.Request, p auth.Principal) context.Context {
	return context.WithValue(r.Context(), principalKey{}, p)
}

// principalFrom lee la persona de la sesión del contexto. Solo las rutas envueltas con requireSession la tienen.
func principalFrom(ctx context.Context) (auth.Principal, bool) {
	p, ok := ctx.Value(principalKey{}).(auth.Principal)
	return p, ok
}

// sessionToken saca el token de la petición: de la cookie o del encabezado Authorization: Bearer.
//
// Devuelve el token y, si algo está mal, el problema por responder: las dos credenciales juntas son
// MULTIPLE_CREDENTIALS (ADR-0026 §7: si fueran sesiones distintas, adivinar cuál usar sería un error de
// seguridad); ninguna, o un Authorization que no es Bearer, es UNAUTHENTICATED.
func sessionToken(r *http.Request) (string, *Problem) {
	var fromCookie string
	if c, err := r.Cookie(sessionCookie); err == nil { // err es http.ErrNoCookie si no viene.
		fromCookie = c.Value
	}
	header := r.Header.Get("Authorization")
	fromHeader, isBearer := strings.CutPrefix(header, "Bearer ")
	switch {
	case header != "" && fromCookie != "":
		return "", &Problem{Status: http.StatusBadRequest, Code: CodeMultipleCredentials, Title: "Dos credenciales a la vez",
			Detail: "Manda la sesión en la cookie o en Authorization, no en las dos."}
	case header != "" && !isBearer:
		return "", unauthenticated("El encabezado Authorization tiene que ser «Bearer <token>».")
	case header != "":
		return fromHeader, nil
	case fromCookie != "":
		return fromCookie, nil
	default:
		return "", unauthenticated("Inicia sesión para continuar.")
	}
}

// unauthenticated arma el problema 401 UNAUTHENTICATED.
func unauthenticated(detail string) *Problem {
	return &Problem{Status: http.StatusUnauthorized, Code: CodeUnauthenticated, Title: "Sin sesión", Detail: detail}
}

// requireSession es el middleware de las rutas con sesión: reconoce el token, pone la persona en el contexto y
// llama a la ruta. Si no hay sesión válida responde 401 (y vence la cookie, si venía una que ya no sirve).
func (h *handlers) requireSession(next http.HandlerFunc) http.HandlerFunc {
	return h.requireSessionAllowing(false, next)
}

// requireSessionAllowing es requireSession que, con allowTemporaryPIN, también deja pasar una sesión pin abierta con
// un PIN temporal. Solo tres rutas lo permiten (ver AllowTemporaryPIN en routes.go): ver la sesión, cambiar el PIN y
// salir. Las demás responden 403 PIN_CHANGE_REQUIRED hasta que la persona ponga un PIN que solo ella conozca (CU-023).
func (h *handlers) requireSessionAllowing(allowTemporaryPIN bool, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, problem := sessionToken(r)
		if problem != nil {
			writeProblem(w, r, h.logger, *problem)
			return
		}
		p, err := h.auth.Authenticate(r.Context(), token)
		if err != nil {
			if errors.Is(err, auth.ErrUnauthenticated) {
				clearSessionCookie(w)
			}
			h.authError(w, r, err)
			return
		}
		if p.MustChangePIN && !allowTemporaryPIN {
			writeProblem(w, r, h.logger, Problem{Status: http.StatusForbidden, Code: CodePINChangeRequired,
				Title: "Cambia tu PIN", Detail: "Tu PIN es temporal: cámbialo por uno que solo tú conozcas para continuar."})
			return
		}
		next(w, r.WithContext(contextWithPrincipal(r, p)))
	}
}

// requireCompany es el middleware de las rutas de negocio (desde la 1.2.3): exige que la sesión ya tenga empresa.
// Si no la tiene, responde 403 COMPANY_NOT_SELECTED. Va DESPUÉS de requireSession.
func (h *handlers) requireCompany(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if p, ok := principalFrom(r.Context()); !ok || p.CompanyID == nil {
			writeProblem(w, r, h.logger, Problem{Status: http.StatusForbidden, Code: CodeCompanyNotSelected,
				Title: "Falta elegir la empresa", Detail: "Elige con qué empresa vas a trabajar."})
			return
		}
		next(w, r)
	}
}

// limitByIP es el middleware del límite por IP de las rutas de autenticación (ADR-0026 §9): pasado el límite
// responde 429 RATE_LIMITED con Retry-After.
func (h *handlers) limitByIP(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if ok, wait := h.limiter.Allow(clientIP(r)); !ok {
			h.tooMany(w, r, wait, "Demasiados intentos desde esta conexión.")
			return
		}
		next(w, r)
	}
}

// tooMany responde 429 RATE_LIMITED con Retry-After en segundos enteros (hacia arriba: 0.2 s es 1).
func (h *handlers) tooMany(w http.ResponseWriter, r *http.Request, wait time.Duration, detail string) {
	seconds := int(math.Ceil(wait.Seconds()))
	w.Header().Set("Retry-After", strconv.Itoa(seconds))
	writeProblem(w, r, h.logger, Problem{Status: http.StatusTooManyRequests, Code: CodeRateLimited,
		Title: "Demasiados intentos", Detail: detail + " Espera " + strconv.Itoa(seconds) + " segundos."})
}

// authError traduce un error del dominio auth a la respuesta del contrato.
func (h *handlers) authError(w http.ResponseWriter, r *http.Request, err error) {
	var locked *auth.LockedError
	var invalid *auth.ValidationError
	switch {
	case errors.As(err, &invalid):
		fields := make([]FieldError, 0, len(invalid.Fields))
		for _, f := range invalid.Fields {
			fields = append(fields, FieldError{Pointer: f.Field, Code: ErrorCode(f.Code), Message: f.Message})
		}
		h.badRequest(w, r, fields...)
	case errors.As(err, &locked):
		h.tooMany(w, r, locked.RetryAfter, "Demasiados intentos con este correo.")
	case errors.Is(err, auth.ErrInvalidCredentials):
		writeProblem(w, r, h.logger, Problem{Status: http.StatusUnauthorized, Code: CodeInvalidCredentials,
			Title: "Datos de acceso incorrectos", Detail: "El correo o la contraseña no son correctos."})
	case errors.Is(err, auth.ErrUnauthenticated):
		writeProblem(w, r, h.logger, *unauthenticated("Tu sesión terminó. Inicia sesión otra vez."))
	case errors.Is(err, auth.ErrCompanyNotFound):
		writeProblem(w, r, h.logger, Problem{Status: http.StatusNotFound, Code: CodeNotFound,
			Title: "No encontrado", Detail: "No tienes acceso a esa empresa."})
	case errors.Is(err, auth.ErrWrongSessionKind):
		writeProblem(w, r, h.logger, Problem{Status: http.StatusForbidden, Code: CodeForbidden,
			Title: "No permitido", Detail: "Esta acción no se puede hacer con este tipo de sesión."})
	default:
		h.internalError(w, r, err)
	}
}

// internalError registra el error y responde 500 sin dar detalles internos al cliente.
//
// Registra el patrón de la ruta (r.Pattern, que pone http.ServeMux desde Go 1.23: «POST /v1/invitations/
// {invitation_token}/accept») y no la ruta con sus valores: el enlace de una invitación lleva su token en la ruta, y
// un secreto nunca va a un log (CLAUDE.md, «Datos reales»; revisión de la 1.3.4). Con el request_id se encuentra la
// petición exacta.
func (h *handlers) internalError(w http.ResponseWriter, r *http.Request, err error) {
	h.logger.Error("error en una ruta", "error", err, "request_id", requestIDFrom(r.Context()), "route", r.Pattern)
	writeProblem(w, r, h.logger, Problem{Status: http.StatusInternalServerError, Code: CodeInternalError,
		Title: "Error interno del servidor", Detail: "Algo falló de nuestro lado. Si se repite, comparte el request_id con soporte."})
}

// ---------------------------------------------------------------------------------------------------------------
// Cookies
// ---------------------------------------------------------------------------------------------------------------

// setSessionCookie pone la cookie de la sesión con los atributos de ADR-0026 §7. Max-Age es lo que falta para la
// caducidad absoluta: el navegador la borra sola cuando la sesión ya no podría servir.
func setSessionCookie(w http.ResponseWriter, token string, expiresAt, now time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		MaxAge:   int(expiresAt.Sub(now).Seconds()),
		Secure:   true, // Solo por HTTPS (los navegadores aceptan Secure en http://localhost).
		HttpOnly: true, // JavaScript no la puede leer: un XSS no se lleva la sesión.
		SameSite: http.SameSiteStrictMode,
	})
}

// clearSessionCookie vence la cookie de la sesión (MaxAge negativo manda «Max-Age=0»).
func clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", MaxAge: -1,
		Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode})
}

// ---------------------------------------------------------------------------------------------------------------
// Cuerpos (los nombres y la forma son los del contrato: LoginRequest, Session…)
// ---------------------------------------------------------------------------------------------------------------

type loginRequest struct {
	Email    string        `json:"email"`
	Password string        `json:"password"`
	Delivery tokenDelivery `json:"delivery"`
}

type companySelectionRequest struct {
	CompanyID uuid.UUID     `json:"company_id"`
	Delivery  tokenDelivery `json:"delivery"`
}

type passwordChangeRequest struct {
	CurrentPassword string        `json:"current_password"`
	NewPassword     string        `json:"new_password"`
	Delivery        tokenDelivery `json:"delivery"`
}

type userJSON struct {
	ID    uuid.UUID `json:"id"`
	Name  string    `json:"name"`
	Email *string   `json:"email"` // Puntero: nil sale como null.
}

type companyJSON struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type branchJSON struct {
	ID            uuid.UUID `json:"id"`
	Name          string    `json:"name"`
	Roles         []string  `json:"roles"`
	CanTakeOrders bool      `json:"can_take_orders"`
}

// sessionJSON es Session del contrato. Token lleva omitempty: solo aparece con delivery = bearer.
type sessionJSON struct {
	Kind          string        `json:"kind"`
	User          userJSON      `json:"user"`
	Company       *companyJSON  `json:"company"`
	Companies     []companyJSON `json:"companies"`
	Branches      []branchJSON  `json:"branches"`
	DeviceID      *uuid.UUID    `json:"device_id"`
	MustChangePin bool          `json:"must_change_pin"`
	IdleExpiresAt *time.Time    `json:"idle_expires_at"`
	ExpiresAt     time.Time     `json:"expires_at"`
	Token         string        `json:"token,omitempty"`
}

// toSessionJSON convierte la vista de la sesión al cuerpo del contrato. Las fechas van en UTC (contrato: «Z»).
func toSessionJSON(v auth.SessionView) sessionJSON {
	out := sessionJSON{
		Kind:      string(v.Principal.Kind),
		User:      userJSON{ID: v.User.ID, Name: v.User.Name, Email: v.User.Email},
		Companies: make([]companyJSON, 0, len(v.Companies)),
		Branches:  make([]branchJSON, 0, len(v.Branches)),
		ExpiresAt: v.Principal.ExpiresAt.UTC(),
	}
	if v.Company != nil {
		out.Company = &companyJSON{ID: v.Company.ID, Name: v.Company.Name}
	}
	for _, c := range v.Companies {
		out.Companies = append(out.Companies, companyJSON{ID: c.ID, Name: c.Name})
	}
	for _, b := range v.Branches {
		roles := b.Roles
		if roles == nil {
			roles = []string{} // Una lista vacía sale como [], no como null.
		}
		out.Branches = append(out.Branches, branchJSON{ID: b.ID, Name: b.Name, Roles: roles, CanTakeOrders: b.CanTakeOrders})
	}
	out.DeviceID = v.Principal.DeviceID
	out.MustChangePin = v.Principal.MustChangePIN
	if v.Principal.IdleExpiresAt != nil {
		idle := v.Principal.IdleExpiresAt.UTC()
		out.IdleExpiresAt = &idle
	}
	return out
}

// validDelivery revisa el campo delivery; vacío es cookie (el valor por omisión del contrato).
func (h *handlers) validDelivery(w http.ResponseWriter, r *http.Request, d *tokenDelivery) bool {
	switch *d {
	case "":
		*d = deliveryCookie
	case deliveryCookie, deliveryBearer:
	default:
		h.badRequest(w, r, FieldError{Pointer: "/delivery", Code: CodeValidationFailed, Message: "Usa «cookie» o «bearer»."})
		return false
	}
	return true
}

// respondIssued responde una sesión recién emitida: la vista completa y el token por donde se pidió.
func (h *handlers) respondIssued(w http.ResponseWriter, r *http.Request, issued auth.Issued, d tokenDelivery) {
	view, err := h.auth.Session(r.Context(), issued.Principal)
	if err != nil {
		// La sesión ya se creó pero no se puede entregar: se cierra para que no quede una sesión abierta que
		// nadie tiene (revisión de seguridad de la 1.2.2). Si también falla el cierre, se registra.
		if rerr := h.auth.Revoke(r.Context(), issued.Principal); rerr != nil {
			h.logger.Error("no se pudo cerrar una sesión no entregada", "error", rerr, "request_id", requestIDFrom(r.Context()))
		}
		h.authError(w, r, err)
		return
	}
	body := toSessionJSON(view)
	if d == deliveryBearer {
		body.Token = issued.Token
	} else {
		setSessionCookie(w, issued.Token, issued.Principal.ExpiresAt, h.now())
	}
	writeJSON(w, h.logger, http.StatusOK, body)
}

// ---------------------------------------------------------------------------------------------------------------
// Rutas
// ---------------------------------------------------------------------------------------------------------------

// login es POST /v1/auth/login.
func (h *handlers) login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if !h.decodeJSON(w, r, &req) || !h.validDelivery(w, r, &req.Delivery) {
		return
	}
	var fields []FieldError
	if req.Email == "" || len(req.Email) > 254 || !strings.Contains(req.Email, "@") {
		fields = append(fields, FieldError{Pointer: "/email", Code: CodeValidationFailed, Message: "Escribe tu correo."})
	}
	if req.Password == "" || len([]rune(req.Password)) > auth.MaxPasswordLength {
		fields = append(fields, FieldError{Pointer: "/password", Code: CodeValidationFailed, Message: "Escribe tu contraseña."})
	}
	if len(fields) > 0 {
		h.badRequest(w, r, fields...)
		return
	}
	issued, err := h.auth.Login(r.Context(), req.Email, req.Password, requestInfo(r))
	if err != nil {
		h.authError(w, r, err)
		return
	}
	h.closePreviousSession(r)
	h.respondIssued(w, r, issued, req.Delivery)
}

// closePreviousSession cierra la sesión que el navegador traía antes de volver a iniciar sesión, si todavía servía:
// sin esto quedaría abierta hasta vencer, sin que nadie la use (revisión de seguridad de la 1.2.2). Si la cookie no
// sirve o no viene, no hace nada; un error al cerrarla no impide el inicio de sesión nuevo, pero se registra.
func (h *handlers) closePreviousSession(r *http.Request) {
	token, problem := sessionToken(r)
	if problem != nil {
		return
	}
	previous, err := h.auth.Authenticate(r.Context(), token)
	if err != nil {
		return // Ya no servía: no hay nada que cerrar.
	}
	if err := h.auth.Logout(r.Context(), previous, requestInfo(r)); err != nil {
		h.logger.Error("no se pudo cerrar la sesión anterior", "error", err, "request_id", requestIDFrom(r.Context()))
	}
}

// logout es POST /v1/auth/logout: cierra esta sesión.
func (h *handlers) logout(w http.ResponseWriter, r *http.Request) {
	p, _ := principalFrom(r.Context()) // requireSession ya lo puso.
	if err := h.auth.Logout(r.Context(), p, requestInfo(r)); err != nil {
		h.authError(w, r, err)
		return
	}
	h.noContentAfterLogout(w, p)
}

// logoutAll es POST /v1/auth/logout-all: cierra todas las sesiones de la persona.
func (h *handlers) logoutAll(w http.ResponseWriter, r *http.Request) {
	p, _ := principalFrom(r.Context())
	if err := h.auth.LogoutAll(r.Context(), p, requestInfo(r)); err != nil {
		h.authError(w, r, err)
		return
	}
	h.noContentAfterLogout(w, p)
}

// noContentAfterLogout vence la cookie y responde 204. En una sesión con contraseña agrega Clear-Site-Data; en una
// de PIN no, porque también borraría la cookie del dispositivo (ADR-0026 §1).
func (h *handlers) noContentAfterLogout(w http.ResponseWriter, p auth.Principal) {
	clearSessionCookie(w)
	if p.Kind == auth.KindPassword {
		w.Header().Set("Clear-Site-Data", `"cookies"`)
	}
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}

// getSession es GET /v1/auth/session.
func (h *handlers) getSession(w http.ResponseWriter, r *http.Request) {
	p, _ := principalFrom(r.Context())
	view, err := h.auth.Session(r.Context(), p)
	if err != nil {
		h.authError(w, r, err)
		return
	}
	writeJSON(w, h.logger, http.StatusOK, toSessionJSON(view))
}

// selectCompany es PUT /v1/auth/session/company.
func (h *handlers) selectCompany(w http.ResponseWriter, r *http.Request) {
	var req companySelectionRequest
	if !h.decodeJSON(w, r, &req) || !h.validDelivery(w, r, &req.Delivery) {
		return
	}
	if req.CompanyID == uuid.Nil() {
		h.badRequest(w, r, FieldError{Pointer: "/company_id", Code: CodeValidationFailed, Message: "Elige una empresa."})
		return
	}
	p, _ := principalFrom(r.Context())
	issued, err := h.auth.SelectCompany(r.Context(), p, req.CompanyID, requestInfo(r))
	if err != nil {
		h.authError(w, r, err)
		return
	}
	h.respondIssued(w, r, issued, req.Delivery)
}

// changePassword es PUT /v1/auth/password.
func (h *handlers) changePassword(w http.ResponseWriter, r *http.Request) {
	var req passwordChangeRequest
	if !h.decodeJSON(w, r, &req) || !h.validDelivery(w, r, &req.Delivery) {
		return
	}
	if req.CurrentPassword == "" || len([]rune(req.CurrentPassword)) > auth.MaxPasswordLength {
		h.badRequest(w, r, FieldError{Pointer: "/current_password", Code: CodeValidationFailed, Message: "Escribe tu contraseña actual."})
		return
	}
	p, _ := principalFrom(r.Context())
	issued, err := h.auth.ChangePassword(r.Context(), p, req.CurrentPassword, req.NewPassword, requestInfo(r))
	if err != nil {
		h.authError(w, r, err)
		return
	}
	h.respondIssued(w, r, issued, req.Delivery)
}
