package store_test

import (
	"errors" // errors.Is y errors.As.
	"sync"   // WaitGroup: dos guardados a la vez.
	"testing"

	"uuid"

	"github.com/bayalad7/umami/backend/internal/catalog"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
	"github.com/bayalad7/umami/backend/internal/store/storetest"
)

// ruleByID busca una regla de un producto por id (nil si no está).
func ruleByID(p catalog.Product, id uuid.UUID) *catalog.PriceRule {
	for i := range p.Rules {
		if p.Rules[i].ID == id {
			return &p.Rules[i]
		}
	}
	return nil
}

// fieldConflict devuelve el *catalog.FieldConflictError de err, o nil.
func fieldConflict(err error) *catalog.FieldConflictError {
	var fc *catalog.FieldConflictError
	if errors.As(err, &fc) {
		return fc
	}
	return nil
}

// TestSaveProductKeepsReplacesAndVersions recorre el guardado de un producto completo contra PostgreSQL real (CU-022):
// subir el precio del pescado conserva la regla; cambiar las condiciones del pulpo crea una regla nueva que se lleva su
// precio propio de la sucursal; cada guardado deja una versión umami.menu/1; un If-Match viejo es EDIT_CONFLICT; un
// producto con dos reglas para lo mismo no se guarda (y no deja versión); y un nombre repetido es NAME_IN_USE.
func TestSaveProductKeepsReplacesAndVersions(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	m := saveSmallMenu(t, db, a)
	ana := addStaff(t, db.Store, a, "Ana", "ana@a.example", false)
	// Un precio propio de la sucursal para la regla del pulpo.
	if err := db.Store.InCompany(ctx, a.company.ID, func(q *sqlcgen.Queries) error {
		return q.SetBranchPriceOverride(ctx, sqlcgen.SetBranchPriceOverrideParams{CompanyID: a.company.ID, BranchID: a.branch.ID, RuleID: m.octopusRule, PriceCents: 31000})
	}); err != nil {
		t.Fatal(err)
	}

	before, err := db.Store.LoadAdminProduct(ctx, a.company.ID, m.ceviche)
	if err != nil {
		t.Fatal(err)
	}
	doc := before
	doc.Rules = append([]catalog.PriceRule(nil), before.Rules...)
	ruleByID(doc, m.fishRule).PriceCents = 24000
	octo := ruleByID(doc, m.octopusRule)
	// Otras condiciones (se agrega «al menos un marisco»): es otra forma de regla, aunque cobre lo mismo.
	octo.Conditions = []catalog.Condition{{Kind: catalog.Includes, GroupID: m.seafood, OptionID: m.pulpo}, {Kind: catalog.CountAtLeast, GroupID: m.seafood, N: 1}, {Kind: catalog.Count, GroupID: m.seafood, N: 1}}
	updated := before.UpdatedAt
	saved, err := db.Store.SaveProduct(ctx, catalog.SaveProductParams{CompanyID: a.company.ID, ActorID: ana.userID, ProductID: m.ceviche, Product: doc, IfMatch: &updated})
	if err != nil {
		t.Fatal(err)
	}
	if saved.Version != 1 {
		t.Errorf("versión = %d, se esperaba 1 (la primera del editor)", saved.Version)
	}
	if r := ruleByID(saved.Product, m.fishRule); r == nil || r.PriceCents != 24000 {
		t.Errorf("el pescado no conservó su regla con el precio nuevo: %+v", r)
	}
	if ruleByID(saved.Product, m.octopusRule) != nil || len(saved.Product.Rules) != 3 {
		t.Fatalf("el pulpo conservó su regla vieja o se perdió una: %+v", saved.Product.Rules)
	}
	var newOcto uuid.UUID
	for _, r := range saved.Product.Rules {
		if r.ID != m.fishRule && r.ID != m.mixedRule {
			newOcto = r.ID
		}
	}
	menu, err := db.Store.LoadMenu(ctx, a.company.ID, a.branch.ID)
	if err != nil {
		t.Fatal(err)
	}
	if menu.Branches[a.branch.ID].PriceOverrides[newOcto] != 31000 || menu.Branches[a.branch.ID].PriceOverrides[m.octopusRule] != 0 {
		t.Errorf("el precio propio no pasó a la regla nueva: %+v", menu.Branches[a.branch.ID].PriceOverrides)
	}
	sum, doc1, err := db.Store.GetMenuVersion(ctx, a.company.ID, 1)
	if err != nil || doc1 == nil || sum.Format != catalog.FormatMenuV1 || sum.PublishedBy == nil || sum.PublishedBy.Name != "Ana" ||
		len(doc1.Products) != 2 || len(doc1.Branches) != 1 || len(doc1.Branches[0].PriceOverrides) != 1 {
		t.Fatalf("versión 1: %+v, documento %+v, %v", sum, doc1, err)
	}

	// If-Match viejo: alguien guardó después.
	if _, err := db.Store.SaveProduct(ctx, catalog.SaveProductParams{CompanyID: a.company.ID, ProductID: m.ceviche, Product: doc, IfMatch: &updated}); !errors.Is(err, catalog.ErrEditConflict) {
		t.Errorf("If-Match viejo: err = %v", err)
	}
	// Dos reglas para lo mismo: no se guarda ni deja versión.
	bad := saved.Product
	bad.Rules = append(append([]catalog.PriceRule(nil), saved.Product.Rules...), catalog.PriceRule{ID: uuid.NewV7(), VariantID: m.liter, PriceCents: 1,
		Conditions: []catalog.Condition{{Kind: catalog.CountAtLeast, GroupID: m.seafood, N: 2}}})
	var invalid *catalog.InvalidMenuError
	if _, err := db.Store.SaveProduct(ctx, catalog.SaveProductParams{CompanyID: a.company.ID, ProductID: m.ceviche, Product: bad}); !errors.As(err, &invalid) {
		t.Errorf("reglas que se traslapan: err = %v", err)
	}
	// Un nombre que ya usa otro producto.
	dup := saved.Product
	dup.Name = "Michelada"
	if fc := fieldConflict(func() error {
		_, err := db.Store.SaveProduct(ctx, catalog.SaveProductParams{CompanyID: a.company.ID, ProductID: m.ceviche, Product: dup})
		return err
	}()); fc == nil || fc.Code != catalog.NameInUse || fc.Pointer != "/name" {
		t.Errorf("nombre repetido: %+v", fc)
	}
	// Guardar un producto archivado no lo saca del archivo (para eso está …/unarchive).
	if _, err := db.Store.SetProductArchived(ctx, a.company.ID, uuid.Nil(), m.michelada, true); err != nil {
		t.Fatal(err)
	}
	mich, err := db.Store.LoadAdminProduct(ctx, a.company.ID, m.michelada)
	if err != nil {
		t.Fatal(err)
	}
	if saved, err := db.Store.SaveProduct(ctx, catalog.SaveProductParams{CompanyID: a.company.ID, ProductID: m.michelada, Product: mich}); err != nil || saved.Product.ArchivedAt == nil {
		t.Errorf("guardar un producto archivado: archivado = %v, %v", saved.Product.ArchivedAt, err)
	}
	versions, err := db.Store.ListMenuVersions(ctx, a.company.ID)
	if err != nil || len(versions) != 3 || versions[0].Restorable {
		t.Errorf("historial = %+v (%v); se esperaba solo la versión 1, que es la actual", versions, err)
	}
}

// TestSaveProductRejectsPiecesOfOthers comprueba que un documento no puede tomar piezas ajenas: una opción del picor
// puesta en el grupo de mariscos (otro grupo del mismo producto) y una presentación de otra empresa son ID_IN_USE; y otra
// empresa no puede leer ni guardar el producto (catalog.ErrNotFound).
func TestSaveProductRejectsPiecesOfOthers(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	b := newTenant(t, db.Store, "Mariscos B", "BBB")
	ma := saveSmallMenu(t, db, a)
	mb := saveSmallMenu(t, db, b)
	cev, err := db.Store.LoadAdminProduct(ctx, a.company.ID, ma.ceviche)
	if err != nil {
		t.Fatal(err)
	}

	moved := cev
	moved.Groups = append([]catalog.OptionGroup(nil), cev.Groups...)
	moved.Groups[0].Options = append(append([]catalog.Option(nil), cev.Groups[0].Options...), catalog.Option{ID: ma.picante, Name: "Picante"})
	_, err = db.Store.SaveProduct(ctx, catalog.SaveProductParams{CompanyID: a.company.ID, ProductID: ma.ceviche, Product: moved})
	if fc := fieldConflict(err); fc == nil || fc.Code != catalog.IDInUse || fc.Pointer != "/option_groups/0/options/2/id" {
		t.Errorf("opción de otro grupo: err = %v", err)
	}

	stolen := cev
	stolen.Variants = append(append([]catalog.Variant(nil), cev.Variants...), catalog.Variant{ID: mb.kilo, Name: "Kilo de B", Unit: "size"})
	_, err = db.Store.SaveProduct(ctx, catalog.SaveProductParams{CompanyID: a.company.ID, ProductID: ma.ceviche, Product: stolen})
	if fc := fieldConflict(err); fc == nil || fc.Code != catalog.IDInUse {
		t.Errorf("presentación de otra empresa: err = %v", err)
	}

	if _, err := db.Store.LoadAdminProduct(ctx, b.company.ID, ma.ceviche); !errors.Is(err, catalog.ErrNotFound) {
		t.Errorf("B lee el producto de A: err = %v", err)
	}
	if _, err := db.Store.SaveProduct(ctx, catalog.SaveProductParams{CompanyID: b.company.ID, ProductID: ma.ceviche, Product: cev}); !errors.Is(err, catalog.ErrNotFound) {
		t.Errorf("B guarda el producto de A: err = %v", err)
	}
}

// TestTwoSavesAtOnceGetTheirOwnVersions comprueba P-059: dos guardados del menú a la vez (dos productos distintos) se
// forman en fila con el candado del menú y cada uno recibe su propio número de versión, sin errores.
func TestTwoSavesAtOnceGetTheirOwnVersions(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	m := saveSmallMenu(t, db, a)
	var wg sync.WaitGroup
	versions := make([]int, 2)
	errs := make([]error, 2)
	for i, id := range []uuid.UUID{m.ceviche, m.michelada} {
		p, err := db.Store.LoadAdminProduct(ctx, a.company.ID, id)
		if err != nil {
			t.Fatal(err)
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			var saved catalog.SavedProduct
			saved, errs[i] = db.Store.SaveProduct(ctx, catalog.SaveProductParams{CompanyID: a.company.ID, ProductID: id, Product: p})
			versions[i] = saved.Version
		}()
	}
	wg.Wait()
	if errs[0] != nil || errs[1] != nil || versions[0] == versions[1] || versions[0]+versions[1] != 3 {
		t.Errorf("guardados a la vez: versiones %v, errores %v; se esperaban 1 y 2", versions, errs)
	}
}

// TestRestoreBringsBackAVersion comprueba restaurar (CU-022): después de cambiar el pulpo y crear un producto nuevo,
// restaurar la versión 1 regresa la regla vieja del pulpo con su precio propio, archiva el producto nuevo y guarda una
// versión nueva; la versión actual no se puede restaurar.
func TestRestoreBringsBackAVersion(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	m := saveSmallMenu(t, db, a)
	if err := db.Store.InCompany(ctx, a.company.ID, func(q *sqlcgen.Queries) error {
		return q.SetBranchPriceOverride(ctx, sqlcgen.SetBranchPriceOverrideParams{CompanyID: a.company.ID, BranchID: a.branch.ID, RuleID: m.octopusRule, PriceCents: 31000})
	}); err != nil {
		t.Fatal(err)
	}
	cev, err := db.Store.LoadAdminProduct(ctx, a.company.ID, m.ceviche)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Store.SaveProduct(ctx, catalog.SaveProductParams{CompanyID: a.company.ID, ProductID: m.ceviche, Product: cev}); err != nil {
		t.Fatal(err) // Versión 1: el menú como está.
	}
	changed := cev
	changed.Rules = append([]catalog.PriceRule(nil), cev.Rules...)
	ruleByID(changed, m.octopusRule).Conditions = []catalog.Condition{{Kind: catalog.Includes, GroupID: m.seafood, OptionID: m.pulpo}, {Kind: catalog.CountAtLeast, GroupID: m.seafood, N: 1}, {Kind: catalog.Count, GroupID: m.seafood, N: 1}}
	if _, err := db.Store.SaveProduct(ctx, catalog.SaveProductParams{CompanyID: a.company.ID, ProductID: m.ceviche, Product: changed}); err != nil {
		t.Fatal(err) // Versión 2.
	}
	soda := catalog.Product{Name: "Refresco", CategoryID: cev.CategoryID, StationKind: "bar", TaxProfileID: cev.TaxProfileID, Active: true,
		Variants: []catalog.Variant{{ID: uuid.NewV7(), Name: "Lata", Unit: "unit"}}}
	soda.Rules = []catalog.PriceRule{{ID: uuid.NewV7(), VariantID: soda.Variants[0].ID, PriceCents: 3500}}
	created, err := db.Store.SaveProduct(ctx, catalog.SaveProductParams{CompanyID: a.company.ID, Product: soda})
	if err != nil {
		t.Fatal(err) // Versión 3.
	}

	if _, err := db.Store.RestoreMenuVersion(ctx, a.company.ID, uuid.Nil(), 3); !errors.Is(err, catalog.ErrNotRestorable) {
		t.Errorf("restaurar la versión actual: err = %v", err)
	}
	change, err := db.Store.RestoreMenuVersion(ctx, a.company.ID, uuid.Nil(), 1)
	if err != nil || change.Version != 4 {
		t.Fatalf("restaurar la 1: %+v, %v", change, err)
	}
	menu, err := db.Store.LoadMenu(ctx, a.company.ID, a.branch.ID)
	if err != nil {
		t.Fatal(err)
	}
	var octopus, sodaVisible bool
	for _, p := range menu.Products {
		if p.ID == created.Product.ID {
			sodaVisible = true
		}
		if p.ID == m.ceviche && ruleByID(p, m.octopusRule) != nil {
			octopus = true
		}
	}
	if !octopus || sodaVisible || menu.Branches[a.branch.ID].PriceOverrides[m.octopusRule] != 31000 {
		t.Errorf("después de restaurar: regla vieja del pulpo = %v, refresco visible = %v, precio propio = %d", octopus, sodaVisible,
			menu.Branches[a.branch.ID].PriceOverrides[m.octopusRule])
	}
	versions, err := db.Store.ListMenuVersions(ctx, a.company.ID)
	if err != nil || len(versions) != 4 || versions[0].Label == nil || *versions[0].Label != "Restaurada de la versión 1" || !versions[1].Restorable {
		t.Errorf("historial: %+v, %v", versions, err)
	}
}

// TestCategoriesCreateRenameReorderAndArchive recorre las secciones: crear va al final; un nombre repetido es
// NAME_IN_USE; reordenar con una lista incompleta es un error de datos; archivar una sección con productos es
// CATEGORY_NOT_EMPTY; una vacía se archiva (otra vez es INVALID_STATE) y se regresa al final del orden.
func TestCategoriesCreateRenameReorderAndArchive(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	saveSmallMenu(t, db, a) // La sección «Ceviches», con productos.
	menu, err := db.Store.LoadAdminMenu(ctx, a.company.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	ceviches := menu.Categories[0].ID

	drinks, v1, err := db.Store.CreateCategory(ctx, a.company.ID, uuid.Nil(), "Bebidas")
	if err != nil || v1 != 1 || drinks.Sort != 1 {
		t.Fatalf("crear: %+v, versión %d, %v", drinks, v1, err)
	}
	if _, _, err := db.Store.RenameCategory(ctx, a.company.ID, uuid.Nil(), drinks.ID, "Ceviches"); fieldConflict(err) == nil {
		t.Errorf("nombre repetido: err = %v", err)
	}
	if _, _, err := db.Store.ReorderCategories(ctx, a.company.ID, uuid.Nil(), []uuid.UUID{drinks.ID}); fieldConflict(err) == nil {
		t.Errorf("reordenar con una lista incompleta: err = %v", err)
	}
	ordered, _, err := db.Store.ReorderCategories(ctx, a.company.ID, uuid.Nil(), []uuid.UUID{drinks.ID, ceviches})
	if err != nil || ordered[0].ID != drinks.ID || ordered[0].Sort != 0 {
		t.Fatalf("reordenar: %+v, %v", ordered, err)
	}
	if _, _, err := db.Store.SetCategoryArchived(ctx, a.company.ID, uuid.Nil(), ceviches, true); !errors.Is(err, catalog.ErrCategoryNotEmpty) {
		t.Errorf("archivar una sección con productos: err = %v", err)
	}
	if _, _, err := db.Store.SetCategoryArchived(ctx, a.company.ID, uuid.Nil(), drinks.ID, true); err != nil {
		t.Fatal(err)
	}
	if _, _, err := db.Store.SetCategoryArchived(ctx, a.company.ID, uuid.Nil(), drinks.ID, true); !errors.Is(err, catalog.ErrInvalidState) {
		t.Errorf("archivar dos veces: err = %v", err)
	}
	back, _, err := db.Store.SetCategoryArchived(ctx, a.company.ID, uuid.Nil(), drinks.ID, false)
	if err != nil || back.ArchivedAt != nil || back.Sort != 2 {
		t.Errorf("regresar: %+v, %v (se esperaba al final del orden)", back, err)
	}
	if _, _, err := db.Store.SetCategoryArchived(ctx, a.company.ID, uuid.Nil(), uuid.NewV7(), true); !errors.Is(err, catalog.ErrNotFound) {
		t.Errorf("sección que no existe: err = %v", err)
	}
}

// TestSaveProductSwapsNamesInOneSave comprueba que dos presentaciones (litro y kilo) y dos opciones (pescado y pulpo)
// pueden intercambiar sus nombres en un solo guardado (P-080). Antes, el primer Upsert chocaba con el nombre viejo de
// la otra pieza en el índice de nombres únicos y el editor respondía NAME_IN_USE.
func TestSaveProductSwapsNamesInOneSave(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	m := saveSmallMenu(t, db, a)
	ana := addStaff(t, db.Store, a, "Ana", "ana@a.example", false)

	before, err := db.Store.LoadAdminProduct(ctx, a.company.ID, m.ceviche)
	if err != nil {
		t.Fatal(err)
	}
	// names arma «id → nombre» de las presentaciones y las opciones de un producto.
	names := func(p catalog.Product) map[uuid.UUID]string {
		out := map[uuid.UUID]string{}
		for _, v := range p.Variants {
			out[v.ID] = v.Name
		}
		for _, g := range p.Groups {
			for _, o := range g.Options {
				out[o.ID] = o.Name
			}
		}
		return out
	}
	old := names(before)

	// El documento: el mismo producto con los nombres cruzados. Se copian los slices para no tocar before.
	doc := before
	doc.Variants = append([]catalog.Variant(nil), before.Variants...)
	doc.Groups = append([]catalog.OptionGroup(nil), before.Groups...)
	swap := map[uuid.UUID]uuid.UUID{m.liter: m.kilo, m.kilo: m.liter, m.pescado: m.pulpo, m.pulpo: m.pescado}
	for i, v := range doc.Variants {
		if other, ok := swap[v.ID]; ok {
			doc.Variants[i].Name = old[other]
		}
	}
	for gi, g := range doc.Groups {
		doc.Groups[gi].Options = append([]catalog.Option(nil), g.Options...)
		for oi, o := range g.Options {
			if other, ok := swap[o.ID]; ok {
				doc.Groups[gi].Options[oi].Name = old[other]
			}
		}
	}

	updated := before.UpdatedAt
	saved, err := db.Store.SaveProduct(ctx, catalog.SaveProductParams{CompanyID: a.company.ID, ActorID: ana.userID,
		ProductID: m.ceviche, Product: doc, IfMatch: &updated})
	if err != nil {
		t.Fatalf("intercambiar los nombres: %v", err)
	}
	after, err := db.Store.LoadAdminProduct(ctx, a.company.ID, m.ceviche)
	if err != nil {
		t.Fatal(err)
	}
	got := names(after)
	for id, other := range swap {
		if got[id] != old[other] {
			t.Errorf("%v se llama %q; se esperaba %q", id, got[id], old[other])
		}
	}
	if saved.Version != 1 {
		t.Errorf("versión = %d, se esperaba 1", saved.Version)
	}
}
