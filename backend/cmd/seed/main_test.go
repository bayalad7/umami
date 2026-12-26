// Pruebas de los argumentos de seed, sin base de datos.
package main

import (
	"bytes" // bytes.Buffer: guardar el reporte para revisarlo.
	"io"    // io.Discard.
	"os"    // Escribir el punto de partida de una prueba.
	"path/filepath"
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
		{"logo sin https", []string{"--catalog", "x.json", "--company", "X", "--logo-url", "http://imagenes.example/logo.png"}, "tiene que ser una dirección https"},
		{"color con nombre", []string{"--catalog", "x.json", "--company", "X", "--brand-color", "azul"}, "se escribe como #0e7490"},
		{"dirección reservada", []string{"--catalog", "../../../contracts/examples/pricing/el-machin/catalog.json", "--company", "X",
			"--folio", "MACH", "--slug", "admin"}, "palabra reservada"},
		{"dirección con espacios", []string{"--catalog", "../../../contracts/examples/pricing/el-machin/catalog.json", "--company", "X",
			"--folio", "MACH", "--slug", "el machin"}, "no sirve"},
		{"horarios de un archivo que no los trae", []string{"--catalog", "../../../contracts/examples/pricing/el-machin/catalog.json", "--company", "X",
			"--folio", "MACH", "--ordering", "../../../contracts/examples/pricing/el-machin/catalog.json"}, "no trae settings"},
		{"horarios que no caben en el día de la sucursal", []string{"--catalog", "../../../contracts/examples/pricing/el-machin/catalog.json", "--company", "X",
			"--folio", "MACH", "--day-start", "14:00", "--ordering", "../../../contracts/examples/ordering/el-machin.json"}, "tienen problemas"},
		{"punto de partida sin tarifario", []string{"--catalog", "x.json", "--company", "X", "--origin", "x.json"}, "va junto con --delivery"},
		{"tarifario de un archivo que no lo trae", []string{"--catalog", "../../../contracts/examples/pricing/el-machin/catalog.json", "--company", "X",
			"--folio", "MACH", "--delivery", "../../../contracts/examples/pricing/el-machin/catalog.json"}, "no trae settings"},
		{"punto de partida de un archivo que no lo trae", []string{"--catalog", "../../../contracts/examples/pricing/el-machin/catalog.json", "--company", "X",
			"--folio", "MACH", "--delivery", "../../../contracts/examples/delivery/el-machin.json", "--origin", "../../../contracts/examples/pricing/el-machin/catalog.json"},
			"no trae el punto de partida"},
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

// TestSlugForAddsTheBranchKeyOnlyWithSeveralBranches: con una sola sucursal la dirección es la de --slug (en
// minúsculas); con varias, cada sucursal lleva su llave al final, para que no choquen entre sí.
func TestSlugForAddsTheBranchKeyOnlyWithSeveralBranches(t *testing.T) {
	cases := []struct {
		base, key string
		several   bool
		want      string
	}{
		{"Mariscos-El-Machin", "", false, "mariscos-el-machin"},
		{"taqueria", "centro", true, "taqueria-centro"},
		{"taqueria", "norte", true, "taqueria-norte"},
	}
	for _, tc := range cases {
		got, err := slugFor(tc.base, tc.key, tc.several)
		if err != nil || got != tc.want {
			t.Errorf("slugFor(%q, %q, %v) = %q, %v; se esperaba %q", tc.base, tc.key, tc.several, got, err, tc.want)
		}
	}
	// Una llave con ñ hace inválida la dirección: se dice cuál, antes de tocar la base.
	if _, err := slugFor("taqueria", "ñuñoa", true); err == nil || !strings.Contains(err.Error(), "taqueria-ñuñoa") {
		t.Errorf("con ñ: %v", err)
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
		"--company", "Mariscos El Machín", "--branch", "Matriz", "--folio", "MACH",
		"--slug", "mariscos-el-machin", "--brand-color", "#0E7490",
		"--ordering", "../../../contracts/examples/ordering/el-machin.json",
		"--delivery", "../../../contracts/examples/delivery/el-machin.json"}, env, &out)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Mariscos El Machín", `Sucursal "Matriz" (folio MACH)`, "16 productos", "77 reglas", "3 estaciones",
		"versión del menú 1", "Página de pedidos: /mariscos-el-machin", `color "#0e7490"`,
		"Pedidos en línea: 6 horarios y 5 formas de pago", "renglones en el tarifario", "punto de partida INVENTADO"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("el reporte no dice %q:\n%s", want, out.String())
		}
	}

	// Con --origin, el punto de partida es el de ese archivo, y el reporte dice de dónde salió sin escribirlo.
	originFile := filepath.Join(t.TempDir(), "origen.json")
	if err := os.WriteFile(originFile, []byte(`{"nota":"inventado","lat":32.5,"lng":-117}`), 0o600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := run([]string{"--catalog", "../../../contracts/examples/pricing/taqueria/catalog.json", "--company", "Taquería con reparto",
		"--delivery", "../../../contracts/examples/delivery/taqueria.json", "--origin", originFile}, env, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "punto de partida el de "+originFile) || strings.Contains(out.String(), "32.5") {
		t.Errorf("con --origin, el reporte dice:\n%s", out.String())
	}
	var located int
	if err := db.Admin.QueryRow(t.Context(), `SELECT count(*) FROM branches b JOIN delivery_rate_tables r ON r.branch_id = b.id AND r.kind = 'normal'
		WHERE b.lat = 32.5 AND b.lng = -117`).Scan(&located); err != nil || located != 2 {
		t.Errorf("sucursales con su tarifario y su punto = %d, se esperaban 2 (%v)", located, err)
	}

	// La taquería trae dos sucursales: cada una con la llave al final de la dirección.
	out.Reset()
	if err := run([]string{"--catalog", "../../../contracts/examples/pricing/taqueria/catalog.json", "--company", "Taquería de prueba",
		"--slug", "taqueria", "--logo-url", "https://imagenes.example/taqueria.png"}, env, &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Página de pedidos: /taqueria-centro", "Página de pedidos: /taqueria-norte", `logo "https://imagenes.example/taqueria.png"`} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("el reporte de la taquería no dice %q:\n%s", want, out.String())
		}
	}

	// Otra carga con la dirección de El Machín: la dirección es única en todo Umami. El menú sí se carga y el error dice
	// en qué empresa quedó.
	err = run([]string{"--catalog", "../../../contracts/examples/pricing/el-machin/catalog.json",
		"--company", "Otra empresa", "--folio", "OTRA", "--slug", "mariscos-el-machin"}, env, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "ya usa la dirección") || !strings.Contains(err.Error(), "el menú quedó cargado") {
		t.Errorf("dirección repetida: %v", err)
	}
}
