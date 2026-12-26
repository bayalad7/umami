package httpapi

import (
	"context"  // Firma de AccessLoader y el dispositivo en el contexto.
	"errors"   // errors.Is con los errores de auth.
	"net/http" // Handlers.
	"time"     // Hasta cuándo está pausado el dispositivo.

	"uuid" // El id de la sucursal de la ruta.

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/identity"
)

// AccessLoader lee qué puede hacer una persona en una empresa. *store.Store la cumple (LoadAccess, con InCompany);
// las pruebas usan una falsa. Es una interfaz para que httpapi no dependa del store.
type AccessLoader interface {
	LoadAccess(ctx context.Context, companyID, userID uuid.UUID) (identity.Access, error)
}

// requirePermission es el middleware de las rutas con permiso: lee los permisos de la persona en la empresa de su
// sesión (frescos en cada petición) y deja pasar si tiene el permiso en la sucursal de la ruta ({branch_id}).
//
// Responde:
//   - 404 NOT_FOUND si la sucursal no existe, es de otra empresa o la persona no trabaja en ella: las tres se ven
//     igual, para no revelar qué sucursales existen (contracts/README.md);
//   - 403 FORBIDDEN si trabaja en ella pero ningún rol suyo da el permiso.
//
// Va DESPUÉS de requireSession y requireCompany (ver wrap en routes.go).
func (h *handlers) requirePermission(p identity.Permission, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		principal, _ := principalFrom(r.Context()) // requireSession ya lo puso.
		// PathValue lee un parámetro del patrón de la ruta ("/v1/branches/{branch_id}/…"), desde Go 1.22.
		branchID, err := uuid.Parse(r.PathValue("branch_id"))
		if err != nil {
			h.notFound(w, r)
			return
		}
		acc, err := h.access.LoadAccess(r.Context(), *principal.CompanyID, principal.UserID)
		if err != nil {
			h.internalError(w, r, err)
			return
		}
		switch {
		case !acc.WorksIn(branchID):
			h.notFound(w, r)
		case principal.BranchID != nil && *principal.BranchID != branchID:
			// Una sesión pin solo sirve en la sucursal de su dispositivo (ADR-0026 §5): otra se ve como inexistente.
			h.notFound(w, r)
		case !acc.Can(branchID, p):
			writeProblem(w, r, h.logger, Problem{Status: http.StatusForbidden, Code: CodeForbidden, Title: "No permitido",
				Detail: "Tu rol en esta sucursal no permite esta acción."})
		default:
			next(w, r.WithContext(context.WithValue(r.Context(), accessKey{}, acc)))
		}
	}
}

// accessKey es la llave del contexto para los permisos de la persona, que requirePermission ya leyó.
type accessKey struct{}

// canIn devuelve la función que dice si la persona tiene un permiso en esa sucursal, con los permisos que ya leyó requirePermission:
// quien arma la lista de lo que puede hacer no los vuelve a pedir a la base. Sin ese middleware no permite nada.
func canIn(r *http.Request, branchID uuid.UUID) func(identity.Permission) bool {
	acc, _ := r.Context().Value(accessKey{}).(identity.Access) // El Access vacío no da ningún permiso.
	return func(p identity.Permission) bool { return acc.Can(branchID, p) }
}

// requireCompanyPermission es el middleware de las rutas con permiso que son de la empresa y no llevan {branch_id}
// (routeSpec.AllBranches; el menú, /v1/menu/…): deja pasar si la persona tiene el permiso en TODAS las sucursales de la
// empresa donde trabaja (identity.Access.CanEverywhere), leído fresco en cada petición.
//
// Responde 403 FORBIDDEN si en alguna no lo tiene, y también a una sesión de PIN: una tablet es de una sucursal
// (ADR-0026 §5) y lo que es de toda la empresa se hace desde una sesión con contraseña.
//
// Va DESPUÉS de requireSession y requireCompany (ver wrap en routes.go).
func (h *handlers) requireCompanyPermission(p identity.Permission, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		principal, _ := principalFrom(r.Context()) // requireSession ya lo puso.
		forbidden := Problem{Status: http.StatusForbidden, Code: CodeForbidden, Title: "No permitido",
			Detail: "Esto cambia a todas las sucursales: hace falta el permiso en cada una de las tuyas."}
		if principal.BranchID != nil {
			forbidden.Detail = "Esto es de toda la empresa: entra con tu correo y contraseña, no con PIN."
			writeProblem(w, r, h.logger, forbidden)
			return
		}
		acc, err := h.access.LoadAccess(r.Context(), *principal.CompanyID, principal.UserID)
		if err != nil {
			h.internalError(w, r, err)
			return
		}
		if !acc.CanEverywhere(*principal.CompanyID, p) {
			writeProblem(w, r, h.logger, forbidden)
			return
		}
		next(w, r)
	}
}

// notFound responde 404 NOT_FOUND.
func (h *handlers) notFound(w http.ResponseWriter, r *http.Request) {
	writeProblem(w, r, h.logger, Problem{Status: http.StatusNotFound, Code: CodeNotFound, Title: "No encontrado",
		Detail: "No existe o no tienes acceso."})
}

// deviceCookie es la cookie del token del dispositivo emparejado (ADR-0026 §7). Mismos atributos que la de sesión.
const deviceCookie = "__Host-umami_device"

// deviceKey es la llave del contexto para el dispositivo que hace la petición.
type deviceKey struct{}

// deviceContext es lo que requireDevice pone en el contexto: el dispositivo y, si está pausado, hasta cuándo.
type deviceContext struct {
	device      auth.DevicePrincipal
	pausedUntil *time.Time
}

// deviceFrom lee el dispositivo del contexto. Solo las rutas envueltas con requireDevice lo tienen.
func deviceFrom(ctx context.Context) (deviceContext, bool) {
	d, ok := ctx.Value(deviceKey{}).(deviceContext)
	return d, ok
}

// requireDevice es el middleware de las rutas de un dispositivo emparejado: el token viene en la cookie
// __Host-umami_device o en X-Device-Token (nunca los dos: 400 MULTIPLE_CREDENTIALS). Si no sirve (no existe, se dio de
// baja o pasó 30 días sin conectarse) responde 401 y vence la cookie.
func (h *handlers) requireDevice(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var fromCookie string
		if c, err := r.Cookie(deviceCookie); err == nil {
			fromCookie = c.Value
		}
		fromHeader := r.Header.Get("X-Device-Token")
		token := fromCookie
		switch {
		case fromCookie != "" && fromHeader != "":
			writeProblem(w, r, h.logger, Problem{Status: http.StatusBadRequest, Code: CodeMultipleCredentials,
				Title: "Dos credenciales a la vez", Detail: "Manda el token del dispositivo en la cookie o en X-Device-Token, no en los dos."})
			return
		case fromHeader != "":
			token = fromHeader
		case token == "":
			writeProblem(w, r, h.logger, *unauthenticated("Este equipo no está emparejado con la sucursal."))
			return
		}
		dp, paused, err := h.devices.Authenticate(r.Context(), token)
		if err != nil {
			if errors.Is(err, auth.ErrUnauthenticated) {
				clearDeviceCookie(w)
				writeProblem(w, r, h.logger, *unauthenticated("Este equipo ya no está emparejado. Pide un código nuevo al administrador."))
				return
			}
			h.internalError(w, r, err)
			return
		}
		ctx := context.WithValue(r.Context(), deviceKey{}, deviceContext{device: dp, pausedUntil: paused})
		next(w, r.WithContext(ctx))
	}
}
