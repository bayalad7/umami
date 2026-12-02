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
	if err := run(env, &out); err != nil {
		t.Fatalf("%v\n%s", err, out.String())
	}
	report := out.String()
	if strings.Contains(report, "⚠") {
		t.Errorf("algún flujo no respondió lo esperado:\n%s", report)
	}
	for _, want := range []string{
		"user_credentials: 3 personas",
		"sessions:         1 abiertas", // Solo la de Gerardo en El Faro.
		"login_succeeded",
		"login_failed",
		"login_locked",
		"password_changed",
		"logged_out_everywhere",
		"company_selected",
		"bloqueado hasta",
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
	if err := run(env, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "production") {
		t.Errorf("error = %v", err)
	}
}
