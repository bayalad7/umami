# Aprender Go con Umami

Capítulos cortos que explican los conceptos de Go la primera vez que aparecen en el código de Umami, con ejemplos
tomados del propio repositorio. Complementan los comentarios del código (nivel máximo, ver «Estado» en `CLAUDE.md`):
el comentario dice qué hace una línea; el capítulo explica la idea completa.

Los capítulos van **numerados en el orden en que conviene leerlos** (`01-`, `02-`…): cada uno supone los anteriores.
Uno nuevo toma el número siguiente y se agrega a esta tabla y a `SUMMARY.md` en el mismo orden.

| # | Capítulo | Conceptos | Dónde aparecen |
|---|---|---|---|
| 01 | [PostgreSQL desde Go: pgx, transacciones y context](01-pgx-transacciones-context.md) | `context.Context`, pgx y `pgxpool`, transacciones, funciones como argumento, `defer` con resultado con nombre, errores centinela y `errors.As`, `embed`, pruebas con `t.Helper`, `t.Cleanup`, `t.Skip` | `backend/internal/store/` (sesión 1.1.1) |
| 02 | [Tipos propios, mapas y métodos: el paquete `identity`](02-tipos-mapas-y-metodos.md) | Tipos basados en `string` y constantes con tipo, slices de paquete, mapas (`make`, lectura con `ok`, orden de recorrido), métodos con receptor de valor, campos sin exportar, expresiones de método | `backend/internal/identity/` (sesión 1.1.2) |
| 03 | [Interfaces y pruebas de tabla: el paquete `catalog`](03-interfaces-y-pruebas-de-tabla.md) | Interfaces (cumplirlas sin declararlo, revisarlas al compilar), errores propios y `errors.As`, leer JSON con etiquetas de struct, `json.RawMessage` y `json.Number`, subpruebas, recursión con funciones anónimas | `backend/internal/catalog/`, `store/catalog.go` (sesión 1.1.3) |
| 04 | [Comandos, argumentos y ciclos de importación: la semilla](04-comandos-y-paquetes.md) | `flag` con un `FlagSet` propio, `time.Parse` y su fecha de ejemplo, paquetes anidados, ciclos de importación y pruebas externas (`package x_test`) | `backend/cmd/seed`, `internal/catalog/catalogfile` (sesión 1.1.4) |
| 05 | [HTTP, middleware y seguridad: la autenticación](05-http-middleware-y-seguridad.md) | `http.Handler` y `HandlerFunc`, cadenas de middleware y su orden, valores del contexto con llave propia, `recover`, `mux.Handler`, cookies (`MaxAge`), `CrossOriginProtection`, leer JSON con límite, canal con búfer como semáforo, `sync.Mutex`, goroutines que terminan, `crypto/rand`, `sha256`, argon2id, `subtle`, NFC, `//go:embed`, tipos incrustados, `httptest`, `b.Loop` | `backend/internal/httpapi`, `internal/auth` (sesión 1.2.2) |
| 06 | [Tablas de funciones, genéricos y punteros compartidos](06-tablas-genericos-y-punteros.md) | Structs con campos función y su valor `nil`, funciones que devuelven funciones (capturan variables), `r.PathValue`, genéricos (`[T any]`, deducción del tipo), errores con datos y `errors.As`, valor cero contra puntero `nil`, `min`, punteros compartidos (`httptest.Server.Client()`), funciones `plpgsql` que se defienden | `backend/internal/httpapi/routes.go`, `internal/auth`, `cmd/sampledata` (sesión 1.2.3) |
| 07 | [Goroutines, canales y `select`: el tiempo real](07-goroutines-canales-y-select.md) | `go` y cuándo termina una goroutine, canales con y sin búfer, `select` y `default`, confinar datos a una goroutine, cerrar un canal, `sync.Once`, `sync.WaitGroup`, `time.Ticker`, contextos hijos, `-race` | `backend/internal/realtime/` (sesión 1.5.1) |
