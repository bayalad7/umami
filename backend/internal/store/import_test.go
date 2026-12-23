// Pruebas de la importación de catálogos (sesión 1.1.4): el menú que se carga en la base reproduce TODOS los casos de
// precio de su negocio, pasa la validación, y la importación es todo o nada.
package store_test

import (
	"errors"        // errors.Is.
	"path/filepath" // Rutas de los catálogos de ejemplo.
	"slices"        // slices.ContainsFunc.
	"strings"       // strings.ToUpper y strings.Contains.
	"testing"       // Pruebas de Go.
	"time"          // La hora de inicio del día de operación.
	"uuid"          // Ids.

	"github.com/bayalad7/umami/backend/internal/catalog"
	"github.com/bayalad7/umami/backend/internal/catalog/catalogfile"
	"github.com/bayalad7/umami/backend/internal/store"
	"github.com/bayalad7/umami/backend/internal/store/storetest"
)

// examplesDir es la carpeta de los catálogos y casos de ejemplo, vista desde backend/internal/store.
const examplesDir = "../../../contracts/examples/pricing"

// importOptions arma las opciones de importación de un catálogo: una sucursal por cada sucursal del catálogo o, si no
// tiene, una sola.
func importOptions(f *catalogfile.File, company string) store.ImportOptions {
	opts := store.ImportOptions{CompanyName: company, Timezone: "America/Mexico_City", BusinessDayStartsAt: 5 * time.Hour}
	if len(f.Branches) == 0 {
		opts.Branches = []store.ImportBranch{{Name: "Matriz", FolioPrefix: "MACH"}}
	}
	for key := range f.Branches {
		opts.Branches = append(opts.Branches, store.ImportBranch{Key: key, Name: "Sucursal " + key, FolioPrefix: strings.ToUpper(key[:3])})
	}
	return opts
}

// loadAllBranches carga el menú de la empresa con los ajustes de todas sus sucursales, como lo vería cada una.
func loadAllBranches(t *testing.T, st *store.Store, report store.ImportReport) catalog.Menu {
	t.Helper()
	menu, err := st.LoadMenu(t.Context(), report.CompanyID, uuid.Nil())
	if err != nil {
		t.Fatal(err)
	}
	for _, branchID := range report.Branches {
		withBranch, err := st.LoadMenu(t.Context(), report.CompanyID, branchID)
		if err != nil {
			t.Fatal(err)
		}
		menu.Branches[branchID] = withBranch.Branches[branchID]
	}
	return menu
}

// TestImportedCatalogsReproduceSharedCases es el criterio de terminado de la 1.1.4: después de importar cada catálogo
// de ejemplo, el menú cargado DE LA BASE da exactamente lo que dicen todos sus casos (precio y opciones ofrecidas),
// igual que la calculadora de referencia.
func TestImportedCatalogsReproduceSharedCases(t *testing.T) {
	cases := []struct {
		business          string
		products, rules   int
		warningForProduct string // Un producto que debe traer el aviso de combinaciones sin precio.
	}{
		{"el-machin", 16, 77, "aguachile_mariposa"},
		{"taqueria", 5, 12, "torta"},
	}
	for _, tc := range cases {
		t.Run(tc.business, func(t *testing.T) {
			db := storetest.New(t)
			dir := filepath.Join(examplesDir, tc.business)
			f, err := catalogfile.Read(filepath.Join(dir, "catalog.json"))
			if err != nil {
				t.Fatal(err)
			}
			report, err := db.Store.ImportCatalog(t.Context(), f, importOptions(f, "Empresa "+tc.business))
			if err != nil {
				t.Fatal(err)
			}
			if report.Products != tc.products || report.Rules != tc.rules {
				t.Errorf("se cargaron %d productos y %d reglas; se esperaban %d y %d", report.Products, report.Rules, tc.products, tc.rules)
			}
			if report.Stations != 3*len(report.Branches) {
				t.Errorf("se crearon %d estaciones para %d sucursales; se esperaban tres por sucursal", report.Stations, len(report.Branches))
			}
			if report.SnapshotVersion != 1 || report.EditableVersion != 2 {
				t.Errorf("versiones del menú = %d y %d; se esperaban 1 (semilla) y 2 (editor)", report.SnapshotVersion, report.EditableVersion)
			}
			productID := report.Keys.ID(catalogfile.ProductKey(tc.warningForProduct))
			if !slices.ContainsFunc(report.Warnings, func(p catalog.Problem) bool {
				return p.Code == catalog.ProblemUnpricedCombinations && p.ProductID == productID
			}) {
				t.Errorf("se esperaba el aviso de combinaciones sin precio de %s", tc.warningForProduct)
			}

			menu := loadAllBranches(t, db.Store, report)
			// Lo agotado del día (P-058) no es menú: la importación no lo guarda. Los casos lo traen en el catálogo, así
			// que se agrega aquí, sobre el menú leído de la base, para repetirlos tal cual.
			for key, jb := range f.Branches {
				id := report.Branches[key]
				adj := menu.Branches[id]
				adj.SoldOutProducts, adj.SoldOutOptions = jb.SoldOut(report.Keys)
				menu.Branches[id] = adj
			}
			files, err := catalogfile.ReadCases(dir)
			if err != nil {
				t.Fatal(err)
			}
			total := 0
			for _, cf := range files {
				for _, c := range cf.Cases {
					total++
					t.Run(cf.Name+"/"+c.ID, func(t *testing.T) {
						if err := catalogfile.Check(cf.Kind, c, menu, report.Keys); err != nil {
							t.Fatal(err)
						}
					})
				}
			}
			if total == 0 {
				t.Fatal("no se corrió ningún caso")
			}
		})
	}
}

// TestImportRefusesACompanyThatAlreadyHasAMenu comprueba que importar en una empresa que ya tiene menú se niega: si
// no, el menú quedaría duplicado.
func TestImportRefusesACompanyThatAlreadyHasAMenu(t *testing.T) {
	db := storetest.New(t)
	f, err := catalogfile.Read(filepath.Join(examplesDir, "el-machin", "catalog.json"))
	if err != nil {
		t.Fatal(err)
	}
	first, err := db.Store.ImportCatalog(t.Context(), f, importOptions(f, "Mariscos"))
	if err != nil {
		t.Fatal(err)
	}
	opts := importOptions(f, "")
	opts.CompanyID = first.CompanyID
	opts.Branches[0].FolioPrefix = "OTRA"
	if _, err := db.Store.ImportCatalog(t.Context(), f, opts); !errors.Is(err, store.ErrMenuAlreadyLoaded) {
		t.Fatalf("err = %v, se esperaba store.ErrMenuAlreadyLoaded", err)
	}

	// Aunque todo el menú esté archivado: seguiría ocupando los nombres únicos (revisión de la 1.1.4).
	if _, err := db.Admin.Exec(t.Context(), "UPDATE products SET archived_at = now() WHERE company_id = $1", first.CompanyID); err != nil {
		t.Fatal(err)
	}
	opts.Branches[0].FolioPrefix = "OTRA2"
	if _, err := db.Store.ImportCatalog(t.Context(), f, opts); !errors.Is(err, store.ErrMenuAlreadyLoaded) {
		t.Fatalf("con el menú archivado: err = %v, se esperaba store.ErrMenuAlreadyLoaded", err)
	}

	// El perfil de impuesto se llama con la tasa exacta del catálogo.
	var profile string
	if err := db.Admin.QueryRow(t.Context(), "SELECT name FROM tax_profiles WHERE company_id = $1", first.CompanyID).Scan(&profile); err != nil {
		t.Fatal(err)
	}
	if profile != "IVA 16 %" {
		t.Errorf("perfil = %q, se esperaba «IVA 16 %%»", profile)
	}
}

// TestImportIsAllOrNothing comprueba que lo que no se puede cargar se reporta, en español y con su nombre, y que no queda
// nada a medias (la empresa ni siquiera se crea): dos reglas para la misma combinación, una regla con una presentación
// mal escrita y una presentación sin unit. Desde la revisión de la 1.1.4 se detectan ANTES de tocar la base.
func TestImportIsAllOrNothing(t *testing.T) {
	db := storetest.New(t)
	f, err := catalogfile.Read(filepath.Join(examplesDir, "taqueria", "catalog.json"))
	if err != nil {
		t.Fatal(err)
	}

	t.Run("dos reglas para la misma combinación: se deshace todo", func(t *testing.T) {
		broken := *f
		broken.Products = slices.Clone(f.Products)
		p := &broken.Products[0] // El taco.
		dup := p.PriceRules[0]
		dup.Key += "/copia"
		p.PriceRules = append(slices.Clone(p.PriceRules), dup)
		_, err := db.Store.ImportCatalog(t.Context(), &broken, importOptions(&broken, "Taquería rota"))
		if err == nil || !strings.Contains(err.Error(), string(catalog.ProblemAmbiguousRules)) {
			t.Fatalf("err = %v, se esperaba un error de validación %s", err, catalog.ProblemAmbiguousRules)
		}
		var n int
		if err := db.Admin.QueryRow(t.Context(), "SELECT count(*) FROM companies WHERE name = 'Taquería rota'").Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Errorf("quedaron %d empresas a medias", n)
		}
	})

	t.Run("una regla con una presentación mal escrita se reporta, no llega a la base", func(t *testing.T) {
		broken := *f
		broken.Products = slices.Clone(f.Products)
		p := &broken.Products[1] // La torta, con presentaciones small y large.
		p.PriceRules = slices.Clone(p.PriceRules)
		typo := "grnade"
		p.PriceRules[0].Variant = &typo
		_, err := db.Store.ImportCatalog(t.Context(), &broken, importOptions(&broken, "Taquería con error"))
		if err == nil || !strings.Contains(err.Error(), string(catalog.ProblemRuleUnknownVariant)) {
			t.Fatalf("err = %v, se esperaba %s (en español, no un error de llave foránea)", err, catalog.ProblemRuleUnknownVariant)
		}
		var n int
		if err := db.Admin.QueryRow(t.Context(), "SELECT count(*) FROM companies WHERE name = 'Taquería con error'").Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Errorf("quedaron %d empresas a medias", n)
		}
	})

	t.Run("una presentación sin unit se reporta antes de tocar la base", func(t *testing.T) {
		broken := *f
		broken.Products = slices.Clone(f.Products)
		broken.Products[0].Variants = []catalogfile.Variant{{Key: "unit", Name: "Unidad"}}
		_, err := db.Store.ImportCatalog(t.Context(), &broken, importOptions(&broken, "Sin unit"))
		if err == nil || !strings.Contains(err.Error(), "taco/unit") {
			t.Fatalf("err = %v, se esperaba un error que nombre la presentación taco/unit", err)
		}
	})
}
