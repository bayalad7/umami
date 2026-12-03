package httpapi

import (
	"encoding/base64" // El cursor de paginación.
	"errors"          // errors.Is y errors.As con los errores de auth.
	"net/http"        // Handlers y cookies.
	"strconv"         // El cursor de paginación.
	"strings"         // El cursor de paginación.
	"time"            // Fechas y la cookie del dispositivo.

	"uuid" // Ids.

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/identity"
)

// Rutas de personal con PIN, dispositivos y PIN (sesión 1.2.3, ADR-0026 §5, CU-023). Traducen; las reglas están en
// auth.DeviceService.

// deviceCookieMaxAge son 400 días: el máximo que aceptan los navegadores para una cookie. El token del dispositivo
// vence antes si pasa 30 días sin conectarse (lo revisa el servidor).
const deviceCookieMaxAge = 400 * 24 * 60 * 60

// setDeviceCookie pone la cookie del dispositivo con los mismos atributos que la de sesión (ADR-0026 §7).
func setDeviceCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{Name: deviceCookie, Value: token, Path: "/", MaxAge: deviceCookieMaxAge,
		Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode})
}

// clearDeviceCookie vence la cookie del dispositivo.
func clearDeviceCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: deviceCookie, Value: "", Path: "/", MaxAge: -1,
		Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode})
}

// ---------------------------------------------------------------------------------------------------------------
// Cuerpos (los del contrato)
// ---------------------------------------------------------------------------------------------------------------

type deviceJSON struct {
	ID         uuid.UUID  `json:"id"`
	BranchID   uuid.UUID  `json:"branch_id"`
	Name       string     `json:"name"`
	Kind       string     `json:"kind"`
	Paired     bool       `json:"paired"`
	LastSeenAt *time.Time `json:"last_seen_at"`
	ArchivedAt *time.Time `json:"archived_at"`
	CreatedAt  time.Time  `json:"created_at"`
}

// utcPtr pasa una fecha que puede ser nula a UTC (el contrato pide «Z»).
func utcPtr(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	u := t.UTC()
	return &u
}

func toDeviceJSON(d auth.Device) deviceJSON {
	return deviceJSON{ID: d.ID, BranchID: d.BranchID, Name: d.Name, Kind: string(d.Kind), Paired: d.Paired,
		LastSeenAt: utcPtr(d.LastSeenAt), ArchivedAt: utcPtr(d.ArchivedAt), CreatedAt: d.CreatedAt.UTC()}
}

type devicePairingJSON struct {
	Device      deviceJSON `json:"device"`
	PairingCode string     `json:"pairing_code"`
	ExpiresAt   time.Time  `json:"expires_at"`
}

type pairedDeviceJSON struct {
	Device      deviceJSON  `json:"device"`
	Branch      companyJSON `json:"branch"` // Misma forma {id, name}.
	Company     companyJSON `json:"company"`
	DeviceToken string      `json:"device_token,omitempty"`
}

func toPairedDeviceJSON(det auth.DeviceDetails) pairedDeviceJSON {
	return pairedDeviceJSON{Device: toDeviceJSON(det.Device), Branch: companyJSON{ID: det.Device.BranchID, Name: det.BranchName},
		Company: companyJSON{ID: det.CompanyID, Name: det.CompanyName}}
}

type deviceStaffMemberJSON struct {
	UserID      uuid.UUID  `json:"user_id"`
	Name        string     `json:"name"`
	Roles       []string   `json:"roles"`
	LockedUntil *time.Time `json:"locked_until"`
	PinDisabled bool       `json:"pin_disabled"`
}

type staffMemberJSON struct {
	UserID         uuid.UUID `json:"user_id"`
	Name           string    `json:"name"`
	Roles          []string  `json:"roles"`
	CanTakeOrders  bool      `json:"can_take_orders"`
	PinIsTemporary bool      `json:"pin_is_temporary"`
}

type pageJSON struct {
	NextCursor *string `json:"next_cursor"`
	HasMore    bool    `json:"has_more"`
}

type listJSON[T any] struct {
	Data []T      `json:"data"`
	Page pageJSON `json:"page"`
}

type deviceRequest struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
}

type pairRequest struct {
	PairingCode string   `json:"pairing_code"`
	Delivery    delivery `json:"delivery"`
}

type pinLoginRequest struct {
	UserID   uuid.UUID `json:"user_id"`
	PIN      string    `json:"pin"`
	Delivery delivery  `json:"delivery"`
}

type pinChangeRequest struct {
	CurrentPIN string   `json:"current_pin"`
	NewPIN     string   `json:"new_pin"`
	Delivery   delivery `json:"delivery"`
}

type staffRequest struct {
	Name          string   `json:"name"`
	Roles         []string `json:"roles"`
	CanTakeOrders bool     `json:"can_take_orders"`
	PIN           string   `json:"pin"`
}

type pinResetRequest struct {
	PIN string `json:"pin"`
}

// ---------------------------------------------------------------------------------------------------------------
// Paginación
// ---------------------------------------------------------------------------------------------------------------

// paginate corta una lista con ?limit= (1 a 100, 25 por omisión) y ?cursor= (opaco). El cursor es la posición
// codificada: las listas de esta sesión son cortas (dispositivos y personal de una sucursal) y se leen completas; si
// algún día crecen, el cursor pasa a ser por llave sin cambiar el contrato. Devuelve false si respondió un error.
func paginate[T any](h *handlers, w http.ResponseWriter, r *http.Request, items []T) (listJSON[T], bool) {
	limit := 25
	if v := r.URL.Query().Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 100 {
			h.badRequest(w, r, FieldError{Pointer: "limit", Code: CodeValidationFailed, Message: "limit va de 1 a 100."})
			return listJSON[T]{}, false
		}
		limit = n
	}
	start := 0
	if c := r.URL.Query().Get("cursor"); c != "" {
		raw, err := base64.RawURLEncoding.DecodeString(c)
		n, convErr := strconv.Atoi(strings.TrimPrefix(string(raw), "o:"))
		if err != nil || convErr != nil || !strings.HasPrefix(string(raw), "o:") || n < 0 || n > len(items) {
			writeProblem(w, r, h.logger, Problem{Status: http.StatusBadRequest, Code: "INVALID_CURSOR", Title: "Cursor inválido",
				Detail: "El cursor no es válido o caducó: pide la lista desde el principio."})
			return listJSON[T]{}, false
		}
		start = n
	}
	end := min(start+limit, len(items))
	out := listJSON[T]{Data: append([]T{}, items[start:end]...)}
	if end < len(items) {
		next := base64.RawURLEncoding.EncodeToString([]byte("o:" + strconv.Itoa(end)))
		out.Page = pageJSON{NextCursor: &next, HasMore: true}
	}
	return out, true
}

// ---------------------------------------------------------------------------------------------------------------
// Errores
// ---------------------------------------------------------------------------------------------------------------

// deviceError traduce los errores de dispositivos y PIN; los demás, a authError.
func (h *handlers) deviceError(w http.ResponseWriter, r *http.Request, err error) {
	var pinLocked *auth.PINLockedError
	var paused *auth.DevicePausedError
	switch {
	case errors.As(err, &pinLocked):
		w.Header().Set("Retry-After", strconv.Itoa(int(pinLocked.RetryAfter.Seconds()+0.999)))
		writeProblem(w, r, h.logger, Problem{Status: http.StatusTooManyRequests, Code: CodePINLocked, Title: "PIN bloqueado",
			Detail: "Demasiados intentos con este PIN. Espera unos minutos o pide ayuda al administrador."})
	case errors.As(err, &paused):
		h.tooMany(w, r, paused.RetryAfter, "Demasiados PIN equivocados en este equipo.")
	case errors.Is(err, auth.ErrInvalidPIN):
		writeProblem(w, r, h.logger, Problem{Status: http.StatusUnauthorized, Code: CodeInvalidPIN, Title: "PIN incorrecto",
			Detail: "El PIN no es correcto."})
	case errors.Is(err, auth.ErrPINDisabled):
		writeProblem(w, r, h.logger, Problem{Status: http.StatusForbidden, Code: CodePINDisabled, Title: "PIN deshabilitado",
			Detail: "Tu PIN se deshabilitó por demasiados intentos. Pide al administrador que te ponga uno nuevo."})
	case errors.Is(err, auth.ErrInvalidPairingCode):
		writeProblem(w, r, h.logger, Problem{Status: http.StatusUnauthorized, Code: CodeInvalidPairingCode, Title: "Código inválido",
			Detail: "El código no es correcto, ya se usó o venció. Pide uno nuevo al administrador."})
	case errors.Is(err, auth.ErrNotFound):
		h.notFound(w, r)
	case errors.Is(err, auth.ErrDeviceArchived):
		writeProblem(w, r, h.logger, Problem{Status: http.StatusConflict, Code: CodeInvalidStateTransition, Title: "Dispositivo dado de baja",
			Detail: "Este dispositivo se dio de baja; registra uno nuevo."})
	default:
		h.authError(w, r, err)
	}
}

// pathUUID lee un id de la ruta; responde 404 si no es un UUID.
func (h *handlers) pathUUID(w http.ResponseWriter, r *http.Request, name string) (uuid.UUID, bool) {
	id, err := uuid.Parse(r.PathValue(name))
	if err != nil {
		h.notFound(w, r)
		return uuid.UUID{}, false
	}
	return id, true
}

// ---------------------------------------------------------------------------------------------------------------
// Personal con PIN (ManageStaff)
// ---------------------------------------------------------------------------------------------------------------

// createStaff es POST /v1/branches/{branch_id}/staff.
func (h *handlers) createStaff(w http.ResponseWriter, r *http.Request) {
	var req staffRequest
	if !h.decodeJSON(w, r, &req) {
		return
	}
	// Los roles se revisan aquí con identity (auth no conoce los roles): al menos uno, válidos, sin repetir y sin SUP.
	seen := map[string]bool{}
	for _, role := range req.Roles {
		if _, err := identity.ParseRole(role); err != nil || seen[role] {
			h.badRequest(w, r, FieldError{Pointer: "/roles", Code: CodeValidationFailed, Message: "Elige roles válidos y sin repetir (ADM, CAJ, MES, COC, BAR o REP)."})
			return
		}
		seen[role] = true
	}
	if len(req.Roles) == 0 {
		h.badRequest(w, r, FieldError{Pointer: "/roles", Code: CodeValidationFailed, Message: "Elige al menos un rol."})
		return
	}
	p, _ := principalFrom(r.Context())
	branchID, _ := h.pathUUID(w, r, "branch_id") // requirePermission ya validó que es un UUID.
	m, err := h.devices.CreateStaff(r.Context(), p, branchID, req.Name, req.Roles, req.CanTakeOrders, req.PIN, requestInfo(r))
	if err != nil {
		h.deviceError(w, r, err)
		return
	}
	writeJSON(w, h.logger, http.StatusCreated, staffMemberJSON{UserID: m.UserID, Name: m.Name, Roles: m.Roles,
		CanTakeOrders: m.CanTakeOrders, PinIsTemporary: m.PINIsTemporary})
}

// resetStaffPin es PUT /v1/branches/{branch_id}/staff/{user_id}/pin.
func (h *handlers) resetStaffPin(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.pathUUID(w, r, "user_id")
	if !ok {
		return
	}
	var req pinResetRequest
	if !h.decodeJSON(w, r, &req) {
		return
	}
	p, _ := principalFrom(r.Context())
	branchID, _ := h.pathUUID(w, r, "branch_id")
	if !h.canManageEverywhere(w, r, p, branchID, userID) {
		return
	}
	if err := h.devices.ResetStaffPIN(r.Context(), p, branchID, userID, req.PIN, requestInfo(r)); err != nil {
		h.deviceError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}

// canManageEverywhere revisa que quien resetea el PIN pueda administrar al personal (ManageStaff) en TODAS las
// sucursales donde la persona trabaja, no solo en la de la ruta. Si no, responde y devuelve false: 404 si la persona
// no trabaja en la sucursal de la ruta, 403 si trabaja también donde quien lo pide no administra.
//
// Por qué: el PIN es de la empresa. Sin esta regla, el gerente de Playa podría ponerle un PIN a la dueña (que trabaja
// en Playa y en Centro), entrar con él en una tablet de Centro y actuar ahí como ella (revisión de la 1.2.3).
func (h *handlers) canManageEverywhere(w http.ResponseWriter, r *http.Request, p auth.Principal, branchID, userID uuid.UUID) bool {
	actor, err := h.access.LoadAccess(r.Context(), *p.CompanyID, p.UserID)
	if err != nil {
		h.internalError(w, r, err)
		return false
	}
	target, err := h.access.LoadAccess(r.Context(), *p.CompanyID, userID)
	if err != nil {
		h.internalError(w, r, err)
		return false
	}
	if !target.WorksIn(branchID) {
		h.notFound(w, r)
		return false
	}
	for _, b := range target.Branches(*p.CompanyID) {
		if !actor.Can(b, identity.PermManageStaff) {
			writeProblem(w, r, h.logger, Problem{Status: http.StatusForbidden, Code: CodeForbidden, Title: "No permitido",
				Detail: "Esta persona también trabaja en una sucursal que tú no administras: pide su PIN a quien administra ahí."})
			return false
		}
	}
	return true
}

// ---------------------------------------------------------------------------------------------------------------
// Dispositivos (ManageDevices)
// ---------------------------------------------------------------------------------------------------------------

// listDevices es GET /v1/branches/{branch_id}/devices.
func (h *handlers) listDevices(w http.ResponseWriter, r *http.Request) {
	p, _ := principalFrom(r.Context())
	branchID, _ := h.pathUUID(w, r, "branch_id")
	devices, err := h.devices.ListDevices(r.Context(), p, branchID)
	if err != nil {
		h.deviceError(w, r, err)
		return
	}
	items := make([]deviceJSON, 0, len(devices))
	for _, d := range devices {
		items = append(items, toDeviceJSON(d))
	}
	if page, ok := paginate(h, w, r, items); ok {
		writeJSON(w, h.logger, http.StatusOK, page)
	}
}

// createDevice es POST /v1/branches/{branch_id}/devices.
func (h *handlers) createDevice(w http.ResponseWriter, r *http.Request) {
	var req deviceRequest
	if !h.decodeJSON(w, r, &req) {
		return
	}
	p, _ := principalFrom(r.Context())
	branchID, _ := h.pathUUID(w, r, "branch_id")
	dev, code, expires, err := h.devices.CreateDevice(r.Context(), p, branchID, req.Name, auth.DeviceKind(req.Kind))
	if err != nil {
		h.deviceError(w, r, err)
		return
	}
	writeJSON(w, h.logger, http.StatusCreated, devicePairingJSON{Device: toDeviceJSON(dev), PairingCode: code, ExpiresAt: expires.UTC()})
}

// createPairingCode es POST /v1/branches/{branch_id}/devices/{device_id}/pairing-code.
func (h *handlers) createPairingCode(w http.ResponseWriter, r *http.Request) {
	deviceID, ok := h.pathUUID(w, r, "device_id")
	if !ok {
		return
	}
	p, _ := principalFrom(r.Context())
	branchID, _ := h.pathUUID(w, r, "branch_id")
	dev, code, expires, err := h.devices.NewPairingCode(r.Context(), p, branchID, deviceID)
	if err != nil {
		h.deviceError(w, r, err)
		return
	}
	writeJSON(w, h.logger, http.StatusCreated, devicePairingJSON{Device: toDeviceJSON(dev), PairingCode: code, ExpiresAt: expires.UTC()})
}

// revokeDevice es POST /v1/branches/{branch_id}/devices/{device_id}/revoke.
func (h *handlers) revokeDevice(w http.ResponseWriter, r *http.Request) {
	deviceID, ok := h.pathUUID(w, r, "device_id")
	if !ok {
		return
	}
	p, _ := principalFrom(r.Context())
	branchID, _ := h.pathUUID(w, r, "branch_id")
	dev, err := h.devices.RevokeDevice(r.Context(), p, branchID, deviceID, requestInfo(r))
	if err != nil {
		h.deviceError(w, r, err)
		return
	}
	writeJSON(w, h.logger, http.StatusOK, toDeviceJSON(dev))
}

// pairDevice es POST /v1/devices/pair (pública).
func (h *handlers) pairDevice(w http.ResponseWriter, r *http.Request) {
	var req pairRequest
	if !h.decodeJSON(w, r, &req) || !h.validDelivery(w, r, &req.Delivery) {
		return
	}
	det, token, err := h.devices.Pair(r.Context(), req.PairingCode, requestInfo(r))
	if err != nil {
		h.deviceError(w, r, err)
		return
	}
	body := toPairedDeviceJSON(det)
	if req.Delivery == deliveryBearer {
		body.DeviceToken = token
	} else {
		setDeviceCookie(w, token)
	}
	writeJSON(w, h.logger, http.StatusOK, body)
}

// ---------------------------------------------------------------------------------------------------------------
// El dispositivo emparejado y el PIN
// ---------------------------------------------------------------------------------------------------------------

// getCurrentDevice es GET /v1/device.
func (h *handlers) getCurrentDevice(w http.ResponseWriter, r *http.Request) {
	dc, _ := deviceFrom(r.Context()) // requireDevice ya lo puso.
	det, err := h.devices.Details(r.Context(), dc.device)
	if err != nil {
		h.deviceError(w, r, err)
		return
	}
	writeJSON(w, h.logger, http.StatusOK, toPairedDeviceJSON(det))
}

// listDeviceStaff es GET /v1/device/staff.
func (h *handlers) listDeviceStaff(w http.ResponseWriter, r *http.Request) {
	dc, _ := deviceFrom(r.Context())
	staff, err := h.devices.Staff(r.Context(), dc.device)
	if err != nil {
		h.deviceError(w, r, err)
		return
	}
	items := make([]deviceStaffMemberJSON, 0, len(staff))
	for _, m := range staff {
		roles := m.Roles
		if roles == nil {
			roles = []string{}
		}
		items = append(items, deviceStaffMemberJSON{UserID: m.UserID, Name: m.Name, Roles: roles, LockedUntil: utcPtr(m.LockedUntil),
			PinDisabled: m.PINDisabled})
	}
	if page, ok := paginate(h, w, r, items); ok {
		writeJSON(w, h.logger, http.StatusOK, page)
	}
}

// pinLogin es POST /v1/device/sessions.
func (h *handlers) pinLogin(w http.ResponseWriter, r *http.Request) {
	var req pinLoginRequest
	if !h.decodeJSON(w, r, &req) || !h.validDelivery(w, r, &req.Delivery) {
		return
	}
	if req.UserID == uuid.Nil() {
		h.badRequest(w, r, FieldError{Pointer: "/user_id", Code: CodeValidationFailed, Message: "Elige tu nombre."})
		return
	}
	dc, _ := deviceFrom(r.Context())
	issued, err := h.devices.PINLogin(r.Context(), dc.device, dc.pausedUntil, req.UserID, req.PIN, requestInfo(r))
	if err != nil {
		h.deviceError(w, r, err)
		return
	}
	h.respondIssued(w, r, issued, req.Delivery)
}

// changePin es PUT /v1/device/session/pin.
func (h *handlers) changePin(w http.ResponseWriter, r *http.Request) {
	var req pinChangeRequest
	if !h.decodeJSON(w, r, &req) || !h.validDelivery(w, r, &req.Delivery) {
		return
	}
	p, _ := principalFrom(r.Context())
	issued, err := h.devices.ChangePIN(r.Context(), p, req.CurrentPIN, req.NewPIN, requestInfo(r))
	if err != nil {
		h.deviceError(w, r, err)
		return
	}
	h.respondIssued(w, r, issued, req.Delivery)
}
