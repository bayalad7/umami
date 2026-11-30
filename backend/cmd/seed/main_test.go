// Pruebas de los argumentos de seed, sin base de datos.
package main

import (
	"bytes"   // bytes.Buffer: guardar el reporte para revisarlo.
	"io"      // io.Discard.
	"strings" // strings.Contains.
	"testing" // Pruebas de Go.

	"github.com/bayalad7/umami/backend/internal/store/storetest"
)

// TestSeedRefusesIncompleteArguments comprueba que sin los argumentos obligatorios el comando se detiene con un
// mensaje claro, antes de conectarse a la base.
func TestSeedRefusesIncompleteArguments(t *testing.T) {
	noEnv := func(string) (string, bool) { return "", false }
	cases := []struct {
		name string
		args []string
		want string
	}{
		{"sin catálogo ni empresa", nil, "faltan --catalog y --company"},
		{"sin empresa", []string{"--catalog", "x.json"}, "faltan --catalog y --company"},
		{"hora inválida", []string{"--catalog", "x.json", "--company", "X", "--day-start", "25:99"}, "no es una hora"},
		{"El Machín sin folio", []string{"--catalog", "../../../contracts/examples/pricing/el-machin/catalog.json", "--company", "X"}, "falta --folio"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := run(tc.args, noEnv, io.Discard)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, se esperaba un error con %q", err, tc.want)
			}
		})
	}
}

// TestFolioForMakesValidUniquePrefixes: el prefijo de folios de cada sucursal es válido para la base (A-Z y 0-9) y no
// se repite en una misma carga.
func TestFolioForMakesValidUniquePrefixes(t *testing.T) {
	used := map[string]bool{}
	cases := []struct{ key, want string }{
		{"centro", "CEN"},
		{"norte", "NOR"},
		{"noreste", "NOR2"}, // Las mismas tres letras: se numera.
		{"nor-oeste", "NOR3"},
		{"ñuñoa", "UOA"}, // La ñ no está en A-Z: se salta.
		{"--", "SUC"},    // Sin letras válidas.
		{"sur2", "SUR"},
	}
	for _, tc := range cases {
		if got := folioFor(tc.key, used); got != tc.want {
			t.Errorf("folioFor(%q) = %q, se esperaba %q", tc.key, got, tc.want)
		}
	}
}

// TestSeedLoadsElMachinIntoTheDatabase corre el comando completo contra una base de prueba: lee los argumentos, se
// conecta con DATABASE_URL (el rol de la API) y carga el menú de El Machín. Revisa el reporte que imprime.
func TestSeedLoadsElMachinIntoTheDatabase(t *testing.T) {
	db := storetest.New(t)
	env := func(key string) (string, bool) {
		if key == "DATABASE_URL" {
			return db.AppURL, true
		}
		return "", false
	}
	var out bytes.Buffer
	err := run([]string{"--catalog", "../../../contracts/examples/pricing/el-machin/catalog.json",
		"--company", "Mariscos El Machín", "--branch", "Matriz", "--folio", "MACH"}, env, &out)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Mariscos El Machín", `Sucursal "Matriz" (folio MACH)`, "16 productos", "77 reglas", "3 estaciones", "versión del menú 1"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("el reporte no dice %q:\n%s", want, out.String())
		}
	}
}
