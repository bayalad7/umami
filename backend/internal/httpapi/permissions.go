package httpapi

import (
	"context"  // Firma de AccessLoader.
	"net/http" // Handlers.

	"uuid" // El id de la sucursal de la ruta.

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
		case !acc.Can(branchID, p):
			writeProblem(w, r, h.logger, Problem{Status: http.StatusForbidden, Code: CodeForbidden, Title: "No permitido",
				Detail: "Tu rol en esta sucursal no permite esta acción."})
		default:
			next(w, r)
		}
	}
}

// notFound responde 404 NOT_FOUND.
func (h *handlers) notFound(w http.ResponseWriter, r *http.Request) {
	writeProblem(w, r, h.logger, Problem{Status: http.StatusNotFound, Code: CodeNotFound, Title: "No encontrado",
		Detail: "No existe o no tienes acceso."})
}

// requireDevice es el middleware de las rutas de un dispositivo emparejado (cookie __Host-umami_device o
// X-Device-Token). Se implementa en el tramo B de la 1.2.3; mientras, ninguna ruta con accessDevice está registrada
// (no tienen handler) y esta función no se llega a usar.
func (h *handlers) requireDevice(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeProblem(w, r, h.logger, *unauthenticated("Este dispositivo no está emparejado."))
	}
}
