// Pruebas contra los casos compartidos de contracts/examples/pricing/: los mismos que pasa la calculadora de
// referencia (price-calculator.mjs) y que pasará la vista previa de las apps (1.3.3). Si Go da otra cosa en un solo
// caso, el precio del servidor y el de la pantalla no coincidirían.
//
// package catalog_test (con _test): las pruebas usan catalogfile, que a su vez importa catalog. Desde una prueba
// interna (package catalog) eso sería un ciclo de importación, que Go no permite.
package catalog_test

import (
	"path/filepath" // Rutas y búsqueda de archivos.
	"testing"       // Pruebas de Go.

	"github.com/bayalad7/umami/backend/internal/catalog"
	"github.com/bayalad7/umami/backend/internal/catalog/catalogfile"
)

// examplesDir es la carpeta de los casos, vista desde backend/internal/catalog (donde go test corre este paquete).
const examplesDir = "../../../contracts/examples/pricing"

// example es un catálogo de ejemplo armado en memoria, con su tabla de llaves.
type example struct {
	menu catalog.Menu
	keys *catalogfile.Keys
}

// loadExample lee un catalog.json y lo arma como un Menu.
func loadExample(t *testing.T, dir string) *example {
	t.Helper()
	f, err := catalogfile.Read(filepath.Join(dir, "catalog.json"))
	if err != nil {
		t.Fatal(err)
	}
	keys := catalogfile.NewKeys()
	return &example{menu: f.Menu(keys), keys: keys}
}

// quote es un atajo de las pruebas: cotiza con las llaves del JSON en lugar de ids.
func (e *example) quote(t *testing.T, product, branch, variant string, options map[string][]string, quantity int) (catalog.Quote, error) {
	t.Helper()
	var c catalogfile.Case
	c.Input.Product, c.Input.Options = product, options
	if branch != "" {
		c.Input.Branch = &branch
	}
	if variant != "" {
		c.Input.Variant = &variant
	}
	req, err := c.Request(e.keys)
	if err != nil {
		t.Fatal(err)
	}
	req.Quantity = quantity
	return e.menu.Quote(req)
}

// TestSharedPricingCases corre todos los casos de todos los negocios de ejemplo (El Machín y la taquería): precio de
// un artículo y opciones que se ofrecen. Cada caso es una subprueba con el id del caso: si falla uno, se ve cuál.
func TestSharedPricingCases(t *testing.T) {
	catalogs, err := filepath.Glob(filepath.Join(examplesDir, "*", "catalog.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(catalogs) < 2 {
		t.Fatalf("se esperaban al menos dos negocios de ejemplo y hay %d", len(catalogs))
	}
	total := 0
	for _, path := range catalogs {
		dir := filepath.Dir(path)
		files, err := catalogfile.ReadCases(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, cf := range files {
			for _, c := range cf.Cases {
				total++
				t.Run(filepath.Base(dir)+"/"+cf.Name+"/"+c.ID, func(t *testing.T) {
					// Un catálogo nuevo por caso: los ids de llaves desconocidas de un caso no afectan a otro.
					e := loadExample(t, dir)
					if err := catalogfile.Check(cf.Kind, c, e.menu, e.keys); err != nil {
						t.Fatal(err)
					}
				})
			}
		}
	}
	if total < 70 {
		t.Errorf("se corrieron %d casos; se esperaban al menos 70 (¿cambió la carpeta de ejemplos?)", total)
	}
}
