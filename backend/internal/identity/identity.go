// Package identity tiene los tipos y las reglas de quién es quién en Umami: roles, asignaciones a
// sucursales y qué puede hacer una persona en cada una (CU-023).
//
// Cómo funciona: no habla con la base de datos ni con HTTP. Recibe las asignaciones de una persona
// (las lee store con ListUserMemberships) y responde preguntas: ¿trabaja en esta sucursal?, ¿tiene
// este rol ahí?, ¿puede atender pedidos ahí?
//
// Por qué así: las reglas de negocio viven en Go y se prueban sin base de datos (ADR-0004). La base
// ya impide que una empresa vea las asignaciones de otra (RLS, ADR-0011); este paquete decide, dentro
// de lo que sí se ve, qué está permitido.
package identity

import (
	"fmt"    // fmt.Errorf para el error de un rol desconocido.
	"slices" // slices.Clone: copiar la lista de roles.
	"uuid"   // uuid.UUID: los ids de empresa y sucursal.
)

// Role es la clave de un rol del personal (glosario): ADM, CAJ, MES, COC, BAR o REP.
//
// Es un tipo propio basado en string: el compilador no deja pasar un texto cualquiera donde se
// espera un Role sin convertirlo a propósito, y ParseRole revisa que sea uno de los conocidos.
type Role string

// Los roles de una sucursal. Son los mismos que acepta el CHECK de membership_roles.role; si se
// agrega uno, cambian los dos (la prueba TestRolesMatchDatabaseCheck de internal/store lo vigila).
//
// El superadministrador (SUP) no está aquí: no trabaja en una sucursal, es users.is_platform_admin.
const (
	RoleAdmin     Role = "ADM" // Administrador: menú, precios, personal, reportes.
	RoleCashier   Role = "CAJ" // Cajero: turnos, cobros, mostrador, pedidos en línea.
	RoleWaiter    Role = "MES" // Mesero: mesas, órdenes, entregas en sala.
	RoleCook      Role = "COC" // Cocinero: comandas de su estación.
	RoleBartender Role = "BAR" // Bartender: comandas de bebidas.
	RoleCourier   Role = "REP" // Repartidor: entregas a domicilio.
)

// AllRoles son todos los roles válidos, en el orden en que se muestran.
//
// Es una variable (no constante) porque Go no tiene slices constantes; nadie debe modificarla.
var AllRoles = []Role{RoleAdmin, RoleCashier, RoleWaiter, RoleCook, RoleBartender, RoleCourier}

// ParseRole convierte una clave de texto («CAJ») en un Role, o devuelve un error si no es un rol
// conocido. Distingue mayúsculas: «caj» no es válido, igual que en la base de datos.
func ParseRole(s string) (Role, error) {
	for _, r := range AllRoles {
		if string(r) == s {
			return r, nil
		}
	}
	return "", fmt.Errorf("identity: rol desconocido %q; los válidos son ADM, CAJ, MES, COC, BAR y REP", s)
}

// Membership es una asignación: una persona en una sucursal, con sus roles y el permiso «Atender
// pedidos». Es la forma «de negocio» de una fila de memberships con sus membership_roles.
type Membership struct {
	CompanyID uuid.UUID
	BranchID  uuid.UUID
	// Roles son los roles activos en esa sucursal (los quitados ya no vienen).
	Roles []Role
	// CanTakeOrders es el permiso «Atender pedidos» (P-036), independiente del rol.
	CanTakeOrders bool
	// Archived es verdadero si se dio de baja a la persona en esa sucursal.
	Archived bool
}

// Access responde qué puede hacer una persona, a partir de sus asignaciones.
//
// Se arma con NewAccess. Solo guarda las asignaciones activas: una archivada es como si no
// existiera, así que quien fue dado de baja no puede nada en esa sucursal.
type Access struct {
	// byBranch guarda, por sucursal, su asignación activa. Un map (mapa) relaciona una llave con un
	// valor y encuentra la llave sin recorrer todo; aquí la llave es el id de la sucursal.
	byBranch map[uuid.UUID]Membership
}

// NewAccess arma el Access de una persona con todas sus asignaciones (de una o de varias empresas).
// Las archivadas se descartan. Si llegaran dos asignaciones activas para la misma sucursal (la base no
// lo permite: UNIQUE (user_id, branch_id)), se queda la última.
func NewAccess(memberships []Membership) Access {
	// make crea el mapa vacío, con espacio para len(memberships) elementos.
	byBranch := make(map[uuid.UUID]Membership, len(memberships))
	for _, m := range memberships {
		if m.Archived {
			continue // Dado de baja: no cuenta.
		}
		// Guardamos una copia de la lista de roles. Un slice comparte su contenido con el original: si
		// quien llamó modificara su lista después, cambiaría también lo que este Access permite.
		m.Roles = slices.Clone(m.Roles)
		byBranch[m.BranchID] = m
	}
	return Access{byBranch: byBranch}
}

// WorksIn dice si la persona tiene una asignación activa en la sucursal.
func (a Access) WorksIn(branchID uuid.UUID) bool {
	// Leer un mapa devuelve dos valores: el elemento y si la llave existía. Aquí solo importa el segundo.
	_, ok := a.byBranch[branchID]
	return ok
}

// HasRole dice si la persona tiene ese rol en esa sucursal. Un rol en otra sucursal no cuenta: una
// cajera de Centro no es cajera de Norte.
func (a Access) HasRole(branchID uuid.UUID, role Role) bool {
	m, ok := a.byBranch[branchID]
	if !ok {
		return false
	}
	for _, r := range m.Roles {
		if r == role {
			return true
		}
	}
	return false
}

// CanTakeOrders dice si la persona puede atender pedidos (capturar y confirmar pedidos de WhatsApp,
// teléfono y web) en esa sucursal, sea cual sea su rol (CU-004, CU-005).
func (a Access) CanTakeOrders(branchID uuid.UUID) bool {
	m, ok := a.byBranch[branchID]
	return ok && m.CanTakeOrders
}

// Branches devuelve las sucursales de la empresa en las que la persona trabaja. Sirve, por ejemplo,
// para mostrarle a un gerente de dos sucursales a cuál quiere entrar. El orden no está garantizado:
// Go no define en qué orden se recorre un mapa (y lo cambia a propósito de una vez a otra).
func (a Access) Branches(companyID uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	for branchID, m := range a.byBranch {
		if m.CompanyID == companyID {
			out = append(out, branchID)
		}
	}
	return out
}
