package httpapi

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/bayalad7/umami/backend/internal/catalog/catalogfile"
	"github.com/bayalad7/umami/backend/internal/store"
	"github.com/bayalad7/umami/backend/internal/store/storetest"
)

// maxPublicMenu es lo más que puede tardar el menú público con el menú de El Machín (prompt de la 1.3.2).
const maxPublicMenu = 100 * time.Millisecond

// elMachinMenu carga el menú de El Machín (16 productos, 77 reglas) en una base desechable y devuelve un router con las
// rutas del menú y la ruta del menú público de su sucursal.
//
// testing.TB es la interfaz que cumplen *testing.T y *testing.B: así la misma función sirve a la prueba y al benchmark.
func elMachinMenu(tb testing.TB) (http.Handler, string) {
	tb.Helper()
	db := storetest.New(tb)
	f, err := catalogfile.Read(filepath.Join("..", "..", "..", "contracts", "examples", "pricing", "el-machin", "catalog.json"))
	if err != nil {
		tb.Fatal(err)
	}
	report, err := db.Store.ImportCatalog(tb.Context(), f, store.ImportOptions{CompanyName: "Mariscos (ficticia)",
		Timezone: "America/Mexico_City", BusinessDayStartsAt: 5 * time.Hour,
		Branches: []store.ImportBranch{{Name: "Matriz", FolioPrefix: "MACH"}}})
	if err != nil {
		tb.Fatal(err)
	}
	router := NewRouter(Deps{Version: "test", Logger: discardLogger(), Menu: db.Store, Now: menuNow})
	return router, "/v1/branches/" + report.Branches[""].String() + "/menu"
}

// TestPublicMenuAnswersInUnder100ms es el criterio de la 1.3.2: con el menú de El Machín y PostgreSQL real, la mediana
// de 25 peticiones al menú público tarda menos de 100 ms. Se mide la mediana (no el máximo) para que una pausa del
// recolector de basura o de la máquina no haga fallar la prueba por una sola petición.
func TestPublicMenuAnswersInUnder100ms(t *testing.T) {
	router, path := elMachinMenu(t)
	durations := make([]time.Duration, 0, 25)
	for range 25 { // range sobre un entero (Go 1.22): repite 25 veces.
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		start := time.Now()
		router.ServeHTTP(rec, req)
		durations = append(durations, time.Since(start))
		if rec.Code != http.StatusOK {
			t.Fatalf("menú de El Machín: %d %s", rec.Code, rec.Body)
		}
	}
	slices.Sort(durations)
	median := durations[len(durations)/2]
	t.Logf("menú público de El Machín: mediana %v, la más lenta %v", median, durations[len(durations)-1])
	if median > maxPublicMenu {
		t.Errorf("el menú público tarda %v (mediana); el máximo es %v", median, maxPublicMenu)
	}
}

// BenchmarkPublicMenu mide el menú público de El Machín: go test ./internal/httpapi -run '^$' -bench PublicMenu (con
// UMAMI_TEST_DATABASE_URL). b.Loop (Go 1.24) repite el cuerpo las veces necesarias para una medida estable y deja fuera
// del tiempo lo que se hizo antes del ciclo (cargar el menú).
func BenchmarkPublicMenu(b *testing.B) {
	router, path := elMachinMenu(b)
	for b.Loop() {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			b.Fatalf("menú: %d", rec.Code)
		}
	}
}
