package identity

import (
	"slices" // slices.ContainsFunc y slices.Contains.

	"uuid" // Id de la sucursal.
)

// Permission es algo que una persona puede hacer en una sucursal. Las rutas de la API piden permisos, no roles:
// así, si mañana un cajero también puede registrar dispositivos, se cambia una línea de esta tabla y no cada ruta.
//
// Es la tabla de docs/src/conceptos/permisos.md; contracts/scripts/check-routes.mjs comprueba que los dos digan lo
// mismo y que toda ruta del contrato declare el suyo.
type Permission string

// Los permisos. El nombre está en inglés (es un identificador de código); su descripción, en español, en
// permissionInfo.
const (
	// PermManageStaff: dar de alta al personal con PIN y ponerle un PIN temporal (CU-023).
	PermManageStaff Permission = "ManageStaff"
	// PermManageDevices: registrar, emparejar, listar y dar de baja los dispositivos de la sucursal.
	PermManageDevices Permission = "ManageDevices"
	// PermRequestApproval: pedir la autorización del administrador para una acción delicada (CU-024). Lo tiene
	// cualquiera con un rol en la sucursal: quien intenta la acción es quien la pide.
	PermRequestApproval Permission = "RequestApproval"
	// PermDecideApprovals: ver, aprobar o negar las solicitudes de autorización (CU-024): solo el administrador.
	PermDecideApprovals Permission = "DecideApprovals"
	// PermInvite: invitar por correo a una persona (ADR-0026 §4; llega en la 1.3).
	PermInvite Permission = "Invite"
)

// permissionInfo es la tabla: qué roles dan cada permiso y qué significa. Es la única fuente en Go.
var permissionInfo = map[Permission]struct {
	roles       []Role
	description string
}{
	PermManageStaff:     {[]Role{RoleAdmin}, "Dar de alta al personal con PIN y ponerle un PIN temporal (CU-023)"},
	PermManageDevices:   {[]Role{RoleAdmin}, "Registrar, emparejar, listar y dar de baja los dispositivos de la sucursal"},
	PermRequestApproval: {AllRoles, "Pedir la autorización del administrador para una acción delicada (CU-024)"},
	PermDecideApprovals: {[]Role{RoleAdmin}, "Ver, aprobar o negar las solicitudes de autorización (CU-024)"},
	PermInvite:          {[]Role{RoleAdmin}, "Invitar por correo a una persona a la sucursal (ADR-0026 §4)"},
}

// AllPermissions son todos los permisos, en un orden fijo (el de la documentación).
var AllPermissions = []Permission{PermManageStaff, PermManageDevices, PermRequestApproval, PermDecideApprovals, PermInvite}

// RolesFor devuelve los roles que dan un permiso (una copia: quien la reciba no cambia la tabla). Un permiso que
// no existe no lo da ningún rol.
func RolesFor(p Permission) []Role {
	return slices.Clone(permissionInfo[p].roles)
}

// Describe devuelve la descripción en español de un permiso, para la documentación.
func Describe(p Permission) string {
	return permissionInfo[p].description
}

// Can dice si la persona tiene ese permiso en esa sucursal: si alguno de sus roles activos ahí lo da. Un rol en
// otra sucursal no cuenta, y una asignación dada de baja no da nada (Access ya la descartó).
func (a Access) Can(branchID uuid.UUID, p Permission) bool {
	m, ok := a.byBranch[branchID]
	if !ok {
		return false
	}
	allowed := permissionInfo[p].roles
	// ContainsFunc recorre los roles de la persona y devuelve true si alguno está entre los permitidos.
	return slices.ContainsFunc(m.Roles, func(r Role) bool { return slices.Contains(allowed, r) })
}
