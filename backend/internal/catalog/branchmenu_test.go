package catalog_test

import (
	"path/filepath"
	"testing"

	"github.com/bayalad7/umami/backend/internal/catalog"
	"github.com/bayalad7/umami/backend/internal/catalog/catalogfile"
)

// TestForBranchShowsWhatTheBranchSells comprueba el menú de la sucursal norte de la taquería como lo ve el cliente: no
// trae el combo (no lo vende), la regla del pastor trae el precio de la sucursal ($28.00) sin cambiar el menú de la
// empresa, el refresco sale agotado, el taco sigue a la venta con el suadero marcado como agotado, y la sección
// «Combos» no aparece porque se quedó vacía. Una sucursal que no está en el menú da una lista vacía.
func TestForBranchShowsWhatTheBranchSells(t *testing.T) {
	e := loadExample(t, filepath.Join(examplesDir, "taqueria"))
	norte := e.keys.ID(catalogfile.BranchKey("norte"))
	taco, refresco := e.keys.ID(catalogfile.ProductKey("taco")), e.keys.ID(catalogfile.ProductKey("refresco"))
	pastorRule := e.keys.ID(catalogfile.RuleKey("taco/unit/protein=pastor"))
	suadero := e.keys.ID(catalogfile.OptionKey("taco", "protein", "suadero"))

	var names []string
	found := map[string]catalog.BranchProduct{}
	for _, c := range e.menu.ForBranch(norte) {
		names = append(names, c.Name)
		for _, p := range c.Products {
			found[p.Name] = p
		}
	}
	if len(names) != 3 || names[0] != "Tacos" || names[1] != "Tortas" || names[2] != "Bebidas" {
		t.Errorf("secciones = %v; se esperaban Tacos, Tortas y Bebidas (sin Combos)", names)
	}
	combo := e.keys.ID(catalogfile.ProductKey("combo_taquero"))
	for _, p := range found {
		if p.ID == combo {
			t.Error("el combo aparece en el norte, que no lo vende")
		}
	}
	if len(found) != 4 {
		t.Errorf("productos en el norte = %d; se esperaban 4 (taco, torta, agua y refresco)", len(found))
	}
	tacoView := found["Taco"]
	if tacoView.ID != taco || tacoView.SoldOut || !tacoView.SoldOutOptions[suadero] {
		t.Errorf("taco: agotado = %v, opciones agotadas = %v", tacoView.SoldOut, tacoView.SoldOutOptions)
	}
	for _, r := range tacoView.Rules {
		if r.ID == pastorRule && r.PriceCents != 2800 {
			t.Errorf("regla del pastor en el norte = %d, se esperaba 2800", r.PriceCents)
		}
	}
	for _, p := range e.menu.Products {
		for _, r := range p.Rules {
			if r.ID == pastorRule && r.PriceCents != 2500 {
				t.Errorf("ForBranch cambió el menú de la empresa: pastor = %d", r.PriceCents)
			}
		}
	}
	for _, p := range found {
		if p.ID == refresco && !p.SoldOut {
			t.Error("el refresco del norte no sale agotado")
		}
	}
	if got := e.menu.ForBranch(e.keys.ID(catalogfile.BranchKey("playa"))); len(got) != 0 {
		t.Errorf("sucursal que no existe: %d secciones", len(got))
	}
}
