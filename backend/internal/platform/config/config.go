// Package config lee la configuración del servidor desde variables de entorno.
//
// Cómo funciona: Load recibe una función que busca variables (en producción, os.LookupEnv),
// aplica los valores por omisión documentados en cada campo de Config y valida el resultado.
// Si algo es inválido devuelve un error que dice qué variable revisar; nunca hace panic.
//
// Por qué así: CLAUDE.md exige que la configuración venga solo de variables de entorno, sin
// valores fijos en el código. Recibir la función de búsqueda (en lugar de llamar a os.Getenv
// adentro) permite probar Load con un mapa, sin tocar las variables reales del proceso.
package config

// Importamos solo paquetes de la librería estándar.
import (
	"errors"   // errors.Join junta varios errores en uno solo.
	"fmt"      // fmt.Errorf arma mensajes de error con valores.
	"log/slog" // slog.Value: cómo se ve Config cuando se registra en el log.
	"net"      // net.JoinHostPort arma "host:puerto" (también con IPv6).
	"net/url"  // url.Parse y Redacted: ocultar la contraseña de DATABASE_URL.
	"strconv"  // strconv.Atoi convierte texto a número entero.
	"strings"  // strings.Contains revisa que HOST no traiga un puerto; TrimRight, la «/» final de UMAMI_WEB_URL.
)

// Environment es el ambiente en el que corre el servidor.
//
// Es un tipo propio basado en string: así el compilador distingue un ambiente de cualquier
// otro texto, y solo se aceptan los valores declarados abajo.
type Environment string

// Los ambientes válidos. Son constantes: no cambian mientras corre el programa.
const (
	// Development es la computadora de quien desarrolla (valor por omisión).
	Development Environment = "development"
	// Test es el ambiente de pruebas automáticas y del CI.
	Test Environment = "test"
	// Production es el servidor real del restaurante.
	Production Environment = "production"
)

// Valores por omisión. Están juntos y con nombre para que se lean y se documenten en un solo lugar.
const (
	// DefaultHost es la interfaz de red en la que escucha el servidor. 127.0.0.1 («solo esta
	// computadora») para que con `go run` nadie en la misma red llegue a la API. Dentro de
	// Docker se cambia a 0.0.0.0 (ver backend/Dockerfile), porque ahí Compose es quien decide
	// qué se publica.
	DefaultHost = "127.0.0.1"
	// DefaultPort es el puerto HTTP. 8090 y no 8080 para no chocar con la API de cargo-3d.
	DefaultPort = 8090
	// DefaultEnvironment es el ambiente cuando UMAMI_ENV no viene.
	DefaultEnvironment = Development
	// DefaultWebURL es la dirección de apps/web en desarrollo (sesión 1.3.4): Vite con HTTPS en un puerto fijo, el
	// 5180, para no chocar con la vista previa de @umami/ui ni con los bocetos (5173 y 5174). En producción no hay
	// valor por omisión (ver Config.WebURL).
	DefaultWebURL = "https://localhost:5180"
)

// Config es toda la configuración que el servidor necesita para arrancar.
//
// Un struct agrupa varios valores con nombre en un solo tipo. Los campos empiezan con
// mayúscula: en Go eso los hace «exportados», visibles desde otros paquetes (como main).
type Config struct {
	// Environment viene de UMAMI_ENV. Por omisión: development.
	Environment Environment
	// Host viene de HOST. Por omisión: 127.0.0.1. Es solo la dirección, sin puerto.
	Host string
	// Port viene de PORT. Por omisión: 8090. Debe estar entre 1 y 65535.
	Port int
	// DatabaseURL viene de DATABASE_URL: la conexión de la API, con el rol limitado umami_app
	// (ADR-0011). Por omisión: vacía. La usan store.Open y, desde la sesión 1.3.1, la API.
	DatabaseURL string
	// MigrationsDatabaseURL viene de MIGRATIONS_DATABASE_URL: la conexión de `migrate up/down/status`,
	// con el rol dueño de las tablas umami_owner. Por omisión: vacía. La API nunca la usa.
	MigrationsDatabaseURL string
	// AdminDatabaseURL viene de ADMIN_DATABASE_URL: la conexión de `migrate bootstrap`, con un rol
	// que puede crear roles (en desarrollo, el usuario de Docker). Por omisión: vacía. Solo se usa
	// para crear umami_owner y umami_app la primera vez.
	AdminDatabaseURL string
	// WebURL viene de UMAMI_WEB_URL: la dirección pública de apps/web (https://…, sin «/» al final), con la que la
	// API arma los enlaces que comparte, como el de una invitación (CU-040). Por omisión: DefaultWebURL, salvo en
	// producción, donde queda vacía (un enlace a localhost no le serviría a nadie) y cmd/api se niega a arrancar sin
	// ella. Los demás comandos (migrate, seed, admin) no la necesitan.
	WebURL string
	// PedidosDir viene de UMAMI_PEDIDOS_DIR: la carpeta con la web de pedidos ya compilada (apps/pedidos/dist, sesión
	// 1.4.1, ADR-0029 §4). Si tiene valor, la API sirve también esa página: /{dirección} con las etiquetas para
	// compartir y los datos dentro del HTML, y sus archivos en /assets/. Por omisión: vacía, y la API solo responde la
	// API (en desarrollo, Vite sirve la página). Se guarda tal cual: cmd/api revisa al arrancar que tenga index.html.
	PedidosDir string
}

// LookupFunc busca una variable de entorno: devuelve su valor y si existe.
//
// Tiene la misma forma que os.LookupEnv, así que en producción se pasa esa función tal cual.
// En Go las funciones son valores: se pueden guardar en variables y pasar como argumento.
type LookupFunc func(key string) (value string, ok bool)

// Load arma la configuración con las variables que encuentra lookup y los valores por omisión.
//
// Devuelve dos valores: la configuración y un error. Así se manejan los errores en Go:
// como un valor más que quien llama debe revisar (if err != nil). Si el error no es nil,
// la Config devuelta no se debe usar.
func Load(lookup LookupFunc) (Config, error) {
	// Empezamos con los valores por omisión; luego cada variable que exista los reemplaza.
	cfg := Config{
		Environment: DefaultEnvironment,
		Host:        DefaultHost,
		Port:        DefaultPort,
	}

	// Juntamos todos los problemas en lugar de detenernos en el primero, para que quien
	// configura vea de una vez todo lo que debe corregir.
	var problems []error

	// "if v, ok := ...; ok" declara v y ok solo dentro del if: no ensucian el resto de la función.
	if v, ok := lookup("UMAMI_ENV"); ok && v != "" {
		env := Environment(v) // Conversión de tipo: de string a Environment.
		switch env {
		case Development, Test, Production:
			cfg.Environment = env
		default:
			// %q pone el valor entre comillas, útil para ver espacios o texto vacío.
			problems = append(problems, fmt.Errorf("UMAMI_ENV=%q no es válido: usa development, test o production", v))
		}
	}

	if v, ok := lookup("HOST"); ok && v != "" {
		// Un puerto en HOST (por ejemplo "127.0.0.1:8090") es un error común: el puerto va en PORT.
		// Una IPv6 trae dos puntos, pero entonces net.ParseIP la reconoce como dirección válida.
		if strings.Contains(v, ":") && net.ParseIP(v) == nil {
			problems = append(problems, fmt.Errorf("HOST=%q no debe incluir el puerto; el puerto va en PORT", v))
		} else {
			cfg.Host = v
		}
	}

	if v, ok := lookup("PORT"); ok && v != "" {
		// Atoi devuelve el número y un error si el texto no es un entero.
		port, err := strconv.Atoi(v)
		switch {
		case err != nil:
			problems = append(problems, fmt.Errorf("PORT=%q no es un número entero", v))
		case port < 1 || port > 65535:
			problems = append(problems, fmt.Errorf("PORT=%d está fuera del rango 1 a 65535", port))
		default:
			cfg.Port = port
		}
	}

	// Las tres URLs de PostgreSQL se guardan tal cual: las valida pgx al conectarse (store.Open),
	// que da un mensaje más preciso que cualquier revisión que hiciéramos aquí.
	if v, ok := lookup("DATABASE_URL"); ok {
		cfg.DatabaseURL = v
	}
	if v, ok := lookup("MIGRATIONS_DATABASE_URL"); ok {
		cfg.MigrationsDatabaseURL = v
	}
	if v, ok := lookup("ADMIN_DATABASE_URL"); ok {
		cfg.AdminDatabaseURL = v
	}

	// UMAMI_WEB_URL se revisa aquí (y no al conectarse, como las de la base) porque un error solo se notaría cuando
	// alguien abriera un enlace roto.
	if v, ok := lookup("UMAMI_WEB_URL"); ok && v != "" {
		if web, err := parseWebURL(v); err != nil {
			problems = append(problems, err)
		} else {
			cfg.WebURL = web
		}
	} else if cfg.Environment != Production {
		cfg.WebURL = DefaultWebURL
	}

	if v, ok := lookup("UMAMI_PEDIDOS_DIR"); ok {
		cfg.PedidosDir = v
	}

	// errors.Join devuelve nil si la lista está vacía, así que solo hay error si hubo problemas.
	if err := errors.Join(problems...); err != nil {
		// Devolvemos Config{} (el «valor cero» del struct: todos sus campos vacíos) para que
		// nadie use por accidente una configuración a medias.
		return Config{}, fmt.Errorf("configuración inválida: %w", err)
	}
	return cfg, nil
}

// Addr devuelve la dirección en la que escucha el servidor HTTP, por ejemplo "127.0.0.1:8090".
//
// Es un método: una función atada al tipo Config. El receptor (c Config) es una copia del
// valor; aquí basta porque solo lee y Config es pequeño.
func (c Config) Addr() string {
	// JoinHostPort pone corchetes a una IPv6 ("[::1]:8090"); armarlo a mano con Sprintf no lo haría.
	return net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
}

// LogValue define cómo se ve Config en el log: igual que siempre, pero con la contraseña de
// las URLs de PostgreSQL oculta.
//
// Cómo funciona: slog revisa si un valor cumple la interfaz slog.LogValuer (tener un método
// LogValue() slog.Value). Config la cumple sin declararlo en ningún lado: en Go un tipo cumple
// una interfaz con solo tener sus métodos. Así, logger.Info("config", "cfg", cfg) llama a este
// método en lugar de imprimir los campos tal cual.
//
// Por qué así: en producción DATABASE_URL lleva la contraseña de la base, y CLAUDE.md prohíbe
// secretos en los logs. Ocultarla aquí protege incluso si alguien registra la configuración completa.
func (c Config) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("environment", string(c.Environment)),
		slog.String("addr", c.Addr()),
		slog.String("database_url", redactURL(c.DatabaseURL)),
		slog.String("migrations_database_url", redactURL(c.MigrationsDatabaseURL)),
		slog.String("admin_database_url", redactURL(c.AdminDatabaseURL)),
		slog.String("web_url", c.WebURL), // No lleva secretos: es la dirección pública de apps/web.
		slog.String("pedidos_dir", c.PedidosDir),
	)
}

// redactURL devuelve la URL con la contraseña reemplazada por "xxxxx".
// Si el texto no se puede leer como URL, no se muestra nada de él: podría contener la contraseña.
func redactURL(raw string) string {
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "(no se muestra: URL inválida)"
	}
	// Redacted cambia la contraseña por "xxxxx" y deja igual el resto (usuario, host, base).
	return u.Redacted()
}

// parseWebURL revisa UMAMI_WEB_URL: una dirección absoluta con https, con servidor, sin usuario, consulta ni fragmento.
// Devuelve la dirección sin «/» al final, lista para pegarle una ruta («/invitacion#…»).
//
// Por qué solo https: la sesión viaja en una cookie __Host-, que el navegador solo acepta por HTTPS (ADR-0026 §7);
// apps/web tampoco funcionaría por http.
func parseWebURL(v string) (string, error) {
	u, err := url.Parse(v)
	switch {
	case err != nil:
		return "", fmt.Errorf("UMAMI_WEB_URL=%q no es una dirección válida", v)
	case u.Scheme != "https" || u.Host == "":
		return "", fmt.Errorf("UMAMI_WEB_URL=%q tiene que empezar con https:// y llevar el servidor (https://umami.example)", v)
	case u.User != nil || u.RawQuery != "" || u.Fragment != "":
		return "", fmt.Errorf("UMAMI_WEB_URL=%q no debe llevar usuario, «?» ni «#»", v)
	}
	// TrimRight quita todas las «/» del final: «https://umami.example/» queda «https://umami.example».
	return strings.TrimRight(v, "/"), nil
}
