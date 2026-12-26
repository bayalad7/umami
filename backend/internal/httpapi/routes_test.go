package httpapi

import (
	"bytes"             // Comparar el archivo guardado.
	"context"           // Firma de AccessLoader.
	"encoding/json"     // Escribir la tabla.
	"errors"            // Un error de mentira.
	"net/http"          // Métodos y códigos.
	"net/http/httptest" // Peticiones falsas.
	"os"                // Leer y escribir el archivo.
	"path/filepath"     // La ruta del archivo.
	"sort"              // Ordenar la tabla.
	"strings"           // Ver si la ruta lleva {branch_id}.
	"testing"

	"uuid"

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/identity"
)

// exportedRoute es una fila de contracts/fixtures/routes.json.
type exportedRoute struct {
	Method      string   `json:"method"`
	Path        string   `json:"path"`
	Access      string   `json:"access"`
	Permission  string   `json:"permission,omitempty"`
	AllBranches bool     `json:"all_branches,omitempty"`
	Roles       []string `json:"roles,omitempty"`
	// OrderTakers: el permiso también lo da «Atender pedidos», sea cual sea el rol.
	OrderTakers bool   `json:"order_takers,omitempty"`
	LimitByIP   bool   `json:"limit_by_ip,omitempty"`
	Idempotent  bool   `json:"idempotent,omitempty"`
	Since       string `json:"since,omitempty"`
}

// TestRouteTableIsExported guarda la tabla de rutas (routes.go) en contracts/fixtures/routes.json, o la compara si
// no se pasa -update. contracts/scripts/check-routes.mjs revisa ese archivo contra openapi.yaml y permisos.md: es
// la prueba de que ninguna ruta del contrato queda sin permiso declarado (prompt de la 1.2.3).
func TestRouteTableIsExported(t *testing.T) {
	var rows []exportedRoute
	seen := map[string]bool{}
	for _, s := range routeTable() {
		key := s.Method + " " + s.Path
		if seen[key] {
			t.Errorf("la ruta %s está dos veces en la tabla", key)
		}
		seen[key] = true
		if (s.Access == accessPermission) != (s.Permission != "") {
			t.Errorf("%s: una ruta con permiso tiene que decir cuál, y solo esas", key)
		}
		// strings.Contains dice si el texto tiene esa parte. Lo que es de una sucursal lleva {branch_id} y pide el
		// permiso ahí; lo que es de la empresa no lo lleva y lo pide en todas sus sucursales (AllBranches).
		if s.Access == accessPermission && s.AllBranches == strings.Contains(s.Path, "{branch_id}") {
			t.Errorf("%s: una ruta con permiso sin {branch_id} tiene que pedirlo en todas las sucursales (AllBranches), y solo esas", key)
		}
		if s.AllBranches && s.Access != accessPermission {
			t.Errorf("%s: AllBranches solo tiene sentido en una ruta con permiso", key)
		}
		row := exportedRoute{Method: s.Method, Path: s.Path, Access: string(s.Access), Permission: string(s.Permission),
			AllBranches: s.AllBranches, OrderTakers: identity.OrderTakersCan(s.Permission), LimitByIP: s.LimitByIP, Idempotent: s.Idempotent, Since: s.Since}
		for _, r := range identity.RolesFor(s.Permission) {
			row.Roles = append(row.Roles, string(r))
		}
		rows = append(rows, row)
	}
	// sort.Slice ordena con la función que dice si i va antes que j: por ruta y luego por método.
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Path != rows[j].Path {
			return rows[i].Path < rows[j].Path
		}
		return rows[i].Method < rows[j].Method
	})
	got, err := json.MarshalIndent(rows, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	got = append(got, '\n')
	file := filepath.Join(responsesDir, "..", "routes.json")
	if *update {
		if err := os.WriteFile(file, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(file)
	if err != nil || !bytes.Equal(got, want) {
		t.Errorf("contracts/fixtures/routes.json no coincide con routeTable (error: %v); si el cambio es a propósito, corre `go test ./internal/httpapi -update`", err)
	}
}

// fakeAccess es un AccessLoader de prueba: devuelve el Access que tenga, o su error.
type fakeAccess struct {
	acc identity.Access
	err error
}

// LoadAccess cumple AccessLoader.
func (f fakeAccess) LoadAccess(context.Context, uuid.UUID, uuid.UUID) (identity.Access, error) {
	return f.acc, f.err
}

// TestRequirePermissionChecksRoleInTheRouteBranch comprueba el middleware de permisos: sin empresa elegida, 403
// COMPANY_NOT_SELECTED; una sucursal donde no trabaja (o que no existe, o un id roto), 404 sin revelar cuál; un rol
// sin el permiso, 403 FORBIDDEN; con el permiso, pasa. Los permisos se leen en cada petición.
func TestRequirePermissionChecksRoleInTheRouteBranch(t *testing.T) {
	company := uuid.NewV7()
	centro, norte := uuid.NewV7(), uuid.NewV7()
	ana := identity.NewAccess([]identity.Membership{
		{CompanyID: company, BranchID: centro, Roles: []identity.Role{identity.RoleAdmin}},
		{CompanyID: company, BranchID: norte, Roles: []identity.Role{identity.RoleWaiter}},
	})
	cases := []struct {
		name    string
		company *uuid.UUID
		branch  string
		loader  AccessLoader
		want    int
		code    ErrorCode
	}{
		{"administradora en su sucursal", &company, centro.String(), fakeAccess{acc: ana}, http.StatusOK, ""},
		{"mesera en Norte: sin el permiso", &company, norte.String(), fakeAccess{acc: ana}, http.StatusForbidden, CodeForbidden},
		{"sucursal donde no trabaja", &company, uuid.NewV7().String(), fakeAccess{acc: ana}, http.StatusNotFound, CodeNotFound},
		{"id de sucursal roto", &company, "no-es-un-uuid", fakeAccess{acc: ana}, http.StatusNotFound, CodeNotFound},
		{"sin empresa elegida", nil, centro.String(), fakeAccess{acc: ana}, http.StatusForbidden, CodeCompanyNotSelected},
		{"la base falla", &company, centro.String(), fakeAccess{err: errors.New("sin conexión")}, http.StatusInternalServerError, CodeInternalError},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := &handlers{logger: discardLogger(), access: tc.loader}
			route := h.requireCompany(h.requirePermission(identity.PermManageDevices, func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			}))
			// El mux llena PathValue; aquí se arma uno con la misma ruta de una operación con permiso.
			mux := http.NewServeMux()
			mux.HandleFunc("GET /v1/branches/{branch_id}/devices", route)
			req := httptest.NewRequest(http.MethodGet, "/v1/branches/"+tc.branch+"/devices", nil)
			req = req.WithContext(contextWithPrincipal(req, auth.Principal{UserID: uuid.NewV7(), CompanyID: tc.company}))
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("código = %d, se esperaba %d (%s)", rec.Code, tc.want, rec.Body)
			}
			if tc.code != "" && problemOf(t, rec).Code != tc.code {
				t.Errorf("problema = %s", rec.Body)
			}
		})
	}
}

// TestRequireCompanyPermissionNeedsItInEveryBranch comprueba el middleware de lo que es de la empresa (el menú,
// AllBranches): administradora en sus dos sucursales, pasa; administradora en una y mesera en otra, 403; una sesión de
// PIN, 403 aunque sea administradora (la tablet es de una sucursal); sin empresa elegida, 403 COMPANY_NOT_SELECTED; y
// si la base falla, 500.
func TestRequireCompanyPermissionNeedsItInEveryBranch(t *testing.T) {
	company := uuid.NewV7()
	centro, norte := uuid.NewV7(), uuid.NewV7()
	owner := identity.NewAccess([]identity.Membership{
		{CompanyID: company, BranchID: centro, Roles: []identity.Role{identity.RoleAdmin}},
		{CompanyID: company, BranchID: norte, Roles: []identity.Role{identity.RoleAdmin}},
	})
	manager := identity.NewAccess([]identity.Membership{
		{CompanyID: company, BranchID: centro, Roles: []identity.Role{identity.RoleAdmin}},
		{CompanyID: company, BranchID: norte, Roles: []identity.Role{identity.RoleWaiter}},
	})
	cases := []struct {
		name    string
		company *uuid.UUID
		branch  *uuid.UUID // La sucursal de una sesión de PIN; nil en una sesión con contraseña.
		loader  AccessLoader
		want    int
		code    ErrorCode
	}{
		{"administradora en sus dos sucursales", &company, nil, fakeAccess{acc: owner}, http.StatusOK, ""},
		{"administradora en una, mesera en otra", &company, nil, fakeAccess{acc: manager}, http.StatusForbidden, CodeForbidden},
		{"sesión de PIN de la administradora", &company, &centro, fakeAccess{acc: owner}, http.StatusForbidden, CodeForbidden},
		{"sin empresa elegida", nil, nil, fakeAccess{acc: owner}, http.StatusForbidden, CodeCompanyNotSelected},
		{"la base falla", &company, nil, fakeAccess{err: errors.New("sin conexión")}, http.StatusInternalServerError, CodeInternalError},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := &handlers{logger: discardLogger(), access: tc.loader}
			route := h.requireCompany(h.requireCompanyPermission(identity.PermManageMenu, func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			}))
			req := httptest.NewRequest(http.MethodGet, "/v1/menu", nil)
			req = req.WithContext(contextWithPrincipal(req, auth.Principal{UserID: uuid.NewV7(), CompanyID: tc.company, BranchID: tc.branch}))
			rec := httptest.NewRecorder()
			route(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("código = %d, se esperaba %d (%s)", rec.Code, tc.want, rec.Body)
			}
			if tc.code != "" && problemOf(t, rec).Code != tc.code {
				t.Errorf("problema = %s", rec.Body)
			}
		})
	}
}

// TestUnimplementedRoutesAnswer404 comprueba que una ruta del contrato que todavía no se implementa (está en la tabla
// con su sesión futura) no se registra: responde 404 en problem+json, no algo a medias.
func TestUnimplementedRoutesAnswer404(t *testing.T) {
	env := newAuthEnv(t, 100)
	rec := env.call(http.MethodPost, "/v1/realtime/tickets", "")
	if rec.Code != http.StatusNotFound || problemOf(t, rec).Code != CodeNotFound {
		t.Errorf("ruta no implementada: %d %s", rec.Code, rec.Body)
	}
}
