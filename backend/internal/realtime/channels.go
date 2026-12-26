package realtime

import (
	"encoding/json" // Leer a qué orden pertenece un evento.
	"slices"        // Buscar un rol en una lista.
	"strings"       // Partir la dirección de un canal.

	"uuid" // Ids.

	"github.com/bayalad7/umami/backend/internal/events"
	"github.com/bayalad7/umami/backend/internal/identity"
)

// Un canal es un tema al que una pantalla se suscribe, como «branch.<id>.orders» (contracts/asyncapi.yaml). Este archivo
// decide dos cosas: quién puede entrar a cada canal y a qué canales va cada evento.

// channelKind es la clase de un canal, sin el id de su sucursal o su persona.
type channelKind string

// Las clases de canal del contrato.
const (
	channelKitchen   channelKind = "kitchen"
	channelCashier   channelKind = "cashier"
	channelFloor     channelKind = "floor"
	channelOrders    channelKind = "orders"
	channelApprovals channelKind = "approvals"
	channelUser      channelKind = "user"
	channelTracking  channelKind = "tracking"
)

// subscriberRule es quién puede suscribirse a un canal de sucursal.
type subscriberRule struct {
	roles []identity.Role
	// orderTakers: también quien tiene el permiso «Atender pedidos» ahí, sea cual sea su rol (CU-004).
	orderTakers bool
}

// branchChannels son los canales de una sucursal y quién entra. Es la misma tabla que x-subscribers de asyncapi.yaml: la
// prueba TestChannelSubscribersAreExported la guarda en contracts/fixtures/channels.json y el contrato la compara.
var branchChannels = map[channelKind]subscriberRule{
	channelKitchen:   {roles: []identity.Role{identity.RoleCook, identity.RoleBartender, identity.RoleAdmin}},
	channelCashier:   {roles: []identity.Role{identity.RoleCashier, identity.RoleAdmin}},
	channelFloor:     {roles: []identity.Role{identity.RoleWaiter, identity.RoleCashier, identity.RoleAdmin}},
	channelOrders:    {roles: []identity.Role{identity.RoleAdmin}, orderTakers: true},
	channelApprovals: {roles: []identity.Role{identity.RoleAdmin}},
}

// channel es la dirección de un canal ya leída.
type channel struct {
	kind channelKind
	// branch es la sucursal de los canales de sucursal; user, la persona de «user.<id>».
	branch, user uuid.UUID
	// link es el enlace de «tracking.<enlace>».
	link string
}

// parseChannel lee la dirección de un canal; false si no tiene la forma de ninguno.
func parseChannel(address string) (channel, bool) {
	parts := strings.Split(address, ".")
	switch {
	case len(parts) == 2 && parts[0] == string(channelTracking):
		return channel{kind: channelTracking, link: parts[1]}, parts[1] != ""
	case len(parts) == 2 && parts[0] == string(channelUser):
		id, err := parseID(parts[1])
		return channel{kind: channelUser, user: id}, err == nil
	case len(parts) >= 3 && parts[0] == "branch":
		id, err := parseID(parts[1])
		kind := channelKind(parts[2])
		if _, known := branchChannels[kind]; !known || err != nil {
			return channel{}, false
		}
		// La cocina lleva además su estación: «branch.<id>.kitchen.<estación>». Los demás terminan ahí.
		if kind != channelKitchen {
			return channel{kind: kind, branch: id}, len(parts) == 3
		}
		if len(parts) != 4 {
			return channel{}, false
		}
		_, err = parseID(parts[3])
		return channel{kind: kind, branch: id}, err == nil
	default:
		return channel{}, false
	}
}

// parseID lee un id escrito como lo escribe Umami: en minúsculas y con guiones. uuid.Parse acepta otras formas, pero los
// canales se comparan como texto: uno en mayúsculas se aceptaría y no recibiría nada.
func parseID(text string) (uuid.UUID, error) {
	id, err := uuid.Parse(text)
	if err == nil && id.String() != text {
		return uuid.UUID{}, errBadMessage
	}
	return id, err
}

// viewer es la persona del otro lado de una conexión y lo que puede hacer, leído hace un momento.
type viewer struct {
	userID uuid.UUID
	access identity.Access
	// onlyBranch es la sucursal del dispositivo en una sesión de PIN: la sesión solo sirve ahí. Nil en las demás.
	onlyBranch *uuid.UUID
}

// mayJoin dice si la persona puede entrar a un canal. El del seguimiento de un cliente nunca: es para quien tiene su boleto.
func (v viewer) mayJoin(ch channel) bool {
	if ch.kind == channelUser {
		return ch.user == v.userID
	}
	rule, ok := branchChannels[ch.kind]
	if !ok || (v.onlyBranch != nil && *v.onlyBranch != ch.branch) {
		return false
	}
	if rule.orderTakers && v.access.CanTakeOrders(ch.branch) {
		return true
	}
	return slices.ContainsFunc(rule.roles, func(r identity.Role) bool { return v.access.HasRole(ch.branch, r) })
}

// eventRoutes dice a qué canales de su sucursal va cada tipo de evento. Un tipo que no está no le llega a nadie, y la prueba
// TestEveryEventTypeHasARoute no deja que falte.
//
// Un pedido en línea, sus pagos y su entrega son de quien atiende pedidos y de caja. A la sala no le tocan: no son de una mesa.
var eventRoutes = map[events.Type][]channelKind{
	events.OrderReceived: ordersAndCashier, events.OrderConfirmed: ordersAndCashier, events.OrderRejected: ordersAndCashier,
	events.OrderClosed: ordersAndCashier, events.OrderCancelled: ordersAndCashier, events.OrderHeld: ordersAndCashier,
	events.OrderReleased: ordersAndCashier, events.OrderPromisedChanged: ordersAndCashier, events.OrderPreparing: ordersAndCashier,
	events.OrderReady: ordersAndCashier, events.OrderReverted: ordersAndCashier, events.OrderDelivered: ordersAndCashier,

	events.PaymentRegistered: ordersAndCashier, events.PaymentConfirmed: ordersAndCashier, events.PaymentNotArrived: ordersAndCashier,
	events.PaymentCancelled: ordersAndCashier, events.PaymentRefundRegistered: ordersAndCashier,

	events.DeliveryCreated: ordersAndCashier, events.DeliveryRequested: ordersAndCashier, events.DeliveryOut: ordersAndCashier,
	events.DeliveryDelivered: ordersAndCashier, events.DeliveryFailed: ordersAndCashier, events.DeliveryCancelled: ordersAndCashier,
}

// ordersAndCashier son el panel de pedidos y la caja.
var ordersAndCashier = []channelKind{channelOrders, channelCashier}

// addressesOf son las direcciones de los canales a los que va un evento.
func addressesOf(e events.Stored) []string {
	if e.BranchID == nil {
		return nil // Los eventos de toda la empresa llegan con el menú (P-077).
	}
	kinds := eventRoutes[e.Type]
	out := make([]string, len(kinds))
	for i, kind := range kinds {
		out[i] = "branch." + e.BranchID.String() + "." + string(kind)
	}
	return out
}

// orderOf es la orden a la que pertenece un evento: ella misma, o la de su artículo, su comanda o su entrega. Sirve para
// saber si a un cliente le cambió su pedido. False si el evento no es de una orden.
func orderOf(e events.Stored) (uuid.UUID, bool) {
	if e.Aggregate == events.AggregateOrder {
		return e.AggregateID, true
	}
	var data struct {
		OrderID uuid.UUID `json:"order_id"`
	}
	if err := json.Unmarshal(e.Data, &data); err != nil {
		return uuid.UUID{}, false
	}
	return data.OrderID, data.OrderID != uuid.Nil()
}
