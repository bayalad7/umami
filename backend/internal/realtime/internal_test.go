package realtime

import (
	"bytes"         // Comparar el archivo.
	"context"       // Lo piden las interfaces.
	"encoding/json" // La tabla exportada.
	"errors"        // Una base que no contesta.
	"flag"          // -update.
	"log/slog"      // Un registro que no escribe.
	"os"            // Leer y escribir el archivo.
	"path/filepath" // Su ruta.
	"testing"       // Pruebas de Go.

	"github.com/coder/websocket"

	"uuid" // Ids.

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/events"
)

// update vuelve a guardar la tabla de canales: go test ./backend/internal/realtime -run TestChannelSubscribers -update.
var update = flag.Bool("update", false, "vuelve a guardar contracts/fixtures/channels.json")

// TestChannelSubscribersAreExported guarda quién puede entrar a cada canal de sucursal en contracts/fixtures/channels.json,
// que contracts/scripts/check-consistency.mjs compara con x-subscribers de asyncapi.yaml: el contrato y el código no pueden
// decir cosas distintas.
func TestChannelSubscribersAreExported(t *testing.T) {
	table := map[string][]string{}
	for kind, rule := range branchChannels {
		who := []string{}
		for _, role := range rule.roles {
			who = append(who, string(role))
		}
		if rule.orderTakers {
			who = append(who, "can_take_orders")
		}
		table[string(kind)] = who
	}
	got, err := json.MarshalIndent(table, "", "  ") // Las llaves de un mapa salen en orden.
	if err != nil {
		t.Fatal(err)
	}
	got = append(got, '\n')
	file := filepath.Join("..", "..", "..", "contracts", "fixtures", "channels.json")
	if *update {
		if err := os.WriteFile(file, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(file)
	if err != nil || !bytes.Equal(got, want) {
		t.Errorf("los canales cambiaron (%v): corre esta prueba con -update y revisa asyncapi.yaml\n%s", err, got)
	}
}

// TestEveryEventTypeHasARoute comprueba que ningún evento que se escribe se quede sin canal: nadie lo recibiría, y nada lo
// diría.
func TestEveryEventTypeHasARoute(t *testing.T) {
	for _, typ := range events.Types {
		if len(eventRoutes[typ]) == 0 {
			t.Errorf("%s no va a ningún canal", typ)
		}
		for _, kind := range eventRoutes[typ] {
			if _, ok := branchChannels[kind]; !ok {
				t.Errorf("%s va al canal %q, que no existe", typ, kind)
			}
		}
	}
}

// TestASlowAppIsCutInsteadOfHoldingTheRest comprueba que una app que no alcanza a leer se cierra con 1013 al llenarse su
// fila, y que dejarle un mensaje nunca espera. Si esperara, un celular con mala señal detendría los avisos del restaurante.
func TestASlowAppIsCutInsteadOfHoldingTheRest(t *testing.T) {
	h := NewHub(Deps{Logger: slog.New(slog.DiscardHandler)}, Options{Queue: 2})
	c := newConn(h, nil) // Nadie lee su fila: no hay goroutine que escriba.
	for range 2 {
		c.enqueue([][]byte{[]byte("{}")})
	}
	select {
	case <-c.closed:
		t.Fatal("se cerró con la fila apenas llena")
	default:
	}
	for range 3 { // Se repite: cerrarla dos veces no debe fallar.
		c.enqueue([][]byte{[]byte("{}")})
	}
	<-c.closed
	if c.code != websocket.StatusTryAgainLater {
		t.Errorf("se cerró con %d", c.code)
	}
}

// TestNothingFollowsAMissedMessage comprueba que, después de un mensaje que no cupo, ya no entra ningún otro aunque se libere
// lugar. Si entrara, la app creería tener también el que falta y al volver no lo pediría.
func TestNothingFollowsAMissedMessage(t *testing.T) {
	h := NewHub(Deps{Logger: slog.New(slog.DiscardHandler)}, Options{Queue: 1})
	c := newConn(h, nil)
	c.enqueue([][]byte{[]byte("1")})
	c.enqueue([][]byte{[]byte("2")}) // No cabe.
	<-c.out                          // Se libera el lugar antes de que nadie cierre.
	c.enqueue([][]byte{[]byte("3")})
	if len(c.out) != 0 {
		t.Errorf("después de perder el 2 entró %s", (<-c.out)[0])
	}
}

// brokenOrders es una base que no contesta al leer un pedido. asked cuenta cuántas veces se le preguntó.
type brokenOrders struct{ asked int }

func (*brokenOrders) OrderOfLink(context.Context, string) (auth.TicketOrder, bool, error) {
	return auth.TicketOrder{}, false, nil
}

func (b *brokenOrders) CustomerStatus(context.Context, auth.TicketOrder) (string, int, error) {
	b.asked++
	return "", 0, errors.New("la base no contesta")
}

// TestAFailedCustomerReadDoesNotCostTheStaffAnEvent comprueba que, si no se puede leer el pedido de un cliente, el evento les
// llega de todos modos a las pantallas del personal, y que a ese cliente se le pide volver. Se pregunta una sola vez aunque
// lo miren dos. Se repite porque el orden en que se recorre un mapa cambia en cada vuelta.
func TestAFailedCustomerReadDoesNotCostTheStaffAnEvent(t *testing.T) {
	for range 100 {
		orders := &brokenOrders{}
		h := NewHub(Deps{Logger: slog.New(slog.DiscardHandler), Orders: orders}, Options{Queue: 4})
		f := newFeed(h, uuid.NewV7())
		branch, order := uuid.NewV7(), auth.TicketOrder{OrderID: uuid.NewV7()}
		staff, phone, laptop := newConn(h, nil), newConn(h, nil), newConn(h, nil)
		phone.order, laptop.order = &order, &order
		f.members[staff] = member{channels: []string{"branch." + branch.String() + ".orders"}}
		f.members[phone] = member{channels: []string{"tracking.x"}}
		f.members[laptop] = member{channels: []string{"tracking.x"}}

		f.deliver(events.Stored{Type: events.OrderReceived, Aggregate: events.AggregateOrder, AggregateID: order.OrderID, BranchID: &branch, Seq: 1})
		if len(staff.out) != 1 {
			t.Fatal("el personal no recibió el pedido")
		}
		for _, c := range []*conn{phone, laptop} {
			if !c.closing() || c.code != websocket.StatusInternalError {
				t.Fatalf("la conexión del cliente quedó abierta o se cerró con %d", c.code)
			}
		}
		if orders.asked != 1 {
			t.Fatalf("se preguntó %d veces por el mismo pedido", orders.asked)
		}
	}
}
