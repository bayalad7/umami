package main

import (
	"context"       // El resumen.
	"encoding/json" // Leer las cotizaciones.
	"errors"        // Una cotización que no es la esperada.
	"fmt"           // Los cuerpos y el reporte.
	"io"            // io.Writer.

	"github.com/jackc/pgx/v5/pgxpool" // El pool del dueño para el resumen.

	"github.com/bayalad7/umami/backend/internal/money"
)

// Los puntos de la escena, inventados y con números redondos (los mismos del ejemplo del contrato): de dónde sale el
// reparto, un cliente a 4 km y otro a 14 km, más lejos de lo que Centro lleva.
const (
	deliveryOrigin = `{"lat":20,"lng":-104}`
	nearCustomer   = `{"lat":20.03,"lng":-104}`
	farCustomer    = `{"lat":20.1,"lng":-104}`
)

// sceneDelivery es la escena de los envíos (sesión 1.4.5, ADR-0032; CU-001, CU-017, CU-033), toda por la API y con las
// sesiones que Ana y Carla abrieron en la escena ordenes (run no deja correrla sin ella):
//   - Un cliente sin sesión pregunta cuánto cuesta su envío antes de que haya tarifario: por confirmar. Ana (ADM) lo pone;
//     otra pestaña suya choca (412) y Carla (CAJ) no puede verlo (403).
//   - El cliente ve su costo. Empieza a llover: Carla sí puede encender la lluvia, y el envío de hoy sube, pero no el de
//     otro día.
//   - El cliente manda su pedido con un envío viejo (409, con el nuevo) y con el correcto (201). Otro, demasiado lejos,
//     pide y su envío queda por confirmar. Carla apaga la lluvia.
func (f *flows) sceneDelivery() error {
	f.deliveryRan = true
	centro := "/v1/branches/" + f.olaCentro.String()
	settings, quotes, rain, orders := centro+"/delivery-settings", centro+"/delivery-quotes", centro+"/rain-rate", centro+"/orders"

	// quote cotiza el envío a un punto (para un día, o para hoy si date viene vacío) y comprueba el costo; want nil = por
	// confirmar.
	quote := func(label, point, date string, want *int64) error {
		body := `{"location":` + point + `}`
		if date != "" {
			body = fmt.Sprintf(`{"location":%s,"date":%q}`, point, date)
		}
		data, err := f.step("cliente-env", label, "POST", quotes, body, 200)
		if err != nil {
			return err
		}
		var q struct {
			Fee *int64 `json:"fee_cents"`
			Km  *int   `json:"charged_km"`
		}
		if err := json.Unmarshal(data, &q); err != nil {
			return err
		}
		if (q.Fee == nil) != (want == nil) || (q.Fee != nil && *q.Fee != *want) {
			return errors.New(label + ": el envío no costó lo esperado: " + string(data))
		}
		switch {
		case q.Fee != nil:
			fmt.Fprintf(f.out, "    (%d km: %s)\n", *q.Km, money.Format(*q.Fee))
		case q.Km != nil:
			fmt.Fprintf(f.out, "    (%d km: por confirmar)\n", *q.Km)
		default:
			fmt.Fprintln(f.out, "    (sin tarifario: por confirmar)")
		}
		return nil
	}

	if err := quote("Un cliente pregunta por su envío antes de que haya tarifario", nearCustomer, "", nil); err != nil {
		return err
	}
	if _, err := f.step("ana-ord", "Ana ve que Centro no tiene tarifario de envío", "GET", settings, "", 200); err != nil {
		return err
	}
	const rates = `{"origin":` + deliveryOrigin + `,"street_factor_permille":1300,"max_km":8,"rain_minutes":120,
		"normal":{"bands":[{"up_to_km":3,"price_cents":3000},{"up_to_km":5,"price_cents":4500}],"extra_km_cents":1000},
		"rain":{"bands":[{"up_to_km":3,"price_cents":4500},{"up_to_km":5,"price_cents":6500}],"extra_km_cents":1500}}`
	if _, err := f.step("ana-ord", "Ana pone el tarifario: hasta 8 km, con tarifa de lluvia", "PUT", settings, rates, 200, append(key(), "If-Match", `"delivery-0"`)...); err != nil {
		return err
	}
	if _, err := f.step("ana-ord", "Otra pestaña de Ana guarda sin haberlo leído otra vez", "PUT", settings, rates, 412, append(key(), "If-Match", `"delivery-0"`)...); err != nil {
		return err
	}
	if _, err := f.step("carla-ord", "Carla (CAJ) intenta ver el tarifario", "GET", settings, "", 403); err != nil {
		return err
	}

	if err := quote("El cliente ve cuánto cuesta su envío", nearCustomer, "", new(int64(4500))); err != nil {
		return err
	}
	if _, err := f.step("carla-ord", "Llueve: Carla enciende la tarifa de lluvia", "POST", rain+"/activate", "", 200, key()...); err != nil {
		return err
	}
	if err := quote("El envío de hoy sube", nearCustomer, "", new(int64(6500))); err != nil {
		return err
	}
	if err := quote("El de otro día no: para entonces no se sabe si llueve", nearCustomer, f.orderDay, new(int64(4500))); err != nil {
		return err
	}

	first := key() // La misma llave en los dos intentos: el rechazado no la gasta.
	send := func(label, point, fee string, want int, headers []string) error {
		_, err := f.step("cliente-env", label, "POST", orders, f.orderBody(deliveryMode(point, fee), transfer, f.orderAt, f.orderTotal), want, headers...)
		return err
	}
	if err := send("Manda el pedido con un envío viejo: cambió", nearCustomer, "3000", 409, first); err != nil {
		return err
	}
	if err := send("Acepta el nuevo y lo manda", nearCustomer, "4500", 201, first); err != nil {
		return err
	}
	if err := quote("Otro cliente está más lejos de lo que Centro lleva", farCustomer, f.orderDay, nil); err != nil {
		return err
	}
	if err := send("Pide de todos modos: su envío queda por confirmar", farCustomer, "null", 201, key()); err != nil {
		return err
	}
	_, err := f.step("carla-ord", "Deja de llover: Carla apaga la tarifa de lluvia", "POST", rain+"/deactivate", "", 200, key()...)
	return err
}

// deliverySummary imprime el tarifario y de dónde salió el envío de cada entrega.
func deliverySummary(ctx context.Context, owner *pgxpool.Pool, f *flows, out io.Writer) error {
	tx, err := owner.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // Solo se leyó: no hay nada que confirmar ni que perder.
	if _, err := tx.Exec(ctx, "SELECT set_config('app.company_id', $1, true)", f.w.ola.String()); err != nil {
		return err
	}
	var tables, bands, priced, beyond, noPoint int
	if err := tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM delivery_rate_tables WHERE archived_at IS NULL), (SELECT count(*) FROM delivery_rate_bands),
		count(*) FILTER (WHERE o.delivery_fee_cents IS NOT NULL), count(*) FILTER (WHERE o.delivery_fee_cents IS NULL AND d.distance_m IS NOT NULL),
		count(*) FILTER (WHERE d.address_lat IS NULL) FROM deliveries d JOIN orders o ON o.id = d.order_id`).
		Scan(&tables, &bands, &priced, &beyond, &noPoint); err != nil {
		return err
	}
	fmt.Fprintf(out, "  delivery_rate_tables: %d tablas de envío vigentes en Centro (normal y lluvia) con %d renglones (delivery_rate_bands)\n", tables, bands)
	fmt.Fprintf(out, "  deliveries:       %d con su envío calculado, %d por confirmar por lejos y %d sin ubicación\n", priced, beyond, noPoint)
	return nil
}
