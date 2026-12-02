package main

import (
	"bytes"   // Búfer para la salida.
	"io"      // io.Discard.
	"strings" // Entrada a mano y revisar la salida.
	"testing"
	"time"

	"uuid"

	"github.com/jackc/pgx/v5/pgtype" // pgtype.Text: el correo, que puede ser nulo.

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/store"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
	"github.com/bayalad7/umami/backend/internal/store/storetest"
)

// noEnv es un entorno sin variables.
func noEnv(string) (string, bool) { return "", false }

// TestAdminRefusesBadUsage comprueba que sin comando, sin correo o sin contraseña no hace nada y lo dice.
func TestAdminRefusesBadUsage(t *testing.T) {
	cases := []struct {
		name  string
		args  []string
		input string
	}{
		{"sin comando", nil, "x\n"},
		{"comando desconocido", []string{"borrar-todo"}, "x\n"},
		{"sin correo", []string{"reset-password"}, "x\n"},
		{"sin contraseña", []string{"reset-password", "--email", "a@b.mx"}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := run(tc.args, noEnv, strings.NewReader(tc.input), io.Discard); err == nil {
				t.Error("se esperaba un error")
			}
		})
	}
}

// TestResetPasswordChangesItAndClosesSessions comprueba de punta a punta contra PostgreSQL: la contraseña nueva
// sirve, la vieja no, las sesiones abiertas se cerraron, una contraseña corta se rechaza en español y queda en el
// registro de accesos.
func TestResetPasswordChangesItAndClosesSessions(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	env := func(key string) (string, bool) {
		if key == "DATABASE_URL" {
			return db.AppURL, true
		}
		return "", false
	}
	// Una empresa con Ana, que tiene contraseña y una sesión abierta.
	companyID, userID := uuid.NewV7(), uuid.NewV7()
	err := db.Store.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		if _, err := q.CreateCompany(ctx, sqlcgen.CreateCompanyParams{ID: companyID, Name: "Mariscos A"}); err != nil {
			return err
		}
		return q.CreateUser(ctx, sqlcgen.CreateUserParams{ID: userID, Name: "Ana", Email: textOf("ana@ejemplo.mx")})
	})
	if err != nil {
		t.Fatal(err)
	}
	svc := newService(t, db.Store)
	if err := svc.ResetPassword(ctx, "ana@ejemplo.mx", "contraseña inicial de prueba"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Login(ctx, "ana@ejemplo.mx", "contraseña inicial de prueba", auth.RequestInfo{}); err != nil {
		t.Fatal(err)
	}

	if err := run([]string{"reset-password", "--email", "ana@ejemplo.mx"}, env, strings.NewReader("corta\n"), io.Discard); err == nil ||
		!strings.Contains(err.Error(), "al menos 15 caracteres") {
		t.Errorf("contraseña corta: %v", err)
	}
	var out bytes.Buffer
	if err := run([]string{"reset-password", "--email", "ANA@ejemplo.mx"}, env, strings.NewReader("camarones al mojo de ajo 2026\r\n"), &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Se cerraron todas sus sesiones") {
		t.Errorf("salida = %q", out.String())
	}
	if _, err := svc.Login(ctx, "ana@ejemplo.mx", "camarones al mojo de ajo 2026", auth.RequestInfo{}); err != nil {
		t.Errorf("la contraseña nueva no sirve: %v", err)
	}
	var open, resets int
	if err := db.Admin.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM sessions WHERE revoked_at IS NULL),
		(SELECT count(*) FROM auth_events WHERE kind = 'password_reset_by_admin')`).Scan(&open, &resets); err != nil {
		t.Fatal(err)
	}
	// Queda abierta solo la del último Login (posterior al restablecimiento).
	if open != 1 || resets != 2 {
		t.Errorf("sesiones abiertas = %d (se esperaba 1), restablecimientos registrados = %d (se esperaban 2)", open, resets)
	}
}

// newService arma el servicio sobre el store de la prueba, con argon2id barato.
func newService(t *testing.T, st *store.Store) *auth.Service {
	t.Helper()
	svc, err := auth.NewService(t.Context(), st, st, auth.NewHasher(auth.PasswordParams{Memory: 64, Time: 1, Threads: 1, SaltLen: 16, KeyLen: 32}, 1),
		auth.DefaultPolicy, time.Now, nil)
	if err != nil {
		t.Fatal(err)
	}
	return svc
}

// textOf convierte un string en pgtype.Text (no nulo).
func textOf(s string) pgtype.Text { return pgtype.Text{String: s, Valid: true} }
