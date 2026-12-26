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
	// PermManageMenu: editar el menú (categorías, productos, precios, versiones) y sus ajustes en la sucursal
	// (qué vende, sus precios propios y sus estaciones). Lo que es de la empresa (/v1/menu/…) lo pide en TODAS las
	// sucursales donde trabaja la persona (routeSpec.AllBranches): cambiar el menú cambia lo que venden todas.
	PermManageMenu Permission = "ManageMenu"
	// PermMarkUnavailable: marcar productos u opciones agotados por día y volver a ofrecerlos (CU-011). Lo tienen la
	// cocina, la barra y la caja, además del administrador. Quien atiende pedidos sin uno de esos roles (un mesero con
	// «Atender pedidos») todavía no lo tiene: se lo da ese permiso desde la 1.5.3.
	PermMarkUnavailable Permission = "MarkUnavailable"
	// PermManageStorefront: la página de pedidos (ADR-0029): la marca del restaurante (logo y color) y la dirección
	// pública de la sucursal. La marca es de la empresa y se pide en TODAS las sucursales de la persona
	// (/v1/storefront, AllBranches); la dirección de una sucursal, solo en ella.
	PermManageStorefront Permission = "ManageStorefront"
	// PermManageOnlineOrdering: los pedidos en línea de la sucursal (CU-025): días y horas, hora de corte, formas de
	// pago, días cerrados y la pausa. Es de cada sucursal; llega en la 1.4.3 (ADR-0030).
	PermManageOnlineOrdering Permission = "ManageOnlineOrdering"
	// PermManageDelivery: el tarifario de envío de la sucursal y su punto de partida (ADR-0032, 1.4.5).
	PermManageDelivery Permission = "ManageDelivery"
	// PermSetRainRate: ver, encender y apagar la tarifa de lluvia (CU-017). Va aparte de ManageDelivery porque la enciende
	// quien atiende cuando el proveedor la pide, y no por eso puede cambiar los precios.
	PermSetRainRate Permission = "SetRainRate"
	// PermViewOrders: ver los pedidos de la sucursal, con los datos del cliente (CU-004).
	PermViewOrders Permission = "ViewOrders"
	// PermTakeOrders: confirmar o rechazar un pedido, ponerle hora y llevar su preparación (CU-004, CU-030). No lo da el rol de
	// cajero: quien confirma queda como «quién atendió».
	PermTakeOrders Permission = "TakeOrders"
	// PermDeliverOrders: pedir repartidor, entregar, cobrar el efectivo del pedido y cancelarlo (CU-017, CU-018, CU-030).
	PermDeliverOrders Permission = "DeliverOrders"
	// PermConfirmTransfers: decir si una transferencia llegó al banco y registrar una devolución (CU-031). «Atender pedidos» no
	// lo da: es de quien puede ver la cuenta.
	PermConfirmTransfers Permission = "ConfirmTransfers"
)

// permissionInfo es la tabla: qué roles dan cada permiso y qué significa. Es la única fuente en Go.
var permissionInfo = map[Permission]struct {
	roles       []Role
	description string
	// orderTakers: también lo tiene quien «atiende pedidos» en la sucursal, sea cual sea su rol (P-036, CU-004).
	orderTakers bool
}{
	PermManageStaff:          {[]Role{RoleAdmin}, "Dar de alta al personal con PIN y ponerle un PIN temporal (CU-023)", false},
	PermManageDevices:        {[]Role{RoleAdmin}, "Registrar, emparejar, listar y dar de baja los dispositivos de la sucursal", false},
	PermRequestApproval:      {AllRoles, "Pedir la autorización del administrador para una acción delicada (CU-024)", false},
	PermDecideApprovals:      {[]Role{RoleAdmin}, "Ver, aprobar o negar las solicitudes de autorización (CU-024)", false},
	PermInvite:               {[]Role{RoleAdmin}, "Invitar por correo a una persona a la sucursal (ADR-0026 §4)", false},
	PermManageMenu:           {[]Role{RoleAdmin}, "Editar el menú de la empresa y sus ajustes en la sucursal: qué vende, sus precios propios y sus estaciones (CU-022)", false},
	PermMarkUnavailable:      {[]Role{RoleAdmin, RoleCashier, RoleCook, RoleBartender}, "Marcar productos u opciones agotados y volver a ofrecerlos (CU-011)", false},
	PermManageStorefront:     {[]Role{RoleAdmin}, "La página de pedidos: la marca del restaurante (logo y color) y la dirección pública de la sucursal (ADR-0029)", false},
	PermManageOnlineOrdering: {[]Role{RoleAdmin}, "Los pedidos en línea de la sucursal: horarios, hora de corte, formas de pago, días cerrados y pausa (CU-025)", false},
	PermManageDelivery:       {[]Role{RoleAdmin}, "El tarifario de envío de la sucursal y su punto de partida (CU-017)", false},
	PermSetRainRate:          {[]Role{RoleAdmin, RoleCashier}, "Ver, encender y apagar la tarifa de lluvia del envío (CU-017)", false},
	PermViewOrders:           {[]Role{RoleAdmin, RoleCashier}, "Ver los pedidos de la sucursal, con los datos del cliente (CU-004)", true},
	PermTakeOrders:           {[]Role{RoleAdmin}, "Confirmar o rechazar un pedido, ponerle hora y llevar su preparación (CU-004, CU-030)", true},
	PermDeliverOrders:        {[]Role{RoleAdmin, RoleCashier}, "Pedir repartidor, entregar, cobrar el efectivo del pedido y cancelarlo (CU-017, CU-018, CU-030)", true},
	PermConfirmTransfers:     {[]Role{RoleAdmin, RoleCashier}, "Decir si una transferencia llegó y registrar una devolución (CU-031)", false},
}

// AllPermissions son todos los permisos, en un orden fijo (el de la documentación).
var AllPermissions = []Permission{PermManageStaff, PermManageDevices, PermRequestApproval, PermDecideApprovals, PermInvite,
	PermManageMenu, PermMarkUnavailable, PermManageStorefront, PermManageOnlineOrdering, PermManageDelivery, PermSetRainRate,
	PermViewOrders, PermTakeOrders, PermDeliverOrders, PermConfirmTransfers}

// RolesFor devuelve los roles que dan un permiso (una copia: quien la reciba no cambia la tabla). Un permiso que
// no existe no lo da ningún rol.
func RolesFor(p Permission) []Role {
	return slices.Clone(permissionInfo[p].roles)
}

// OrderTakersCan dice si «Atender pedidos» da el permiso, sin importar el rol.
func OrderTakersCan(p Permission) bool { return permissionInfo[p].orderTakers }

// Describe devuelve la descripción en español de un permiso, para la documentación.
func Describe(p Permission) string {
	return permissionInfo[p].description
}

// Can dice si la persona tiene ese permiso en esa sucursal: si alguno de sus roles activos ahí lo da, o si lo da «Atender
// pedidos» y la persona lo tiene ahí. Un rol en otra sucursal no cuenta, y una asignación dada de baja no da nada (Access ya la descartó).
func (a Access) Can(branchID uuid.UUID, p Permission) bool {
	m, ok := a.byBranch[branchID]
	if !ok {
		return false
	}
	if m.CanTakeOrders && permissionInfo[p].orderTakers {
		return true
	}
	allowed := permissionInfo[p].roles
	// ContainsFunc recorre los roles de la persona y devuelve true si alguno está entre los permitidos.
	return slices.ContainsFunc(m.Roles, func(r Role) bool { return slices.Contains(allowed, r) })
}

// CanEverywhere dice si la persona tiene ese permiso en TODAS las sucursales de la empresa donde trabaja (y trabaja en
// al menos una). Es lo que piden las rutas de lo que es de la empresa, como el menú (routeSpec.AllBranches): cambiarlo
// cambia lo que venden todas sus sucursales, así que el administrador de una sola no puede.
//
// Por qué «donde trabaja» y no «todas las de la empresa»: una sucursal donde la persona no tiene asignación no es suya
// para opinar; la dueña que administra Centro y Norte puede editar el menú aunque la empresa abra una tercera sucursal
// mañana, mientras no le den ahí un rol sin el permiso.
func (a Access) CanEverywhere(companyID uuid.UUID, p Permission) bool {
	branches := a.Branches(companyID)
	if len(branches) == 0 {
		return false
	}
	for _, b := range branches {
		if !a.Can(b, p) {
			return false
		}
	}
	return true
}
