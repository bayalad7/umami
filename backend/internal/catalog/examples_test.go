// Pruebas contra los casos compartidos de contracts/examples/pricing/: los mismos que pasa la calculadora de
// referencia (price-calculator.mjs) y que pasará la vista previa de las apps (1.3.3). Si Go da otra cosa en un solo
// caso, el precio del servidor y el de la pantalla no coincidirían.
package catalog

import (
	"encoding/json" // Leer catálogos y casos.
	"errors"        // errors.As para leer el *Error.
	"os"            // Leer archivos.
	"path/filepath" // Unir rutas y buscar archivos.
	"slices"        // slices.Equal.
	"strings"       // strings.HasSuffix.
	"testing"       // Pruebas de Go.
	"uuid"          // Ids.
)

// examplesDir es la carpeta de los casos, vista desde backend/internal/catalog (donde go test corre este paquete).
const examplesDir = "../../../contracts/examples/pricing"

// jsonCatalog es la forma de un catalog.json. Las etiquetas `json:"…"` dicen qué llave del JSON va en cada campo.
type jsonCatalog struct {
	Branches map[string]struct {
		PriceOverrides   map[string]int64 `json:"price_overrides"`
		DisabledProducts []string         `json:"disabled_products"`
	} `json:"branches"`
	Products []struct {
		Key      string `json:"key"`
		Name     string `json:"name"`
		Variants []struct {
			Key  string `json:"key"`
			Name string `json:"name"`
		} `json:"variants"`
		OptionGroups []struct {
			Key               string   `json:"key"`
			Name              string   `json:"name"`
			Min               int      `json:"min"`
			Max               int      `json:"max"`
			Default           *string  `json:"default"` // Puntero: nil si en el JSON es null.
			AppliesToVariants []string `json:"applies_to_variants"`
			AllowRepeats      bool     `json:"allow_repeats"`
			Options           []struct {
				Key             string `json:"key"`
				Name            string `json:"name"`
				PriceDeltaCents int64  `json:"price_delta_cents"`
			} `json:"options"`
		} `json:"option_groups"`
		PriceRules []struct {
			Key        string  `json:"key"`
			Variant    *string `json:"variant"`
			PriceCents int64   `json:"price_cents"`
			When       []struct {
				Group        string  `json:"group"`
				Includes     *string `json:"includes"`
				Count        *int    `json:"count"`
				CountAtLeast *int    `json:"count_at_least"`
			} `json:"when"`
		} `json:"price_rules"`
	} `json:"products"`
}

// example es un catálogo de ejemplo convertido a Menu, con las tablas para traducir entre las llaves del JSON
// («ceviche», «seafood») y los ids de Go.
type example struct {
	menu Menu
	// ids da el id de una llave; las llaves llevan un prefijo para no confundir, por ejemplo, la opción «pastor»
	// del taco con la del combo: "p:taco", "v:taco/unit", "g:taco/protein", "o:taco/protein/pastor", "r:<regla>",
	// "b:norte".
	ids map[string]uuid.UUID
	// keys es la tabla al revés: de un id a su llave sin prefijo (para comparar con lo esperado).
	keys map[uuid.UUID]string
}

// id devuelve el id de una llave y, si no existe, crea uno nuevo. Así una llave desconocida en un caso («langosta»)
// también tiene id, y el error que dé Go se puede traducir de vuelta a «langosta».
func (e *example) id(key string) uuid.UUID {
	if id, ok := e.ids[key]; ok {
		return id
	}
	id := uuid.NewV7()
	e.ids[key] = id
	// La llave sin el prefijo de tipo («o:ceviche/seafood/langosta» → «langosta»): la última parte después de «/».
	plain := key[strings.Index(key, ":")+1:]
	if i := strings.LastIndex(plain, "/"); i >= 0 && !strings.HasPrefix(key, "r:") {
		plain = plain[i+1:]
	}
	e.keys[id] = plain
	return id
}

// loadExample lee un catalog.json y lo convierte en un Menu.
func loadExample(t *testing.T, dir string) *example {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, "catalog.json"))
	if err != nil {
		t.Fatal(err)
	}
	var jc jsonCatalog
	if err := json.Unmarshal(raw, &jc); err != nil {
		t.Fatal(err)
	}
	e := &example{ids: map[string]uuid.UUID{}, keys: map[uuid.UUID]string{}}
	for _, jp := range jc.Products {
		p := Product{ID: e.id("p:" + jp.Key), Name: jp.Name, Active: true}
		for _, jv := range jp.Variants {
			p.Variants = append(p.Variants, Variant{ID: e.id("v:" + jp.Key + "/" + jv.Key), Name: jv.Name})
		}
		for _, jg := range jp.OptionGroups {
			gk := jp.Key + "/" + jg.Key
			g := OptionGroup{ID: e.id("g:" + gk), Name: jg.Name, Min: jg.Min, Max: jg.Max, AllowRepeats: jg.AllowRepeats}
			for _, jo := range jg.Options {
				g.Options = append(g.Options, Option{ID: e.id("o:" + gk + "/" + jo.Key), Name: jo.Name, PriceDeltaCents: jo.PriceDeltaCents})
			}
			if jg.Default != nil {
				g.DefaultOptionID = e.id("o:" + gk + "/" + *jg.Default)
			}
			for _, vk := range jg.AppliesToVariants {
				g.AppliesTo = append(g.AppliesTo, e.id("v:"+jp.Key+"/"+vk))
			}
			p.Groups = append(p.Groups, g)
		}
		for _, jr := range jp.PriceRules {
			r := PriceRule{ID: e.id("r:" + jr.Key), PriceCents: jr.PriceCents}
			if jr.Variant != nil {
				r.VariantID = e.id("v:" + jp.Key + "/" + *jr.Variant)
			}
			for _, jw := range jr.When {
				c := Condition{GroupID: e.id("g:" + jp.Key + "/" + jw.Group)}
				switch {
				case jw.Includes != nil:
					c.Kind, c.OptionID = Includes, e.id("o:"+jp.Key+"/"+jw.Group+"/"+*jw.Includes)
				case jw.Count != nil:
					c.Kind, c.N = Count, *jw.Count
				case jw.CountAtLeast != nil:
					c.Kind, c.N = CountAtLeast, *jw.CountAtLeast
				default:
					t.Fatalf("condición sin tipo en %s", jr.Key)
				}
				r.Conditions = append(r.Conditions, c)
			}
			p.Rules = append(p.Rules, r)
		}
		e.menu.Products = append(e.menu.Products, p)
	}
	e.menu.Branches = map[uuid.UUID]BranchAdjustments{}
	for bk, jb := range jc.Branches {
		adj := BranchAdjustments{DisabledProducts: map[uuid.UUID]bool{}, PriceOverrides: map[uuid.UUID]int64{}}
		for rk, cents := range jb.PriceOverrides {
			adj.PriceOverrides[e.id("r:"+rk)] = cents
		}
		for _, pk := range jb.DisabledProducts {
			adj.DisabledProducts[e.id("p:"+pk)] = true
		}
		e.menu.Branches[e.id("b:"+bk)] = adj
	}
	return e
}

// jsonCase es un caso de precio o de opciones ofrecidas. Expected se lee como JSON crudo (json.RawMessage) porque su
// forma depende del tipo de archivo y de si se espera un error.
type jsonCase struct {
	ID    string `json:"id"`
	Input struct {
		Product  string              `json:"product"`
		Branch   *string             `json:"branch"`
		Variant  *string             `json:"variant"`
		Options  map[string][]string `json:"options"`
		Quantity *json.Number        `json:"quantity"` // json.Number: el número tal cual, para detectar «1.5».
	} `json:"input"`
	Expected json.RawMessage `json:"expected"`
}

// jsonError es la forma de un error esperado: el código y, si viene, el grupo y la opción.
type jsonError struct {
	Error *struct {
		Code   string `json:"code"`
		Group  string `json:"group"`
		Option string `json:"option"`
	} `json:"error"`
}

// request convierte la entrada de un caso en un QuoteRequest. Si la cantidad no es un entero, devuelve el error de
// QuantityFromJSON (así lo hará la API al leer la petición).
func (e *example) request(c jsonCase) (QuoteRequest, error) {
	req := QuoteRequest{ProductID: e.id("p:" + c.Input.Product), Quantity: 1, Selections: map[uuid.UUID][]uuid.UUID{}}
	if c.Input.Branch != nil {
		req.BranchID = e.id("b:" + *c.Input.Branch)
	}
	if c.Input.Variant != nil {
		req.VariantID = e.id("v:" + c.Input.Product + "/" + *c.Input.Variant)
	}
	for gk, options := range c.Input.Options {
		gid := e.id("g:" + c.Input.Product + "/" + gk)
		for _, ok := range options {
			req.Selections[gid] = append(req.Selections[gid], e.id("o:"+c.Input.Product+"/"+gk+"/"+ok))
		}
	}
	if c.Input.Quantity != nil {
		q, err := QuantityFromJSON(*c.Input.Quantity)
		if err != nil {
			return req, err
		}
		req.Quantity = q
	}
	return req, nil
}

// checkError compara un error de Go con el error esperado del caso (código, grupo y opción).
func (e *example) checkError(t *testing.T, got error, want jsonError) {
	t.Helper()
	var perr *Error
	if !errors.As(got, &perr) {
		t.Fatalf("se esperaba el error %s y se obtuvo %v", want.Error.Code, got)
	}
	if string(perr.Code) != want.Error.Code {
		t.Fatalf("código = %s, se esperaba %s", perr.Code, want.Error.Code)
	}
	if want.Error.Group != "" && e.keys[perr.GroupID] != want.Error.Group {
		t.Errorf("grupo = %q, se esperaba %q", e.keys[perr.GroupID], want.Error.Group)
	}
	if want.Error.Option != "" && e.keys[perr.OptionID] != want.Error.Option {
		t.Errorf("opción = %q, se esperaba %q", e.keys[perr.OptionID], want.Error.Option)
	}
}

// TestSharedPricingCases corre todos los casos de todos los negocios de ejemplo (El Machín y la taquería): precio de
// un artículo y opciones que se ofrecen. Cada caso es una subprueba con el id del caso: si falla uno, se ve cuál.
func TestSharedPricingCases(t *testing.T) {
	dirs, err := filepath.Glob(filepath.Join(examplesDir, "*", "catalog.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(dirs) < 2 {
		t.Fatalf("se esperaban al menos dos negocios de ejemplo y hay %d", len(dirs))
	}
	total := 0
	for _, catalogPath := range dirs {
		dir := filepath.Dir(catalogPath)
		business := filepath.Base(dir)
		files, err := filepath.Glob(filepath.Join(dir, "*.json"))
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range files {
			if filepath.Base(file) == "catalog.json" {
				continue
			}
			raw, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			var doc struct {
				Kind  string     `json:"kind"`
				Cases []jsonCase `json:"cases"`
			}
			if err := json.Unmarshal(raw, &doc); err != nil {
				t.Fatalf("%s: %v", file, err)
			}
			for _, c := range doc.Cases {
				total++
				name := business + "/" + strings.TrimSuffix(filepath.Base(file), ".json") + "/" + c.ID
				t.Run(name, func(t *testing.T) {
					// Un catálogo nuevo por caso: los ids de llaves desconocidas de un caso no afectan a otro.
					e := loadExample(t, dir)
					switch doc.Kind {
					case "price":
						e.runPriceCase(t, c)
					case "offered_options":
						e.runOfferedCase(t, c)
					default:
						t.Fatalf("tipo de archivo desconocido %q", doc.Kind)
					}
				})
			}
		}
	}
	if total < 70 {
		t.Errorf("se corrieron %d casos; se esperaban al menos 70 (¿cambió la carpeta de ejemplos?)", total)
	}
}

func (e *example) runPriceCase(t *testing.T, c jsonCase) {
	var want struct {
		jsonError
		UnitPriceCents int64  `json:"unit_price_cents"`
		LineTotalCents int64  `json:"line_total_cents"`
		MatchedRule    string `json:"matched_rule"`
	}
	if err := json.Unmarshal(c.Expected, &want); err != nil {
		t.Fatal(err)
	}
	req, err := e.request(c)
	var got Quote
	if err == nil {
		got, err = e.menu.Quote(req)
	}
	if want.Error != nil {
		e.checkError(t, err, want.jsonError)
		return
	}
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if got.UnitPriceCents != want.UnitPriceCents || got.LineTotalCents != want.LineTotalCents {
		t.Errorf("precio = %d (línea %d), se esperaba %d (línea %d)", got.UnitPriceCents, got.LineTotalCents, want.UnitPriceCents, want.LineTotalCents)
	}
	if e.keys[got.RuleID] != want.MatchedRule {
		t.Errorf("regla = %q, se esperaba %q", e.keys[got.RuleID], want.MatchedRule)
	}
}

func (e *example) runOfferedCase(t *testing.T, c jsonCase) {
	var want struct {
		jsonError
		Offered  map[string][]string `json:"offered"`
		Complete bool                `json:"complete"`
	}
	if err := json.Unmarshal(c.Expected, &want); err != nil {
		t.Fatal(err)
	}
	req, err := e.request(c)
	var got Offered
	if err == nil {
		got, err = e.menu.OfferedOptions(req)
	}
	if want.Error != nil {
		e.checkError(t, err, want.jsonError)
		return
	}
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if got.Complete != want.Complete {
		t.Errorf("complete = %v, se esperaba %v", got.Complete, want.Complete)
	}
	if len(got.Options) != len(want.Offered) {
		t.Errorf("se ofrecen %d grupos, se esperaban %d", len(got.Options), len(want.Offered))
	}
	for gid, ids := range got.Options {
		var names []string
		for _, id := range ids {
			names = append(names, e.keys[id])
		}
		wantNames := want.Offered[e.keys[gid]]
		// slices.Equal con dos listas vacías (una nil y otra con largo 0) da verdadero.
		if !slices.Equal(names, wantNames) {
			t.Errorf("grupo %s: se ofrecen %v, se esperaba %v", e.keys[gid], names, wantNames)
		}
	}
}
