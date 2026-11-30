// Pruebas del desglose de IVA contra los casos de contracts/examples/pricing/tax-breakdown.json.
package money

import (
	"encoding/json" // Leer los casos.
	"os"            // os.ReadFile.
	"testing"       // Pruebas de Go.
)

// TestTaxBreakdownMatchesSharedCases corre cada caso de tax-breakdown.json: los mismos que pasa la calculadora de
// referencia y que pasará la vista previa de las apps.
func TestTaxBreakdownMatchesSharedCases(t *testing.T) {
	// go test corre cada paquete desde su propia carpeta (backend/internal/money): de ahí, tres niveles arriba está la
	// raíz del repositorio.
	raw, err := os.ReadFile("../../../contracts/examples/pricing/tax-breakdown.json")
	if err != nil {
		t.Fatal(err)
	}
	// Un struct anónimo con etiquetas `json:"…"`: le dicen a encoding/json qué llave del JSON va en cada campo.
	var doc struct {
		Cases []struct {
			ID    string `json:"id"`
			Input struct {
				TotalCents int64 `json:"total_cents"`
				RateBps    int64 `json:"rate_bps"`
			} `json:"input"`
			Expected struct {
				BaseCents int64 `json:"base_cents"`
				TaxCents  int64 `json:"tax_cents"`
			} `json:"expected"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Cases) == 0 {
		t.Fatal("no se leyó ningún caso")
	}
	for _, c := range doc.Cases {
		t.Run(c.ID, func(t *testing.T) {
			base, tax := TaxBreakdown(c.Input.TotalCents, c.Input.RateBps)
			if base != c.Expected.BaseCents || tax != c.Expected.TaxCents {
				t.Errorf("TaxBreakdown(%d, %d) = %d, %d; se esperaba %d, %d",
					c.Input.TotalCents, c.Input.RateBps, base, tax, c.Expected.BaseCents, c.Expected.TaxCents)
			}
			if base+tax != c.Input.TotalCents {
				t.Errorf("la base más el impuesto no da el total")
			}
		})
	}
}
