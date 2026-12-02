// Command admin son tareas del superadministrador que se corren EN EL SERVIDOR, no desde la API.
//
// Hoy tiene una: reset-password, que pone una contraseña nueva a una persona y cierra todas sus sesiones. Hace
// falta mientras Umami no envía correos (ADR-0026 §2; P-063): sin correo, nadie puede recuperar su contraseña solo.
//
// Uso:
//
//	read -rs PASS && printf '%s\n' "$PASS" | go run ./backend/cmd/admin reset-password --email persona@ejemplo.mx
//
// La contraseña se lee de la entrada estándar (una línea), nunca de un argumento: los argumentos quedan en el
// historial de la terminal y en la lista de procesos del servidor. `read -s` la pide sin mostrarla en pantalla.
//
// Cómo funciona: lee la configuración (DATABASE_URL, con el rol umami_app), abre el pool y llama a
// auth.Service.ResetPassword, que valida la contraseña (15 a 128 caracteres, no común), la guarda con argon2id,
// cierra las sesiones de la persona, pone en cero sus intentos fallidos y lo deja en el registro de accesos.
package main

import (
	"bufio"     // Leer una línea de la entrada estándar.
	"context"   // Contexto con cancelación por Ctrl+C.
	"errors"    // Errores de uso.
	"flag"      // Los argumentos --email.
	"fmt"       // Mensajes.
	"io"        // io.Reader e io.Writer: la terminal, o búferes en las pruebas.
	"log/slog"  // Avisos del servicio de autenticación.
	"os"        // Argumentos, entrada y salida.
	"os/signal" // Ctrl+C.
	"strings"   // Quitar el salto de línea.
	"syscall"   // SIGTERM.
	"time"      // El reloj del servicio.

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/platform/config"
	"github.com/bayalad7/umami/backend/internal/store"
)

func main() {
	if err := run(os.Args[1:], os.LookupEnv, os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "admin:", err)
		os.Exit(1)
	}
}

// usage es la ayuda que se muestra con un comando que no existe.
const usage = "uso: admin reset-password --email <correo>   (la contraseña nueva se lee de la entrada estándar)"

// run hace el trabajo. Recibe los argumentos, las variables de entorno, la entrada y la salida como parámetros
// (y no las globales de os) para que las pruebas los den a mano.
func run(args []string, lookup config.LookupFunc, in io.Reader, out io.Writer) error {
	if len(args) == 0 || args[0] != "reset-password" {
		return errors.New(usage)
	}
	fs := flag.NewFlagSet("reset-password", flag.ContinueOnError)
	email := fs.String("email", "", "correo de la persona (obligatorio)")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if *email == "" {
		return errors.New("falta --email; " + usage)
	}
	password, err := readLine(in)
	if err != nil {
		return err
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
	svc, err := auth.NewService(ctx, st, st, auth.NewHasher(auth.DefaultPasswordParams, 1), auth.DefaultPolicy, time.Now,
		slog.New(slog.NewTextHandler(os.Stderr, nil))) // Los avisos van a la terminal, separados del resultado.
	if err != nil {
		return err
	}
	if err := svc.ResetPassword(ctx, *email, password); err != nil {
		var invalid *auth.ValidationError
		if errors.As(err, &invalid) {
			return errors.New(invalid.Fields[0].Message) // El mensaje en español de la regla que no se cumplió.
		}
		return err
	}
	fmt.Fprintf(out, "Contraseña cambiada para %s. Se cerraron todas sus sesiones.\n", *email)
	return nil
}

// readLine lee la primera línea de in, sin el salto de línea (\n o \r\n).
func readLine(in io.Reader) (string, error) {
	line, err := bufio.NewReader(in).ReadString('\n')
	// io.EOF sin texto: no llegó nada. io.EOF con texto: la última línea no traía \n, y sirve.
	if err != nil && !(errors.Is(err, io.EOF) && line != "") {
		return "", errors.New("escribe la contraseña nueva en la entrada estándar (ver el uso en la documentación de cmd/admin)")
	}
	return strings.TrimRight(line, "\r\n"), nil
}
