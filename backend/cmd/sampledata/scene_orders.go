package main

import (
	"context"       // El resumen.
	"encoding/json" // Leer el menú, los horarios y la cotización.
	"errors"        // Faltan datos de otra escena.
	"fmt"           // Los cuerpos y el reporte.
	"io"            // io.Writer.
	"time"          // El día que se cierra.

	"github.com/jackc/pgx/v5/pgxpool" // El pool del dueño para el resumen.
	"uuid"

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/money"
)

// sceneOrders es la escena de los pedidos en línea (sesión 1.4.3, ADR-0030; CU-002, CU-025, CU-034, CU-035), toda por la
// API. Usa el menú que cargó la escena catalogo en Mariscos La Ola (run no deja correrla sin ella):
//   - Ana (ADM) ve que Centro no recibe pedidos en línea, le pone horario todos los días de 13:00 a 17:00 con corte a las
//     21:00 y cierra un día por inventario. Carla (CAJ) intenta pausar los pedidos: no tiene el permiso.
//   - Un cliente sin sesión ve las horas disponibles y cotiza dos ceviches con pulpo para otro día: hoy está agotado, pero
//     lo agotado se mide por día de entrega. Manda el pedido con un total viejo (409, con el precio nuevo) y con el
//     correcto (201). No le llega la respuesta y lo repite con la misma llave: recibe la misma orden.
//   - Otro cliente pide a domicilio con transferencia; el envío queda por confirmar. Un tercero pide para una hora que ya
//     pasó (422, con los horarios vigentes).
//   - Ana pausa los pedidos, llega uno más (422) y los reanuda.
//
// El horario es de todos los días para que la escena funcione a cualquier hora que se corra.
func (f *flows) sceneOrders() error {
	f.ordersRan = true
	w := f.w
	if _, err := f.step("ana-ord", "Ana entra para abrir los pedidos en línea", "POST", "/v1/auth/login", login(w.admin.email, Password), 200); err != nil {
		return err
	}
	if _, err := f.step("ana-ord", "Ana elige Mariscos La Ola", "PUT", "/v1/auth/session/company", fmt.Sprintf(`{"company_id":%q}`, w.ola.String()), 200); err != nil {
		return err
	}
	centro := "/v1/branches/" + f.olaCentro.String()
	config, slots, orders := centro+"/online-ordering", centro+"/order-slots", centro+"/orders"
	if _, err := f.step("ana-ord", "Ana ve que Centro todavía no recibe pedidos en línea", "GET", config, "", 200); err != nil {
		return err
	}

	// El mismo horario para cada día y modalidad.
	type hours struct {
		Weekday     int    `json:"weekday"`
		Mode        string `json:"service_mode"`
		StartsAt    string `json:"starts_at"`
		EndsAt      string `json:"ends_at"`
		SlotMinutes int    `json:"slot_minutes"`
	}
	var all []hours
	for day := range 7 {
		for _, mode := range []string{"pickup", "delivery"} {
			all = append(all, hours{day, mode, "13:00", "17:00", 30})
		}
	}
	allJSON, err := json.Marshal(all)
	if err != nil {
		return err
	}
	settings := `{"cutoff_time":"21:00","prep_minutes":30,"max_days_ahead":7,"payment_options":[
		{"service_mode":"pickup","method":"cash","timing":"on_receipt"},{"service_mode":"delivery","method":"transfer","timing":"prepay"}],
		"hours":` + string(allJSON) + `,"transfer_account":null,"whatsapp_phone":null}`
	f.orderSettings = settings // La escena seguimiento le agrega la cuenta y el WhatsApp.
	if _, err := f.step("ana-ord", "Ana pone el horario: diario de 13:00 a 17:00", "PUT", config, settings, 200, append(key(), "If-Match", `"ordering-0"`)...); err != nil {
		return err
	}
	if _, err := f.step("ana-ord", "Otra pestaña de Ana guarda sin haberlo leído otra vez", "PUT", config, settings, 412, append(key(), "If-Match", `"ordering-0"`)...); err != nil {
		return err
	}
	inventory := time.Now().AddDate(0, 0, 3).Format("2006-01-02")
	if _, err := f.step("ana-ord", "Ana cierra un día por inventario", "PUT", config+"/closed-days/"+inventory, `{"reason":"Inventario"}`, 200, key()...); err != nil {
		return err
	}
	carlaPassword := Password
	if f.authRan {
		carlaPassword = newPassword // La escena auth le cambió la contraseña.
	}
	if _, err := f.step("carla-ord", "Carla entra", "POST", "/v1/auth/login", login(w.cajera.email, carlaPassword), 200); err != nil {
		return err
	}
	if _, err := f.step("carla-ord", "Carla (CAJ) intenta pausar los pedidos", "POST", config+"/pause", "", 403, key()...); err != nil {
		return err
	}

	// El cliente ve los horarios y toma la última hora del último día que se ofrece: siempre es otro día.
	data, err := f.step("cliente-ord", "Un cliente ve para qué días y horas puede pedir", "GET", slots, "", 200)
	if err != nil {
		return err
	}
	var offered struct {
		Modes []struct {
			Days []struct {
				Date  string `json:"date"`
				Slots []struct {
					StartsAt string `json:"starts_at"`
				} `json:"slots"`
			} `json:"days"`
		} `json:"modes"`
	}
	if err := json.Unmarshal(data, &offered); err != nil {
		return err
	}
	if len(offered.Modes) == 0 || len(offered.Modes[0].Days) == 0 {
		return errors.New("Centro no ofrece ningún horario")
	}
	days := offered.Modes[0].Days
	day := days[len(days)-1]
	at := day.Slots[len(day.Slots)-1].StartsAt
	fmt.Fprintf(f.out, "    (se ofrecen %d días; pide para el %s)\n", len(days), day.Date)

	item, err := f.octopusCeviche(centro, day.Date)
	if err != nil {
		return err
	}
	data, err = f.step("cliente-ord", "Cotiza 2 ceviches con pulpo para ese día (hoy está agotado)", "POST", centro+"/quotes",
		fmt.Sprintf(`{"date":%q,"items":[%s}]}`, day.Date, item), 200)
	if err != nil {
		return err
	}
	var quote struct {
		Subtotal int64 `json:"subtotal_cents"`
	}
	if err := json.Unmarshal(data, &quote); err != nil {
		return err
	}
	f.orderItem, f.orderDay, f.orderAt, f.orderTotal = item, day.Date, at, quote.Subtotal // Los usa la escena envios.
	order := f.orderBody
	const cash = `{"method":"cash","timing":"on_receipt"}`
	const pickup = `"pickup"`
	link, _ := auth.NewToken(auth.PrefixTracking) // El enlace del primer cliente: el mismo cada vez que lo manda.
	delivery := deliveryMode("null", "null")      // Centro todavía no tiene tarifario: el cliente no vio ningún costo.
	first := key()                                // La misma llave en los tres intentos: el rechazado no la gasta.
	steps := []struct {
		who, label, method, path, body string
		want                           int
		headers                        []string
	}{
		{"cliente-ord", "Lo manda con el total de ayer: el precio cambió", "POST", orders, order(pickup, cash, at, quote.Subtotal-1000), 409, first},
		{"cliente-ord", "Lo manda con el total nuevo, para recoger", "POST", orders, f.orderBodyWithLink(pickup, cash, at, quote.Subtotal, link), 201, first},
		{"cliente-ord", "No le llega la respuesta y lo repite: es la misma orden", "POST", orders, f.orderBodyWithLink(pickup, cash, at, quote.Subtotal, link), 201, first},
		{"cliente-ord", "Otro cliente pide a domicilio, con transferencia", "POST", orders, order(delivery, transfer, at, quote.Subtotal), 201, key()},
		{"cliente-ord", "Alguien pide para una hora que ya pasó", "POST", orders, order(pickup, cash, "2026-12-01T19:00:00Z", quote.Subtotal), 422, key()},
		{"ana-ord", "Ana pausa los pedidos en línea", "POST", config + "/pause", "", 200, key()},
		{"cliente-ord", "Llega un pedido durante la pausa", "POST", orders, order(pickup, cash, at, quote.Subtotal), 422, key()},
		{"ana-ord", "Ana los reanuda", "POST", config + "/resume", "", 200, key()},
	}
	for _, s := range steps {
		if _, err := f.step(s.who, s.label, s.method, s.path, s.body, s.want, s.headers...); err != nil {
			return err
		}
	}
	return nil
}

// transfer es la única forma de pago a domicilio que Ana ofrece en Centro.
const transfer = `{"method":"transfer","timing":"prepay"}`

// orderBody arma un pedido con un enlace de seguimiento nuevo. Para repetir un envío, orderBodyWithLink: con otro enlace ya
// no es el mismo pedido.
func (f *flows) orderBody(mode, payment, scheduled string, total int64) string {
	link, _ := auth.NewToken(auth.PrefixTracking)
	return f.orderBodyWithLink(mode, payment, scheduled, total, link)
}

// orderBodyWithLink arma un pedido con el artículo de la escena; los datos del cliente son inventados. mode es la modalidad
// y, si es a domicilio, a dónde (deliveryMode). link es el enlace de seguimiento que genera el celular (ADR-0033).
func (f *flows) orderBodyWithLink(mode, payment, scheduled string, total int64, link string) string {
	return fmt.Sprintf(`{"service_mode":%s,"scheduled_for":%q,"customer":{"name":"Cliente Ficticio","phone":"3120000000"},"payment":%s,
		"notes":null,"expected_items_total_cents":%d,"tracking_token":%q,"items":[%s,"notes":"Sin cebolla"}]}`, mode, scheduled, payment, total, link, f.orderItem)
}

// deliveryMode es la modalidad a domicilio con la ubicación (JSON o null) y el envío que vio el cliente (centavos o null).
func deliveryMode(location, fee string) string {
	return fmt.Sprintf(`"delivery","delivery":{"address":"Calle Inventada 123, Centro","references":"Portón azul","location":%s,"expected_fee_cents":%s}`, location, fee)
}

// octopusCeviche busca en el menú público los ids de dos ceviches de litro con pulpo y arma el artículo, sin cerrar la
// llave, para poder agregarle la nota.
func (f *flows) octopusCeviche(branch, date string) (string, error) {
	data, err := f.step("cliente-ord", "El cliente ve el menú de ese día", "GET", branch+"/menu?date="+date, "", 200)
	if err != nil {
		return "", err
	}
	type piece struct {
		ID   uuid.UUID `json:"id"`
		Name string    `json:"name"`
	}
	var menu struct {
		Categories []struct {
			Products []struct {
				piece
				Variants     []piece `json:"variants"`
				OptionGroups []struct {
					piece
					Options []piece `json:"options"`
				} `json:"option_groups"`
			} `json:"products"`
		} `json:"categories"`
	}
	if err := json.Unmarshal(data, &menu); err != nil {
		return "", err
	}
	named := func(pieces []piece, name string) (uuid.UUID, bool) {
		for _, p := range pieces {
			if p.Name == name {
				return p.ID, true
			}
		}
		return uuid.UUID{}, false
	}
	for _, c := range menu.Categories {
		for _, p := range c.Products {
			for _, g := range p.OptionGroups {
				liter, okV := named(p.Variants, "Litro")
				octopus, okO := named(g.Options, "Pulpo")
				if p.Name == "Ceviche" && okV && okO {
					return fmt.Sprintf(`{"product_id":%q,"variant_id":%q,"options":{%q:[%q]},"quantity":2`, p.ID.String(), liter.String(), g.ID.String(), octopus.String()), nil
				}
			}
		}
	}
	return "", errors.New("el menú de Centro no tiene ceviche de litro con pulpo")
}

// ordersSummary imprime los horarios y las órdenes que dejó la escena. Las tablas tienen RLS forzado también para su
// dueño: se lee en una transacción que declara la empresa, igual que hace la API.
func ordersSummary(ctx context.Context, owner *pgxpool.Pool, f *flows, out io.Writer) error {
	tx, err := owner.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // Solo se leyó: no hay nada que confirmar ni que perder.
	if _, err := tx.Exec(ctx, "SELECT set_config('app.company_id', $1, true)", f.w.ola.String()); err != nil {
		return err
	}
	var hours, closed, items, options, taxes int
	if err := tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM service_hours WHERE archived_at IS NULL), (SELECT count(*) FROM closed_days WHERE archived_at IS NULL),
		(SELECT count(*) FROM order_items), (SELECT count(*) FROM order_item_options), (SELECT count(*) FROM order_item_taxes)`).
		Scan(&hours, &closed, &items, &options, &taxes); err != nil {
		return err
	}
	fmt.Fprintf(out, "  service_hours:    %d horarios de pedidos en línea en Centro y %d día cerrado (closed_days)\n", hours, closed)
	rows, err := tx.Query(ctx, `SELECT o.folio, o.status, o.service_mode, o.total_cents, o.service_mode = 'delivery' AND o.delivery_fee_cents IS NULL, coalesce(d.address_text, '')
		FROM orders o LEFT JOIN deliveries d ON d.order_id = o.id WHERE o.company_id = $1 ORDER BY o.folio`, f.w.ola) // El dueño lee las órdenes de todas (00018).
	if err != nil {
		return err
	}
	defer rows.Close()
	var lines []string
	for rows.Next() {
		var folio, status, mode, address string
		var total int64
		var pending bool
		if err := rows.Scan(&folio, &status, &mode, &total, &pending, &address); err != nil {
			return err
		}
		line := fmt.Sprintf("    %s %s %-8s %s", folio, status, mode, money.Format(total))
		if pending {
			line += " + envío por confirmar, a " + address
		}
		lines = append(lines, line)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	fmt.Fprintf(out, "  orders:           %d órdenes con %d artículos, %d opciones y %d impuestos copiados\n", len(lines), items, options, taxes)
	for _, l := range lines {
		fmt.Fprintln(out, l)
	}
	return nil
}
