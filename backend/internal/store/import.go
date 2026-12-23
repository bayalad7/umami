package store

import (
	"context"       // Cancelación.
	"encoding/json" // El catálogo completo como versión guardada (menu_snapshots.data).
	"errors"        // errors.New para los errores de la importación.
	"fmt"           // Mensajes con contexto.
	"time"          // La hora de inicio del día de operación.
	"uuid"          // Ids.

	"github.com/jackc/pgx/v5/pgtype" // Tipos de PostgreSQL que pueden ser nulos.

	"github.com/bayalad7/umami/backend/internal/catalog"
	"github.com/bayalad7/umami/backend/internal/catalog/catalogfile"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
)

// ImportBranch es una sucursal que crea la importación. Key es la llave de la sucursal en el catálogo («norte»), para
// cargar sus ajustes; vacía si el catálogo no tiene sucursales (El Machín).
type ImportBranch struct {
	Key         string
	Name        string
	FolioPrefix string
}

// ImportOptions dice dónde cargar el catálogo.
type ImportOptions struct {
	// CompanyID es la empresa en la que se carga. uuid.Nil() = crear una nueva con CompanyName.
	CompanyID   uuid.UUID
	CompanyName string
	// Branches son las sucursales que se crean, con sus tres estaciones. Tiene que haber una por cada sucursal del
	// catálogo y, si el catálogo no tiene sucursales, al menos una sin Key.
	Branches []ImportBranch
	// Timezone y BusinessDayStartsAt son los de las sucursales nuevas.
	Timezone            string
	BusinessDayStartsAt time.Duration // Desde la medianoche: 5 * time.Hour = 05:00.
}

// ImportReport dice qué se cargó.
type ImportReport struct {
	CompanyID uuid.UUID
	// Branches son los ids de las sucursales creadas, por su Key ("" si el catálogo no tiene sucursales).
	Branches map[string]uuid.UUID
	// Keys traduce entre las llaves del catálogo y los ids que les dio la base.
	Keys *catalogfile.Keys
	// Cuántas filas de cada tipo se crearon.
	Products, Variants, Groups, Options, Rules, Conditions, Stations int
	// Warnings son los avisos de catalog.Validate (por ejemplo, combinaciones sin precio, que no se ofrecen).
	Warnings []catalog.Problem
	// SnapshotVersion es la versión del menú que se guardó con el catálogo tal cual (formato seed, no se restaura) y
	// EditableVersion, la que se guarda enseguida en el formato del editor (umami.menu/1, se puede restaurar).
	SnapshotVersion int32
	EditableVersion int32
}

// defaultStations son las tres estaciones que se crean en cada sucursal, con sus minutos de fábrica para marcar una
// comanda como retrasada (D4 de conceptos/estados.md: frío 20, caliente 20, barra 10).
var defaultStations = []struct {
	name, kind string
	lateAfter  int32
}{
	{"Barra fría", "cold", 20},
	{"Cocina caliente", "hot", 20},
	{"Barra de bebidas", "bar", 10},
}

// ErrMenuAlreadyLoaded se devuelve si la empresa ya tiene productos: importar dos veces duplicaría el menú.
var ErrMenuAlreadyLoaded = errors.New("store: la empresa ya tiene menú; la importación no lo reemplaza")

// ImportCatalog carga un catálogo (el formato de contracts/examples/pricing/) en la base: la empresa (si es nueva),
// sus sucursales con tres estaciones, su perfil de impuesto, el menú completo, los ajustes de cada sucursal y una
// versión guardada del menú.
//
// Cómo funciona: todo corre en UNA transacción de la empresa (InCompany). Al final se lee el menú recién guardado con
// las mismas consultas que LoadMenu y se valida (catalog.Validate); si hay errores, o si algo del catálogo no se puede
// cargar (una presentación sin unit, una sucursal del catálogo sin sucursal que la reciba, un impuesto que no está en el
// catálogo del SAT), se deshace todo y no queda nada a medias. Lo que no se puede cargar se reporta, no se inventa.
//
// Por qué así: la semilla de El Machín (cmd/seed) y las pruebas cargan el menú por el mismo camino que lo cargará el
// editor del menú, con RLS y las llaves de la base, en lugar de escribir SQL a mano.
func (s *Store) ImportCatalog(ctx context.Context, f *catalogfile.File, opts ImportOptions) (ImportReport, error) {
	report := ImportReport{Branches: map[string]uuid.UUID{}, Keys: catalogfile.NewKeys()}
	if err := checkImport(f, opts); err != nil {
		return report, err
	}
	newCompany := opts.CompanyID == uuid.Nil()
	companyID := opts.CompanyID
	if newCompany {
		companyID = uuid.NewV7()
	}
	report.CompanyID = companyID

	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		if newCompany {
			if _, err := q.CreateCompany(ctx, sqlcgen.CreateCompanyParams{ID: companyID, Name: opts.CompanyName}); err != nil {
				return fmt.Errorf("crear la empresa: %w", err)
			}
		} else {
			// Contamos también lo archivado: un menú archivado sigue ocupando los nombres únicos.
			existing, err := q.CountProducts(ctx, companyID)
			if err != nil {
				return err
			}
			if existing > 0 {
				return ErrMenuAlreadyLoaded
			}
		}
		if err := importBranches(ctx, q, companyID, f, opts, &report); err != nil {
			return err
		}
		taxProfile, err := importTaxProfile(ctx, q, companyID, f)
		if err != nil {
			return err
		}
		if err := importMenu(ctx, q, companyID, taxProfile, f, &report); err != nil {
			return err
		}
		if err := importAdjustments(ctx, q, companyID, f, &report); err != nil {
			return err
		}
		return validateImported(ctx, q, companyID, f, &report)
	})
	if err != nil {
		return ImportReport{}, fmt.Errorf("store: no se pudo importar el catálogo %q: %w", f.Catalog, err)
	}
	return report, nil
}

// checkImport revisa, antes de tocar la base, lo que se puede saber del archivo y de las opciones: que estén la
// empresa, las sucursales, la moneda y la clase de cada presentación, y que el catálogo armado en memoria pase
// catalog.Validate. Así una referencia rota (una regla con una presentación mal escrita) o dos reglas para la misma
// combinación se reportan en español, con sus nombres, sin escribir nada. La validación del final de la importación
// queda como segunda barrera, sobre lo que de verdad quedó en la base.
func checkImport(f *catalogfile.File, opts ImportOptions) error {
	var problems []error
	if f.Currency == "" {
		problems = append(problems, errors.New("el catálogo no dice su moneda (currency)"))
	}
	if opts.CompanyID == uuid.Nil() && opts.CompanyName == "" {
		problems = append(problems, errors.New("falta el nombre de la empresa nueva"))
	}
	if len(opts.Branches) == 0 {
		problems = append(problems, errors.New("hace falta al menos una sucursal"))
	}
	given := map[string]bool{}
	for _, b := range opts.Branches {
		given[b.Key] = true
	}
	for key := range f.Branches {
		if !given[key] {
			problems = append(problems, fmt.Errorf("el catálogo tiene la sucursal %q y no hay una sucursal que la reciba", key))
		}
	}
	for _, p := range f.Products {
		for _, v := range p.Variants {
			if v.Unit != "size" && v.Unit != "piece" && v.Unit != "unit" {
				problems = append(problems, fmt.Errorf("la presentación %s/%s no dice su unit (size, piece o unit)", p.Key, v.Key))
			}
		}
		if p.Station != "cold" && p.Station != "hot" && p.Station != "bar" {
			problems = append(problems, fmt.Errorf("el producto %s tiene la estación %q (se esperaba cold, hot o bar)", p.Key, p.Station))
		}
	}
	// El catálogo en memoria, con ids de mentiras: lo que importa es que Validate encuentre lo que no cuadra. Una llave
	// que no existe (una presentación mal escrita) recibe un id nuevo que no es de nadie, y Validate lo reporta.
	for _, pr := range f.Menu(catalogfile.NewKeys()).Validate() {
		if pr.Severity == catalog.SeverityError {
			problems = append(problems, fmt.Errorf("%s: %s", pr.Code, pr.Message))
		}
	}
	return errors.Join(problems...)
}

// importBranches crea las sucursales con sus tres estaciones.
func importBranches(ctx context.Context, q *sqlcgen.Queries, companyID uuid.UUID, f *catalogfile.File, opts ImportOptions, report *ImportReport) error {
	for _, b := range opts.Branches {
		branch, err := q.CreateBranch(ctx, sqlcgen.CreateBranchParams{
			CompanyID: companyID, Name: b.Name, FolioPrefix: b.FolioPrefix, Timezone: opts.Timezone,
			// pgtype.Time guarda la hora en microsegundos desde la medianoche.
			BusinessDayStartsAt: pgtype.Time{Microseconds: opts.BusinessDayStartsAt.Microseconds(), Valid: true},
			Currency:            f.Currency,
		})
		if err != nil {
			return fmt.Errorf("crear la sucursal %q: %w", b.Name, err)
		}
		report.Branches[b.Key] = branch.ID
		for i, st := range defaultStations {
			if _, err := q.CreateStation(ctx, sqlcgen.CreateStationParams{
				CompanyID: companyID, BranchID: branch.ID, Name: st.name, Kind: st.kind,
				LateEnabled: true, LateAfterMinutes: st.lateAfter, Sort: int32(i),
			}); err != nil {
				return fmt.Errorf("crear la estación %q: %w", st.name, err)
			}
			report.Stations++
		}
	}
	return nil
}

// importTaxProfile crea el perfil de impuesto del catálogo: IVA trasladado con la tasa del catálogo (tax_rate_bps),
// buscada en c_TasaOCuota. Un catálogo de ejemplo tiene un solo impuesto para todo el menú.
func importTaxProfile(ctx context.Context, q *sqlcgen.Queries, companyID uuid.UUID, f *catalogfile.File) (uuid.UUID, error) {
	return createVATProfile(ctx, q, companyID, f.TaxRateBps, f.PricesIncludeTax)
}

// createVATProfile crea un perfil de impuestos que traslada solo IVA a la tasa rateBps (puntos base: 1600 = 16 %),
// buscando su renglón en el catálogo c_TasaOCuota del SAT y validándolo (catalog.ValidateTaxProfile).
func createVATProfile(ctx context.Context, q *sqlcgen.Queries, companyID uuid.UUID, rateBps int64, includedInPrice bool) (uuid.UUID, error) {
	rows, err := q.ListTaxRates(ctx)
	if err != nil {
		return uuid.Nil(), err
	}
	rates := make([]catalog.TaxRate, 0, len(rows))
	for _, r := range rows {
		rates = append(rates, catalog.TaxRate{ID: r.ID, TaxCode: r.TaxCode, FactorType: catalog.FactorType(r.FactorType),
			IsRange: r.IsRange, MinMicros: r.MinMicros.Int64, MaxMicros: r.MaxMicros, AllowsTransfer: r.AllowsTransfer})
	}
	// Puntos base a millonésimas: 1600 (16 %) × 100 = 160000 (0.160000).
	micros := rateBps * 100
	line := catalog.TaxLine{TaxCode: catalog.TaxIVA, FactorType: catalog.FactorRate, RateMicros: micros}
	if r, ok := catalog.FindTaxRate(rates, line.TaxCode, line.FactorType, micros); ok {
		line.RateID = r.ID
	}
	if problems := catalog.ValidateTaxProfile(catalog.TaxObjectSubject, []catalog.TaxLine{line}, rates); len(problems) > 0 {
		return uuid.Nil(), fmt.Errorf("el impuesto no se puede cargar: %s", problems[0].Message)
	}
	name := "IVA " + catalog.FormatPercent(micros)
	profile, err := q.CreateTaxProfile(ctx, sqlcgen.CreateTaxProfileParams{
		CompanyID: companyID, Name: name, TaxObjectCode: catalog.TaxObjectSubject, IncludedInPrice: includedInPrice,
	})
	if err != nil {
		return uuid.Nil(), err
	}
	_, err = q.AddTaxProfileLine(ctx, sqlcgen.AddTaxProfileLineParams{
		CompanyID: companyID, ProfileID: profile, TaxCode: line.TaxCode, FactorType: string(line.FactorType),
		TaxRateID: pgtype.Int4{Int32: line.RateID, Valid: true}, RateMicros: pgtype.Int8{Int64: micros, Valid: true},
	})
	return profile, err
}

// CreateVATProfile crea en la empresa un perfil de impuestos de solo IVA a la tasa rateBps, con precios que lo
// incluyen. Mientras la API no edite perfiles (P-078), lo usan la semilla y los datos ficticios para preparar una
// empresa antes de cargar su menú por la API.
func (s *Store) CreateVATProfile(ctx context.Context, companyID uuid.UUID, rateBps int64) (uuid.UUID, error) {
	var id uuid.UUID
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		var err error
		id, err = createVATProfile(ctx, q, companyID, rateBps, true)
		return err
	})
	if err != nil {
		return uuid.Nil(), fmt.Errorf("store: crear el perfil de IVA: %w", err)
	}
	return id, nil
}

// importMenu crea las secciones, los productos y todo lo de cada producto, registrando en report.Keys el id que la
// base le dio a cada llave del catálogo.
func importMenu(ctx context.Context, q *sqlcgen.Queries, companyID, taxProfile uuid.UUID, f *catalogfile.File, report *ImportReport) error {
	keys := report.Keys
	categories := map[string]uuid.UUID{} // Sección por nombre, en el orden en que aparece.
	for pi, p := range f.Products {
		category, ok := categories[p.Category]
		if !ok {
			id, err := q.CreateCategory(ctx, sqlcgen.CreateCategoryParams{CompanyID: companyID, Name: p.Category, Sort: int32(len(categories))})
			if err != nil {
				return fmt.Errorf("crear la sección %q: %w", p.Category, err)
			}
			category, categories[p.Category] = id, id
		}
		productID, err := q.CreateProduct(ctx, sqlcgen.CreateProductParams{
			CompanyID: companyID, CategoryID: category, Name: p.Name, StationKind: p.Station, TaxProfileID: taxProfile, Sort: int32(pi),
		})
		if err != nil {
			return fmt.Errorf("crear el producto %s: %w", p.Key, err)
		}
		keys.Set(catalogfile.ProductKey(p.Key), productID)
		report.Products++

		for vi, v := range p.Variants {
			id, err := q.CreateVariant(ctx, sqlcgen.CreateVariantParams{CompanyID: companyID, ProductID: productID, Name: v.Name, Unit: v.Unit, Sort: int32(vi)})
			if err != nil {
				return fmt.Errorf("crear la presentación %s/%s: %w", p.Key, v.Key, err)
			}
			keys.Set(catalogfile.VariantKey(p.Key, v.Key), id)
			report.Variants++
		}

		for gi, g := range p.OptionGroups {
			groupID, err := q.CreateOptionGroup(ctx, sqlcgen.CreateOptionGroupParams{
				CompanyID: companyID, ProductID: productID, Name: g.Name, Min: int32(g.Min), Max: int32(g.Max), AllowRepeats: g.AllowRepeats, Sort: int32(gi),
			})
			if err != nil {
				return fmt.Errorf("crear el grupo %s/%s: %w", p.Key, g.Key, err)
			}
			keys.Set(catalogfile.GroupKey(p.Key, g.Key), groupID)
			report.Groups++
			for oi, o := range g.Options {
				id, err := q.CreateOption(ctx, sqlcgen.CreateOptionParams{CompanyID: companyID, GroupID: groupID, Name: o.Name, PriceDeltaCents: o.PriceDeltaCents, Sort: int32(oi)})
				if err != nil {
					return fmt.Errorf("crear la opción %s/%s/%s: %w", p.Key, g.Key, o.Key, err)
				}
				keys.Set(catalogfile.OptionKey(p.Key, g.Key, o.Key), id)
				report.Options++
			}
			// La opción por omisión, después de crear las opciones (la llave exige que sea de este grupo).
			if g.Default != nil {
				def := keys.ID(catalogfile.OptionKey(p.Key, g.Key, *g.Default))
				if _, err := q.SetGroupDefault(ctx, sqlcgen.SetGroupDefaultParams{CompanyID: companyID, ID: groupID, DefaultOptionID: &def}); err != nil {
					return fmt.Errorf("poner la opción por omisión de %s/%s: %w", p.Key, g.Key, err)
				}
			}
			for _, vk := range g.AppliesToVariants {
				if err := q.ApplyGroupToVariant(ctx, sqlcgen.ApplyGroupToVariantParams{
					CompanyID: companyID, ProductID: productID, GroupID: groupID, VariantID: keys.ID(catalogfile.VariantKey(p.Key, vk)),
				}); err != nil {
					return fmt.Errorf("aplicar %s/%s a la presentación %s: %w", p.Key, g.Key, vk, err)
				}
			}
		}

		for _, r := range p.PriceRules {
			params := sqlcgen.CreatePriceRuleParams{CompanyID: companyID, ProductID: productID, PriceCents: r.PriceCents}
			if r.Variant != nil {
				v := keys.ID(catalogfile.VariantKey(p.Key, *r.Variant))
				params.VariantID = &v
			}
			ruleID, err := q.CreatePriceRule(ctx, params)
			if err != nil {
				return fmt.Errorf("crear la regla %s: %w", r.Key, err)
			}
			keys.Set(catalogfile.RuleKey(r.Key), ruleID)
			report.Rules++
			for _, c := range r.When {
				kind, n, option, ok := c.Kind()
				if !ok {
					return fmt.Errorf("la regla %s tiene una condición sin tipo", r.Key)
				}
				cond := sqlcgen.AddRuleConditionParams{CompanyID: companyID, ProductID: productID, RuleID: ruleID,
					GroupID: keys.ID(catalogfile.GroupKey(p.Key, c.Group)), Kind: string(kind)}
				if kind == catalog.Includes {
					o := keys.ID(catalogfile.OptionKey(p.Key, c.Group, option))
					cond.OptionID = &o
				} else {
					cond.N = pgtype.Int4{Int32: int32(n), Valid: true}
				}
				if err := q.AddRuleCondition(ctx, cond); err != nil {
					return fmt.Errorf("agregar una condición a la regla %s: %w", r.Key, err)
				}
				report.Conditions++
			}
		}
	}
	return nil
}

// importAdjustments carga los ajustes de cada sucursal del catálogo: productos que no vende y precios propios.
func importAdjustments(ctx context.Context, q *sqlcgen.Queries, companyID uuid.UUID, f *catalogfile.File, report *ImportReport) error {
	for key, b := range f.Branches {
		branchID := report.Branches[key]
		report.Keys.Set(catalogfile.BranchKey(key), branchID)
		for _, pk := range b.DisabledProducts {
			if err := q.SetBranchProduct(ctx, sqlcgen.SetBranchProductParams{
				CompanyID: companyID, BranchID: branchID, ProductID: report.Keys.ID(catalogfile.ProductKey(pk)), Enabled: false,
			}); err != nil {
				return fmt.Errorf("quitar %s de la sucursal %s: %w", pk, key, err)
			}
		}
		for rk, cents := range b.PriceOverrides {
			if err := q.SetBranchPriceOverride(ctx, sqlcgen.SetBranchPriceOverrideParams{
				CompanyID: companyID, BranchID: branchID, RuleID: report.Keys.ID(catalogfile.RuleKey(rk)), PriceCents: cents,
			}); err != nil {
				return fmt.Errorf("poner el precio de %s en la sucursal %s: %w", rk, key, err)
			}
		}
	}
	return nil
}

// validateImported lee el menú recién guardado (en la misma transacción, con las consultas de LoadMenu), lo valida y
// guarda la versión del menú. Con errores de validación, devuelve error y la transacción se deshace.
func validateImported(ctx context.Context, q *sqlcgen.Queries, companyID uuid.UUID, f *catalogfile.File, report *ImportReport) error {
	menu, err := loadMenu(ctx, q, companyID, uuid.Nil())
	if err != nil {
		return err
	}
	// Los ajustes de todas las sucursales, para que Validate también los revise.
	for _, branchID := range report.Branches {
		withBranch, err := loadMenu(ctx, q, companyID, branchID)
		if err != nil {
			return err
		}
		menu.Branches[branchID] = withBranch.Branches[branchID]
	}
	var errs []error
	for _, p := range menu.Validate() {
		if p.Severity == catalog.SeverityError {
			errs = append(errs, fmt.Errorf("%s: %s", p.Code, p.Message))
		} else {
			report.Warnings = append(report.Warnings, p)
		}
	}
	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("el menú cargado no pasa la validación: %w", err)
	}

	data, err := json.Marshal(f)
	if err != nil {
		return err
	}
	// El candado del menú de la empresa (P-059): la versión se numera con max + 1 y nadie más puede guardar a la vez.
	if err := q.LockCompanyMenu(ctx, companyID); err != nil {
		return fmt.Errorf("tomar el candado del menú: %w", err)
	}
	// La versión de la semilla guarda el catálogo tal cual (formato «seed», con llaves de texto): no se restaura.
	snapshot, err := q.CreateMenuSnapshot(ctx, sqlcgen.CreateMenuSnapshotParams{
		CompanyID: companyID, Format: "seed", Data: data, Label: pgtype.Text{String: "Semilla: " + f.Catalog, Valid: true},
	})
	if err != nil {
		return fmt.Errorf("guardar la versión del menú: %w", err)
	}
	report.SnapshotVersion = snapshot.Version
	// Y enseguida una versión en el formato del editor (umami.menu/1), con los ids de la base: esa sí se puede restaurar
	// (P-059). La de la semilla queda como registro de qué catálogo se cargó.
	editable, err := writeSnapshot(ctx, q, companyID, uuid.Nil(), "Semilla: "+f.Catalog+" (versión del editor)")
	if err != nil {
		return err
	}
	report.EditableVersion = int32(editable)
	return nil
}
