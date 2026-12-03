package main

import (
	"context"       // El resumen.
	"encoding/json" // Leer las respuestas de la API.
	"fmt"           // El reporte.
	"io"            // io.Writer.
	"time"          // Para calcular qué autorizaciones vencieron.

	"github.com/jackc/pgx/v5/pgxpool" // El pool del dueño para el resumen.
	"uuid"
)

// sceneDevices es la escena de dispositivos, PIN, personal y autorizaciones (sesión 1.2.3, CU-023 y CU-024), toda por
// la API: Ana (administradora, con contraseña) registra la tablet de sala, la tablet se empareja con el código, Ana da
// de alta a Lupe (mesera) y a Jefa (administradora con PIN) y le pone su PIN temporal a Mario; en la tablet, Lupe se
// equivoca de PIN, entra, no puede hacer nada hasta cambiarlo, lo cambia y pide una autorización que Jefa da con su
// PIN; Mario entra en la misma tablet (cambio de usuario) y al final Ana da de baja la tablet.
func (f *flows) sceneDevices() error {
	f.devicesRan = true
	var branch uuid.UUID
	// La sucursal Centro de La Ola: la da la sesión de Ana (si la escena auth no corrió, Ana entra aquí).
	data, err := f.step("ana-dev", "Ana entra para administrar", "POST", "/v1/auth/login", login(f.w.admin.email, Password), 200)
	if err != nil {
		return err
	}
	var session struct {
		Branches []struct {
			ID   uuid.UUID `json:"id"`
			Name string    `json:"name"`
		} `json:"branches"`
	}
	if err := json.Unmarshal(data, &session); err != nil {
		return fmt.Errorf("leer la sesión de Ana: %w", err)
	}
	for _, b := range session.Branches {
		if b.Name == "Centro" {
			branch = b.ID
		}
	}
	f.branchOla = branch
	base := "/v1/branches/" + branch.String()

	data, err = f.step("ana-dev", "Ana registra la tablet de sala", "POST", base+"/devices", `{"name":"Tablet de sala","kind":"tablet"}`, 201)
	if err != nil {
		return err
	}
	var pairing struct {
		Device struct {
			ID uuid.UUID `json:"id"`
		} `json:"device"`
		PairingCode string `json:"pairing_code"`
	}
	if err := json.Unmarshal(data, &pairing); err != nil {
		return fmt.Errorf("leer el código de emparejamiento: %w", err)
	}
	if _, err := f.step("ana-dev", "Ana ve los dispositivos de la sucursal", "GET", base+"/devices", "", 200); err != nil {
		return err
	}
	if _, err := f.step("tablet", "Alguien escribe un código inventado en la tablet", "POST", "/v1/devices/pair", `{"pairing_code":"ZZZZ-ZZZZ"}`, 401); err != nil {
		return err
	}
	if _, err := f.step("tablet", "La tablet se empareja con el código "+pairing.PairingCode, "POST", "/v1/devices/pair",
		fmt.Sprintf(`{"pairing_code":%q}`, pairing.PairingCode), 200); err != nil {
		return err
	}

	newStaff := func(label, body string) (uuid.UUID, error) {
		data, err := f.step("ana-dev", label, "POST", base+"/staff", body, 201)
		if err != nil {
			return uuid.UUID{}, err
		}
		var m struct {
			UserID uuid.UUID `json:"user_id"`
		}
		if err := json.Unmarshal(data, &m); err != nil {
			return uuid.UUID{}, err
		}
		f.extraUsers = append(f.extraUsers, m.UserID)
		return m.UserID, nil
	}
	lupe, err := newStaff("Ana da de alta a Lupe (MES) con PIN temporal 4826", `{"name":"Lupe Ficticia (MES)","roles":["MES"],"can_take_orders":true,"pin":"4826"}`)
	if err != nil {
		return err
	}
	jefa, err := newStaff("Ana da de alta a Jefa (ADM) con PIN 7391", `{"name":"Jefa Ficticia (ADM)","roles":["ADM"],"pin":"7391"}`)
	if err != nil {
		return err
	}
	if _, err := f.step("ana-dev", "Ana le pone a Mario el PIN temporal 5937", "PUT", base+"/staff/"+f.w.mesero.id.String()+"/pin", `{"pin":"5937"}`, 204); err != nil {
		return err
	}
	if _, err := f.step("tablet", "La tablet muestra quién puede entrar", "GET", "/v1/device/staff", "", 200); err != nil {
		return err
	}
	pinLogin := func(user uuid.UUID, pin string) string {
		return fmt.Sprintf(`{"user_id":%q,"pin":%q}`, user.String(), pin)
	}
	steps := []struct {
		label, method, path, body string
		want                      int
	}{
		{"Lupe se equivoca de PIN", "POST", "/v1/device/sessions", pinLogin(lupe, "1593"), 401},
		{"Lupe entra con su PIN temporal", "POST", "/v1/device/sessions", pinLogin(lupe, "4826"), 200},
		{"Lupe intenta ver las autorizaciones sin cambiar su PIN", "GET", base + "/approvals", "", 403},
		{"Lupe cambia su PIN a 602815", "PUT", "/v1/device/session/pin", `{"current_pin":"4826","new_pin":"602815"}`, 200},
		{"Lupe pide autorización; Jefa escribe un PIN equivocado", "POST", base + "/approvals",
			approvalBody(jefa, "1111"), 401},
		{"Lupe pide autorización; Jefa la da con su PIN", "POST", base + "/approvals", approvalBody(jefa, "7391"), 201},
		{"Mario entra en la misma tablet (cambio de usuario)", "POST", "/v1/device/sessions", pinLogin(f.w.mesero.id, "5937"), 200},
	}
	for _, s := range steps {
		if _, err := f.step("tablet", s.label, s.method, s.path, s.body, s.want); err != nil {
			return err
		}
	}
	if _, err := f.step("ana-dev", "Ana ve las autorizaciones concedidas", "GET", base+"/approvals?status=granted", "", 200); err != nil {
		return err
	}
	if _, err := f.step("ana-dev", "Ana da de baja la tablet", "POST", base+"/devices/"+pairing.Device.ID.String()+"/revoke", "", 200); err != nil {
		return err
	}
	_, err = f.step("tablet", "La tablet ya no está emparejada", "GET", "/v1/device", "", 401)
	return err
}

// approvalBody es el cuerpo de una autorización local para cancelar un platillo ya preparado (CU-029). El platillo es
// un id inventado: las órdenes llegan en la fase 1.4.
func approvalBody(approver uuid.UUID, pin string) string {
	return fmt.Sprintf(`{"action":"cancel_prepared_item","subject":{"type":"order_item","id":"019350a4-9100-7000-8000-000000000002"},`+
		`"mode":"local","approver_id":%q,"pin":%q,"reason":"El cliente dice que no lo pidió"}`, approver.String(), pin)
}

// devicesSummary imprime lo que dejó la escena devices: dispositivos, PIN, sesiones pin y autorizaciones. Los PIN y
// los dispositivos se leen con umami_owner; las autorizaciones, por el store con la empresa declarada (RLS).
func devicesSummary(ctx context.Context, owner *pgxpool.Pool, f *flows, out io.Writer) error {
	var devices, paired, archived, temporary, definitive, pinSessions, granted int
	err := owner.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM devices WHERE company_id = $1),
		(SELECT count(*) FROM devices WHERE company_id = $1 AND token_hash IS NOT NULL),
		(SELECT count(*) FROM devices WHERE company_id = $1 AND archived_at IS NOT NULL),
		(SELECT count(*) FROM staff_pins WHERE company_id = $1 AND is_temporary),
		(SELECT count(*) FROM staff_pins WHERE company_id = $1 AND NOT is_temporary),
		(SELECT count(*) FROM sessions WHERE company_id = $1 AND kind = 'pin')`, f.w.ola).
		Scan(&devices, &paired, &archived, &temporary, &definitive, &pinSessions)
	if err != nil {
		return err
	}
	// approvals tiene RLS por empresa sin política para el dueño: se lee por el store, con la empresa declarada. Una
	// concedida que no se usa sale como vencida a los 2 minutos (AU7), así que se suman las dos.
	for _, status := range []string{"granted", "expired"} {
		list, err := f.store.ListApprovals(ctx, f.w.ola, f.branchOla, status, time.Now())
		if err != nil {
			return err
		}
		granted += len(list)
	}
	fmt.Fprintf(out, "  devices:          %d registrados (%d emparejados, %d dados de baja; solo la huella del token)\n", devices, paired, archived)
	fmt.Fprintf(out, "  staff_pins:       temporales %d, definitivos %d (hash argon2id; la API no puede leer el hash)\n", temporary, definitive)
	fmt.Fprintf(out, "  sessions (pin):   %d, todas cerradas al dar de baja la tablet\n", pinSessions)
	fmt.Fprintf(out, "  approvals:        %d concedidas, con quién pidió y quién autorizó (sin usar, vencen a los 2 minutos)\n", granted)
	return nil
}
