package main

import (
	"context"       // El resumen.
	"encoding/json" // Leer el seguimiento.
	"errors"        // Un seguimiento que no es el esperado.
	"fmt"           // Los cuerpos y el reporte.
	"io"            // io.Writer.
	"strings"       // Cambiar la configuración y buscar datos que no deben estar.

	"github.com/jackc/pgx/v5/pgxpool" // El pool del dueño para el resumen.

	"github.com/bayalad7/umami/backend/internal/auth"
)

// La cuenta de Centro, inventada: el banco 000 no existe, pero la CLABE tiene bien su dígito verificador.
const (
	fakeCLABE    = "000000123456789014"
	fakeAccount  = `{"bank_name":"Banco Ficticio","holder_name":"Mariscos La Ola (ficticia)","clabe":"` + fakeCLABE + `"}`
	fakeWhatsapp = "+523120000000"
)

// sceneTracking es la escena del seguimiento (sesión 1.4.6, ADR-0033; CU-003, CU-025, CU-034), toda por la API y con la
// sesión que Ana abrió en la escena ordenes (run no deja correrla sin ella):
//   - Ana (ADM) captura la cuenta de Centro con un dígito mal (400) y después bien, junto con su WhatsApp.
//   - Un cliente pide con transferencia. No le llega la respuesta, pero ya tiene su enlace: lo repite, recibe la misma
//     orden y el enlace le enseña su pedido con la cuenta, sin sus datos personales.
//   - Otro paga en efectivo: su seguimiento no trae la cuenta. Un enlace inventado no abre nada (404).
func (f *flows) sceneTracking() error {
	f.trackingRan = true
	centro := "/v1/branches/" + f.olaCentro.String()
	config, orders := centro+"/online-ordering", centro+"/orders"

	settings := func(account string) string {
		s := strings.Replace(f.orderSettings, `"transfer_account":null`, `"transfer_account":`+account, 1)
		return strings.Replace(s, `"whatsapp_phone":null`, `"whatsapp_phone":"`+fakeWhatsapp+`"`, 1)
	}
	if _, err := f.step("ana-ord", "Ana captura la cuenta para transferir con un dígito mal", "PUT", config,
		settings(strings.Replace(fakeAccount, "9014", "9104", 1)), 400, append(key(), "If-Match", `"ordering-1"`)...); err != nil {
		return err
	}
	if _, err := f.step("ana-ord", "Ana la corrige y agrega el WhatsApp de Centro", "PUT", config,
		settings(fakeAccount), 200, append(key(), "If-Match", `"ordering-1"`)...); err != nil {
		return err
	}

	// follow abre un enlace y comprueba si trae la cuenta, y que no traiga los datos de la persona.
	follow := func(label, token string, wantAccount bool) error {
		data, err := f.step("cliente-seg", label, "GET", "/v1/tracking/"+token, "", 200)
		if err != nil {
			return err
		}
		var got struct {
			Folio   string           `json:"folio"`
			Status  string           `json:"status"`
			Account *json.RawMessage `json:"transfer_account"`
		}
		if err := json.Unmarshal(data, &got); err != nil {
			return err
		}
		body := string(data)
		if (got.Account != nil) != wantAccount || strings.Contains(body, "Cliente Ficticio") || strings.Contains(body, `"3120000000"`) || strings.Contains(body, "Calle Inventada") {
			return errors.New(label + ": el seguimiento no trae lo esperado: " + body)
		}
		fmt.Fprintf(f.out, "    (folio %s, %s; con la cuenta para transferir: %t)\n", got.Folio, got.Status, wantAccount)
		return nil
	}

	paid, _ := auth.NewToken(auth.PrefixTracking) // Lo genera el celular; aquí hace de celular este programa.
	body, once := f.orderBodyWithLink(deliveryMode("null", "null"), transfer, f.orderAt, f.orderTotal, paid), key()
	if _, err := f.step("cliente-seg", "Un cliente pide con transferencia", "POST", orders, body, 201, once...); err != nil {
		return err
	}
	if _, err := f.step("cliente-seg", "No le llega la respuesta y lo repite, con el mismo enlace", "POST", orders, body, 201, once...); err != nil {
		return err
	}
	if err := follow("Abre su enlace: ve su pedido y a dónde transferir", paid, true); err != nil {
		return err
	}
	cash, _ := auth.NewToken(auth.PrefixTracking)
	if _, err := f.step("cliente-seg", "Otro pide para recoger y paga en efectivo", "POST", orders,
		f.orderBodyWithLink(`"pickup"`, `{"method":"cash","timing":"on_receipt"}`, f.orderAt, f.orderTotal, cash), 201, key()...); err != nil {
		return err
	}
	if err := follow("Abre el suyo: no le enseña la cuenta", cash, false); err != nil {
		return err
	}
	invented, _ := auth.NewToken(auth.PrefixTracking)
	_, err := f.step("cliente-seg", "Alguien prueba un enlace inventado", "GET", "/v1/tracking/"+invented, "", 404)
	return err
}

// trackingSummary imprime la cuenta de la sucursal y cuántas órdenes se pueden seguir.
func trackingSummary(ctx context.Context, owner *pgxpool.Pool, f *flows, out io.Writer) error {
	tx, err := owner.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // Solo se leyó: no hay nada que confirmar ni que perder.
	if _, err := tx.Exec(ctx, "SELECT set_config('app.company_id', $1, true)", f.w.ola.String()); err != nil {
		return err
	}
	var accounts, orders int
	var whatsapp string
	if err := tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM branch_transfer_accounts WHERE archived_at IS NULL),
		(SELECT whatsapp_phone FROM branch_settings WHERE whatsapp_phone IS NOT NULL),
		(SELECT count(*) FROM orders WHERE company_id = $1 AND tracking_token_hash IS NOT NULL)`, f.w.ola).Scan(&accounts, &whatsapp, &orders); err != nil {
		return err
	}
	fmt.Fprintf(out, "  branch_transfer_accounts: %d cuenta vigente para transferir; WhatsApp de Centro %s (branch_settings)\n", accounts, whatsapp)
	fmt.Fprintf(out, "  orders:           %d con enlace de seguimiento (solo su huella, tracking_token_hash)\n", orders)
	return nil
}
