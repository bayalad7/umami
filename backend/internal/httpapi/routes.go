package httpapi

import (
	"context"  // El máximo del cuerpo de una ruta va en el contexto.
	"net/http" // Handlers.

	"github.com/bayalad7/umami/backend/internal/identity"
	"github.com/bayalad7/umami/backend/internal/ordering"
)

// accessKind dice qué pide una ruta para dejar pasar.
type accessKind string

const (
	// accessPublic: nada (salud, iniciar sesión, emparejar, el seguimiento del cliente).
	accessPublic accessKind = "public"
	// accessSession: una sesión válida, de cualquier persona (ver o cerrar su propia sesión).
	accessSession accessKind = "session"
	// accessDevice: el token de un dispositivo emparejado (la lista del personal, entrar con PIN). Llega en la 1.2.3.
	accessDevice accessKind = "device"
	// accessPermission: una sesión con empresa elegida y un permiso de la tabla de identity en la sucursal de la ruta.
	accessPermission accessKind = "permission"
)

// routeSpec es una operación del contrato y lo que pide.
type routeSpec struct {
	// Method y Path son los del contrato (openapi.yaml), con los parámetros entre llaves: también son el patrón de
	// http.ServeMux, que entiende {branch_id} igual.
	Method, Path string
	Access       accessKind
	// Permission es el permiso que pide, si Access es accessPermission.
	Permission identity.Permission
	// AllBranches pide el permiso en TODAS las sucursales donde trabaja la persona, no en la de la ruta: es para lo
	// que es de la empresa y no lleva {branch_id} (el menú, /v1/menu/…). Así el gerente de una sucursal no cambia lo
	// que venden las demás. Solo con accessPermission; lo revisa requireCompanyPermission.
	AllBranches bool
	// LimitByIP pone el límite por IP: solo las que comprueban una contraseña o un código (ADR-0026 §9). Las del PIN
	// no lo llevan: en un restaurante todas las tablets comparten la IP y cambian de usuario todo el día; las protegen
	// los límites por persona y por dispositivo (revisión de la 1.2.3).
	LimitByIP bool
	// LargeBody acepta un cuerpo de hasta maxDocumentBytes en vez de maxBodyBytes: las rutas que reciben un producto
	// completo.
	LargeBody bool
	// Idempotent pide Idempotency-Key (ADR-0013): toda escritura del contrato que la declara. El middleware idempotent
	// guarda la respuesta para repetirla.
	Idempotent bool
	// Since es la sesión en que se implementa; vacío si ya está implementada.
	Since string
	// AllowTemporaryPIN deja pasar una sesión pin con PIN temporal (ver su sesión, cambiar el PIN, salir).
	AllowTemporaryPIN bool
	// handler arma la función de la ruta con las dependencias de handlers; nil si todavía no se implementa. Puede
	// devolver nil si faltan dependencias (por ejemplo, las pruebas de salud no pasan el servicio de autenticación).
	handler func(h *handlers) http.HandlerFunc
}

// withDevices devuelve el handler solo si hay servicio de dispositivos; si no, nil (la ruta no se registra).
func withDevices(f func(h *handlers) http.HandlerFunc) func(h *handlers) http.HandlerFunc {
	return func(h *handlers) http.HandlerFunc {
		if h.devices == nil {
			return nil
		}
		return f(h)
	}
}

// withApprovals devuelve el handler solo si hay servicio de autorizaciones; si no, nil.
func withApprovals(f func(h *handlers) http.HandlerFunc) func(h *handlers) http.HandlerFunc {
	return func(h *handlers) http.HandlerFunc {
		if h.approvals == nil {
			return nil
		}
		return f(h)
	}
}

// withAuth devuelve el handler solo si hay servicio de autenticación; si no, nil (la ruta no se registra).
func withAuth(f func(h *handlers) http.HandlerFunc) func(h *handlers) http.HandlerFunc {
	return func(h *handlers) http.HandlerFunc {
		if h.auth == nil {
			return nil
		}
		return f(h)
	}
}

// routeTable es la tabla de TODAS las operaciones del contrato, implementadas o no, con lo que pide cada una.
//
// Cómo funciona: NewRouter registra las rutas desde aquí, envueltas con el middleware que corresponde a su Access;
// por eso no puede existir una ruta sin permiso declarado. La prueba TestRouteTableIsExported guarda esta tabla en
// contracts/fixtures/routes.json y contracts/scripts/check-routes.mjs comprueba que tenga exactamente las
// operaciones de openapi.yaml y que sus permisos estén en docs/src/conceptos/permisos.md.
//
// Por qué incluir las que todavía no se implementan: el permiso de cada ruta se decide junto con el contrato, no
// cuando alguien escribe el handler; así queda documentado desde hoy quién podrá aprobar una autorización remota.
func routeTable() []routeSpec {
	return []routeSpec{
		// Operación.
		{Method: "GET", Path: "/health", Access: accessPublic, handler: func(h *handlers) http.HandlerFunc { return healthHandler(h.version, h.logger) }},
		{Method: "GET", Path: "/ready", Access: accessPublic, handler: func(h *handlers) http.HandlerFunc { return readyHandler(h.db, h.logger) }},

		// Autenticación (1.2.2).
		{Method: "POST", Path: "/v1/auth/login", Access: accessPublic, LimitByIP: true, handler: withAuth(func(h *handlers) http.HandlerFunc { return h.login })},
		{Method: "POST", Path: "/v1/auth/logout", Access: accessSession, AllowTemporaryPIN: true, handler: withAuth(func(h *handlers) http.HandlerFunc { return h.logout })},
		{Method: "POST", Path: "/v1/auth/logout-all", Access: accessSession, handler: withAuth(func(h *handlers) http.HandlerFunc { return h.logoutAll })},
		{Method: "GET", Path: "/v1/auth/session", Access: accessSession, AllowTemporaryPIN: true, handler: withAuth(func(h *handlers) http.HandlerFunc { return h.getSession })},
		{Method: "PUT", Path: "/v1/auth/session/company", Access: accessSession, handler: withAuth(func(h *handlers) http.HandlerFunc { return h.selectCompany })},
		{Method: "PUT", Path: "/v1/auth/password", Access: accessSession, LimitByIP: true, handler: withAuth(func(h *handlers) http.HandlerFunc { return h.changePassword })},

		// Invitaciones por correo (CU-040, 1.3.4). Ver y aceptar son públicas: quien abre el enlace puede no tener cuenta.
		{Method: "POST", Path: "/v1/branches/{branch_id}/invitations", Access: accessPermission, Permission: identity.PermInvite, handler: withInvitations(func(h *handlers) http.HandlerFunc { return h.createInvitation })},
		{Method: "GET", Path: "/v1/invitations/{invitation_token}", Access: accessPublic, LimitByIP: true, handler: withInvitations(func(h *handlers) http.HandlerFunc { return h.getInvitation })},
		{Method: "POST", Path: "/v1/invitations/{invitation_token}/accept", Access: accessPublic, LimitByIP: true, handler: withInvitations(func(h *handlers) http.HandlerFunc { return h.acceptInvitation })},

		// Personal con PIN y dispositivos (1.2.3).
		{Method: "POST", Path: "/v1/branches/{branch_id}/staff", Access: accessPermission, Permission: identity.PermManageStaff, handler: withDevices(func(h *handlers) http.HandlerFunc { return h.createStaff })},
		{Method: "PUT", Path: "/v1/branches/{branch_id}/staff/{user_id}/pin", Access: accessPermission, Permission: identity.PermManageStaff, handler: withDevices(func(h *handlers) http.HandlerFunc { return h.resetStaffPin })},
		{Method: "GET", Path: "/v1/branches/{branch_id}/devices", Access: accessPermission, Permission: identity.PermManageDevices, handler: withDevices(func(h *handlers) http.HandlerFunc { return h.listDevices })},
		{Method: "POST", Path: "/v1/branches/{branch_id}/devices", Access: accessPermission, Permission: identity.PermManageDevices, handler: withDevices(func(h *handlers) http.HandlerFunc { return h.createDevice })},
		{Method: "POST", Path: "/v1/branches/{branch_id}/devices/{device_id}/pairing-code", Access: accessPermission, Permission: identity.PermManageDevices, handler: withDevices(func(h *handlers) http.HandlerFunc { return h.createPairingCode })},
		{Method: "POST", Path: "/v1/branches/{branch_id}/devices/{device_id}/revoke", Access: accessPermission, Permission: identity.PermManageDevices, handler: withDevices(func(h *handlers) http.HandlerFunc { return h.revokeDevice })},
		{Method: "POST", Path: "/v1/devices/pair", Access: accessPublic, LimitByIP: true, handler: withDevices(func(h *handlers) http.HandlerFunc { return h.pairDevice })},
		{Method: "GET", Path: "/v1/device", Access: accessDevice, handler: withDevices(func(h *handlers) http.HandlerFunc { return h.getCurrentDevice })},
		{Method: "GET", Path: "/v1/device/staff", Access: accessDevice, handler: withDevices(func(h *handlers) http.HandlerFunc { return h.listDeviceStaff })},
		{Method: "POST", Path: "/v1/device/sessions", Access: accessDevice, handler: withDevices(func(h *handlers) http.HandlerFunc { return h.pinLogin })},
		{Method: "PUT", Path: "/v1/device/session/pin", Access: accessSession, AllowTemporaryPIN: true, handler: withDevices(func(h *handlers) http.HandlerFunc { return h.changePin })},

		// Autorizaciones del administrador: locales desde la 1.2.3, remotas en la 2.2.3 (P-066).
		{Method: "POST", Path: "/v1/branches/{branch_id}/approvals", Access: accessPermission, Permission: identity.PermRequestApproval, handler: withApprovals(func(h *handlers) http.HandlerFunc { return h.requestApproval })},
		{Method: "GET", Path: "/v1/branches/{branch_id}/approvals", Access: accessPermission, Permission: identity.PermDecideApprovals, handler: withApprovals(func(h *handlers) http.HandlerFunc { return h.listApprovals })},
		{Method: "POST", Path: "/v1/branches/{branch_id}/approvals/{approval_id}/grant", Access: accessPermission, Permission: identity.PermDecideApprovals, LimitByIP: true, Since: "2.2.3"},
		{Method: "POST", Path: "/v1/branches/{branch_id}/approvals/{approval_id}/deny", Access: accessPermission, Permission: identity.PermDecideApprovals, Since: "2.2.3"},
		{Method: "POST", Path: "/v1/branches/{branch_id}/approvals/{approval_id}/claim", Access: accessPermission, Permission: identity.PermRequestApproval, Since: "2.2.3"},

		// Menú público y cotización (contrato 1.3.1, implementadas en la 1.3.2).
		{Method: "GET", Path: "/v1/branches/{branch_id}/menu", Access: accessPublic, handler: withMenu(func(h *handlers) http.HandlerFunc { return h.getPublicMenu })},
		{Method: "POST", Path: "/v1/branches/{branch_id}/quotes", Access: accessPublic, handler: withMenu(func(h *handlers) http.HandlerFunc { return h.createQuote })},

		// Administración del menú de la empresa (1.3.2): ManageMenu en todas las sucursales de la persona.
		{Method: "GET", Path: "/v1/menu", Access: accessPermission, Permission: identity.PermManageMenu, AllBranches: true, handler: withMenuEditor(func(h *handlers) http.HandlerFunc { return h.getMenu })},
		{Method: "POST", Path: "/v1/menu/categories", Access: accessPermission, Permission: identity.PermManageMenu, AllBranches: true, Idempotent: true, handler: withMenuEditor(func(h *handlers) http.HandlerFunc { return h.createCategory })},
		{Method: "PUT", Path: "/v1/menu/categories/order", Access: accessPermission, Permission: identity.PermManageMenu, AllBranches: true, Idempotent: true, handler: withMenuEditor(func(h *handlers) http.HandlerFunc { return h.reorderCategories })},
		{Method: "PATCH", Path: "/v1/menu/categories/{category_id}", Access: accessPermission, Permission: identity.PermManageMenu, AllBranches: true, Idempotent: true, handler: withMenuEditor(func(h *handlers) http.HandlerFunc { return h.updateCategory })},
		{Method: "POST", Path: "/v1/menu/categories/{category_id}/archive", Access: accessPermission, Permission: identity.PermManageMenu, AllBranches: true, Idempotent: true, handler: withMenuEditor(func(h *handlers) http.HandlerFunc { return h.setCategoryArchived(true) })},
		{Method: "POST", Path: "/v1/menu/categories/{category_id}/unarchive", Access: accessPermission, Permission: identity.PermManageMenu, AllBranches: true, Idempotent: true, handler: withMenuEditor(func(h *handlers) http.HandlerFunc { return h.setCategoryArchived(false) })},
		{Method: "POST", Path: "/v1/menu/products", LargeBody: true, Access: accessPermission, Permission: identity.PermManageMenu, AllBranches: true, Idempotent: true, handler: withMenuEditor(func(h *handlers) http.HandlerFunc { return h.createProduct })},
		{Method: "POST", Path: "/v1/menu/products/validate", LargeBody: true, Access: accessPermission, Permission: identity.PermManageMenu, AllBranches: true, handler: withMenuEditor(func(h *handlers) http.HandlerFunc { return h.validateProduct })},
		{Method: "GET", Path: "/v1/menu/products/{product_id}", Access: accessPermission, Permission: identity.PermManageMenu, AllBranches: true, handler: withMenuEditor(func(h *handlers) http.HandlerFunc { return h.getProduct })},
		{Method: "PUT", Path: "/v1/menu/products/{product_id}", LargeBody: true, Access: accessPermission, Permission: identity.PermManageMenu, AllBranches: true, Idempotent: true, handler: withMenuEditor(func(h *handlers) http.HandlerFunc { return h.saveProduct })},
		{Method: "POST", Path: "/v1/menu/products/{product_id}/archive", Access: accessPermission, Permission: identity.PermManageMenu, AllBranches: true, Idempotent: true, handler: withMenuEditor(func(h *handlers) http.HandlerFunc { return h.setProductArchived(true) })},
		{Method: "POST", Path: "/v1/menu/products/{product_id}/unarchive", Access: accessPermission, Permission: identity.PermManageMenu, AllBranches: true, Idempotent: true, handler: withMenuEditor(func(h *handlers) http.HandlerFunc { return h.setProductArchived(false) })},
		{Method: "GET", Path: "/v1/menu/tax-profiles", Access: accessPermission, Permission: identity.PermManageMenu, AllBranches: true, handler: withMenu(func(h *handlers) http.HandlerFunc { return h.listTaxProfiles })},
		{Method: "GET", Path: "/v1/menu/versions", Access: accessPermission, Permission: identity.PermManageMenu, AllBranches: true, handler: withMenuEditor(func(h *handlers) http.HandlerFunc { return h.listMenuVersions })},
		{Method: "GET", Path: "/v1/menu/versions/{version}", Access: accessPermission, Permission: identity.PermManageMenu, AllBranches: true, handler: withMenuEditor(func(h *handlers) http.HandlerFunc { return h.getMenuVersion })},
		{Method: "POST", Path: "/v1/menu/versions/{version}/restore", Access: accessPermission, Permission: identity.PermManageMenu, AllBranches: true, Idempotent: true, handler: withMenuEditor(func(h *handlers) http.HandlerFunc { return h.restoreMenuVersion })},

		// Menú de una sucursal (1.3.2): ManageMenu en la sucursal de la ruta.
		{Method: "GET", Path: "/v1/branches/{branch_id}/menu/settings", Access: accessPermission, Permission: identity.PermManageMenu, handler: withBranchMenu(func(h *handlers) http.HandlerFunc { return h.getBranchMenuSettings })},
		{Method: "PUT", Path: "/v1/branches/{branch_id}/menu/products/{product_id}", Access: accessPermission, Permission: identity.PermManageMenu, Idempotent: true, handler: withBranchMenu(func(h *handlers) http.HandlerFunc { return h.setBranchProduct })},
		{Method: "PUT", Path: "/v1/branches/{branch_id}/menu/price-overrides/{rule_id}", Access: accessPermission, Permission: identity.PermManageMenu, Idempotent: true, handler: withBranchMenu(func(h *handlers) http.HandlerFunc { return h.setBranchPriceOverride })},
		{Method: "DELETE", Path: "/v1/branches/{branch_id}/menu/price-overrides/{rule_id}", Access: accessPermission, Permission: identity.PermManageMenu, Idempotent: true, handler: withBranchMenu(func(h *handlers) http.HandlerFunc { return h.removeBranchPriceOverride })},
		{Method: "GET", Path: "/v1/branches/{branch_id}/stations", Access: accessPermission, Permission: identity.PermManageMenu, handler: withBranchMenu(func(h *handlers) http.HandlerFunc { return h.listStations })},
		{Method: "POST", Path: "/v1/branches/{branch_id}/stations", Access: accessPermission, Permission: identity.PermManageMenu, Idempotent: true, handler: withBranchMenu(func(h *handlers) http.HandlerFunc { return h.createStation })},
		{Method: "PATCH", Path: "/v1/branches/{branch_id}/stations/{station_id}", Access: accessPermission, Permission: identity.PermManageMenu, Idempotent: true, handler: withBranchMenu(func(h *handlers) http.HandlerFunc { return h.updateStation })},
		{Method: "POST", Path: "/v1/branches/{branch_id}/stations/{station_id}/archive", Access: accessPermission, Permission: identity.PermManageMenu, Idempotent: true, handler: withBranchMenu(func(h *handlers) http.HandlerFunc { return h.archiveStation })},

		// Agotados (CU-011, 1.3.2): MarkUnavailable en la sucursal de la ruta.
		{Method: "GET", Path: "/v1/branches/{branch_id}/availability-blocks", Access: accessPermission, Permission: identity.PermMarkUnavailable, handler: withBranchMenu(func(h *handlers) http.HandlerFunc { return h.listAvailabilityBlocks })},
		{Method: "POST", Path: "/v1/branches/{branch_id}/availability-blocks", Access: accessPermission, Permission: identity.PermMarkUnavailable, Idempotent: true, handler: withBranchMenu(func(h *handlers) http.HandlerFunc { return h.createAvailabilityBlocks })},
		{Method: "POST", Path: "/v1/branches/{branch_id}/availability-blocks/{block_id}/release", Access: accessPermission, Permission: identity.PermMarkUnavailable, Idempotent: true, handler: withBranchMenu(func(h *handlers) http.HandlerFunc { return h.releaseAvailabilityBlock })},

		// Página de pedidos (ADR-0029, 1.4.1): pública por su dirección; la marca, de la empresa (ManageStorefront en todas
		// las sucursales de la persona); la dirección, de cada sucursal.
		{Method: "GET", Path: "/v1/storefronts/{slug}", Access: accessPublic, handler: withPublicStorefront(func(h *handlers) http.HandlerFunc { return h.getStorefront })},
		{Method: "GET", Path: "/v1/storefront", Access: accessPermission, Permission: identity.PermManageStorefront, AllBranches: true, handler: withStorefront(func(h *handlers) http.HandlerFunc { return h.getStorefrontSettings })},
		{Method: "PATCH", Path: "/v1/storefront", Access: accessPermission, Permission: identity.PermManageStorefront, AllBranches: true, Idempotent: true, handler: withStorefront(func(h *handlers) http.HandlerFunc { return h.updateStorefrontBrand })},
		{Method: "PUT", Path: "/v1/branches/{branch_id}/storefront", Access: accessPermission, Permission: identity.PermManageStorefront, Idempotent: true, handler: withStorefront(func(h *handlers) http.HandlerFunc { return h.setBranchStorefront })},

		// Pedidos en línea (contrato 0.8.0, ADR-0030): los horarios y la orden son públicos; la configuración pide
		// ManageOnlineOrdering en la sucursal. La orden lleva Idempotency-Key, pero quien pide no tiene sesión: su llave se
		// guarda en la orden (CU-034), no con el middleware idempotent, que la guarda por persona.
		{Method: "GET", Path: "/v1/branches/{branch_id}/order-slots", Access: accessPublic, handler: withOnlineOrdering(func(h *handlers) http.HandlerFunc { return h.getOrderSlots })},
		{Method: "POST", Path: "/v1/branches/{branch_id}/orders", LargeBody: true, Access: accessPublic, Idempotent: true, handler: withOrders(func(h *handlers) http.HandlerFunc { return h.createOnlineOrder })},
		{Method: "GET", Path: "/v1/branches/{branch_id}/online-ordering", Access: accessPermission, Permission: identity.PermManageOnlineOrdering, handler: withOnlineOrdering(func(h *handlers) http.HandlerFunc { return h.getOnlineOrdering })},
		{Method: "PUT", Path: "/v1/branches/{branch_id}/online-ordering", Access: accessPermission, Permission: identity.PermManageOnlineOrdering, Idempotent: true, handler: withOnlineOrdering(func(h *handlers) http.HandlerFunc { return h.saveOnlineOrdering })},
		{Method: "POST", Path: "/v1/branches/{branch_id}/online-ordering/pause", Access: accessPermission, Permission: identity.PermManageOnlineOrdering, Idempotent: true, handler: withOnlineOrdering(func(h *handlers) http.HandlerFunc { return h.setOnlineOrdersPaused(true) })},
		{Method: "POST", Path: "/v1/branches/{branch_id}/online-ordering/resume", Access: accessPermission, Permission: identity.PermManageOnlineOrdering, Idempotent: true, handler: withOnlineOrdering(func(h *handlers) http.HandlerFunc { return h.setOnlineOrdersPaused(false) })},
		{Method: "PUT", Path: "/v1/branches/{branch_id}/online-ordering/closed-days/{date}", Access: accessPermission, Permission: identity.PermManageOnlineOrdering, Idempotent: true, handler: withOnlineOrdering(func(h *handlers) http.HandlerFunc { return h.setClosedDay })},
		{Method: "DELETE", Path: "/v1/branches/{branch_id}/online-ordering/closed-days/{date}", Access: accessPermission, Permission: identity.PermManageOnlineOrdering, Idempotent: true, handler: withOnlineOrdering(func(h *handlers) http.HandlerFunc { return h.removeClosedDay })},

		// Ver y atender los pedidos (contrato 0.13.0, ADR-0035, 1.5.2). Cada acción es una ruta y su permiso sale del dominio.
		{Method: "GET", Path: "/v1/branches/{branch_id}/orders", Access: accessPermission, Permission: identity.PermViewOrders, handler: withStaffOrders(func(h *handlers) http.HandlerFunc { return h.listOrders })},
		{Method: "GET", Path: "/v1/branches/{branch_id}/orders/{order_id}", Access: accessPermission, Permission: identity.PermViewOrders, handler: withStaffOrders(func(h *handlers) http.HandlerFunc { return h.getOrder })},
		orderActionRoute("confirm", ordering.ActionConfirm, (*handlers).readPromise),
		orderActionRoute("reject", ordering.ActionReject, (*handlers).readReason),
		orderActionRoute("promised-time", ordering.ActionChangePromisedTime, (*handlers).readPromise),
		orderActionRoute("release", ordering.ActionRelease, nil),
		orderActionRoute("start-preparing", ordering.ActionStartPreparing, nil),
		orderActionRoute("ready", ordering.ActionMarkReady, nil),
		orderActionRoute("back-to-preparing", ordering.ActionBackToPreparing, nil),
		orderActionRoute("request-courier", ordering.ActionRequestCourier, nil),
		orderActionRoute("send-out", ordering.ActionSendOut, (*handlers).readCash),
		orderActionRoute("deliver", ordering.ActionDeliver, (*handlers).readCash),
		orderActionRoute("delivery-failed", ordering.ActionFailDelivery, (*handlers).readReason),
		orderActionRoute("cancel", ordering.ActionCancel, (*handlers).readReason),
		orderActionRoute("cash-payment", ordering.ActionCollectCash, nil),
		orderActionRoute("transfer/confirm", ordering.ActionConfirmTransfer, nil),
		orderActionRoute("transfer/not-arrived", ordering.ActionTransferNotArrived, nil),
		orderActionRoute("transfer/switch-to-cash", ordering.ActionSwitchToCash, nil),
		orderActionRoute("refund/confirm", ordering.ActionConfirmRefund, nil),

		// Seguimiento del pedido (contrato 0.11.0, ADR-0033, CU-003): público para quien tiene el enlace. Sin límite por IP,
		// como las demás rutas públicas que no revisan una credencial (P-079): el enlace tiene 256 bits.
		{Method: "GET", Path: "/v1/tracking/{tracking_token}", Access: accessPublic, handler: withTracking(func(h *handlers) http.HandlerFunc { return h.getOrderTracking })},

		// Envío a domicilio (contrato 0.10.0, ADR-0032): la cotización es pública; el tarifario pide ManageDelivery y la
		// tarifa de lluvia, SetRainRate, los dos en la sucursal.
		{Method: "POST", Path: "/v1/branches/{branch_id}/delivery-quotes", Access: accessPublic, handler: withDelivery(func(h *handlers) http.HandlerFunc { return h.createDeliveryQuote })},
		{Method: "GET", Path: "/v1/branches/{branch_id}/delivery-settings", Access: accessPermission, Permission: identity.PermManageDelivery, handler: withDelivery(func(h *handlers) http.HandlerFunc { return h.getDeliverySettings })},
		{Method: "PUT", Path: "/v1/branches/{branch_id}/delivery-settings", Access: accessPermission, Permission: identity.PermManageDelivery, Idempotent: true, handler: withDelivery(func(h *handlers) http.HandlerFunc { return h.saveDeliverySettings })},
		{Method: "GET", Path: "/v1/branches/{branch_id}/rain-rate", Access: accessPermission, Permission: identity.PermSetRainRate, handler: withDelivery(func(h *handlers) http.HandlerFunc { return h.getRainRate })},
		{Method: "POST", Path: "/v1/branches/{branch_id}/rain-rate/activate", Access: accessPermission, Permission: identity.PermSetRainRate, Idempotent: true, handler: withDelivery(func(h *handlers) http.HandlerFunc { return h.activateRainRate })},
		{Method: "POST", Path: "/v1/branches/{branch_id}/rain-rate/deactivate", Access: accessPermission, Permission: identity.PermSetRainRate, Idempotent: true, handler: withDelivery(func(h *handlers) http.HandlerFunc { return h.deactivateRainRate })},

		// Tiempo real (1.5.1).
		{Method: "POST", Path: "/v1/realtime/tickets", Access: accessSession, handler: withRealtime(func(h *handlers) http.HandlerFunc { return h.requireCompany(h.createRealtimeTicket) })},
		// La llave de esta ruta es el boleto, que se gasta al abrir: por eso no pide sesión.
		{Method: "GET", Path: "/v1/realtime", Access: accessPublic, handler: withRealtime(func(h *handlers) http.HandlerFunc { return h.openRealtime })},
		{Method: "POST", Path: "/v1/tracking/{tracking_token}/realtime-tickets", Access: accessPublic, LimitByIP: true, handler: withRealtime(withTracking(func(h *handlers) http.HandlerFunc { return h.createTrackingTicket }))},
	}
}

// wrap envuelve la función de una ruta con el middleware que corresponde a lo que pide. El orden de afuera hacia
// adentro: límite por IP (frena una ráfaga antes de tocar la base), sesión, empresa y permiso.
func (h *handlers) wrap(spec routeSpec, f http.HandlerFunc) http.HandlerFunc {
	// La idempotencia va lo más adentro: solo guarda llave una petición que ya pasó sesión, empresa y permiso.
	// Una ruta pública con llave (la orden en línea) la revisa en su propio dominio: idempotent la guarda por persona.
	if spec.Idempotent && spec.Access != accessPublic {
		f = h.idempotent(f)
	}
	switch spec.Access {
	case accessSession:
		f = h.requireSessionAllowing(spec.AllowTemporaryPIN, f)
	case accessPermission:
		if spec.AllBranches {
			f = h.requireSession(h.requireCompany(h.requireCompanyPermission(spec.Permission, f)))
		} else {
			f = h.requireSession(h.requireCompany(h.requirePermission(spec.Permission, f)))
		}
	case accessDevice:
		f = h.requireDevice(f)
	}
	if spec.LimitByIP {
		f = h.limitByIP(f)
	}
	if spec.LargeBody {
		inner := f
		f = func(w http.ResponseWriter, r *http.Request) {
			inner(w, r.WithContext(context.WithValue(r.Context(), bodyLimitKey{}, int64(maxDocumentBytes))))
		}
	}
	return f
}
