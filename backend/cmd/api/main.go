// Command api es el servidor de Umami: hoy sirve la API REST; después también el WebSocket y los
// trabajos en segundo plano, todo en este mismo binario (ADR-0002).
//
// Cómo funciona: lee la configuración de las variables de entorno, arma el router, escucha en el
// puerto configurado y, al recibir Ctrl+C o la señal de apagado de Docker (SIGTERM), deja de
// aceptar conexiones nuevas y espera hasta 10 segundos a que terminen las peticiones en curso.
//
// Por qué así: un restaurante no debe perder una orden porque el servidor se reinició a mitad
// de una petición. El apagado limpio permite desplegar sin cortar a nadie.
package main // El paquete main con su función main es lo que Go convierte en un ejecutable.

import (
	"context"   // Contexto: lleva cancelaciones y tiempos límite entre funciones.
	"errors"    // errors.Is compara un error con otro conocido.
	"log/slog"  // Registro estructurado (en JSON) de la librería estándar.
	"net/http"  // Servidor HTTP.
	"os"        // Variables de entorno, salida estándar y código de salida.
	"os/signal" // Escuchar señales del sistema operativo (Ctrl+C, SIGTERM).
	"syscall"   // El valor de la señal SIGTERM.
	"time"      // Duraciones para los tiempos máximos.

	// Paquetes internos del proyecto: la ruta empieza con el nombre del módulo (go.mod).
	// "internal" significa que solo código dentro de backend/ puede importarlos.
	"github.com/bayalad7/umami/backend/internal/httpapi"
	"github.com/bayalad7/umami/backend/internal/platform/config"
)

// version se reemplaza al compilar con -ldflags "-X main.version=v0.1.0" (ver backend/Dockerfile).
// Es una variable (no constante) porque el enlazador solo puede cambiar variables de tipo string.
var version = "dev"

// main solo llama a run y convierte su error en un código de salida. Así run se puede leer como
// una función normal que devuelve error, sin os.Exit en medio (os.Exit no ejecuta los defer).
func main() {
	// El logger escribe una línea JSON por evento en la salida estándar; Docker la recoge.
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	if err := run(logger); err != nil {
		logger.Error("el servidor terminó con error", "error", err)
		os.Exit(1) // Código distinto de 0: Docker y los scripts saben que algo falló.
	}
}

// run arranca el servidor y bloquea hasta que se pide apagarlo.
func run(logger *slog.Logger) error {
	// Pasamos os.LookupEnv como función: Load no depende de las variables reales (ver config).
	cfg, err := config.Load(os.LookupEnv)
	if err != nil {
		return err
	}

	// ctx se cancela solo cuando llega Ctrl+C (os.Interrupt) o SIGTERM (lo que manda Docker al
	// detener el contenedor). stop libera el aviso de señales; defer lo ejecuta al salir de run.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// &http.Server{...} crea el servidor y nos da un puntero a él: un solo servidor compartido,
	// no copias. Los tiempos máximos evitan que un cliente lento o malicioso tenga conexiones
	// abiertas para siempre.
	srv := &http.Server{
		Addr:              cfg.Addr(),
		Handler:           httpapi.NewRouter(version, logger),
		ReadHeaderTimeout: 5 * time.Second,  // Tiempo para recibir los encabezados.
		ReadTimeout:       15 * time.Second, // Tiempo para recibir toda la petición.
		WriteTimeout:      30 * time.Second, // Tiempo para enviar la respuesta.
		IdleTimeout:       60 * time.Second, // Conexión inactiva antes de cerrarla.
	}

	// Un canal comunica goroutines. Este lleva el error con el que termine ListenAndServe.
	// Capacidad 1: la goroutine puede dejar su resultado aunque nadie lo esté esperando todavía.
	serverErr := make(chan error, 1)

	// "go func() {...}()" corre la función en una goroutine: en paralelo con el resto de run.
	// ListenAndServe bloquea mientras el servidor esté vivo, por eso va en su propia goroutine.
	go func() {
		// cfg se registra con su método LogValue: la contraseña de la base sale oculta.
		logger.Info("servidor escuchando", "config", cfg, "version", version)
		serverErr <- srv.ListenAndServe() // "<-" envía el valor al canal.
	}()

	// select espera al primero de dos eventos: que el servidor falle o que pidan apagarlo.
	select {
	case err := <-serverErr: // "<-" recibe del canal.
		// Si falló al arrancar (por ejemplo, el puerto ya está ocupado), regresamos el error.
		return err
	case <-ctx.Done():
		logger.Info("apagando el servidor")
	}

	// Damos hasta 10 segundos para que terminen las peticiones en curso. Usamos un contexto
	// nuevo porque ctx ya está cancelado.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Shutdown deja de aceptar conexiones nuevas y espera a que terminen las abiertas.
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}

	// Después de Shutdown, ListenAndServe devuelve http.ErrServerClosed: es la salida normal.
	if err := <-serverErr; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	logger.Info("servidor detenido")
	return nil
}
