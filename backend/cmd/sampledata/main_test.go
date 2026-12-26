package main

import (
	"bytes"   // Búfer para el reporte.
	"strings" // Revisar el reporte.
	"testing"

	"github.com/bayalad7/umami/backend/internal/store/storetest"
)

// TestSampleDataRunsEveryFlowAndReportsWhatWasStored comprueba el comando de punta a punta en una base de prueba
// desechable: todos los flujos responden lo esperado (ningún «⚠») y el resumen dice lo que quedó guardado.
func TestSampleDataRunsEveryFlowAndReportsWhatWasStored(t *testing.T) {
	db := storetest.New(t)
	env := func(key string) (string, bool) {
		switch key {
		case "DATABASE_URL":
			return db.AppURL, true
		case "MIGRATIONS_DATABASE_URL":
			return db.OwnerURL, true
		}
		return "", false
	}
	var out bytes.Buffer
	if err := run(nil, env, &out); err != nil {
		t.Fatalf("%v\n%s", err, out.String())
	}
	report := out.String()
	if strings.Contains(report, "⚠") {
		t.Errorf("algún flujo no respondió lo esperado:\n%s", report)
	}
	for _, want := range []string{
		"user_credentials: 4 personas", // Ana, Carla, Gerardo y Nora (la creó al aceptar su invitación).
		// Gerardo en El Faro, Ana en las escenas devices y catalogo, y en la escena invitaciones: Nora, Ana (ya en El
		// Faro) y Gerardo.
		"sessions:         11 abiertas", // Y en la escena pedidos: Ana, Carla y Gerardo otra vez; en ordenes, Ana y Carla.
		"login_succeeded",
		"login_failed",
		"login_locked",
		"password_changed",
		"logged_out_everywhere",
		"company_selected",
		"bloqueado hasta",
		// Escena devices (1.2.3).
		"devices:          1 registrados (1 emparejados, 1 dados de baja",
		"staff_pins:       temporales 3, definitivos 1", // Jefa, Mario y Sofía (escena estados) siguen con el temporal; Lupe lo cambió.
		"approvals:        1 concedidas",
		"pin_succeeded", "pin_failed", "pin_changed", "device_paired", "device_revoked", "staff_created", "approval_granted",
		// Escena catalogo (1.3.2): 9 secciones y 16 productos de El Machín, una versión por cambio, el pulpo agotado.
		"categories:       9 secciones",
		"products:         16 productos con 77 reglas",
		// 9 secciones + 16 productos + el precio del ceviche + los nombres cruzados + restaurar + el precio de Playa;
		// las estaciones y lo agotado no crean versión.
		"menu_snapshots:   29 versiones del menú (la última: \"Precio propio de una sucursal\")",
		"availability_blocks: 5 agotados hoy en Centro",
		// Escena invitaciones (1.3.4): Nora creó su cuenta y Ana aceptó la de El Faro; la primera de Nora se reemplazó.
		"invitations:      2 aceptadas, 1 reemplazadas y 0 pendientes",
		"aceptó: Nora Ficticia (MES)",
		"invitation_created         3",
		"invitation_accepted        2",
		// Escena pedidos (1.4.1): La Ola con logo y color, El Faro solo con color; Centro, Playa y El Faro con dirección.
		"companies:        1 con logo y 2 con color de marca",
		"branches.slug:    3 sucursales con página de pedidos",
		// El pulpo agotado es solo una opción: los 16 productos se pueden pedir con otra y todos traen su precio desde.
		"(la página trae 16 productos, 16 con «desde $X», y 1 sucursal(es) más de La Ola)",
		// La página HTML (sin UMAMI_PEDIDOS_DIR, la mínima en memoria): La Ola tiene dos sucursales con página, así que
		// el título lleva la sucursal.
		"(la vista previa dice «Mariscos La Ola (ficticia ",
		// Escena ordenes (1.4.3): 7 días por 2 modalidades; dos órdenes aunque la primera se envió dos veces.
		"service_hours:    14 horarios de pedidos en línea en Centro y 1 día cerrado",
		// Más las dos de cada una de las escenas envios (1.4.5), seguimiento (1.4.6) y eventos (1.5.1).
		"orders:           11 órdenes con 11 artículos",
		"-001 received pickup",
		"+ envío por confirmar, a Calle Inventada 123, Centro",
		// Escena envios (1.4.5): el tarifario con lluvia; una entrega con costo, una demasiado lejos y la de ordenes, sin
		// ubicación. Que cada envío costara lo esperado lo comprueba la escena.
		"delivery_rate_tables: 2 tablas de envío vigentes en Centro (normal y lluvia) con 4 renglones",
		"deliveries:       2 con su envío calculado, 1 por confirmar por lejos y 2 sin ubicación", // La 2.ª, de seguimiento.
		// Escena seguimiento (1.4.6): qué trae cada enlace lo comprueba la escena.
		"branch_transfer_accounts: 1 cuenta vigente para transferir; WhatsApp de Centro +523120000000",
		"orders:           11 con enlace de seguimiento",
		// Escena eventos (1.5.1): un evento por orden, seguidos. Que al volver llegue el que faltaba lo comprueba la escena.
		"domain_events:    11 order.received en La Ola; el último número es el 34", // Los demás, de los pasos de la escena estados.
		"(recibe el que se perdió: folio ",
		"(su conexión se termina: logged_out)",
		"realtime_tickets: 0 sin usar",
		// Escena estados: los pedidos que atendió Carla. Ocho siguen sin atender, de las escenas anteriores.
		"(ve «rejected»: Se terminó el camarón)",
		"(closed, cocina delivered; sigue: )",
		"(ve «cancelled»: No se pudo entregar)",
		"orders:           8 sin atender, 1 cerrada, 1 rechazada y 1 cancelada",
		"payments:         2 cobros confirmados y 1 devolución hecha",
		"audit_log:        15 acciones con quién las hizo, el antes y el después; 2 las autorizó el administrador (approvals usadas: 2)",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("el reporte no dice %q:\n%s", want, report)
		}
	}
}

// TestSampleDataRefusesProduction comprueba que nunca carga datos ficticios en producción.
func TestSampleDataRefusesProduction(t *testing.T) {
	env := func(key string) (string, bool) {
		if key == "UMAMI_ENV" {
			return "production", true
		}
		return "", false
	}
	if err := run(nil, env, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "production") {
		t.Errorf("error = %v", err)
	}
}

// TestSampleDataRunsOnlyTheChosenScenes comprueba --only: con «auth» no corre la escena devices, y una escena que no
// existe se rechaza antes de tocar la base.
func TestSampleDataRunsOnlyTheChosenScenes(t *testing.T) {
	db := storetest.New(t)
	env := func(key string) (string, bool) {
		switch key {
		case "DATABASE_URL":
			return db.AppURL, true
		case "MIGRATIONS_DATABASE_URL":
			return db.OwnerURL, true
		}
		return "", false
	}
	var out bytes.Buffer
	if err := run([]string{"--only", "auth"}, env, &out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "Escena «devices»") || !strings.Contains(out.String(), "Escena «auth»") {
		t.Errorf("con --only auth:\n%s", out.String())
	}
	if err := run([]string{"--only", "ordenes"}, env, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "catalogo") {
		t.Errorf("ordenes sin el menú de catalogo: %v", err)
	}
	if err := run([]string{"--only", "catalogo,envios"}, env, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "ordenes") {
		t.Errorf("envios sin los horarios de ordenes: %v", err)
	}
	if err := run([]string{"--only", "catalogo,seguimiento"}, env, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "ordenes") {
		t.Errorf("seguimiento sin los horarios de ordenes: %v", err)
	}
	if err := run([]string{"--only", "catalogo,eventos"}, env, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "ordenes") {
		t.Errorf("eventos sin los horarios de ordenes: %v", err)
	}
	if err := run([]string{"--only", "catalogo,ordenes,estados"}, env, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "envios") {
		t.Errorf("estados sin el tarifario de envios: %v", err)
	}
	if err := run([]string{"--only", "reparto"}, env, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "reparto") {
		t.Errorf("escena inexistente: %v", err)
	}
}
