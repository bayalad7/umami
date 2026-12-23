package catalog_test

import (
	"errors" // errors.As para leer el código del error.
	"path/filepath"
	"testing"

	"uuid"

	"github.com/bayalad7/umami/backend/internal/catalog"
	"github.com/bayalad7/umami/backend/internal/catalog/catalogfile"
)

// soldOutTaqueria arma la taquería de ejemplo y pone en la sucursal centro lo agotado que pide cada prueba (por llave:
// "taco/tortilla/maiz"), además de lo que el catálogo ya trae agotado en el norte.
func soldOutTaqueria(t *testing.T, products []string, options [][3]string) (*example, uuid.UUID) {
	t.Helper()
	e := loadExample(t, filepath.Join(examplesDir, "taqueria"))
	centro := e.keys.ID(catalogfile.BranchKey("centro"))
	adj := e.menu.Branches[centro]
	adj.SoldOutProducts, adj.SoldOutOptions = map[uuid.UUID]bool{}, map[uuid.UUID]bool{}
	for _, p := range products {
		adj.SoldOutProducts[e.keys.ID(catalogfile.ProductKey(p))] = true
	}
	for _, o := range options {
		adj.SoldOutOptions[e.keys.ID(catalogfile.OptionKey(o[0], o[1], o[2]))] = true
	}
	e.menu.Branches[centro] = adj
	return e, centro
}

// TestSoldOutDefaultOptionIsNotPickedAutomatically comprueba que una opción por omisión agotada no se pone sola: con la
// tortilla de maíz agotada, un taco sin elegir tortilla ya no se completa con maíz (falta la respuesta), y con harina
// sí se vende.
func TestSoldOutDefaultOptionIsNotPickedAutomatically(t *testing.T) {
	e, _ := soldOutTaqueria(t, nil, [][3]string{{"taco", "tortilla", "maiz"}})
	_, err := e.quote(t, "taco", "centro", "", map[string][]string{"protein": {"pastor"}}, 1)
	var perr *catalog.Error
	if !errors.As(err, &perr) || perr.Code != catalog.ErrMissingRequiredOption {
		t.Fatalf("sin tortilla y con el maíz agotado: err = %v, se esperaba MISSING_REQUIRED_OPTION", err)
	}
	q, err := e.quote(t, "taco", "centro", "", map[string][]string{"protein": {"pastor"}, "tortilla": {"harina"}}, 2)
	if err != nil || q.LineTotalCents != 5000 {
		t.Fatalf("con harina: %+v, %v; se esperaban $50.00", q, err)
	}
}

// TestSoldOutProductFollowsFromItsOptions comprueba SoldOut con una tabla: un producto agotado lo está; un producto con
// alguna opción agotada pero otras con precio no; un producto cuyas opciones agotadas no dejan ninguna combinación con
// precio, sí; y lo que la sucursal no vende no cuenta como agotado.
func TestSoldOutProductFollowsFromItsOptions(t *testing.T) {
	allProteins := [][3]string{{"taco", "protein", "pastor"}, {"taco", "protein", "bistec"}, {"taco", "protein", "suadero"}}
	cases := []struct {
		name     string
		products []string
		options  [][3]string
		branch   string
		product  string
		want     bool
	}{
		{"nada agotado", nil, nil, "centro", "taco", false},
		{"el producto agotado", []string{"refresco"}, nil, "centro", "refresco", true},
		{"una proteína agotada: el taco sigue a la venta", nil, [][3]string{{"taco", "protein", "suadero"}}, "centro", "taco", false},
		{"todas las proteínas agotadas: el taco se agota", nil, allProteins, "centro", "taco", true},
		// La torta chica solo tiene precio con pastor o bistec; la grande, además, con milanesa.
		{"sin pastor ni bistec la torta grande sigue (milanesa)", nil, [][3]string{{"torta", "protein", "pastor"}, {"torta", "protein", "bistec"}}, "centro", "torta", false},
		{"lo agotado del catálogo en el norte: refresco", nil, nil, "norte", "refresco", true},
		{"lo que no se vende no es agotado: el combo en el norte", nil, nil, "norte", "combo_taquero", false},
	}
	for _, tc := range cases {
		e, _ := soldOutTaqueria(t, tc.products, tc.options)
		branch := e.keys.ID(catalogfile.BranchKey(tc.branch))
		if got := e.menu.SoldOut(branch, e.keys.ID(catalogfile.ProductKey(tc.product))); got != tc.want {
			t.Errorf("%s: SoldOut = %v, se esperaba %v", tc.name, got, tc.want)
		}
	}
}
