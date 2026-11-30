// Pruebas del comando migrate que no necesitan base de datos: revisan lo que run decide antes de
// conectarse.
package main

import (
	"errors"   // errors.Is para reconocer errDownInProduction.
	"io"       // io.Discard: un destino que tira lo que se escribe (el log no interesa aquí).
	"log/slog" // El logger que recibe run.
	"testing"  // Pruebas de Go.
)

// TestDownIsRefusedInProduction comprueba que «down» se niega con UMAMI_ENV=production, antes de
// intentar conectarse (la URL apunta a un puerto donde no hay nada: si run se conectara, el error
// sería otro).
func TestDownIsRefusedInProduction(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	cases := []struct {
		name    string
		args    []string
		env     string
		refused bool
	}{
		{name: "down en producción se niega", args: []string{"down"}, env: "production", refused: true},
		{name: "down en desarrollo sí intenta conectarse", args: []string{"down"}, env: "development", refused: false},
		{name: "up en producción sí intenta conectarse", args: []string{"up"}, env: "production", refused: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := map[string]string{
				"UMAMI_ENV": tc.env,
				// Puerto 1: nadie escucha ahí, así que conectarse falla rápido y sin tocar ninguna base.
				"MIGRATIONS_DATABASE_URL": "postgres://umami_owner@127.0.0.1:1/umami?sslmode=disable&connect_timeout=2",
			}
			lookup := func(key string) (string, bool) {
				v, ok := env[key]
				return v, ok
			}
			err := run(tc.args, lookup, logger)
			if got := errors.Is(err, errDownInProduction); got != tc.refused {
				t.Fatalf("err = %v; ¿se negó? %v, se esperaba %v", err, got, tc.refused)
			}
			if !tc.refused && err == nil {
				t.Fatal("se esperaba un error de conexión (no hay base en el puerto 1)")
			}
		})
	}
}
