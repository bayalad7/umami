package httpapi

import (
	"net/http" // Métodos y códigos.
	"testing"
)

// TestLocalApprovalOverHTTP recorre CU-024 por HTTP contra PostgreSQL: un mesero en la tablet intenta una acción
// delicada y pide la autorización; un mesero no puede autorizar (403); el PIN equivocado de la jefa da INVALID_PIN; con
// su PIN sale el X-Approval-Token (201); el modo remoto todavía responde 400 en /mode; la jefa ve la autorización en la
// lista y el mesero no puede verla (403). Guarda las respuestas para el contrato.
func TestLocalApprovalOverHTTP(t *testing.T) {
	e := newDeviceEnv(t)
	admin := e.login(t, "admin@ejemplo.mx")
	pairing := decode[devicePairingJSON](t, e.call(http.MethodPost, branchPath(e.centro, "/devices"), `{"name":"Tablet","kind":"tablet"}`, withCookie(admin)...).Body.Bytes())
	device := cookieNamed(e.call(http.MethodPost, "/v1/devices/pair", `{"pairing_code":"`+pairing.PairingCode+`"}`), deviceCookie)
	jefa := decode[staffMemberJSON](t, e.call(http.MethodPost, branchPath(e.centro, "/staff"), `{"name":"Jefa","roles":["ADM"],"pin":"7391"}`, withCookie(admin)...).Body.Bytes())
	mario := decode[staffMemberJSON](t, e.call(http.MethodPost, branchPath(e.centro, "/staff"), `{"name":"Mario","roles":["MES"],"pin":"4826"}`, withCookie(admin)...).Body.Bytes())
	pin := sessionCookieOf(t, e.call(http.MethodPost, "/v1/device/sessions", `{"user_id":"`+mario.UserID.String()+`","pin":"4826"}`, withCookie(device)...))
	pin = sessionCookieOf(t, e.call(http.MethodPut, "/v1/device/session/pin", `{"current_pin":"4826","new_pin":"592704"}`, withCookie(pin)...))

	body := func(approver, pinValue, mode string) string {
		return `{"action":"cancel_prepared_item","subject":{"type":"order_item","id":"019350a4-9100-7000-8000-000000000002"},` +
			`"mode":"` + mode + `","approver_id":"` + approver + `","pin":"` + pinValue + `","reason":"El cliente no lo pidió"}`
	}
	path := branchPath(e.centro, "/approvals")

	if rec := e.call(http.MethodPost, path, body(mario.UserID.String(), "592704", "local"), withCookie(pin)...); rec.Code != http.StatusForbidden {
		t.Errorf("un mesero autorizando: %d %s", rec.Code, rec.Body)
	}
	wrong := e.call(http.MethodPost, path, body(jefa.UserID.String(), "1593", "local"), withCookie(pin)...)
	if wrong.Code != http.StatusUnauthorized || problemOf(t, wrong).Code != CodeInvalidPIN {
		t.Errorf("PIN equivocado de la jefa: %d %s", wrong.Code, wrong.Body)
	}
	rec := e.call(http.MethodPost, path, body(jefa.UserID.String(), "7391", "local"), withCookie(pin)...)
	granted := decode[approvalGrantedJSON](t, rec.Body.Bytes())
	if rec.Code != http.StatusCreated || granted.Approval.Status != "granted" || len(granted.ApprovalToken) != 47 || granted.Approval.DecidedBy == nil {
		t.Fatalf("autorización local: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "post-approvals-201", http.MethodPost, "/v1/branches/{branch_id}/approvals", rec)

	remote := e.call(http.MethodPost, path, `{"action":"refund","mode":"remote"}`, withCookie(pin)...)
	if p := problemOf(t, remote); remote.Code != http.StatusBadRequest || p.Errors[0].Pointer != "/mode" {
		t.Errorf("modo remoto: %d %s", remote.Code, remote.Body)
	}

	rec = e.call(http.MethodGet, path+"?status=granted", "", withCookie(admin)...)
	if list := decode[listJSON[approvalJSON]](t, rec.Body.Bytes()); rec.Code != http.StatusOK || len(list.Data) != 1 || list.Data[0].Reason == nil {
		t.Fatalf("lista de la jefa: %d %s", rec.Code, rec.Body)
	}
	checkContractNormalized(t, "get-approvals-200", http.MethodGet, "/v1/branches/{branch_id}/approvals", rec)
	if rec := e.call(http.MethodGet, path, "", withCookie(pin)...); rec.Code != http.StatusForbidden {
		t.Errorf("el mesero viendo la lista: %d", rec.Code)
	}
}
