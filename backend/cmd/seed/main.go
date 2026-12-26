// Command seed carga un catálogo en la base de datos: crea una empresa con sus sucursales (cada una con sus tres
// estaciones) y carga el menú. Sirve para la semilla de El Machín y para cargar el catálogo de ejemplo de la taquería
// en una empresa de prueba.
//
// Uso (desde la raíz del repositorio, con las variables de .env cargadas y las migraciones aplicadas):
//
//	go run ./backend/cmd/seed --catalog contracts/examples/pricing/el-machin/catalog.json \
//	  --company "Mariscos El Machín" --branch Matriz --folio MACH
//
//	go run ./backend/cmd/seed --catalog contracts/examples/pricing/taqueria/catalog.json --company "Taquería de prueba"
//
// Si el catálogo trae sucursales (la taquería: centro y norte), se crea una por cada una («Sucursal centro», folio
// CEN); si no trae, se crea una con --branch y --folio.
//
// Con --slug, cada sucursal queda con su página de pedidos (ADR-0029): si hay una sola sucursal, con esa dirección
// («--slug mariscos-el-machin» → /mariscos-el-machin); si hay varias, con la llave de cada una al final
// («--slug taqueria» → /taqueria-centro y /taqueria-norte). --logo-url y --brand-color ponen la marca de la empresa:
//
//	go run ./backend/cmd/seed --catalog contracts/examples/pricing/el-machin/catalog.json \
//	  --company "Mariscos El Machín" --branch Matriz --folio MACH --slug mariscos-el-machin --brand-color "#0e7490"
//
// Las direcciones se revisan antes de conectarse a la base (forma y palabras reservadas). Que no las use otra sucursal
// solo se sabe al guardarlas, después de cargar el menú: si una ya está en uso, el menú queda cargado sin página y el
// error dice en qué empresa, para ponerle otra dirección desde la API (PUT /v1/branches/{id}/storefront).
//
// Con --ordering, cada sucursal queda con sus horarios de pedidos en línea (ADR-0030), leídos de un archivo de
// contracts/examples/ordering/ (su campo settings). Se guardan al final, igual que la página; sin --ordering, la
// sucursal no recibe pedidos en línea hasta que alguien ponga sus horarios.
//
// Con --delivery, cada sucursal queda con su tarifario de envío (ADR-0032), leído del campo settings de un archivo de
// contracts/examples/delivery/. El punto de donde sale el reparto se da con --origin, un JSON con lat y lng: la ubicación
// de un negocio real se guarda en docs/datos/, que no se sube a git, y nunca en los ejemplos. Sin --origin se usa el punto
// inventado del ejemplo y el reporte lo avisa, porque con él los envíos de una dirección real salen mal.
//
// Cada corrida crea una empresa NUEVA: correrla dos veces deja dos empresas con el mismo menú (así se cargan el piloto
// y la taquería de prueba por separado). Para empezar de cero en desarrollo, ver base-de-datos.md §Desde cero.
//
// Se conecta con DATABASE_URL, el rol de la API (umami_app): la semilla pasa por Row Level Security y por las mismas
// llaves que el editor del menú. No lee menu-default.json ni datos del personal (CLAUDE.md, «Datos reales»).
package main

import (
	"context"       // Contexto con cancelación por Ctrl+C.
	"encoding/json" // Leer los horarios.
	"errors"        // errors.New para los errores de uso.
	"flag"          // flag: leer los argumentos --nombre valor.
	"fmt"           // Imprimir el reporte.
	"io"            // io.Writer: a dónde se escribe el reporte (la terminal o, en una prueba, un búfer).
	"maps"          // maps.Keys: las llaves de un mapa.
	"os"            // Argumentos, variables de entorno y salida.
	"os/signal"     // Ctrl+C.
	"slices"        // slices.Sorted: las llaves del mapa en orden.
	"strings"       // strings.ToUpper.
	"syscall"       // SIGTERM.
	"time"          // La hora de inicio del día de operación.
	"uuid"          // uuid.Nil: la semilla no es una persona.

	"github.com/bayalad7/umami/backend/internal/businessday"
	"github.com/bayalad7/umami/backend/internal/catalog/catalogfile"
	"github.com/bayalad7/umami/backend/internal/delivery"
	"github.com/bayalad7/umami/backend/internal/ordering"
	"github.com/bayalad7/umami/backend/internal/platform/config"
	"github.com/bayalad7/umami/backend/internal/store"
	"github.com/bayalad7/umami/backend/internal/storefront"
)

func main() {
	if err := run(os.Args[1:], os.LookupEnv, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "seed:", err)
		os.Exit(1)
	}
}

// options son los argumentos ya leídos.
type options struct {
	catalog, company, branch, folio, timezone, dayStart string
	// slug, logoURL y brandColor son la página de pedidos (vacíos: sin página ni marca).
	slug, logoURL, brandColor string
	// ordering es el archivo con los horarios de pedidos en línea (vacío: sin horarios).
	ordering string
	// delivery es el archivo con el tarifario de envío (vacío: sin tarifario) y origin, el del punto de partida (vacío: el
	// punto inventado que trae el tarifario).
	delivery, origin string
}

// parse lee los argumentos. flag.NewFlagSet crea un lector propio (y no el global del programa), para que las
// pruebas lo puedan llamar varias veces. ContinueOnError hace que devuelva el error en lugar de terminar el programa.
func parse(args []string) (options, error) {
	var o options
	fs := flag.NewFlagSet("seed", flag.ContinueOnError)
	// Cada fs.StringVar dice: el argumento --nombre va en esta variable, con este valor por omisión y esta ayuda.
	fs.StringVar(&o.catalog, "catalog", "", "ruta del catalog.json a cargar (obligatorio)")
	fs.StringVar(&o.company, "company", "", "nombre de la empresa nueva (obligatorio)")
	fs.StringVar(&o.branch, "branch", "Matriz", "nombre de la sucursal, si el catálogo no trae sucursales")
	fs.StringVar(&o.folio, "folio", "", "prefijo de folios de esa sucursal, en mayúsculas (obligatorio si el catálogo no trae sucursales)")
	fs.StringVar(&o.timezone, "timezone", "America/Mexico_City", "zona horaria IANA de las sucursales")
	fs.StringVar(&o.dayStart, "day-start", "05:00", "hora local en que empieza el día de operación (HH:MM)")
	fs.StringVar(&o.slug, "slug", "", "dirección de la página de pedidos (con varias sucursales, se le agrega la llave de cada una)")
	fs.StringVar(&o.logoURL, "logo-url", "", "dirección https del logo de la empresa")
	fs.StringVar(&o.brandColor, "brand-color", "", "color de la marca, como #0e7490")
	fs.StringVar(&o.ordering, "ordering", "", "ruta de un archivo de contracts/examples/ordering/ con los horarios de pedidos en línea")
	fs.StringVar(&o.delivery, "delivery", "", "ruta de un archivo de contracts/examples/delivery/ con el tarifario de envío")
	fs.StringVar(&o.origin, "origin", "", "ruta de un JSON con lat y lng: de dónde sale el reparto (sin él, el punto inventado de --delivery)")
	if err := fs.Parse(args); err != nil {
		return o, err
	}
	if o.catalog == "" || o.company == "" {
		return o, errors.New("faltan --catalog y --company")
	}
	if o.origin != "" && o.delivery == "" {
		return o, errors.New("--origin va junto con --delivery: el punto de partida se guarda con el tarifario")
	}
	// La marca se revisa aquí, con las mismas reglas que la API, para no conectarse a la base si viene mal.
	if o.logoURL != "" && !storefront.ValidLogoURL(o.logoURL) {
		return o, fmt.Errorf("--logo-url=%q tiene que ser una dirección https", o.logoURL)
	}
	if o.brandColor != "" {
		color, ok := storefront.NormalizeColor(o.brandColor)
		if !ok {
			return o, fmt.Errorf("--brand-color=%q se escribe como #0e7490", o.brandColor)
		}
		o.brandColor = color
	}
	return o, nil
}

// slugFor arma la dirección de una sucursal: la de --slug si es la única sucursal, o «<slug>-<llave>» si hay varias.
// Devuelve un error con la razón si la dirección no es válida o es una palabra reservada.
func slugFor(base, key string, several bool) (string, error) {
	slug := base
	if several {
		slug = base + "-" + key
	}
	// NormalizeSlug devuelve la dirección en minúsculas y, si no sirve, por qué (storefront.SlugProblem).
	normalized, problem := storefront.NormalizeSlug(slug)
	switch problem {
	case storefront.SlugOK:
		return normalized, nil
	case storefront.SlugReserved:
		return "", fmt.Errorf("la dirección %q es una palabra reservada de Umami; elige otra con --slug", slug)
	default:
		return "", fmt.Errorf("la dirección %q no sirve: de %d a %d letras minúsculas, números o guiones, sin guion al inicio ni al final",
			slug, storefront.MinSlugLength, storefront.MaxSlugLength)
	}
}

// readOrdering lee los horarios de un archivo de contracts/examples/ordering/ (solo su campo settings) y los revisa con
// las mismas reglas que la API, con el reloj que van a tener las sucursales nuevas.
func readOrdering(path, timezone string, dayStart time.Duration) (ordering.Settings, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return ordering.Settings{}, err
	}
	var f struct {
		Settings *ordering.Settings `json:"settings"`
	}
	if err := json.Unmarshal(data, &f); err != nil {
		return ordering.Settings{}, fmt.Errorf("leer %s: %w", path, err)
	}
	if f.Settings == nil {
		return ordering.Settings{}, fmt.Errorf("%s no trae settings", path)
	}
	clock, err := businessday.NewClock(timezone, dayStart)
	if err != nil {
		return ordering.Settings{}, err
	}
	if problems := f.Settings.Validate(clock); len(problems) > 0 {
		return ordering.Settings{}, fmt.Errorf("los horarios de %s tienen problemas; el primero, en settings%s", path, problems[0].Pointer)
	}
	return *f.Settings, nil
}

// readDelivery lee el tarifario de un archivo de contracts/examples/delivery/ y el punto de partida de originPath (o, si
// viene vacío, el inventado del mismo archivo), y los revisa con las mismas reglas que la API.
func readDelivery(path, originPath string) (delivery.Settings, delivery.Point, error) {
	fail := func(err error) (delivery.Settings, delivery.Point, error) {
		return delivery.Settings{}, delivery.Point{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return fail(err)
	}
	// Los punteros distinguen «no viene» de «viene en cero»: 0 es una latitud válida.
	type point struct {
		Lat *float64 `json:"lat"`
		Lng *float64 `json:"lng"`
	}
	var f struct {
		Origin   point              `json:"origin"`
		Settings *delivery.Settings `json:"settings"`
	}
	if err := json.Unmarshal(data, &f); err != nil {
		return fail(fmt.Errorf("leer %s: %w", path, err))
	}
	if f.Settings == nil {
		return fail(fmt.Errorf("%s no trae settings", path))
	}
	if problems := f.Settings.Validate(); len(problems) > 0 {
		return fail(fmt.Errorf("el tarifario de %s tiene problemas; el primero, en settings%s", path, problems[0].Pointer))
	}
	from, at := path, f.Origin
	if originPath != "" {
		from, at = originPath, point{}
		data, err := os.ReadFile(originPath)
		if err != nil {
			return fail(err)
		}
		if err := json.Unmarshal(data, &at); err != nil {
			return fail(fmt.Errorf("leer %s: %w", originPath, err))
		}
	}
	// El error dice en qué archivo está, sin escribir el punto: puede ser el de un negocio real.
	if at.Lat == nil || at.Lng == nil {
		return fail(fmt.Errorf("%s no trae el punto de partida (lat y lng)", from))
	}
	origin, ok := delivery.NewPoint(*at.Lat, *at.Lng)
	if !ok {
		return fail(fmt.Errorf("el punto de partida de %s no es una ubicación", from))
	}
	return *f.Settings, origin, nil
}

// folioFor arma el prefijo de folios de una sucursal a partir de su llave: hasta tres letras o dígitos en mayúsculas
// (branches.folio_prefix solo acepta A-Z y 0-9, hasta 8). Si ya se usó, le agrega un número («NOR», «NOR2»); si la
// llave no tiene ninguna letra válida, usa «SUC». used guarda los ya usados en esta carga.
func folioFor(key string, used map[string]bool) string {
	var base []rune
	for _, r := range strings.ToUpper(key) {
		if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			base = append(base, r)
			if len(base) == 3 {
				break
			}
		}
	}
	prefix := string(base)
	if prefix == "" {
		prefix = "SUC"
	}
	folio := prefix
	for n := 2; used[folio]; n++ {
		folio = fmt.Sprintf("%s%d", prefix, n)
	}
	used[folio] = true
	return folio
}

// run hace el trabajo. Recibe la función que lee variables de entorno y a dónde escribir, para poder probarlo.
func run(args []string, lookup config.LookupFunc, out io.Writer) error {
	o, err := parse(args)
	if err != nil {
		return err
	}
	// time.Parse con el formato «15:04» lee una hora HH:MM. En Go el formato se escribe con una fecha de ejemplo fija
	// (las 15:04 del 2 de enero de 2006), no con letras.
	start, err := time.Parse("15:04", o.dayStart)
	if err != nil {
		return fmt.Errorf("--day-start=%q no es una hora HH:MM", o.dayStart)
	}
	f, err := catalogfile.Read(o.catalog)
	if err != nil {
		return err
	}

	opts := store.ImportOptions{
		CompanyName: o.company, Timezone: o.timezone,
		BusinessDayStartsAt: time.Duration(start.Hour())*time.Hour + time.Duration(start.Minute())*time.Minute,
	}
	if len(f.Branches) == 0 {
		if o.folio == "" {
			return errors.New("el catálogo no trae sucursales: falta --folio para la sucursal " + o.branch)
		}
		opts.Branches = []store.ImportBranch{{Name: o.branch, FolioPrefix: o.folio}}
	}
	// Las sucursales del catálogo, en orden alfabético (recorrer un mapa no tiene orden fijo, y así los prefijos que
	// se numeran salen siempre igual).
	used := map[string]bool{}
	for _, key := range slices.Sorted(maps.Keys(f.Branches)) {
		opts.Branches = append(opts.Branches, store.ImportBranch{Key: key, Name: "Sucursal " + key, FolioPrefix: folioFor(key, used)})
	}

	// Las direcciones de las sucursales, revisadas antes de conectarse a la base (por la Key de cada una).
	slugs := map[string]string{}
	if o.slug != "" {
		for _, b := range opts.Branches {
			slug, err := slugFor(o.slug, b.Key, len(opts.Branches) > 1)
			if err != nil {
				return err
			}
			slugs[b.Key] = slug
		}
	}

	// Los horarios, también antes de conectarse.
	var hours *ordering.Settings
	if o.ordering != "" {
		settings, err := readOrdering(o.ordering, opts.Timezone, opts.BusinessDayStartsAt)
		if err != nil {
			return err
		}
		hours = &settings
	}

	// Y el tarifario de envío con su punto de partida.
	var rates delivery.Settings
	var origin delivery.Point
	if o.delivery != "" {
		if rates, origin, err = readDelivery(o.delivery, o.origin); err != nil {
			return err
		}
	}

	cfg, err := config.Load(lookup)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	pool, err := store.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	st := store.New(pool)
	report, err := st.ImportCatalog(ctx, f, opts)
	if err != nil {
		return err
	}
	if err := setStorefront(ctx, st, report, o, slugs); err != nil {
		// El menú ya quedó cargado: se dice cuál empresa es para poder ponerle la página desde la API.
		return fmt.Errorf("el menú quedó cargado en la empresa %s, pero no su página de pedidos: %w", report.CompanyID, err)
	}
	if hours != nil {
		for _, b := range opts.Branches {
			// Versión 0: la sucursal es nueva y nadie la ha configurado. uuid.Nil() = lo hizo la semilla.
			if err := st.SaveOnlineOrdering(ctx, report.CompanyID, uuid.Nil(), report.Branches[b.Key], 0, *hours); err != nil {
				return fmt.Errorf("el menú quedó cargado en la empresa %s, pero no sus horarios: %w", report.CompanyID, err)
			}
		}
	}
	if o.delivery != "" {
		for _, b := range opts.Branches {
			if err := st.SaveDelivery(ctx, report.CompanyID, uuid.Nil(), report.Branches[b.Key], 0, origin, rates); err != nil {
				return fmt.Errorf("el menú quedó cargado en la empresa %s, pero no su tarifario de envío: %w", report.CompanyID, err)
			}
		}
	}
	fmt.Fprintf(out, "Empresa %q: %s\n", o.company, report.CompanyID)
	for _, b := range opts.Branches {
		fmt.Fprintf(out, "  Sucursal %q (folio %s): %s\n", b.Name, b.FolioPrefix, report.Branches[b.Key])
		if slug, ok := slugs[b.Key]; ok {
			fmt.Fprintf(out, "    Página de pedidos: /%s\n", slug)
		}
	}
	if hours != nil {
		fmt.Fprintf(out, "Pedidos en línea: %d horarios y %d formas de pago por sucursal.\n", len(hours.Hours), len(hours.PaymentOptions))
	}
	if o.delivery != "" {
		from := "el de " + o.origin
		if o.origin == "" {
			from = "INVENTADO (el del ejemplo): los envíos a una dirección real saldrán mal; usa --origin"
		}
		fmt.Fprintf(out, "Envío: %d renglones en el tarifario por sucursal; punto de partida %s.\n", len(rates.Normal.Bands), from)
	}
	if o.logoURL != "" || o.brandColor != "" {
		fmt.Fprintf(out, "Marca: logo %q, color %q.\n", o.logoURL, o.brandColor)
	}
	fmt.Fprintf(out, "Cargado: %d productos, %d presentaciones, %d grupos, %d opciones, %d reglas, %d condiciones, %d estaciones; versión del menú %d.\n",
		report.Products, report.Variants, report.Groups, report.Options, report.Rules, report.Conditions, report.Stations, report.SnapshotVersion)
	for _, w := range report.Warnings {
		fmt.Fprintf(out, "  Aviso %s: %s\n", w.Code, w.Message)
	}
	return nil
}

// setStorefront pone la marca de la empresa y la dirección de cada sucursal con las mismas funciones del store que usa
// la API (UpdateBrand y SetBranchSlug), después de cargar el menú. Sin --slug, --logo-url ni --brand-color no hace nada.
func setStorefront(ctx context.Context, st *store.Store, report store.ImportReport, o options, slugs map[string]string) error {
	if o.logoURL != "" || o.brandColor != "" {
		// Solo se marca lo que vino: un logo sin color deja el color como esté (y al revés).
		var u storefront.BrandUpdate
		if o.logoURL != "" {
			u.SetLogoURL, u.LogoURL = true, &o.logoURL
		}
		if o.brandColor != "" {
			u.SetBrandColor, u.BrandColor = true, &o.brandColor
		}
		if _, err := st.UpdateBrand(ctx, report.CompanyID, u); err != nil {
			return err
		}
	}
	// En orden alfabético de llave, para que un error salga siempre en la misma sucursal.
	for _, key := range slices.Sorted(maps.Keys(slugs)) {
		slug := slugs[key]
		if err := st.SetBranchSlug(ctx, report.CompanyID, report.Branches[key], &slug); err != nil {
			if errors.Is(err, storefront.ErrSlugInUse) {
				return fmt.Errorf("otra sucursal ya usa la dirección %q", slug)
			}
			return err
		}
	}
	return nil
}
