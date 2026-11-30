// Pruebas del catálogo contra PostgreSQL: lo que se guarda se carga igual (LoadMenu) y se cotiza con catalog; cada
// empresa ve solo su menú; las llaves compuestas impiden mezclar piezas de productos, grupos o sucursales distintos.
package store_test

import (
	"errors"  // errors.As para leer el *catalog.Error.
	"testing" // Pruebas de Go.
	"time"    // time.Date: un día de entrega para un agotado.
	"uuid"    // Ids.

	"github.com/jackc/pgx/v5/pgtype" // pgtype.Int4, pgtype.Date: valores de PostgreSQL que pueden ser nulos.

	"github.com/bayalad7/umami/backend/internal/catalog"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
	"github.com/bayalad7/umami/backend/internal/store/storetest"
)

// savedMenu son los ids de un menú chico guardado en la base: un ceviche con litro y kilo, un grupo de mariscos
// (pescado, pulpo; 1 a 2), un grupo de picor con «sin» por omisión, y tres reglas en el litro (pescado solo, pulpo
// solo, dos mariscos). Un segundo producto, «michelada», tiene un grupo «camarón» que solo aplica a una presentación.
type savedMenu struct {
	ceviche, liter, kilo, seafood, pescado, pulpo, heat, sin, picante uuid.UUID
	fishRule, octopusRule, mixedRule                                  uuid.UUID
	michelada, plain, withShrimp, shrimp, shrimpLimon                 uuid.UUID
}

// ptr devuelve un puntero a una copia del id (las columnas que pueden ser nulas usan *uuid.UUID).
func ptr(id uuid.UUID) *uuid.UUID { return &id }

// saveSmallMenu guarda el menú chico en la empresa de tn, como lo hará el editor del menú (o la semilla de la 1.1.4).
func saveSmallMenu(t *testing.T, db *storetest.DB, tn tenant) savedMenu {
	t.Helper()
	ctx := t.Context()
	c := tn.company.ID
	var m savedMenu
	err := db.Store.InCompany(ctx, c, func(q *sqlcgen.Queries) error {
		tax, err := q.CreateTaxProfile(ctx, sqlcgen.CreateTaxProfileParams{CompanyID: c, Name: "IVA 16 %", TaxObjectCode: "02", IncludedInPrice: true})
		if err != nil {
			return err
		}
		cat, err := q.CreateCategory(ctx, sqlcgen.CreateCategoryParams{CompanyID: c, Name: "Ceviches"})
		if err != nil {
			return err
		}
		if m.ceviche, err = q.CreateProduct(ctx, sqlcgen.CreateProductParams{CompanyID: c, CategoryID: cat, Name: "Ceviche", StationKind: "cold", TaxProfileID: tax}); err != nil {
			return err
		}
		if m.liter, err = q.CreateVariant(ctx, sqlcgen.CreateVariantParams{CompanyID: c, ProductID: m.ceviche, Name: "Litro", Unit: "size", Sort: 1}); err != nil {
			return err
		}
		if m.kilo, err = q.CreateVariant(ctx, sqlcgen.CreateVariantParams{CompanyID: c, ProductID: m.ceviche, Name: "Kilo", Unit: "size", Sort: 2}); err != nil {
			return err
		}
		if m.seafood, err = q.CreateOptionGroup(ctx, sqlcgen.CreateOptionGroupParams{CompanyID: c, ProductID: m.ceviche, Name: "Marisco", Min: 1, Max: 2, Sort: 1}); err != nil {
			return err
		}
		if m.pescado, err = q.CreateOption(ctx, sqlcgen.CreateOptionParams{CompanyID: c, GroupID: m.seafood, Name: "Pescado", Sort: 1}); err != nil {
			return err
		}
		if m.pulpo, err = q.CreateOption(ctx, sqlcgen.CreateOptionParams{CompanyID: c, GroupID: m.seafood, Name: "Pulpo", Sort: 2}); err != nil {
			return err
		}
		if m.heat, err = q.CreateOptionGroup(ctx, sqlcgen.CreateOptionGroupParams{CompanyID: c, ProductID: m.ceviche, Name: "Picor", Min: 1, Max: 1, Sort: 2}); err != nil {
			return err
		}
		if m.sin, err = q.CreateOption(ctx, sqlcgen.CreateOptionParams{CompanyID: c, GroupID: m.heat, Name: "Sin", Sort: 1}); err != nil {
			return err
		}
		if m.picante, err = q.CreateOption(ctx, sqlcgen.CreateOptionParams{CompanyID: c, GroupID: m.heat, Name: "Picante", Sort: 2}); err != nil {
			return err
		}
		if _, err = q.SetGroupDefault(ctx, sqlcgen.SetGroupDefaultParams{CompanyID: c, ID: m.heat, DefaultOptionID: ptr(m.sin)}); err != nil {
			return err
		}
		// Reglas del litro. Una condición «incluye» lleva la opción; una de conteo, el número.
		rule := func(price int64, conds ...sqlcgen.AddRuleConditionParams) (uuid.UUID, error) {
			id, err := q.CreatePriceRule(ctx, sqlcgen.CreatePriceRuleParams{CompanyID: c, ProductID: m.ceviche, VariantID: ptr(m.liter), PriceCents: price})
			if err != nil {
				return id, err
			}
			for _, cond := range conds {
				cond.CompanyID, cond.ProductID, cond.RuleID = c, m.ceviche, id
				if err := q.AddRuleCondition(ctx, cond); err != nil {
					return id, err
				}
			}
			return id, nil
		}
		includes := func(option uuid.UUID) sqlcgen.AddRuleConditionParams {
			return sqlcgen.AddRuleConditionParams{GroupID: m.seafood, Kind: "includes", OptionID: ptr(option)}
		}
		count := func(kind string, n int32) sqlcgen.AddRuleConditionParams {
			return sqlcgen.AddRuleConditionParams{GroupID: m.seafood, Kind: kind, N: pgtype.Int4{Int32: n, Valid: true}}
		}
		if m.fishRule, err = rule(23000, includes(m.pescado), count("count", 1)); err != nil {
			return err
		}
		if m.octopusRule, err = rule(30000, includes(m.pulpo), count("count", 1)); err != nil {
			return err
		}
		if m.mixedRule, err = rule(32000, count("count_at_least", 2)); err != nil {
			return err
		}

		// Michelada: el grupo «camarón» solo aplica a la presentación «con camarón».
		if m.michelada, err = q.CreateProduct(ctx, sqlcgen.CreateProductParams{CompanyID: c, CategoryID: cat, Name: "Michelada", StationKind: "bar", TaxProfileID: tax}); err != nil {
			return err
		}
		if m.plain, err = q.CreateVariant(ctx, sqlcgen.CreateVariantParams{CompanyID: c, ProductID: m.michelada, Name: "Sencilla", Unit: "unit"}); err != nil {
			return err
		}
		if m.withShrimp, err = q.CreateVariant(ctx, sqlcgen.CreateVariantParams{CompanyID: c, ProductID: m.michelada, Name: "Con camarón", Unit: "unit", Sort: 1}); err != nil {
			return err
		}
		if m.shrimp, err = q.CreateOptionGroup(ctx, sqlcgen.CreateOptionGroupParams{CompanyID: c, ProductID: m.michelada, Name: "Camarón", Min: 1, Max: 1}); err != nil {
			return err
		}
		if m.shrimpLimon, err = q.CreateOption(ctx, sqlcgen.CreateOptionParams{CompanyID: c, GroupID: m.shrimp, Name: "En limón"}); err != nil {
			return err
		}
		if err = q.ApplyGroupToVariant(ctx, sqlcgen.ApplyGroupToVariantParams{CompanyID: c, ProductID: m.michelada, GroupID: m.shrimp, VariantID: m.withShrimp}); err != nil {
			return err
		}
		for _, v := range []struct {
			id    uuid.UUID
			price int64
		}{{m.plain, 7500}, {m.withShrimp, 18500}} {
			if _, err = q.CreatePriceRule(ctx, sqlcgen.CreatePriceRuleParams{CompanyID: c, ProductID: m.michelada, VariantID: ptr(v.id), PriceCents: v.price}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("guardar el menú: %v", err)
	}
	return m
}

// TestLoadMenuReturnsWhatWasSavedAndQuotes comprueba que el menú que se guarda en la base se carga igual y que
// catalog lo cotiza: precios por regla, opción por omisión, grupo que solo aplica a una presentación y opciones
// ofrecidas. También que el menú guardado pasa Validate sin errores.
func TestLoadMenuReturnsWhatWasSavedAndQuotes(t *testing.T) {
	db := storetest.New(t)
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	m := saveSmallMenu(t, db, a)
	menu, err := db.Store.LoadMenu(t.Context(), a.company.ID, a.branch.ID)
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name    string
		product uuid.UUID
		variant uuid.UUID
		sel     map[uuid.UUID][]uuid.UUID
		want    int64
		rule    uuid.UUID
	}{
		{"pescado solo en el litro, picor por omisión", m.ceviche, m.liter, map[uuid.UUID][]uuid.UUID{m.seafood: {m.pescado}}, 23000, m.fishRule},
		{"pulpo solo", m.ceviche, m.liter, map[uuid.UUID][]uuid.UUID{m.seafood: {m.pulpo}, m.heat: {m.picante}}, 30000, m.octopusRule},
		{"dos mariscos: mixto", m.ceviche, m.liter, map[uuid.UUID][]uuid.UUID{m.seafood: {m.pulpo, m.pescado}}, 32000, m.mixedRule},
		{"michelada con camarón: el grupo aplica", m.michelada, m.withShrimp, map[uuid.UUID][]uuid.UUID{m.shrimp: {m.shrimpLimon}}, 18500, uuid.Nil()},
		{"michelada sencilla: no pregunta por el camarón", m.michelada, m.plain, nil, 7500, uuid.Nil()},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := menu.Quote(catalog.QuoteRequest{ProductID: tc.product, BranchID: a.branch.ID, VariantID: tc.variant, Selections: tc.sel, Quantity: 1})
			if err != nil || got.UnitPriceCents != tc.want {
				t.Fatalf("= %d, %v; se esperaba %d", got.UnitPriceCents, err, tc.want)
			}
			if tc.rule != uuid.Nil() && got.RuleID != tc.rule {
				t.Errorf("regla = %s, se esperaba %s", got.RuleID, tc.rule)
			}
		})
	}

	t.Run("el kilo no tiene precio: no se ofrece", func(t *testing.T) {
		_, err := menu.Quote(catalog.QuoteRequest{ProductID: m.ceviche, VariantID: m.kilo, Selections: map[uuid.UUID][]uuid.UUID{m.seafood: {m.pescado}}, Quantity: 1})
		if codeOf(err) != catalog.ErrNotOffered {
			t.Fatalf("err = %v, se esperaba %s", err, catalog.ErrNotOffered)
		}
	})
	t.Run("el menú guardado pasa Validate sin errores", func(t *testing.T) {
		for _, p := range menu.Validate() {
			if p.Severity == catalog.SeverityError {
				t.Errorf("%s: %s", p.Code, p.Message)
			}
		}
	})
}

// codeOf devuelve el código de un *catalog.Error, o "" si el error es de otro tipo o es nil.
func codeOf(err error) catalog.ErrorCode {
	var perr *catalog.Error
	if errors.As(err, &perr) {
		return perr.Code
	}
	return ""
}

// TestBranchAdjustmentsApplyOnlyToTheirBranch comprueba que los ajustes de una sucursal (otro precio, un producto que
// no vende) se cargan para esa sucursal y no para otra, y que una sucursal de otra empresa es desconocida.
func TestBranchAdjustmentsApplyOnlyToTheirBranch(t *testing.T) {
	db := storetest.New(t)
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	b := newTenant(t, db.Store, "Tacos B", "BBB")
	m := saveSmallMenu(t, db, a)
	ctx := t.Context()

	// Segunda sucursal de A, con otro precio para el pescado y sin micheladas.
	var norte uuid.UUID
	err := db.Store.InCompany(ctx, a.company.ID, func(q *sqlcgen.Queries) error {
		br, err := q.CreateBranch(ctx, sqlcgen.CreateBranchParams{CompanyID: a.company.ID, Name: "Norte", FolioPrefix: "NTE",
			Timezone: "America/Mexico_City", BusinessDayStartsAt: pgtype.Time{Valid: true}, Currency: "MXN"})
		if err != nil {
			return err
		}
		norte = br.ID
		if err := q.SetBranchPriceOverride(ctx, sqlcgen.SetBranchPriceOverrideParams{CompanyID: a.company.ID, BranchID: norte, RuleID: m.fishRule, PriceCents: 25000}); err != nil {
			return err
		}
		return q.SetBranchProduct(ctx, sqlcgen.SetBranchProductParams{CompanyID: a.company.ID, BranchID: norte, ProductID: m.michelada, Enabled: false})
	})
	if err != nil {
		t.Fatal(err)
	}

	fish := catalog.QuoteRequest{ProductID: m.ceviche, VariantID: m.liter, Selections: map[uuid.UUID][]uuid.UUID{m.seafood: {m.pescado}}, Quantity: 1}
	plain := catalog.QuoteRequest{ProductID: m.michelada, VariantID: m.plain, Quantity: 1}
	cases := []struct {
		name     string
		branch   uuid.UUID
		req      catalog.QuoteRequest
		want     int64
		wantCode catalog.ErrorCode
	}{
		{"pescado en la sucursal centro: precio de la empresa", a.branch.ID, fish, 23000, ""},
		{"pescado en la sucursal norte: su precio", norte, fish, 25000, ""},
		{"michelada en centro: se vende", a.branch.ID, plain, 7500, ""},
		{"michelada en norte: no se vende", norte, plain, 0, catalog.ErrNotOffered},
		{"la sucursal de otra empresa es desconocida", b.branch.ID, fish, 0, catalog.ErrUnknownBranch},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			menu, err := db.Store.LoadMenu(ctx, a.company.ID, tc.branch)
			if err != nil {
				t.Fatal(err)
			}
			req := tc.req
			req.BranchID = tc.branch
			got, err := menu.Quote(req)
			if tc.wantCode != "" {
				if codeOf(err) != tc.wantCode {
					t.Fatalf("err = %v, se esperaba %s", err, tc.wantCode)
				}
				return
			}
			if err != nil || got.UnitPriceCents != tc.want {
				t.Fatalf("= %d, %v; se esperaba %d", got.UnitPriceCents, err, tc.want)
			}
		})
	}
}

// TestCatalogIsSeparatedByCompany comprueba que la empresa B no ve nada del menú de A, aunque pida el company_id de A
// dentro de su propia transacción.
func TestCatalogIsSeparatedByCompany(t *testing.T) {
	db := storetest.New(t)
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	b := newTenant(t, db.Store, "Tacos B", "BBB")
	saveSmallMenu(t, db, a)
	ctx := t.Context()

	menuB, err := db.Store.LoadMenu(ctx, b.company.ID, b.branch.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(menuB.Products) != 0 {
		t.Errorf("B ve %d productos; su menú está vacío", len(menuB.Products))
	}

	err = db.Store.InCompany(ctx, b.company.ID, func(q *sqlcgen.Queries) error {
		products, err := q.ListMenuProducts(ctx, a.company.ID)
		if err != nil {
			return err
		}
		rules, err := q.ListMenuRules(ctx, a.company.ID)
		if err != nil {
			return err
		}
		if len(products)+len(rules) != 0 {
			t.Errorf("B vio %d productos y %d reglas de A", len(products), len(rules))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	// Y A sí ve lo suyo (si no, la prueba de arriba pasaría con un menú que nadie puede leer).
	menuA, err := db.Store.LoadMenu(ctx, a.company.ID, a.branch.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(menuA.Products) != 2 {
		t.Errorf("A ve %d productos, se esperaban 2", len(menuA.Products))
	}
}

// TestCatalogKeysRejectMixingPieces comprueba que las llaves compuestas impiden armar un menú con piezas que no van
// juntas, aunque todas sean de la misma empresa: una regla que mira la opción de otro grupo, una presentación de otro
// producto, una opción por omisión ajena, un agotado de producto y opción a la vez, y una pantalla con la estación
// de otra sucursal.
func TestCatalogKeysRejectMixingPieces(t *testing.T) {
	db := storetest.New(t)
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	m := saveSmallMenu(t, db, a)
	c := a.company.ID
	ctx := t.Context()

	cases := []struct {
		name     string
		run      func(q *sqlcgen.Queries) error
		wantCode string
	}{
		{"una condición de mariscos con la opción «picante» (de otro grupo)", func(q *sqlcgen.Queries) error {
			return q.AddRuleCondition(ctx, sqlcgen.AddRuleConditionParams{CompanyID: c, ProductID: m.ceviche, RuleID: m.fishRule, GroupID: m.seafood, Kind: "includes", OptionID: ptr(m.picante)})
		}, codeForeignKeyViolation},
		{"una regla del ceviche con una presentación de la michelada", func(q *sqlcgen.Queries) error {
			_, err := q.CreatePriceRule(ctx, sqlcgen.CreatePriceRuleParams{CompanyID: c, ProductID: m.ceviche, VariantID: ptr(m.plain), PriceCents: 100})
			return err
		}, codeForeignKeyViolation},
		{"el picor por omisión del ceviche con una opción de mariscos", func(q *sqlcgen.Queries) error {
			_, err := q.SetGroupDefault(ctx, sqlcgen.SetGroupDefaultParams{CompanyID: c, ID: m.heat, DefaultOptionID: ptr(m.pulpo)})
			return err
		}, codeForeignKeyViolation},
		{"el grupo «camarón» aplicado al litro del ceviche", func(q *sqlcgen.Queries) error {
			return q.ApplyGroupToVariant(ctx, sqlcgen.ApplyGroupToVariantParams{CompanyID: c, ProductID: m.michelada, GroupID: m.shrimp, VariantID: m.liter})
		}, codeForeignKeyViolation},
		{"una condición de conteo con opción (el CHECK pide solo el número)", func(q *sqlcgen.Queries) error {
			return q.AddRuleCondition(ctx, sqlcgen.AddRuleConditionParams{CompanyID: c, ProductID: m.ceviche, RuleID: m.fishRule, GroupID: m.seafood, Kind: "count", OptionID: ptr(m.pulpo), N: pgtype.Int4{Int32: 1, Valid: true}})
		}, codeCheckViolation},
		{"un agotado de producto y opción a la vez", func(q *sqlcgen.Queries) error {
			_, err := q.BlockAvailability(ctx, sqlcgen.BlockAvailabilityParams{CompanyID: c, BranchID: a.branch.ID, ProductID: ptr(m.ceviche), OptionID: ptr(m.pulpo),
				FromDate: pgtype.Date{Time: time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC), Valid: true}})
			return err
		}, codeCheckViolation},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := db.Store.InCompany(ctx, c, tc.run)
			if code := sqlState(err); code != tc.wantCode {
				t.Fatalf("err = %v, se esperaba SQLSTATE %s", err, tc.wantCode)
			}
		})
	}

	t.Run("una pantalla con la estación de otra sucursal", func(t *testing.T) {
		// Pantalla en la sucursal centro; estación en una sucursal norte de la misma empresa.
		err := db.Store.InCompany(ctx, c, func(q *sqlcgen.Queries) error {
			norte, err := q.CreateBranch(ctx, sqlcgen.CreateBranchParams{CompanyID: c, Name: "Norte", FolioPrefix: "NTE",
				Timezone: "America/Mexico_City", BusinessDayStartsAt: pgtype.Time{Valid: true}, Currency: "MXN"})
			if err != nil {
				return err
			}
			station, err := q.CreateStation(ctx, sqlcgen.CreateStationParams{CompanyID: c, BranchID: norte.ID, Name: "Barra fría", Kind: "cold", LateEnabled: true, LateAfterMinutes: 20})
			if err != nil {
				return err
			}
			device, err := q.CreateDevice(ctx, sqlcgen.CreateDeviceParams{CompanyID: c, BranchID: a.branch.ID, Name: "Pantalla", Kind: "kitchen_screen"})
			if err != nil {
				return err
			}
			// Con la sucursal de la pantalla: la estación no es de ella.
			return q.AssignDeviceStation(ctx, sqlcgen.AssignDeviceStationParams{CompanyID: c, BranchID: a.branch.ID, DeviceID: device.ID, StationID: station})
		})
		if code := sqlState(err); code != codeForeignKeyViolation {
			t.Fatalf("err = %v, se esperaba SQLSTATE %s", err, codeForeignKeyViolation)
		}
	})
}

// TestRuleConditionsAreImmutable comprueba que las condiciones de una regla no se cambian (la API no tiene permiso)
// y que para cambiar una regla se desactiva: desactivada, LoadMenu ya no la trae y esa combinación deja de venderse.
func TestRuleConditionsAreImmutable(t *testing.T) {
	db := storetest.New(t)
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	m := saveSmallMenu(t, db, a)
	ctx := t.Context()

	if _, err := execAs(t, db, a.company.ID, "UPDATE price_rule_conditions SET n = 3 WHERE rule_id = $1", m.mixedRule); sqlState(err) != codeInsufficientPrivilege {
		t.Fatalf("cambiar una condición: err = %v, se esperaba SQLSTATE %s", err, codeInsufficientPrivilege)
	}

	err := db.Store.InCompany(ctx, a.company.ID, func(q *sqlcgen.Queries) error {
		n, err := q.DeactivateRule(ctx, sqlcgen.DeactivateRuleParams{CompanyID: a.company.ID, ID: m.octopusRule})
		if err == nil && n != 1 {
			t.Errorf("DeactivateRule cambió %d filas, se esperaba 1", n)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	menu, err := db.Store.LoadMenu(ctx, a.company.ID, a.branch.ID)
	if err != nil {
		t.Fatal(err)
	}
	_, err = menu.Quote(catalog.QuoteRequest{ProductID: m.ceviche, VariantID: m.liter, Selections: map[uuid.UUID][]uuid.UUID{m.seafood: {m.pulpo}}, Quantity: 1})
	if codeOf(err) != catalog.ErrNotOffered {
		t.Fatalf("con la regla del pulpo desactivada: err = %v, se esperaba %s", err, catalog.ErrNotOffered)
	}
}

// satRates lee el catálogo c_TasaOCuota de la base y lo convierte en los tipos de catalog.
func satRates(t *testing.T, db *storetest.DB) []catalog.TaxRate {
	t.Helper()
	var out []catalog.TaxRate
	err := db.Store.Global(func(q *sqlcgen.Queries) error {
		rows, err := q.ListTaxRates(t.Context())
		for _, r := range rows {
			out = append(out, catalog.TaxRate{ID: r.ID, TaxCode: r.TaxCode, FactorType: catalog.FactorType(r.FactorType),
				IsRange: r.IsRange, MinMicros: r.MinMicros.Int64, MaxMicros: r.MaxMicros, AllowsTransfer: r.AllowsTransfer})
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// TestTaxProfilesUseTheSATCatalogs comprueba los catálogos de impuestos del SAT cargados por la migración 00004 y que un
// perfil de impuesto solo acepta lo que esos catálogos permiten: en Go (catalog.ValidateTaxProfile) y en la base (las
// llaves y los CHECK de tax_profile_lines).
func TestTaxProfilesUseTheSATCatalogs(t *testing.T) {
	db := storetest.New(t)
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	b := newTenant(t, db.Store, "Tacos B", "BBB")
	ctx := t.Context()

	t.Run("los catálogos vienen completos del archivo del SAT", func(t *testing.T) {
		for table, want := range map[string]int{"taxes": 3, "tax_factor_types": 3, "tax_rates": 19, "tax_objects": 8} {
			var n int
			if err := db.App.QueryRow(ctx, "SELECT count(*) FROM "+table).Scan(&n); err != nil {
				t.Fatal(err)
			}
			if n != want {
				t.Errorf("%s tiene %d filas, se esperaban %d", table, n, want)
			}
		}
	})

	rates := satRates(t, db)
	iva16, ok := catalog.FindTaxRate(rates, catalog.TaxIVA, catalog.FactorRate, 160000)
	if !ok {
		t.Fatal("no está el IVA 16 % para traslado en c_TasaOCuota")
	}
	ieps265, ok := catalog.FindTaxRate(rates, catalog.TaxIEPS, catalog.FactorRate, 265000)
	if !ok {
		t.Fatal("no está el IEPS 26.5 % para traslado en c_TasaOCuota")
	}
	if _, ok := catalog.FindTaxRate(rates, catalog.TaxISR, catalog.FactorRate, 100000); ok {
		t.Error("el ISR no debe poder trasladarse")
	}

	t.Run("la cerveza: IEPS 26.5 % e IVA 16 %, válida en Go y en la base", func(t *testing.T) {
		lines := []catalog.TaxLine{
			{TaxCode: catalog.TaxIEPS, FactorType: catalog.FactorRate, RateID: ieps265.ID, RateMicros: 265000},
			{TaxCode: catalog.TaxIVA, FactorType: catalog.FactorRate, RateID: iva16.ID, RateMicros: 160000},
		}
		if problems := catalog.ValidateTaxProfile(catalog.TaxObjectSubject, lines, rates); len(problems) != 0 {
			t.Fatalf("problemas: %+v", problems)
		}
		err := db.Store.InCompany(ctx, a.company.ID, func(q *sqlcgen.Queries) error {
			profile, err := q.CreateTaxProfile(ctx, sqlcgen.CreateTaxProfileParams{CompanyID: a.company.ID, Name: "Cerveza", TaxObjectCode: "02", IncludedInPrice: true})
			if err != nil {
				return err
			}
			for i, l := range lines {
				if _, err := q.AddTaxProfileLine(ctx, sqlcgen.AddTaxProfileLineParams{CompanyID: a.company.ID, ProfileID: profile, TaxCode: l.TaxCode,
					FactorType: string(l.FactorType), TaxRateID: pgtype.Int4{Int32: l.RateID, Valid: true}, RateMicros: pgtype.Int8{Int64: l.RateMicros, Valid: true}, Sort: int32(i)}); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	})

	// Lo que la base rechaza aunque alguien se salte ValidateTaxProfile.
	var profile uuid.UUID
	err := db.Store.InCompany(ctx, a.company.ID, func(q *sqlcgen.Queries) error {
		var err error
		profile, err = q.CreateTaxProfile(ctx, sqlcgen.CreateTaxProfileParams{CompanyID: a.company.ID, Name: "Pruebas", TaxObjectCode: "02", IncludedInPrice: true})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	isr, ok := func() (catalog.TaxRate, bool) {
		for _, r := range rates {
			if r.TaxCode == catalog.TaxISR {
				return r, true
			}
		}
		return catalog.TaxRate{}, false
	}()
	if !ok {
		t.Fatal("no está el ISR en c_TasaOCuota")
	}
	cases := []struct {
		name     string
		params   sqlcgen.AddTaxProfileLineParams
		wantCode string
	}{
		{"IEPS con el renglón del IVA: la llave exige el mismo impuesto", sqlcgen.AddTaxProfileLineParams{TaxCode: catalog.TaxIEPS, FactorType: "Tasa",
			TaxRateID: pgtype.Int4{Int32: iva16.ID, Valid: true}, RateMicros: pgtype.Int8{Int64: 160000, Valid: true}}, codeForeignKeyViolation},
		{"ISR trasladado: su renglón solo permite retener", sqlcgen.AddTaxProfileLineParams{TaxCode: catalog.TaxISR, FactorType: "Tasa",
			TaxRateID: pgtype.Int4{Int32: isr.ID, Valid: true}, RateMicros: pgtype.Int8{Int64: 100000, Valid: true}}, codeForeignKeyViolation},
		{"exento con valor", sqlcgen.AddTaxProfileLineParams{TaxCode: catalog.TaxIVA, FactorType: "Exento",
			TaxRateID: pgtype.Int4{Int32: iva16.ID, Valid: true}, RateMicros: pgtype.Int8{Int64: 160000, Valid: true}}, codeCheckViolation},
		{"tasa sin renglón del catálogo", sqlcgen.AddTaxProfileLineParams{TaxCode: catalog.TaxIVA, FactorType: "Tasa"}, codeCheckViolation},
		{"un impuesto que no está en c_Impuesto", sqlcgen.AddTaxProfileLineParams{TaxCode: "009", FactorType: "Exento"}, codeForeignKeyViolation},
		{"ISR exento: el ISR no se traslada, ni siquiera exento", sqlcgen.AddTaxProfileLineParams{TaxCode: catalog.TaxISR, FactorType: "Exento"}, codeForeignKeyViolation},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := db.Store.InCompany(ctx, a.company.ID, func(q *sqlcgen.Queries) error {
				p := tc.params
				p.CompanyID, p.ProfileID = a.company.ID, profile
				_, err := q.AddTaxProfileLine(ctx, p)
				return err
			})
			if code := sqlState(err); code != tc.wantCode {
				t.Fatalf("err = %v, se esperaba SQLSTATE %s", err, tc.wantCode)
			}
		})
	}

	t.Run("una clave de c_ObjetoImp que no existe", func(t *testing.T) {
		err := db.Store.InCompany(ctx, a.company.ID, func(q *sqlcgen.Queries) error {
			_, err := q.CreateTaxProfile(ctx, sqlcgen.CreateTaxProfileParams{CompanyID: a.company.ID, Name: "Otro", TaxObjectCode: "09", IncludedInPrice: true})
			return err
		})
		if code := sqlState(err); code != codeForeignKeyViolation {
			t.Fatalf("err = %v, se esperaba SQLSTATE %s", err, codeForeignKeyViolation)
		}
	})

	t.Run("B no ve los impuestos de los perfiles de A", func(t *testing.T) {
		err := db.Store.InCompany(ctx, b.company.ID, func(q *sqlcgen.Queries) error {
			lines, err := q.ListTaxProfileLines(ctx, a.company.ID)
			if len(lines) != 0 {
				t.Errorf("B vio %d renglones de A", len(lines))
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	})
}

// TestLoadMenuSkipsArchivedPieces comprueba que LoadMenu deja fuera lo que ya no está vigente (revisión de la 1.1.3):
// una sucursal cerrada es desconocida, los productos de una sección archivada no se venden y una opción por omisión
// archivada no se cobra (el cliente tiene que elegir). Se archiva con el administrador porque las consultas para
// archivar llegan con el editor del menú (1.3).
func TestLoadMenuSkipsArchivedPieces(t *testing.T) {
	db := storetest.New(t)
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	m := saveSmallMenu(t, db, a)
	ctx := t.Context()
	fish := catalog.QuoteRequest{ProductID: m.ceviche, BranchID: a.branch.ID, VariantID: m.liter, Quantity: 1,
		Selections: map[uuid.UUID][]uuid.UUID{m.seafood: {m.pescado}}}

	cases := []struct {
		name     string
		archive  string // La sentencia del administrador que archiva algo.
		req      catalog.QuoteRequest
		wantCode catalog.ErrorCode
	}{
		{"opción por omisión archivada: el cliente tiene que elegir el picor",
			"UPDATE options SET archived_at = now() WHERE id = '" + m.sin.String() + "'", fish, catalog.ErrMissingRequiredOption},
		{"sucursal cerrada: es desconocida",
			"UPDATE branches SET archived_at = now() WHERE id = '" + a.branch.ID.String() + "'", fish, catalog.ErrUnknownBranch},
		// Al final: sin el producto, Quote se detiene en UNKNOWN_PRODUCT antes de mirar la sucursal.
		{"sección archivada: sus productos ya no existen en el menú",
			"UPDATE categories SET archived_at = now() WHERE company_id = '" + a.company.ID.String() + "'", fish, catalog.ErrUnknownProduct},
	}
	// Antes de archivar nada, el pescado se vende.
	menu, err := db.Store.LoadMenu(ctx, a.company.ID, a.branch.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := menu.Quote(fish); err != nil {
		t.Fatalf("antes de archivar: %v", err)
	}
	// Los casos se acumulan en orden (cada uno archiva algo más), por eso el error esperado es el primero que aparece.
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := db.Admin.Exec(ctx, tc.archive); err != nil {
				t.Fatal(err)
			}
			menu, err := db.Store.LoadMenu(ctx, a.company.ID, a.branch.ID)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := menu.Quote(tc.req); codeOf(err) != tc.wantCode {
				t.Fatalf("err = %v, se esperaba %s", err, tc.wantCode)
			}
		})
	}
}
