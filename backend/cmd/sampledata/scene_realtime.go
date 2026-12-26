package main

import (
	"context"       // Límites de espera.
	"encoding/json" // Leer los boletos y los mensajes.
	"errors"        // Un mensaje que no es el esperado.
	"fmt"           // Los cuerpos y el reporte.
	"io"            // io.Writer.
	"strings"       // Buscar datos que no deben estar.
	"time"          // Cuánto se espera un mensaje.

	"github.com/coder/websocket" // La conexión, como la abriría una pantalla.

	"github.com/jackc/pgx/v5/pgxpool" // El pool del dueño para el resumen.
)

// sceneRealtime es la escena del tiempo real (sesión 1.5.1, ADR-0034; CU-004), con los horarios de la escena ordenes (run no
// deja correrla sin ella):
//   - Carla (CAJ, «Atender pedidos») pide un boleto y abre el panel de Centro. El canal de autorizaciones no le toca.
//   - Un cliente manda un pedido y le llega al instante, sin los datos del cliente.
//   - Se le corta la conexión, llega otro pedido, vuelve con un boleto nuevo y recibe el que se perdió.
//   - Cierra sesión y su conexión se termina.
func (f *flows) sceneRealtime() error {
	f.realtimeRan = true
	password := Password
	if f.authRan {
		password = newPassword // Carla la cambió en la escena auth.
	}
	if _, err := f.step("carla-rt", "Carla entra para atender pedidos", "POST", "/v1/auth/login", login(f.w.cajera.email, password), 200); err != nil {
		return err
	}
	if _, err := f.step("nadie", "Alguien sin sesión pide un boleto", "POST", "/v1/realtime/tickets", "", 401); err != nil {
		return err
	}
	panel := "branch." + f.olaCentro.String()
	first, err := f.openPanel("Carla pide un boleto y abre el panel de pedidos", fmt.Sprintf(`{"type":"subscribe","channels":["%[1]s.orders","%[1]s.approvals"]}`, panel))
	if err != nil {
		return err
	}
	defer first.CloseNow() //nolint:errcheck // Ya se cerró en medio de la escena.
	if err := f.placeOrder("Un cliente manda un pedido"); err != nil {
		return err
	}
	event, err := f.hear(first, "order.received")
	if err != nil {
		return err
	}
	fmt.Fprintf(f.out, "    (a Carla le llega al instante: folio %s, evento %d)\n", event.Data.Folio, event.Seq)

	if err := first.CloseNow(); err != nil { // Sin despedirse, como al perder la señal.
		return err
	}
	if err := f.placeOrder("Se le corta la conexión y llega otro pedido"); err != nil {
		return err
	}
	second, err := f.openPanel("Vuelve con otro boleto y dice cuál fue el último que recibió",
		fmt.Sprintf(`{"type":"subscribe","channels":["%s.orders"],"since_seq":%d}`, panel, event.Seq))
	if err != nil {
		return err
	}
	defer second.CloseNow() //nolint:errcheck // Ya la cerró el servidor.
	missed, err := f.hear(second, "order.received")
	if err != nil {
		return err
	}
	if !missed.Replayed || missed.Seq != event.Seq+1 {
		return fmt.Errorf("al volver, Carla no recibió el pedido que se perdió: %+v", missed)
	}
	fmt.Fprintf(f.out, "    (recibe el que se perdió: folio %s, evento %d)\n", missed.Data.Folio, missed.Seq)

	if _, err := f.step("carla-rt", "Carla sale", "POST", "/v1/auth/logout", "", 204); err != nil {
		return err
	}
	ended, err := f.hear(second, "session_ended")
	if err != nil {
		return err
	}
	fmt.Fprintf(f.out, "    (su conexión se termina: %s)\n", ended.Reason)
	return nil
}

// realtimeMessage es lo que la escena lee de un mensaje del servidor.
type realtimeMessage struct {
	Type     string `json:"type"`
	Seq      int64  `json:"seq"`
	Replayed bool   `json:"replayed"`
	Reason   string `json:"reason"`
	Rejected []any  `json:"rejected"`
	Data     struct {
		Folio string `json:"folio"`
	} `json:"data"`
}

// openPanel pide un boleto con la sesión de Carla, abre el WebSocket y se suscribe.
func (f *flows) openPanel(label, subscribe string) (*websocket.Conn, error) {
	data, err := f.step("carla-rt", label, "POST", "/v1/realtime/tickets", "", 201)
	if err != nil {
		return nil, err
	}
	var ticket struct {
		Ticket string `json:"ticket"`
	}
	if err := json.Unmarshal(data, &ticket); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	// srv.Client conoce el certificado del servidor de prueba. No hace falta la cookie: la llave es el boleto.
	ws, _, err := websocket.Dial(ctx, f.srv.URL+"/v1/realtime?ticket="+ticket.Ticket, &websocket.DialOptions{HTTPClient: f.srv.Client()})
	if err != nil {
		return nil, fmt.Errorf("abrir el WebSocket: %w", err)
	}
	if err := ws.Write(ctx, websocket.MessageText, []byte(subscribe)); err != nil {
		return nil, err
	}
	reply, err := f.hear(ws, "subscribed")
	if err != nil {
		return nil, err
	}
	if len(reply.Rejected) > 0 {
		fmt.Fprintf(f.out, "    (%d canal no le toca: el de autorizaciones es del administrador)\n", len(reply.Rejected))
	}
	return ws, nil
}

// hear espera un mensaje de ese tipo, sin contar los demás, y comprueba que no traiga datos del cliente.
func (f *flows) hear(ws *websocket.Conn, kind string) (realtimeMessage, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for {
		_, raw, err := ws.Read(ctx)
		if err != nil {
			return realtimeMessage{}, fmt.Errorf("esperar %s: %w", kind, err)
		}
		var m realtimeMessage
		if err := json.Unmarshal(raw, &m); err != nil {
			return realtimeMessage{}, err
		}
		if strings.Contains(string(raw), "Cliente Ficticio") || strings.Contains(string(raw), "3120000000") {
			return realtimeMessage{}, errors.New("un evento trae datos del cliente: " + string(raw))
		}
		if m.Type == kind {
			return m, nil
		}
	}
}

// placeOrder manda un pedido para recoger, sin sesión.
func (f *flows) placeOrder(label string) error {
	_, err := f.step("cliente-rt", label, "POST", "/v1/branches/"+f.olaCentro.String()+"/orders",
		f.orderBody(`"pickup"`, `{"method":"cash","timing":"on_receipt"}`, f.orderAt, f.orderTotal), 201, key()...)
	return err
}

// realtimeSummary imprime los eventos guardados de La Ola.
func realtimeSummary(ctx context.Context, owner *pgxpool.Pool, f *flows, out io.Writer) error {
	tx, err := owner.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // Solo se leyó: no hay nada que confirmar ni que perder.
	if _, err := tx.Exec(ctx, "SELECT set_config('app.company_id', $1, true)", f.w.ola.String()); err != nil {
		return err
	}
	var received, last, tickets int
	if err := tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM domain_events WHERE type = 'order.received'),
		(SELECT last_seq FROM event_counters), (SELECT count(*) FROM realtime_tickets)`).Scan(&received, &last, &tickets); err != nil {
		return err
	}
	fmt.Fprintf(out, "  domain_events:    %d order.received en La Ola; el último número es el %d (event_counters)\n", received, last)
	fmt.Fprintf(out, "  realtime_tickets: %d sin usar (usar uno lo borra)\n", tickets)
	return nil
}
