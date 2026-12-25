// Package catalogfile lee el formato de los catálogos y los casos de contracts/examples/pricing/ (catalog.json y los
// archivos de casos) y los convierte a los tipos de catalog.
//
// Cómo funciona: Read lee un catalog.json; File.Menu lo arma como un catalog.Menu; ReadCases lee los casos de un negocio
// y Check corre uno contra un menú. Las llaves de texto del JSON («ceviche», «seafood») se traducen a ids con Keys.
//
// Por qué así: lo usan tres lugares que tienen que leer lo mismo de la misma forma: la semilla (cmd/seed, que carga un
// catálogo en la base), las pruebas de catalog (que cotizan el menú armado en memoria) y las de store (que cotizan el
// menú cargado de la base). Si cada uno leyera el JSON a su manera, podrían no estar probando lo mismo.
package catalogfile

import (
	"encoding/json" // Leer el JSON.
	"errors"        // errors.As para leer el *catalog.Error.
	"fmt"           // Mensajes de error con contexto.
	"os"            // os.ReadFile.
	"path/filepath" // Rutas y búsqueda de archivos.
	"slices"        // slices.Equal.
	"strings"       // Partir las llaves.
	"uuid"          // Ids.

	"github.com/bayalad7/umami/backend/internal/catalog"
)

// File es un catalog.json. Las etiquetas `json:"…"` dicen qué llave del JSON va en cada campo.
type File struct {
	Catalog          string            `json:"catalog"`
	Description      string            `json:"description"`
	Currency         string            `json:"currency"`
	PricesIncludeTax bool              `json:"prices_include_tax"`
	TaxRateBps       int64             `json:"tax_rate_bps"`
	Branches         map[string]Branch `json:"branches"`
	Products         []Product         `json:"products"`
}

// Branch son los ajustes de una sucursal en el catálogo: precios propios por llave de regla y productos que no vende.
// SoldOutProducts y SoldOutOptions son lo agotado del día en los casos de ejemplo (P-058); la importación no los guarda
// (lo agotado es operación del día, no menú).
type Branch struct {
	PriceOverrides   map[string]int64 `json:"price_overrides"`
	DisabledProducts []string         `json:"disabled_products"`
	SoldOutProducts  []string         `json:"sold_out_products"`
	// SoldOutOptions: producto → grupo → opciones agotadas.
	SoldOutOptions map[string]map[string][]string `json:"sold_out_options"`
}

// Product es un producto del catálogo.
type Product struct {
	Key          string    `json:"key"`
	Name         string    `json:"name"`
	Category     string    `json:"category"`
	Station      string    `json:"station"` // cold, hot o bar.
	Variants     []Variant `json:"variants"`
	OptionGroups []Group   `json:"option_groups"`
	PriceRules   []Rule    `json:"price_rules"`
}

// Variant es una presentación; Unit es size, piece o unit (variants.unit del modelo).
type Variant struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	Unit string `json:"unit"`
}

// Group es una pregunta del producto. Default es un puntero: nil si en el JSON es null.
type Group struct {
	Key               string   `json:"key"`
	Name              string   `json:"name"`
	Min               int      `json:"min"`
	Max               int      `json:"max"`
	Default           *string  `json:"default"`
	AppliesToVariants []string `json:"applies_to_variants"`
	AllowRepeats      bool     `json:"allow_repeats"`
	Options           []Option `json:"options"`
}

// Option es una respuesta de un grupo.
type Option struct {
	Key             string `json:"key"`
	Name            string `json:"name"`
	PriceDeltaCents int64  `json:"price_delta_cents"`
}

// Rule es una regla de precio; Variant nil = cualquier presentación.
type Rule struct {
	Key        string      `json:"key"`
	Variant    *string     `json:"variant"`
	PriceCents int64       `json:"price_cents"`
	When       []Condition `json:"when"`
}

// Condition es una condición de regla: trae exactamente uno de Includes, Count o CountAtLeast.
type Condition struct {
	Group        string  `json:"group"`
	Includes     *string `json:"includes"`
	Count        *int    `json:"count"`
	CountAtLeast *int    `json:"count_at_least"`
}

// Read lee y decodifica un catalog.json.
func Read(path string) (*File, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("catalogfile: %w", err)
	}
	var f File
	if err := json.Unmarshal(raw, &f); err != nil {
		return nil, fmt.Errorf("catalogfile: %s no es un catálogo válido: %w", path, err)
	}
	return &f, nil
}

// Las llaves de Keys llevan un prefijo por tipo, para no confundir, por ejemplo, la opción «pastor» del taco con la del
// combo. Estas funciones arman cada una.

// CategoryKey es la llave de una sección, por su nombre: "c:Tacos".
func CategoryKey(name string) string { return "c:" + name }

// ProductKey es la llave de un producto: "p:ceviche".
func ProductKey(product string) string { return "p:" + product }

// VariantKey es la llave de una presentación: "v:ceviche/liter".
func VariantKey(product, variant string) string { return "v:" + product + "/" + variant }

// GroupKey es la llave de un grupo: "g:ceviche/seafood".
func GroupKey(product, group string) string { return "g:" + product + "/" + group }

// OptionKey es la llave de una opción: "o:ceviche/seafood/pescado".
func OptionKey(product, group, option string) string {
	return "o:" + product + "/" + group + "/" + option
}

// RuleKey es la llave de una regla: "r:" más la llave de la regla en el JSON.
func RuleKey(rule string) string { return "r:" + rule }

// BranchKey es la llave de una sucursal: "b:norte".
func BranchKey(branch string) string { return "b:" + branch }

// Keys traduce entre las llaves de texto de un catálogo y los ids de Go (los que genera Menu, o los de la base si
// alguien los registra con Set).
type Keys struct {
	ids  map[string]uuid.UUID
	keys map[uuid.UUID]string
}

// NewKeys crea una tabla de llaves vacía.
func NewKeys() *Keys {
	return &Keys{ids: map[string]uuid.UUID{}, keys: map[uuid.UUID]string{}}
}

// ID devuelve el id de una llave y, si no existe, crea uno nuevo. Así una llave que no está en el catálogo («langosta»
// en un caso de error) también tiene id, y el error que devuelva catalog se puede traducir de vuelta a «langosta».
func (k *Keys) ID(key string) uuid.UUID {
	if id, ok := k.ids[key]; ok {
		return id
	}
	id := uuid.NewV7()
	k.Set(key, id)
	return id
}

// Set registra el id de una llave (por ejemplo, el que le dio la base de datos al guardarla).
func (k *Keys) Set(key string, id uuid.UUID) {
	k.ids[key] = id
	k.keys[id] = plain(key)
}

// Key devuelve la llave de un id tal como la escriben los casos: «pescado» para una opción, «seafood» para un grupo y
// la llave completa para una regla. "" si el id no se conoce.
func (k *Keys) Key(id uuid.UUID) string { return k.keys[id] }

// plain quita el prefijo de tipo y, salvo en las reglas, se queda con la última parte de la llave.
func plain(key string) string {
	kind, rest, _ := strings.Cut(key, ":")
	if kind == "r" {
		return rest
	}
	if i := strings.LastIndex(rest, "/"); i >= 0 {
		return rest[i+1:]
	}
	return rest
}

// Menu arma el catálogo como un catalog.Menu, con ids nuevos registrados en keys. Todos los productos quedan activos
// y cada sucursal del archivo, con sus ajustes. Las secciones salen del campo «category» de cada producto, en el orden
// en que aparecen por primera vez.
func (f *File) Menu(keys *Keys) catalog.Menu {
	menu := catalog.Menu{Branches: map[uuid.UUID]catalog.BranchAdjustments{}}
	for i, jp := range f.Products {
		cid := keys.ID(CategoryKey(jp.Category))
		if !slices.ContainsFunc(menu.Categories, func(c catalog.Category) bool { return c.ID == cid }) {
			menu.Categories = append(menu.Categories, catalog.Category{ID: cid, Name: jp.Category})
		}
		p := catalog.Product{ID: keys.ID(ProductKey(jp.Key)), Name: jp.Name, Active: true, CategoryID: cid, Sort: i}
		for _, jv := range jp.Variants {
			p.Variants = append(p.Variants, catalog.Variant{ID: keys.ID(VariantKey(jp.Key, jv.Key)), Name: jv.Name, Unit: jv.Unit})
		}
		for _, jg := range jp.OptionGroups {
			g := catalog.OptionGroup{ID: keys.ID(GroupKey(jp.Key, jg.Key)), Name: jg.Name, Min: jg.Min, Max: jg.Max, AllowRepeats: jg.AllowRepeats}
			for _, jo := range jg.Options {
				g.Options = append(g.Options, catalog.Option{ID: keys.ID(OptionKey(jp.Key, jg.Key, jo.Key)), Name: jo.Name, PriceDeltaCents: jo.PriceDeltaCents})
			}
			if jg.Default != nil {
				g.DefaultOptionID = keys.ID(OptionKey(jp.Key, jg.Key, *jg.Default))
			}
			for _, vk := range jg.AppliesToVariants {
				g.AppliesTo = append(g.AppliesTo, keys.ID(VariantKey(jp.Key, vk)))
			}
			p.Groups = append(p.Groups, g)
		}
		for _, jr := range jp.PriceRules {
			r := catalog.PriceRule{ID: keys.ID(RuleKey(jr.Key)), PriceCents: jr.PriceCents}
			if jr.Variant != nil {
				r.VariantID = keys.ID(VariantKey(jp.Key, *jr.Variant))
			}
			for _, jw := range jr.When {
				r.Conditions = append(r.Conditions, jw.condition(jp.Key, keys))
			}
			p.Rules = append(p.Rules, r)
		}
		menu.Products = append(menu.Products, p)
	}
	for bk, jb := range f.Branches {
		menu.Branches[keys.ID(BranchKey(bk))] = jb.Adjustments(keys)
	}
	return menu
}

// condition convierte una condición del JSON en una de catalog. Una condición sin ninguno de los tres tipos queda con
// un tipo vacío, que catalog.Validate reporta como CONDITION_INVALID.
func (c Condition) condition(product string, keys *Keys) catalog.Condition {
	out := catalog.Condition{GroupID: keys.ID(GroupKey(product, c.Group))}
	switch {
	case c.Includes != nil:
		out.Kind, out.OptionID = catalog.Includes, keys.ID(OptionKey(product, c.Group, *c.Includes))
	case c.Count != nil:
		out.Kind, out.N = catalog.Count, *c.Count
	case c.CountAtLeast != nil:
		out.Kind, out.N = catalog.CountAtLeast, *c.CountAtLeast
	}
	return out
}

// Kind devuelve el tipo de la condición como lo guarda la base (includes, count o count_at_least) y su número o
// llave de opción. ok es falso si la condición no trae ningún tipo.
func (c Condition) Kind() (kind catalog.ConditionKind, n int, option string, ok bool) {
	switch {
	case c.Includes != nil:
		return catalog.Includes, 0, *c.Includes, true
	case c.Count != nil:
		return catalog.Count, *c.Count, "", true
	case c.CountAtLeast != nil:
		return catalog.CountAtLeast, *c.CountAtLeast, "", true
	}
	return "", 0, "", false
}

// Adjustments convierte los ajustes de una sucursal del JSON en los de catalog.
func (b Branch) Adjustments(keys *Keys) catalog.BranchAdjustments {
	adj := catalog.BranchAdjustments{DisabledProducts: map[uuid.UUID]bool{}, PriceOverrides: map[uuid.UUID]int64{}}
	for rk, cents := range b.PriceOverrides {
		adj.PriceOverrides[keys.ID(RuleKey(rk))] = cents
	}
	for _, pk := range b.DisabledProducts {
		adj.DisabledProducts[keys.ID(ProductKey(pk))] = true
	}
	adj.SoldOutProducts, adj.SoldOutOptions = b.SoldOut(keys)
	return adj
}

// SoldOut convierte lo agotado de la sucursal en los mapas de catalog.BranchAdjustments.
func (b Branch) SoldOut(keys *Keys) (products, options map[uuid.UUID]bool) {
	products, options = map[uuid.UUID]bool{}, map[uuid.UUID]bool{}
	for _, pk := range b.SoldOutProducts {
		products[keys.ID(ProductKey(pk))] = true
	}
	for pk, groups := range b.SoldOutOptions {
		for gk, opts := range groups {
			for _, ok := range opts {
				options[keys.ID(OptionKey(pk, gk, ok))] = true
			}
		}
	}
	return products, options
}

// CaseFile es un archivo de casos de un negocio: precio de un artículo ("price") u opciones ofrecidas
// ("offered_options").
type CaseFile struct {
	Name  string // El nombre del archivo sin «.json» («aguachile»).
	Kind  string `json:"kind"`
	Cases []Case `json:"cases"`
}

// Case es un caso. Expected se guarda como JSON crudo porque su forma depende del tipo de archivo y de si se espera un
// error.
type Case struct {
	ID    string `json:"id"`
	Input struct {
		Product  string              `json:"product"`
		Branch   *string             `json:"branch"`
		Variant  *string             `json:"variant"`
		Options  map[string][]string `json:"options"`
		Quantity *json.Number        `json:"quantity"` // El número tal cual, para detectar «1.5».
	} `json:"input"`
	Expected json.RawMessage `json:"expected"`
}

// ReadCases lee todos los archivos de casos de la carpeta de un negocio (todos los .json menos catalog.json), en
// orden alfabético.
func ReadCases(dir string) ([]CaseFile, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	var out []CaseFile
	for _, path := range files {
		if filepath.Base(path) == "catalog.json" {
			continue
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("catalogfile: %w", err)
		}
		var cf CaseFile
		if err := json.Unmarshal(raw, &cf); err != nil {
			return nil, fmt.Errorf("catalogfile: %s: %w", path, err)
		}
		cf.Name = strings.TrimSuffix(filepath.Base(path), ".json")
		out = append(out, cf)
	}
	return out, nil
}

// Request convierte la entrada de un caso en un catalog.QuoteRequest. Si la cantidad no es válida («1.5», 1000),
// devuelve el error de catalog.QuantityFromJSON, como lo hará la API al leer la petición.
func (c Case) Request(keys *Keys) (catalog.QuoteRequest, error) {
	in := c.Input
	req := catalog.QuoteRequest{ProductID: keys.ID(ProductKey(in.Product)), Quantity: 1, Selections: map[uuid.UUID][]uuid.UUID{}}
	if in.Branch != nil {
		req.BranchID = keys.ID(BranchKey(*in.Branch))
	}
	if in.Variant != nil {
		req.VariantID = keys.ID(VariantKey(in.Product, *in.Variant))
	}
	for gk, options := range in.Options {
		gid := keys.ID(GroupKey(in.Product, gk))
		for _, ok := range options {
			req.Selections[gid] = append(req.Selections[gid], keys.ID(OptionKey(in.Product, gk, ok)))
		}
	}
	if in.Quantity != nil {
		q, err := catalog.QuantityFromJSON(*in.Quantity)
		if err != nil {
			return req, err
		}
		req.Quantity = q
	}
	return req, nil
}

// expectedError es la forma de un error esperado: el código y, si vienen, el grupo y la opción.
type expectedError struct {
	Error *struct {
		Code   string `json:"code"`
		Group  string `json:"group"`
		Option string `json:"option"`
	} `json:"error"`
}

// Check corre un caso de un archivo del tipo kind contra el menú y devuelve nil si da exactamente lo esperado, o un
// error que dice la diferencia.
func Check(kind string, c Case, menu catalog.Menu, keys *Keys) error {
	switch kind {
	case "price":
		return checkPrice(c, menu, keys)
	case "offered_options":
		return checkOffered(c, menu, keys)
	case "from_price":
		return checkFromPrice(c, menu, keys)
	}
	return fmt.Errorf("tipo de archivo de casos desconocido %q", kind)
}

// checkPrice corre un caso de precio: el precio unitario, el total de la línea y la regla aplicada, o el error esperado.
func checkPrice(c Case, menu catalog.Menu, keys *Keys) error {
	var want struct {
		expectedError
		UnitPriceCents int64  `json:"unit_price_cents"`
		LineTotalCents int64  `json:"line_total_cents"`
		MatchedRule    string `json:"matched_rule"`
	}
	if err := json.Unmarshal(c.Expected, &want); err != nil {
		return err
	}
	req, err := c.Request(keys)
	var got catalog.Quote
	if err == nil {
		got, err = menu.Quote(req)
	}
	if want.Error != nil {
		return checkError(err, want.expectedError, keys)
	}
	if err != nil {
		return fmt.Errorf("error inesperado: %w", err)
	}
	if got.UnitPriceCents != want.UnitPriceCents || got.LineTotalCents != want.LineTotalCents {
		return fmt.Errorf("precio = %d (línea %d), se esperaba %d (línea %d)", got.UnitPriceCents, got.LineTotalCents, want.UnitPriceCents, want.LineTotalCents)
	}
	if keys.Key(got.RuleID) != want.MatchedRule {
		return fmt.Errorf("regla = %q, se esperaba %q", keys.Key(got.RuleID), want.MatchedRule)
	}
	return nil
}

// checkOffered corre un caso de opciones ofrecidas: las opciones de cada grupo y si lo elegido ya tiene precio, o el
// error esperado.
func checkOffered(c Case, menu catalog.Menu, keys *Keys) error {
	var want struct {
		expectedError
		Offered  map[string][]string `json:"offered"`
		Complete bool                `json:"complete"`
	}
	if err := json.Unmarshal(c.Expected, &want); err != nil {
		return err
	}
	req, err := c.Request(keys)
	var got catalog.Offered
	if err == nil {
		got, err = menu.OfferedOptions(req)
	}
	if want.Error != nil {
		return checkError(err, want.expectedError, keys)
	}
	if err != nil {
		return fmt.Errorf("error inesperado: %w", err)
	}
	if got.Complete != want.Complete {
		return fmt.Errorf("complete = %v, se esperaba %v", got.Complete, want.Complete)
	}
	if len(got.Options) != len(want.Offered) {
		return fmt.Errorf("se ofrecen %d grupos, se esperaban %d", len(got.Options), len(want.Offered))
	}
	for gid, ids := range got.Options {
		var names []string
		for _, id := range ids {
			names = append(names, keys.Key(id))
		}
		if wantNames := want.Offered[keys.Key(gid)]; !slices.Equal(names, wantNames) {
			return fmt.Errorf("grupo %s: se ofrecen %v, se esperaba %v", keys.Key(gid), names, wantNames)
		}
	}
	return nil
}

// checkFromPrice corre un caso del «precio desde» (ADR-0029): el precio de uno más bajo (nulo si no hay), si hoy no se
// puede pedir (`sold_out`, que en el menú público sale de Menu.SoldOut) o el error esperado.
func checkFromPrice(c Case, menu catalog.Menu, keys *Keys) error {
	var want struct {
		expectedError
		// Un puntero distingue «null» (nil: sin precio desde) de un número.
		FromPriceCents *int64 `json:"from_price_cents"`
		// SoldOut: hoy no se puede pedir (el producto está agotado o lo agotado no deja ninguna combinación con precio).
		SoldOut bool `json:"sold_out"`
	}
	if err := json.Unmarshal(c.Expected, &want); err != nil {
		return err
	}
	req, err := c.Request(keys)
	var cents int64
	var ok bool
	if err == nil {
		cents, ok, err = menu.FromPrice(req.BranchID, req.ProductID)
	}
	if want.Error != nil {
		return checkError(err, want.expectedError, keys)
	}
	if err != nil {
		return fmt.Errorf("error inesperado: %w", err)
	}
	switch {
	case want.FromPriceCents == nil && ok:
		return fmt.Errorf("precio desde = %d, se esperaba null", cents)
	case want.FromPriceCents != nil && !ok:
		return fmt.Errorf("precio desde = null, se esperaba %d", *want.FromPriceCents)
	case want.FromPriceCents != nil && cents != *want.FromPriceCents:
		return fmt.Errorf("precio desde = %d, se esperaba %d", cents, *want.FromPriceCents)
	}
	// Lo mismo que el menú público pone en sold_out (httpapi, publicMenu).
	if got := menu.SoldOut(req.BranchID, req.ProductID); got != want.SoldOut {
		return fmt.Errorf("sold_out = %v, se esperaba %v", got, want.SoldOut)
	}
	return nil
}

// checkError compara un error de catalog con el esperado: código, grupo y opción.
func checkError(got error, want expectedError, keys *Keys) error {
	var perr *catalog.Error
	if !errors.As(got, &perr) {
		return fmt.Errorf("se esperaba el error %s y se obtuvo %v", want.Error.Code, got)
	}
	if string(perr.Code) != want.Error.Code {
		return fmt.Errorf("código = %s, se esperaba %s", perr.Code, want.Error.Code)
	}
	if want.Error.Group != "" && keys.Key(perr.GroupID) != want.Error.Group {
		return fmt.Errorf("grupo = %q, se esperaba %q", keys.Key(perr.GroupID), want.Error.Group)
	}
	if want.Error.Option != "" && keys.Key(perr.OptionID) != want.Error.Option {
		return fmt.Errorf("opción = %q, se esperaba %q", keys.Key(perr.OptionID), want.Error.Option)
	}
	return nil
}
