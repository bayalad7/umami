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
// Cada corrida crea una empresa NUEVA: correrla dos veces deja dos empresas con el mismo menú (así se cargan el piloto
// y la taquería de prueba por separado). Para empezar de cero en desarrollo, ver base-de-datos.md §Desde cero.
//
// Se conecta con DATABASE_URL, el rol de la API (umami_app): la semilla pasa por Row Level Security y por las mismas
// llaves que el editor del menú. No lee menu-default.json ni datos del personal (CLAUDE.md, «Datos reales»).
package main

import (
	"context"   // Contexto con cancelación por Ctrl+C.
	"errors"    // errors.New para los errores de uso.
	"flag"      // flag: leer los argumentos --nombre valor.
	"fmt"       // Imprimir el reporte.
	"io"        // io.Writer: a dónde se escribe el reporte (la terminal o, en una prueba, un búfer).
	"maps"      // maps.Keys: las llaves de un mapa.
	"os"        // Argumentos, variables de entorno y salida.
	"os/signal" // Ctrl+C.
	"slices"    // slices.Sorted: las llaves del mapa en orden.
	"strings"   // strings.ToUpper.
	"syscall"   // SIGTERM.
	"time"      // La hora de inicio del día de operación.

	"github.com/bayalad7/umami/backend/internal/catalog/catalogfile"
	"github.com/bayalad7/umami/backend/internal/platform/config"
	"github.com/bayalad7/umami/backend/internal/store"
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
	if err := fs.Parse(args); err != nil {
		return o, err
	}
	if o.catalog == "" || o.company == "" {
		return o, errors.New("faltan --catalog y --company")
	}
	return o, nil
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

	report, err := store.New(pool).ImportCatalog(ctx, f, opts)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "Empresa %q: %s\n", o.company, report.CompanyID)
	for _, b := range opts.Branches {
		fmt.Fprintf(out, "  Sucursal %q (folio %s): %s\n", b.Name, b.FolioPrefix, report.Branches[b.Key])
	}
	fmt.Fprintf(out, "Cargado: %d productos, %d presentaciones, %d grupos, %d opciones, %d reglas, %d condiciones, %d estaciones; versión del menú %d.\n",
		report.Products, report.Variants, report.Groups, report.Options, report.Rules, report.Conditions, report.Stations, report.SnapshotVersion)
	for _, w := range report.Warnings {
		fmt.Fprintf(out, "  Aviso %s: %s\n", w.Code, w.Message)
	}
	return nil
}
