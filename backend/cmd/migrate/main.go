// Command migrate prepara la base de datos de Umami: crea los roles y aplica las migraciones.
//
// Uso (desde la raíz del repositorio, con las variables de .env cargadas):
//
//	go run ./backend/cmd/migrate bootstrap   # crea umami_owner y umami_app (ADMIN_DATABASE_URL)
//	go run ./backend/cmd/migrate up          # aplica las migraciones pendientes (MIGRATIONS_DATABASE_URL)
//	go run ./backend/cmd/migrate down        # revierte la última (se niega con UMAMI_ENV=production)
//	go run ./backend/cmd/migrate status      # lista las migraciones y si ya se aplicaron
//
// Por qué un comando aparte y no dentro de la API: la API se conecta con umami_app, que no puede
// cambiar el esquema (ADR-0011). Las migraciones necesitan al dueño de las tablas, y crear roles
// necesita a un administrador. Cada quien con su URL y su permiso.
package main

import (
	"context"   // Contexto con cancelación por Ctrl+C.
	"errors"    // errors.New para los errores de uso.
	"fmt"       // fmt.Fprintf para imprimir el estado.
	"log/slog"  // Registro en JSON, igual que la API.
	"os"        // Argumentos, variables de entorno y código de salida.
	"os/signal" // Ctrl+C cancela la operación en curso.
	"syscall"   // SIGTERM.

	"github.com/bayalad7/umami/backend/internal/platform/config"
	"github.com/bayalad7/umami/backend/internal/store"
)

// usage es la ayuda que se muestra cuando falta el subcomando o no se reconoce.
const usage = "uso: migrate bootstrap | up | down | status"

// errDownInProduction se devuelve si alguien pide «down» con UMAMI_ENV=production.
//
// Por qué: el Down de una migración borra tablas (DROP TABLE branches) y, con ellas, los datos. En
// producción un error se corrige con una migración nueva, nunca bajando el esquema.
var errDownInProduction = errors.New("migrate down no se permite con UMAMI_ENV=production: " +
	"los datos se perderían; corrige con una migración nueva")

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	// os.Args[0] es el nombre del programa; os.Args[1:] son los argumentos que escribió quien lo corrió.
	// os.LookupEnv lee las variables reales; las pruebas pasan un mapa en su lugar.
	if err := run(os.Args[1:], os.LookupEnv, logger); err != nil {
		logger.Error("migrate terminó con error", "error", err)
		os.Exit(1)
	}
}

// run hace el trabajo y devuelve un error en lugar de terminar el programa: así main decide cómo
// salir y run se puede leer de arriba abajo.
func run(args []string, lookup config.LookupFunc, logger *slog.Logger) error {
	if len(args) != 1 {
		return errors.New(usage)
	}
	cfg, err := config.Load(lookup)
	if err != nil {
		return err
	}
	// Se revisa ANTES de conectarse: en producción, down no llega ni a abrir la conexión.
	if args[0] == "down" && cfg.Environment == config.Production {
		return errDownInProduction
	}

	// NotifyContext cancela ctx al recibir Ctrl+C o SIGTERM; las operaciones con la base lo respetan.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// bootstrap no usa goose: corre roles.sql con la URL de administración.
	if args[0] == "bootstrap" {
		if err := store.Bootstrap(ctx, cfg.AdminDatabaseURL); err != nil {
			return err
		}
		logger.Info("roles listos", "roles", []string{"umami_owner", "umami_app"})
		return nil
	}

	m, err := store.NewMigrator(cfg.MigrationsDatabaseURL)
	if err != nil {
		return err
	}
	// Cerramos la conexión al salir. Si Close falla después de un trabajo exitoso, solo lo
	// registramos: las migraciones ya quedaron aplicadas.
	defer func() {
		if err := m.Close(); err != nil {
			logger.Warn("no se pudo cerrar la conexión de migraciones", "error", err)
		}
	}()

	switch args[0] {
	case "up":
		n, err := m.Up(ctx)
		if err != nil {
			return err
		}
		logger.Info("migraciones aplicadas", "nuevas", n)
	case "down":
		if err := m.Down(ctx); err != nil {
			return err
		}
		logger.Info("última migración revertida")
	case "status":
		states, err := m.Status(ctx)
		if err != nil {
			return err
		}
		// Una tabla sencilla en la terminal, no en JSON: es para leerla una persona.
		for _, st := range states {
			mark := "pendiente"
			if st.Applied {
				mark = "aplicada"
			}
			fmt.Fprintf(os.Stdout, "%05d  %-10s  %s\n", st.Version, mark, st.File)
		}
	default:
		return fmt.Errorf("subcomando %q desconocido; %s", args[0], usage)
	}
	return nil
}
