package storefront

import (
	"encoding/json" // Leer los casos compartidos.
	"math"          // math.Abs: comparar números con decimales con una tolerancia.
	"os"            // Los archivos de los casos y de los tokens.
	"path/filepath" // Sus rutas.
	"regexp"        // Los colores del tema claro en tokens.ts.
	"strings"       // Cortar el bloque del tema claro.
	"testing"       // Pruebas de Go.
)

// repoFile es la ruta de un archivo desde la raíz del repositorio (esta prueba corre en backend/internal/storefront).
func repoFile(parts ...string) string {
	return filepath.Join(append([]string{"..", "..", ".."}, parts...)...)
}

// brandCases son los casos compartidos con @umami/ui (contracts/examples/brand-color/cases.json).
type brandCases struct {
	Rules struct {
		MinTextContrast float64  `json:"min_text_contrast"`
		MinUIContrast   float64  `json:"min_ui_contrast"`
		TextCandidates  []string `json:"text_candidates"`
		Canvas          string   `json:"canvas"`
	} `json:"rules"`
	Cases []struct {
		Color   *string   `json:"color"`
		Mode    BrandMode `json:"mode"`
		OnBrand *string   `json:"on_brand"`
		Why     string    `json:"why"`
	} `json:"cases"`
}

// readBrandCases lee los casos compartidos.
func readBrandCases(t *testing.T) brandCases {
	t.Helper()
	b, err := os.ReadFile(repoFile("contracts", "examples", "brand-color", "cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var c brandCases
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	return c
}

// lightTokens lee los colores del tema claro de packages/ui/src/tokens.ts (los genera scripts/tokens.mjs desde
// tokens.css, en hexadecimal): la fuente de verdad de los colores es tokens.css, no estas constantes.
func lightTokens(t *testing.T) map[string]string {
	t.Helper()
	b, err := os.ReadFile(repoFile("packages", "ui", "src", "tokens.ts"))
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	// El bloque «light: { … }» del objeto colors: desde «light: {» hasta el primer «},» que lo cierra.
	start := strings.Index(src, "light: {")
	if start < 0 {
		t.Fatal("tokens.ts no tiene el bloque light")
	}
	block := src[start:]
	block = block[:strings.Index(block, "},")]
	// Cada línea es «'on-accent': '#FFFFFF',» o «ink: '#16213A',»: el nombre (con o sin comillas) y el color.
	line := regexp.MustCompile(`'?([a-z0-9-]+)'?: '(#[0-9A-Fa-f]{6})'`)
	tokens := map[string]string{}
	for _, m := range line.FindAllStringSubmatch(block, -1) {
		tokens["color-"+m[1]] = m[2]
	}
	return tokens
}

// TestThemeForPassesTheSharedCases comprueba ThemeFor con los mismos casos que restaurantTheme() de @umami/ui: lo que
// escribe la API en HTML y lo que pinta React deciden lo mismo con cada color.
func TestThemeForPassesTheSharedCases(t *testing.T) {
	cases := readBrandCases(t)
	tokens := lightTokens(t)
	for _, tc := range cases.Cases {
		t.Run(tc.Why, func(t *testing.T) {
			got := ThemeFor(tc.Color)
			if got.Mode != tc.Mode {
				t.Fatalf("ThemeFor: modo %q, se esperaba %q", got.Mode, tc.Mode)
			}
			wantOn := ""
			if tc.OnBrand != nil {
				wantOn = tokens[*tc.OnBrand]
			}
			if got.OnBrand != wantOn {
				t.Errorf("texto encima %q, se esperaba %q (%v)", got.OnBrand, wantOn, tc.OnBrand)
			}
			if tc.Mode != BrandNone && got.Color != strings.ToLower(*tc.Color) {
				t.Errorf("color %q, se esperaba en minúsculas", got.Color)
			}
		})
	}
}

// TestThemeRulesMatchTheTokens comprueba que las reglas y los colores de Go son los de los casos compartidos y los de
// tokens.css: si alguien cambia la tinta o el lienzo, esta prueba avisa antes de que la página cambie de color al
// cargar.
func TestThemeRulesMatchTheTokens(t *testing.T) {
	cases := readBrandCases(t)
	tokens := lightTokens(t)
	if cases.Rules.MinTextContrast != MinTextContrast || cases.Rules.MinUIContrast != MinUIContrast {
		t.Errorf("reglas distintas: casos %+v, Go %v y %v", cases.Rules, MinTextContrast, MinUIContrast)
	}
	want := []string{OnAccentLight, InkLight}
	for i, name := range cases.Rules.TextCandidates {
		if tokens[name] != want[i] {
			t.Errorf("%s es %q en tokens.ts y %q en Go", name, tokens[name], want[i])
		}
	}
	if tokens[cases.Rules.Canvas] != CanvasLight {
		t.Errorf("%s es %q en tokens.ts y %q en Go", cases.Rules.Canvas, tokens[cases.Rules.Canvas], CanvasLight)
	}
}

// TestContrastRatioIsSymmetric: el contraste no depende del orden, y negro con blanco da 21.
func TestContrastRatioIsSymmetric(t *testing.T) {
	// Con una tolerancia y no con `!=`: un float64 guarda las fracciones en binario (0.05 no cabe exacto), así que una
	// cuenta que en papel da 21 puede salir con una diferencia en el último dígito si cambia la forma de calcularla.
	if r := ContrastRatio("#000000", "#ffffff"); math.Abs(r-21) > 1e-9 {
		t.Errorf("negro y blanco: %v", r)
	}
	if ContrastRatio("#0e7490", "#ffffff") != ContrastRatio("#ffffff", "#0e7490") {
		t.Error("el contraste depende del orden")
	}
}
