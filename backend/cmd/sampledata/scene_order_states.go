package main

import (
	"context"       // El resumen.
	"encoding/json" // Leer los pedidos y el seguimiento.
	"errors"        // Algo que no es lo esperado.
	"fmt"           // Los cuerpos y el reporte.
	"io"            // io.Writer.
	"strings"       // Juntar los botones.
	"time"          // La hora estimada.

	"github.com/jackc/pgx/v5/pgxpool" // El pool del dueño para el resumen.

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/money"
)

// sofiaPIN es el PIN de Sofía, la administradora de turno que autoriza en esta escena.
const sofiaPIN = "8264"

// sceneOrderStates es la escena de atender los pedidos (sesión 1.5.2, ADR-0035; CU-004, CU-009, CU-017, CU-018, CU-030 y CU-031), toda
// por la API, con las sesiones de la escena ordenes y el tarifario de la escena envios (run no deja correrla sin ellas). Carla es
// cajera y atiende pedidos:
//   - No puede confirmar uno sin costo de envío (422). Rechaza otro con su motivo, y el cliente lo ve.
//   - Uno para recoger: lo confirma, no le llega la respuesta y lo repite (el mismo resultado); Ana intenta confirmarlo también (409).
//     Lo prepara, lo entrega y lo cobra: se cierra solo.
//   - Uno a domicilio con transferencia: queda retenido y no se puede preparar (409). Revisa el banco, todavía no llega; después sí.
//     Sale con el repartidor, pero nadie abre. Para anularlo hace falta que Sofía lo autorice con su PIN, y para marcar devuelto el
//     dinero, también.
func (f *flows) sceneOrderStates() error {
	f.orderStatesRan = true
	centro := "/v1/branches/" + f.olaCentro.String()
	orders := centro + "/orders"

	data, err := f.step("ana-ord", "Ana da de alta a Sofía (ADM) con un PIN para autorizar", "POST", centro+"/staff",
		fmt.Sprintf(`{"name":"Sofía Ficticia (ADM)","roles":["ADM"],"pin":%q}`, sofiaPIN), 201)
	if err != nil {
		return err
	}
	var sofia struct {
		ID string `json:"user_id"`
	}
	if err := json.Unmarshal(data, &sofia); err != nil {
		return err
	}

	// place manda un pedido de un cliente y devuelve su folio y su enlace.
	place := func(label, mode, payment string) (folio, link string, err error) {
		link, _ = auth.NewToken(auth.PrefixTracking)
		data, err := f.step("cliente-est", label, "POST", orders, f.orderBodyWithLink(mode, payment, f.orderAt, f.orderTotal, link), 201, key()...)
		if err != nil {
			return "", "", err
		}
		var o struct {
			Folio string `json:"folio"`
		}
		err = json.Unmarshal(data, &o)
		return o.Folio, link, err
	}
	const cash = `{"method":"cash","timing":"on_receipt"}`
	home, homeLink, err := place("Un cliente pide a domicilio, con transferencia", deliveryMode(nearCustomer, "4500"), transfer)
	if err != nil {
		return err
	}
	pickup, pickupLink, err := place("Otro pide para recoger, en efectivo", `"pickup"`, cash)
	if err != nil {
		return err
	}
	late, lateLink, err := place("Otro más pide para recoger", `"pickup"`, cash)
	if err != nil {
		return err
	}

	// Carla abre el panel: de ahí salen los ids.
	if data, err = f.step("carla-ord", "Carla ve los pedidos por atender", "GET", orders+"?limit=100", "", 200); err != nil {
		return err
	}
	var panel struct {
		Data []staffOrder `json:"data"`
	}
	if err := json.Unmarshal(data, &panel); err != nil {
		return err
	}
	ids := map[string]string{}
	noFee := ""
	for _, o := range panel.Data {
		ids[o.Folio] = o.ID
		if o.DeliveryFee == nil {
			noFee = o.Folio
		}
	}
	if ids[home] == "" || ids[pickup] == "" || ids[late] == "" || noFee == "" {
		return fmt.Errorf("al panel le faltan pedidos: %v", ids)
	}
	fmt.Fprintf(f.out, "    (%d pedidos vivos; el de domicilio es %s)\n", len(panel.Data), home)

	// act hace una acción y enseña cómo quedó el pedido.
	act := func(who, label, folio, path, body string, want int, headers ...string) error {
		data, err := f.step(who, label, "POST", orders+"/"+ids[folio]+"/"+path, body, want, headers...)
		if err != nil || want != 200 {
			return err
		}
		var o staffOrder
		if err := json.Unmarshal(data, &o); err != nil {
			return err
		}
		var next []string
		for _, a := range o.Actions {
			next = append(next, a.Action)
		}
		fmt.Fprintf(f.out, "    (%s; sigue: %s)\n", o.state(), strings.Join(next, ", "))
		return nil
	}
	// authorize le pide a Sofía su PIN y devuelve el encabezado con la autorización. amount es el importe en JSON, o null.
	authorize := func(label, folio, action, amount string) ([]string, error) {
		data, err := f.step("carla-ord", label, "POST", centro+"/approvals", fmt.Sprintf(`{"action":%q,"subject":{"type":"order","id":%q},"amount_cents":%s,"mode":"local",
			"approver_id":%q,"pin":%q}`, action, ids[folio], amount, sofia.ID, sofiaPIN), 201)
		if err != nil {
			return nil, err
		}
		var granted struct {
			Token string `json:"approval_token"`
		}
		err = json.Unmarshal(data, &granted)
		return []string{"X-Approval-Token", granted.Token}, err
	}
	// follow abre el enlace del cliente y comprueba qué ve.
	follow := func(label, link, status, reason string) error {
		data, err := f.step("cliente-est", label, "GET", "/v1/tracking/"+link, "", 200)
		if err != nil {
			return err
		}
		var seen struct {
			Status string  `json:"status"`
			Reason *string `json:"reason"`
		}
		if err := json.Unmarshal(data, &seen); err != nil {
			return err
		}
		if seen.Status != status || (seen.Reason == nil) != (reason == "") || (seen.Reason != nil && *seen.Reason != reason) {
			return errors.New(label + ": no ve lo esperado: " + string(data))
		}
		fmt.Fprintf(f.out, "    (ve «%s»%s)\n", status, strings.TrimSuffix(": "+reason, ": "))
		return nil
	}

	from, err := time.Parse(time.RFC3339, f.orderAt)
	if err != nil {
		return err
	}
	promise := fmt.Sprintf(`{"promised":{"from":%q,"to":%q}}`, f.orderAt, from.Add(10*time.Minute).Format(time.RFC3339))
	const (
		sold    = "Se terminó el camarón"
		nobody  = "Nadie abrió la puerta"
		noTry   = "No se pudo entregar"
		paid    = `{"cash_received":true}`
		notPaid = `{"cash_received":false}`
	)
	because := func(reason string) string { return fmt.Sprintf(`{"reason":%q}`, reason) }
	once, cancelKey, refundKey := key(), key(), key() // Las llaves de lo que se repite.

	type step struct {
		who, label, folio, path, body string
		want                          int
		headers                       []string
	}
	run := func(steps ...step) error {
		for _, s := range steps {
			if s.headers == nil {
				s.headers = key()
			}
			if err := act(s.who, s.label, s.folio, s.path, s.body, s.want, s.headers...); err != nil {
				return err
			}
		}
		return nil
	}
	if err := run(
		step{"carla-ord", "Carla quiere confirmar uno sin costo de envío", noFee, "confirm", promise, 422, nil},
		step{"carla-ord", "Carla rechaza uno: ya no hay camarón", late, "reject", because(sold), 200, nil},
	); err != nil {
		return err
	}
	if err := follow("El cliente ve por qué", lateLink, "rejected", sold); err != nil {
		return err
	}
	if err := run(
		step{"carla-ord", "Carla confirma el de recoger y le pone hora", pickup, "confirm", promise, 200, once},
		step{"carla-ord", "No le llega la respuesta y lo repite", pickup, "confirm", promise, 200, once},
		step{"ana-ord", "Ana lo quiere confirmar también: ya lo atendió Carla", pickup, "confirm", promise, 409, nil},
		step{"carla-ord", "Lo empiezan a preparar", pickup, "start-preparing", "", 200, nil},
		step{"carla-ord", "Está listo", pickup, "ready", "", 200, nil},
		step{"carla-ord", "Llega el cliente, paga y se lo lleva: se cierra solo", pickup, "deliver", paid, 200, nil},
	); err != nil {
		return err
	}
	if err := follow("El cliente ve que ya se le entregó", pickupLink, "delivered", ""); err != nil {
		return err
	}
	if err := run(
		step{"carla-ord", "Carla confirma el de domicilio: espera la transferencia", home, "confirm", promise, 200, nil},
		step{"carla-ord", "Todavía no se puede preparar", home, "start-preparing", "", 409, nil},
		step{"carla-ord", "Carla revisa el banco: aún no llega", home, "transfer/not-arrived", "", 200, nil},
	); err != nil {
		return err
	}
	if err := follow("El cliente ve que falta su transferencia", homeLink, "awaiting_transfer", ""); err != nil {
		return err
	}
	if err := run(
		step{"carla-ord", "Ya llegó: el pedido pasa a la cocina", home, "transfer/confirm", "", 200, nil},
		step{"carla-ord", "Lo empiezan a preparar", home, "start-preparing", "", 200, nil},
		step{"carla-ord", "Carla pide repartidor mientras se prepara", home, "request-courier", "", 200, nil},
		step{"carla-ord", "Está listo", home, "ready", "", 200, nil},
		step{"carla-ord", "Sale con el repartidor", home, "send-out", notPaid, 200, nil},
	); err != nil {
		return err
	}
	if err := follow("El cliente ve que va en camino", homeLink, "on_the_way", ""); err != nil {
		return err
	}
	if err := run(
		step{"carla-ord", "El repartidor avisa que nadie abrió", home, "delivery-failed", because(nobody), 200, nil},
		step{"carla-ord", "Carla lo quiere anular: hace falta autorización", home, "cancel", because(noTry), 403, cancelKey},
	); err != nil {
		return err
	}
	token, err := authorize("Sofía autoriza con su PIN", home, "void_failed_delivery", "null")
	if err != nil {
		return err
	}
	if err := run(
		step{"carla-ord", "Ahora sí: queda dinero por devolver", home, "cancel", because(noTry), 200, append(cancelKey, token...)},
		step{"carla-ord", "Marcarlo devuelto también pide autorización", home, "refund/confirm", "", 403, refundKey},
	); err != nil {
		return err
	}
	if err := follow("El cliente ve que se canceló", homeLink, "cancelled", noTry); err != nil {
		return err
	}
	if token, err = authorize("Sofía autoriza la devolución, con su importe", home, "refund", fmt.Sprint(f.orderTotal+4500)); err != nil {
		return err
	}
	return run(step{"carla-ord", "Carla marca devuelto el dinero", home, "refund/confirm", "", 200, append(refundKey, token...)})
}

// staffOrder es lo que la escena lee de un pedido.
type staffOrder struct {
	ID          string `json:"id"`
	Folio       string `json:"folio"`
	Status      string `json:"status"`
	Kitchen     string `json:"kitchen_status"`
	Held        bool   `json:"held"`
	Balance     int64  `json:"balance_cents"`
	Refund      int64  `json:"refund_cents"`
	DeliveryFee *int64 `json:"delivery_fee_cents"`
	Actions     []struct {
		Action string `json:"action"`
	} `json:"available_actions"`
}

// state dice cómo va, para el reporte.
func (o staffOrder) state() string {
	s := o.Status + ", cocina " + o.Kitchen
	if o.Held {
		s += ", retenido"
	}
	if o.Balance > 0 {
		s += ", por cobrar " + money.Format(o.Balance)
	}
	if o.Refund > 0 {
		s += ", por devolver " + money.Format(o.Refund)
	}
	return s
}

// orderStatesSummary imprime cómo quedaron los pedidos, sus pagos y la bitácora.
func orderStatesSummary(ctx context.Context, owner *pgxpool.Pool, f *flows, out io.Writer) error {
	tx, err := owner.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // Solo se leyó: no hay nada que confirmar ni que perder.
	if _, err := tx.Exec(ctx, "SELECT set_config('app.company_id', $1, true)", f.w.ola.String()); err != nil {
		return err
	}
	var received, closed, rejected, cancelled, sales, refunds, entries, authorized, used int
	if err := tx.QueryRow(ctx, `SELECT count(*) FILTER (WHERE status = 'received'), count(*) FILTER (WHERE status = 'closed'),
		count(*) FILTER (WHERE status = 'rejected'), count(*) FILTER (WHERE status = 'cancelled'),
		(SELECT count(*) FROM payments WHERE kind = 'sale' AND status = 'confirmed'), (SELECT count(*) FROM payments WHERE kind = 'refund' AND status = 'confirmed'),
		(SELECT count(*) FROM audit_log), (SELECT count(*) FROM audit_log WHERE authorized_by IS NOT NULL),
		(SELECT count(*) FROM approvals WHERE used_at IS NOT NULL) FROM orders WHERE company_id = $1`, f.w.ola).
		Scan(&received, &closed, &rejected, &cancelled, &sales, &refunds, &entries, &authorized, &used); err != nil {
		return err
	}
	fmt.Fprintf(out, "  orders:           %d sin atender, %d cerrada, %d rechazada y %d cancelada\n", received, closed, rejected, cancelled)
	fmt.Fprintf(out, "  payments:         %d cobros confirmados y %d devolución hecha\n", sales, refunds)
	fmt.Fprintf(out, "  audit_log:        %d acciones con quién las hizo, el antes y el después; %d las autorizó el administrador (approvals usadas: %d)\n", entries, authorized, used)
	return nil
}
