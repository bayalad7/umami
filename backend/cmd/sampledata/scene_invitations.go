package main

import (
	"context"       // El resumen.
	"encoding/json" // Leer las respuestas de la API.
	"fmt"           // El reporte.
	"io"            // io.Writer.
	"strings"       // El token al final del enlace.

	"github.com/jackc/pgx/v5/pgxpool" // El pool del dueño para el resumen.
	"uuid"
)

// inviteePassword es la contraseña que se pone Nora al aceptar su invitación (se imprime en el reporte).
const inviteePassword = "ceviche de pescado fresco 2026"

// sceneInvitations es la escena de las invitaciones por correo (sesión 1.3.4, CU-040), toda por la API:
//   - Ana (ADM de La Ola) invita a Nora, que no tiene cuenta, a Centro como mesera; se equivoca de rol y la invita otra
//     vez, así que el primer enlace deja de servir. Nora abre el enlace nuevo, intenta «Ya tengo cuenta» sin haber
//     entrado, crea su contraseña y entra ya en La Ola; el enlace ya no sirve después.
//   - Gerardo (ADM de El Faro) invita a Ana, que ya tiene cuenta en La Ola, como cajera. Alguien sin sesión intenta
//     «Crear mi contraseña» con el correo de Ana (responde como un inicio de sesión fallido); Nora, con su sesión,
//     intenta aceptarla (es para otro correo); Ana la acepta con su sesión y queda en las dos empresas.
func (f *flows) sceneInvitations() error {
	f.invitationsRan = true
	w := f.w

	// Ana entra en un navegador propio de esta escena y toma la sucursal Centro de su sesión.
	data, err := f.step("ana-inv", "Ana entra para invitar", "POST", "/v1/auth/login", login(w.admin.email, Password), 200)
	if err != nil {
		return err
	}
	centro, err := branchNamed(data, "Centro")
	if err != nil {
		return err
	}
	invite := func(who, label string, branch uuid.UUID, body string) (string, error) {
		data, err := f.step(who, label, "POST", "/v1/branches/"+branch.String()+"/invitations", body, 201)
		if err != nil {
			return "", err
		}
		var created struct {
			InviteURL string `json:"invite_url"`
		}
		if err := json.Unmarshal(data, &created); err != nil {
			return "", fmt.Errorf("leer la invitación: %w", err)
		}
		_, token, _ := strings.Cut(created.InviteURL, "#") // El token va después de «#» (contrato, InvitationCreated).
		return token, nil
	}

	first, err := invite("ana-inv", "Ana invita a Nora a Centro como cajera", centro,
		fmt.Sprintf(`{"email":%q,"name":"Nora Ficticia","roles":["CAJ"]}`, w.invitee))
	if err != nil {
		return err
	}
	token, err := invite("ana-inv", "Se equivocó de rol: la invita otra vez, como mesera", centro,
		fmt.Sprintf(`{"email":%q,"name":"Nora Ficticia","roles":["MES"],"can_take_orders":true}`, w.invitee))
	if err != nil {
		return err
	}
	accept := "/v1/invitations/" + token + "/accept"
	steps := []struct {
		who, label, method, path, body string
		want                           int
	}{
		{"nora", "Nora abre el primer enlace (ya lo reemplazó el otro)", "GET", "/v1/invitations/" + first, "", 404},
		{"nora", "Nora abre el enlace nuevo: quién la invita y con qué rol", "GET", "/v1/invitations/" + token, "", 200},
		{"nora", "Nora toca «Ya tengo cuenta» sin haber entrado", "POST", accept, `{}`, 401},
		{"nora", "Nora crea su contraseña (entra ya en La Ola)", "POST", accept,
			fmt.Sprintf(`{"name":"Nora Ficticia (MES)","password":%q}`, inviteePassword), 200},
		{"otro", "Alguien usa el mismo enlace otra vez", "POST", accept,
			fmt.Sprintf(`{"name":"Otra persona","password":%q}`, inviteePassword), 404},
	}
	for _, s := range steps {
		if _, err := f.step(s.who, s.label, s.method, s.path, s.body, s.want); err != nil {
			return err
		}
	}
	data, err = f.step("nora", "Nora ve su sesión: La Ola, Centro, mesera", "GET", "/v1/auth/session", "", 200)
	if err != nil {
		return err
	}
	var noraSession struct {
		User struct {
			ID uuid.UUID `json:"id"`
		} `json:"user"`
	}
	if err := json.Unmarshal(data, &noraSession); err != nil {
		return fmt.Errorf("leer la sesión de Nora: %w", err)
	}
	f.extraUsers = append(f.extraUsers, noraSession.User.ID) // Para contar su contraseña y sus sesiones en el resumen.

	// Gerardo trabaja en las dos empresas: entra, elige El Faro y toma su sucursal Centro.
	if _, err := f.step("gerardo-inv", "Gerardo entra (dos empresas)", "POST", "/v1/auth/login", login(w.gerente.email, Password), 200); err != nil {
		return err
	}
	data, err = f.step("gerardo-inv", "Gerardo elige Tacos El Faro", "PUT", "/v1/auth/session/company",
		fmt.Sprintf(`{"company_id":%q}`, w.faro.String()), 200)
	if err != nil {
		return err
	}
	faroCentro, err := branchNamed(data, "Centro")
	if err != nil {
		return err
	}
	anaToken, err := invite("gerardo-inv", "Gerardo invita a Ana (ya tiene cuenta) a El Faro como cajera", faroCentro,
		fmt.Sprintf(`{"email":%q,"name":"Ana Ficticia","roles":["CAJ"]}`, w.admin.email))
	if err != nil {
		return err
	}
	anaAccept := "/v1/invitations/" + anaToken + "/accept"
	steps = []struct {
		who, label, method, path, body string
		want                           int
	}{
		{"sin-sesion", "Alguien toca «Crear mi contraseña» con el correo de Ana", "POST", anaAccept,
			fmt.Sprintf(`{"name":"Impostora","password":%q}`, inviteePassword), 401},
		{"nora", "Nora, con su sesión, intenta aceptar la invitación de Ana", "POST", anaAccept, `{}`, 403},
		{"ana-inv", "Ana acepta con su sesión (token nuevo, ya en El Faro)", "POST", anaAccept, `{}`, 200},
		{"ana-inv", "Ana ve su sesión: ahora tiene dos empresas", "GET", "/v1/auth/session", "", 200},
	}
	for _, s := range steps {
		if _, err := f.step(s.who, s.label, s.method, s.path, s.body, s.want); err != nil {
			return err
		}
	}
	return nil
}

// branchNamed busca en una respuesta de sesión (Session del contrato) la sucursal con ese nombre.
func branchNamed(session []byte, name string) (uuid.UUID, error) {
	var s struct {
		Branches []struct {
			ID   uuid.UUID `json:"id"`
			Name string    `json:"name"`
		} `json:"branches"`
	}
	if err := json.Unmarshal(session, &s); err != nil {
		return uuid.UUID{}, fmt.Errorf("leer la sesión: %w", err)
	}
	for _, b := range s.Branches {
		if b.Name == name {
			return b.ID, nil
		}
	}
	return uuid.UUID{}, fmt.Errorf("la sesión no trae la sucursal %q", name)
}

// invitationsSummary imprime las invitaciones de esta corrida por estado y quién quedó en cada empresa por aceptar una.
func invitationsSummary(ctx context.Context, owner *pgxpool.Pool, f *flows, out io.Writer) error {
	w := f.w
	var pending, accepted, superseded int
	if err := owner.QueryRow(ctx, `SELECT
		count(*) FILTER (WHERE accepted_at IS NULL AND superseded_at IS NULL),
		count(*) FILTER (WHERE accepted_at IS NOT NULL),
		count(*) FILTER (WHERE superseded_at IS NOT NULL)
		FROM invitations WHERE company_id = ANY($1)`, []uuid.UUID{w.ola, w.faro}).Scan(&pending, &accepted, &superseded); err != nil {
		return err
	}
	fmt.Fprintf(out, "  invitations:      %d aceptadas, %d reemplazadas y %d pendientes (solo la huella de cada enlace)\n",
		accepted, superseded, pending)
	// Los roles salen de la invitación (son los que quedaron al aceptar): umami_owner no tiene política de lectura en
	// membership_roles, así que con RLS forzado no vería ninguno.
	rows, err := owner.Query(ctx, `SELECT c.name, u.name, array_to_string(i.roles, ', ')
		FROM invitations i
		JOIN users u ON u.id = i.accepted_by
		JOIN companies c ON c.id = i.company_id
		WHERE i.company_id = ANY($1)
		ORDER BY c.name, u.name`, []uuid.UUID{w.ola, w.faro})
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var company, person, roles string
		if err := rows.Scan(&company, &person, &roles); err != nil {
			return err
		}
		fmt.Fprintf(out, "    aceptó: %-30s en %s (%s)\n", person, company, roles)
	}
	return rows.Err()
}
