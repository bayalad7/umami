// Command api es el servidor de Umami: sirve la API REST y el WebSocket del tiempo real; después también
// los trabajos en segundo plano, todo en este mismo binario (ADR-0002).
//
// Cómo funciona: lee la configuración de las variables de entorno, abre el pool de PostgreSQL
// (DATABASE_URL, con el rol umami_app), arma el router, escucha en el puerto configurado y, al
// recibir Ctrl+C o la señal de apagado de Docker (SIGTERM), deja de aceptar conexiones nuevas,
// espera hasta 10 segundos a que terminen las peticiones en curso y cierra el pool.
//
// Por qué así: un restaurante no debe perder una orden porque el servidor se reinició a mitad
// de una petición. El apagado limpio permite desplegar sin cortar a nadie.
package main // El paquete main con su función main es lo que Go convierte en un ejecutable.

import (
	"context"   // Contexto: lleva cancelaciones y tiempos límite entre funciones.
	"errors"    // errors.Is compara un error con otro conocido; errors.New, el aviso de UMAMI_WEB_URL.
	"fmt"       // fmt.Errorf: el error de UMAMI_PEDIDOS_DIR con la carpeta.
	"log/slog"  // Registro estructurado (en JSON) de la librería estándar.
	"net/http"  // Servidor HTTP.
	"os"        // Variables de entorno, salida estándar y código de salida.
	"os/signal" // Escuchar señales del sistema operativo (Ctrl+C, SIGTERM).
	"sync"      // Esperar a que termine el tiempo real al apagar.
	"syscall"   // El valor de la señal SIGTERM.
	"time"      // Duraciones para los tiempos máximos.

	// Paquetes internos del proyecto: la ruta empieza con el nombre del módulo (go.mod).
	// "internal" significa que solo código dentro de backend/ puede importarlos.
	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/httpapi"
	"github.com/bayalad7/umami/backend/internal/ordering"
	"github.com/bayalad7/umami/backend/internal/platform/config"
	"github.com/bayalad7/umami/backend/internal/realtime"
	"github.com/bayalad7/umami/backend/internal/store"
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
	// Sin la dirección de apps/web, la API armaría enlaces que no llevan a ningún lado (el de una invitación, CU-040).
	// config.Load la deja vacía solo en producción, porque ahí no hay valor por omisión; se avisa al arrancar y no
	// cuando alguien abra un enlace roto.
	if cfg.WebURL == "" {
		return errors.New("falta UMAMI_WEB_URL: la dirección pública de apps/web (https://…), con la que se arman los enlaces de las invitaciones")
	}

	// La web de pedidos compilada (ADR-0029 §4): si UMAMI_PEDIDOS_DIR tiene una carpeta, la API sirve la página de cada
	// sucursal en /{slug}. os.DirFS abre esa carpeta como un fs.FS (solo lectura, sin salirse de ella). Si la carpeta no
	// tiene un index.html válido, la API no arranca: mejor saberlo aquí que cuando un cliente abra un enlace.
	var pedidos *httpapi.PedidosApp
	if cfg.PedidosDir != "" {
		pedidos, err = httpapi.NewPedidosApp(os.DirFS(cfg.PedidosDir))
		if err != nil {
			return fmt.Errorf("UMAMI_PEDIDOS_DIR=%s: %w", cfg.PedidosDir, err)
		}
	}

	// ctx se cancela solo cuando llega Ctrl+C (os.Interrupt) o SIGTERM (lo que manda Docker al
	// detener el contenedor). stop libera el aviso de señales; defer lo ejecuta al salir de run.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Abrimos el pool de PostgreSQL antes de escuchar: sin base la API no sirve, y es mejor fallar
	// al arrancar con un mensaje claro («revisa DATABASE_URL») que a la primera petición (P-050).
	// Open hace un ping, así que si la base no está, lo sabemos aquí. Le damos 10 segundos.
	openCtx, cancelOpen := context.WithTimeout(ctx, 10*time.Second)
	pool, err := store.Open(openCtx, cfg.DatabaseURL)
	cancelOpen() // Liberamos el tiempo máximo en cuanto Open termina; ya no hace falta.
	if err != nil {
		return err
	}
	// Close espera a que se devuelvan las conexiones y las cierra. Con defer corre al salir de run,
	// después del apagado del servidor (los defer se ejecutan en orden inverso).
	defer pool.Close()

	// La autenticación (ADR-0026): el store cumple auth.Repository y auth.BranchSource; argon2id con los
	// parámetros de OWASP y como mucho 4 hashes a la vez; el límite de 30 peticiones por minuto por IP en las
	// rutas de /v1/auth. NewService calcula al arrancar el hash de relleno (unos milisegundos).
	st := store.New(pool)
	authService, err := auth.NewService(ctx, st, st, auth.NewHasher(auth.DefaultPasswordParams, 4), auth.DefaultPolicy, time.Now, logger)
	if err != nil {
		return err
	}
	devices := auth.NewDeviceService(authService, st)
	limiter := auth.NewIPLimiter(30, time.Minute, time.Now)
	// La limpieza del limitador corre en su propia goroutine y termina cuando ctx se cancela (Ctrl+C o SIGTERM).
	go limiter.Run(ctx)

	// El tiempo real (ADR-0034): las conexiones de WebSocket y, en su propia goroutine, quien escucha los avisos de
	// PostgreSQL. Run termina cuando ctx se cancela; las conexiones se cierran abajo, con Close.
	tickets := auth.NewTicketService(st, time.Now)
	hub := realtime.NewHub(realtime.Deps{Events: st, Notices: st, Sessions: tickets, Access: st, Orders: st, Logger: logger}, realtime.DefaultOptions)
	go hub.Run(ctx)

	// &http.Server{...} crea el servidor y nos da un puntero a él: un solo servidor compartido,
	// no copias. Los tiempos máximos evitan que un cliente lento o malicioso tenga conexiones
	// abiertas para siempre.
	srv := &http.Server{
		Addr: cfg.Addr(),
		Handler: httpapi.NewRouter(httpapi.Deps{
			Version: version, Logger: logger, DB: pool, Auth: authService, Devices: devices,
			Approvals: auth.NewApprovalService(devices, st), Access: st, Limiter: limiter, Menu: st, MenuEditor: st, BranchMenu: st, Storefront: st, Ordering: st, Delivery: st, Orders: ordering.NewService(st), StaffOrders: st, Tracking: st, Realtime: hub, Tickets: tickets, Pedidos: pedidos, Idempotency: st,
			// Las invitaciones por correo (1.3.4) arman su enlace con la dirección de apps/web (UMAMI_WEB_URL).
			Invitations: auth.NewInvitationService(authService, st), WebURL: cfg.WebURL,
		}),
		ReadHeaderTimeout: 5 * time.Second,  // Tiempo para recibir los encabezados.
		ReadTimeout:       15 * time.Second, // Tiempo para recibir toda la petición.
		WriteTimeout:      30 * time.Second, // Tiempo para enviar la respuesta. No aplica a un WebSocket ya abierto.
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

	// Damos hasta 10 segundos para terminar. Usamos un contexto nuevo porque ctx ya está cancelado.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// El tiempo real se cierra aparte, porque http.Server ya no sabe de una conexión que se volvió WebSocket: Shutdown ni la
	// espera ni la cierra. A cada pantalla se le dice que el servidor se apaga, para que se reconecte. Va en su propia
	// goroutine, a la vez que Shutdown: si fuera antes, una pantalla que no contesta se gastaría los 10 segundos y las
	// peticiones en curso se cortarían. Si alguna no termina a tiempo, se sigue: el proceso se va a cerrar de todos modos.
	var closing sync.WaitGroup
	closing.Go(func() {
		if err := hub.Close(shutdownCtx); err != nil {
			logger.Warn("quedaron conexiones de tiempo real sin cerrar", "error", err)
		}
	})

	// Shutdown deja de aceptar conexiones nuevas y espera a que terminen las peticiones en curso. El error se revisa después
	// de esperar al tiempo real: al regresar se cierra la base, y él todavía la puede estar usando.
	err = srv.Shutdown(shutdownCtx)
	closing.Wait()
	if err != nil {
		return err
	}

	// Después de Shutdown, ListenAndServe devuelve http.ErrServerClosed: es la salida normal.
	if err := <-serverErr; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	logger.Info("servidor detenido")
	return nil
}
