package config

import (
	"log/slog" // Para registrar la Config como lo haría el servidor.
	"strconv"  // strconv.Quote: comillas como las pone el log en texto.
	"strings"  // strings.Contains revisa mensajes de error y líneas de log.
	"testing"  // El paquete de pruebas de la librería estándar.
)

// fakeEnv convierte un mapa en una LookupFunc, para probar Load sin tocar las variables reales.
//
// Devuelve una función que «recuerda» el mapa (un closure): cada vez que se llama, busca en él.
func fakeEnv(vars map[string]string) LookupFunc {
	return func(key string) (string, bool) {
		v, ok := vars[key] // Leer un mapa devuelve el valor y si la llave existe.
		return v, ok
	}
}

// TestLoadAppliesDefaultsAndOverrides comprueba que sin variables se usan los valores por
// omisión y que cada variable presente los reemplaza.
//
// Es una prueba de tabla: una lista de casos que se recorren con el mismo código.
func TestLoadAppliesDefaultsAndOverrides(t *testing.T) {
	// Cada caso tiene un nombre, las variables de entrada y la Config esperada.
	cases := []struct {
		name string
		env  map[string]string
		want Config
	}{
		{
			name: "sin variables usa los valores por omisión",
			env:  map[string]string{},
			want: Config{Environment: Development, Host: DefaultHost, Port: DefaultPort, WebURL: DefaultWebURL},
		},
		{
			name: "variables vacías también usan los valores por omisión",
			env:  map[string]string{"UMAMI_ENV": "", "HOST": "", "PORT": ""},
			want: Config{Environment: Development, Host: DefaultHost, Port: DefaultPort, WebURL: DefaultWebURL},
		},
		{
			name: "cada variable reemplaza su valor por omisión",
			env: map[string]string{
				"UMAMI_ENV":               "production",
				"HOST":                    "0.0.0.0",
				"PORT":                    "9000",
				"DATABASE_URL":            "postgres://umami_app@db:5432/umami",
				"MIGRATIONS_DATABASE_URL": "postgres://umami_owner@db:5432/umami",
				"ADMIN_DATABASE_URL":      "postgres://umami@db:5432/umami",
				"UMAMI_WEB_URL":           "https://umami.example",
				"UMAMI_PEDIDOS_DIR":       "/srv/umami/pedidos",
			},
			want: Config{
				Environment:           Production,
				Host:                  "0.0.0.0",
				Port:                  9000,
				DatabaseURL:           "postgres://umami_app@db:5432/umami",
				MigrationsDatabaseURL: "postgres://umami_owner@db:5432/umami",
				AdminDatabaseURL:      "postgres://umami@db:5432/umami",
				WebURL:                "https://umami.example",
				PedidosDir:            "/srv/umami/pedidos",
			},
		},
		{
			// En producción no hay dirección de apps/web por omisión: un enlace a localhost no le serviría a nadie.
			// Queda vacía y cmd/api se niega a arrancar (migrate, seed y admin no la necesitan).
			name: "en producción UMAMI_WEB_URL no tiene valor por omisión",
			env:  map[string]string{"UMAMI_ENV": "production"},
			want: Config{Environment: Production, Host: DefaultHost, Port: DefaultPort},
		},
		{
			// La API le pega la ruta («/invitacion#…»): la «/» final se quita para que no quede «//invitacion».
			name: "UMAMI_WEB_URL pierde la diagonal del final y puede llevar una ruta",
			env:  map[string]string{"UMAMI_WEB_URL": "https://umami.example/personal/"},
			want: Config{Environment: Development, Host: DefaultHost, Port: DefaultPort, WebURL: "https://umami.example/personal"},
		},
		{
			name: "los puertos en el límite del rango son válidos",
			env:  map[string]string{"PORT": "65535"},
			want: Config{Environment: Development, Host: DefaultHost, Port: 65535, WebURL: DefaultWebURL},
		},
		{
			name: "una dirección IPv6 es un HOST válido aunque tenga dos puntos",
			env:  map[string]string{"HOST": "::1"},
			want: Config{Environment: Development, Host: "::1", Port: DefaultPort, WebURL: DefaultWebURL},
		},
	}

	for _, tc := range cases {
		// t.Run crea una subprueba con nombre: si falla, el reporte dice qué caso fue.
		t.Run(tc.name, func(t *testing.T) {
			got, err := Load(fakeEnv(tc.env))
			if err != nil {
				t.Fatalf("Load devolvió un error inesperado: %v", err)
			}
			// Los structs con campos comparables se pueden comparar con ==.
			if got != tc.want {
				t.Errorf("Load() = %+v, se esperaba %+v", got, tc.want)
			}
		})
	}
}

// TestLoadRejectsInvalidValues comprueba que un valor inválido da un error que nombra la
// variable a corregir, y que se reportan todos los problemas juntos.
func TestLoadRejectsInvalidValues(t *testing.T) {
	cases := []struct {
		name      string
		env       map[string]string
		mentioned []string // Textos que el mensaje de error debe contener.
	}{
		{name: "ambiente desconocido", env: map[string]string{"UMAMI_ENV": "staging"}, mentioned: []string{"UMAMI_ENV"}},
		{name: "puerto que no es número", env: map[string]string{"PORT": "ochenta"}, mentioned: []string{"PORT"}},
		{name: "puerto cero", env: map[string]string{"PORT": "0"}, mentioned: []string{"PORT"}},
		{name: "puerto demasiado grande", env: map[string]string{"PORT": "65536"}, mentioned: []string{"PORT"}},
		{name: "HOST con el puerto incluido", env: map[string]string{"HOST": "127.0.0.1:8090"}, mentioned: []string{"HOST"}},
		// La cookie __Host- de la sesión solo viaja por HTTPS (ADR-0026 §7).
		{name: "UMAMI_WEB_URL con http", env: map[string]string{"UMAMI_WEB_URL": "http://umami.example"}, mentioned: []string{"UMAMI_WEB_URL", "https"}},
		{name: "UMAMI_WEB_URL sin servidor", env: map[string]string{"UMAMI_WEB_URL": "https://"}, mentioned: []string{"UMAMI_WEB_URL"}},
		{name: "UMAMI_WEB_URL con fragmento", env: map[string]string{"UMAMI_WEB_URL": "https://umami.example/#inicio"}, mentioned: []string{"UMAMI_WEB_URL"}},
		{
			name:      "varios errores se reportan juntos",
			env:       map[string]string{"UMAMI_ENV": "qa", "PORT": "-1"},
			mentioned: []string{"UMAMI_ENV", "PORT"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Load(fakeEnv(tc.env))
			if err == nil {
				t.Fatalf("Load() no devolvió error; devolvió %+v", got)
			}
			// Con error, la Config debe venir vacía (valor cero) para que nadie la use.
			if got != (Config{}) {
				t.Errorf("con error, Load() debe devolver Config{}; devolvió %+v", got)
			}
			for _, text := range tc.mentioned {
				if !strings.Contains(err.Error(), text) {
					t.Errorf("el error %q no menciona %s", err, text)
				}
			}
		})
	}
}

// TestAddrJoinsHostAndPort comprueba el formato de la dirección de escucha, incluida una IPv6,
// que necesita corchetes para no confundir sus dos puntos con los del puerto.
func TestAddrJoinsHostAndPort(t *testing.T) {
	cases := []struct {
		host string
		want string
	}{
		{host: "127.0.0.1", want: "127.0.0.1:8090"},
		{host: "0.0.0.0", want: "0.0.0.0:8090"},
		{host: "::1", want: "[::1]:8090"},
	}
	for _, tc := range cases {
		if got := (Config{Host: tc.host, Port: 8090}).Addr(); got != tc.want {
			t.Errorf("Addr() con HOST=%q = %q, se esperaba %q", tc.host, got, tc.want)
		}
	}
}

// TestLogValueHidesDatabasePassword comprueba que registrar la configuración nunca escribe la
// contraseña de la base de datos (CLAUDE.md: secretos nunca en un log).
func TestLogValueHidesDatabasePassword(t *testing.T) {
	cases := []struct {
		name string
		url  string
		want string // Lo que debe aparecer en el log.
	}{
		{name: "con contraseña se oculta", url: "postgres://umami_app:s3cr3t@db:5432/umami", want: "postgres://umami_app:xxxxx@db:5432/umami"},
		{name: "sin contraseña queda igual", url: "postgres://umami@127.0.0.1:5434/umami", want: "postgres://umami@127.0.0.1:5434/umami"},
		{name: "vacía queda vacía", url: "", want: ""},
		{name: "inválida no se muestra", url: "postgres://umami:s3cr3t@[db", want: "(no se muestra: URL inválida)"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Registramos la Config en un búfer, como lo haría el servidor, y revisamos el texto.
			var buf strings.Builder
			logger := slog.New(slog.NewTextHandler(&buf, nil))
			// Las tres URLs llevan el mismo valor: ninguna debe dejar ver la contraseña.
			logger.Info("config", "cfg", Config{
				Environment:           Production,
				Host:                  "0.0.0.0",
				Port:                  8090,
				DatabaseURL:           tc.url,
				MigrationsDatabaseURL: tc.url,
				AdminDatabaseURL:      tc.url,
			})

			out := buf.String()
			if strings.Contains(out, "s3cr3t") {
				t.Fatalf("el log contiene la contraseña: %s", out)
			}
			for _, field := range []string{"database_url", "migrations_database_url", "admin_database_url"} {
				if !strings.Contains(out, "cfg."+field+"="+quoteIfNeeded(tc.want)) {
					t.Errorf("se esperaba %s=%q en el log: %s", field, tc.want, out)
				}
			}
		})
	}
}

// quoteIfNeeded imita al TextHandler de slog: pone comillas a un valor vacío o con espacios,
// paréntesis u otros caracteres especiales.
func quoteIfNeeded(s string) string {
	if s == "" || strings.ContainsAny(s, " ()=\"") {
		return strconv.Quote(s)
	}
	return s
}
