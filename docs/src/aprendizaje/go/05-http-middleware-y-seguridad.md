# HTTP, middleware y seguridad: la autenticación

Este capítulo explica las piezas de Go que aparecen en `backend/internal/httpapi` y `backend/internal/auth` (sesión
1.2.2): cómo se arma una cadena de middleware, cómo viaja la persona de la sesión por el contexto, cómo se ponen las
cookies y cómo se protegen las contraseñas y los tokens. Supone los capítulos anteriores, sobre todo el 01 (`context`)
y el 03 (interfaces).

## Un handler es una interfaz

Todo lo que responde peticiones HTTP en Go cumple `http.Handler`:

```go
type Handler interface {
	ServeHTTP(ResponseWriter, *Request)
}
```

`http.HandlerFunc` es un **tipo función** que la cumple: convierte cualquier función con esa firma en un `Handler`.
Por eso en `router.go` se escribe `mux.HandleFunc("GET /health", healthHandler(...))` sin declarar ningún tipo.

## Middleware: funciones que envuelven handlers

Un middleware recibe un handler y devuelve otro que hace algo antes o después de llamarlo
(`backend/internal/httpapi/middleware.go`):

```go
func withRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := "req_" + rand.Text()
		w.Header().Set("X-Request-Id", id)       // ANTES: el encabezado
		ctx := context.WithValue(r.Context(), requestIDKey{}, id)
		next.ServeHTTP(w, r.WithContext(ctx))   // luego, la ruta
	})
}
```

Se encadenan envolviendo uno dentro de otro. **El último que envuelve es el primero que corre**:

```go
var h http.Handler = withProblemFallback(mux, logger)   // 4.º: elige la ruta
h = withCrossOriginProtection(logger)(h)                // 3.º: rechaza escrituras de otro sitio
h = withRecover(logger)(h)                              // 2.º: atrapa los panic
h = withRequestID(h)                                    // 1.º: pone el id
```

Se comprobó con un programa (sesión 1.2.2): envolviendo `A` y luego `B`, el orden de ejecución es `B`, `A`, ruta.

Algunos middleware reciben parámetros (el logger). Entonces son una función que **devuelve** un middleware:
`withRecover(logger)` devuelve `func(http.Handler) http.Handler`, y por eso se escribe `withRecover(logger)(h)`.

En `auth.go` los middleware de las rutas trabajan con `http.HandlerFunc` y se componen igual:
`h.limitByIP(h.requireSession(h.changePassword))` primero limita por IP, luego exige la sesión y al final cambia la
contraseña. El límite por IP solo envuelve las rutas que comprueban una contraseña.

## Valores en el contexto, con una llave de tipo propio

`context.WithValue(ctx, llave, valor)` devuelve un contexto **nuevo** que lleva ese valor; el original no cambia. La
petición se copia con `r.WithContext(ctx)` para que la siguiente capa lo vea.

La llave es un tipo propio sin exportar:

```go
type principalKey struct{}

ctx := context.WithValue(r.Context(), principalKey{}, p)
p, ok := ctx.Value(principalKey{}).(auth.Principal)
```

- Ningún otro paquete puede crear un `principalKey{}`, así que nadie lee ni pisa el valor por accidente. Con un
  `string` como llave, dos paquetes podrían usar el mismo texto.
- `ctx.Value` devuelve `any`. El **type assertion** `.(auth.Principal)` lo convierte; con la forma de dos valores
  (`p, ok :=`) no hay panic si el valor no está: `ok` sale `false`.

El contexto lleva datos **de la petición** (quién es, su id), no dependencias como el logger o el servicio: esas van
en el struct `handlers`.

## `recover`: un panic sin tumbar la petición

```go
defer func() {
	if v := recover(); v != nil {
		logger.Error("panic en una ruta", "panic", v, "stack", string(debug.Stack()))
		writeProblem(w, r, logger, Problem{Status: 500, Code: CodeInternalError, ...})
	}
}()
next.ServeHTTP(w, r)
```

`defer` ejecuta la función al salir, incluso si hubo panic; `recover()` lo detiene y devuelve su valor. Solo funciona
dentro de una función diferida. `debug.Stack()` da la pila de llamadas para saber en qué línea fue. El proyecto no usa
panic en la lógica; esto es la red para un error de programación.

## Responder sin texto plano: `mux.Handler`

`http.ServeMux` responde `404` y `405` en texto plano. Para que salgan en `problem+json`, `withProblemFallback` pregunta
antes qué ruta atendería la petición:

```go
handler, pattern := mux.Handler(r)
if pattern == "" { /* no hay ruta: 404, o 405 si la ruta existe con otro método */ }
```

Con el patrón vacío ejecuta el handler del mux sobre un `ResponseWriter` propio (`statusRecorder`) que solo guarda el
código y el encabezado `Allow`. Cualquier tipo con `Header`, `Write` y `WriteHeader` cumple `http.ResponseWriter`.

## Cookies

```go
http.SetCookie(w, &http.Cookie{
	Name: "__Host-umami_session", Value: token, Path: "/",
	MaxAge: int(expiresAt.Sub(now).Seconds()),
	Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode,
})
```

- `HttpOnly`: JavaScript no la puede leer. `Secure`: solo viaja por HTTPS (los navegadores aceptan `http://localhost`).
  `SameSite=Strict`: el navegador no la manda en peticiones que nacen en otro sitio.
- El prefijo `__Host-` lo revisa el **navegador**: rechaza la cookie si no trae `Secure`, `Path=/` y nada de `Domain`.
- `MaxAge` en segundos. Ojo con dos valores (comprobado con un programa): **`MaxAge: -1` escribe `Max-Age=0`**, que
  borra la cookie (así se cierra sesión), y **`MaxAge: 0` no escribe el atributo**: la cookie dura lo que el navegador
  esté abierto.

## CSRF con la librería estándar

`http.NewCrossOriginProtection()` (desde Go 1.25) rechaza `POST`, `PUT`, `PATCH` y `DELETE` que vienen de otro sitio:
revisa `Sec-Fetch-Site` y, si falta, compara `Origin` con `Host`. `SetDenyHandler` cambia su respuesta de rechazo por
la nuestra. `Handler` devuelve el middleware: es un **método usado como valor** (`cop.Handler`, sin paréntesis), que
tiene la forma `func(http.Handler) http.Handler`.

## Leer JSON con cuidado

```go
dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
dec.DisallowUnknownFields()
err := dec.Decode(&req)
```

- `MaxBytesReader` corta el cuerpo a 64 KiB (`64 << 10` corre los bits: 64 × 1024).
- `DisallowUnknownFields` rechaza campos que el struct no tiene, como `additionalProperties: false` del contrato.
- `errors.As(err, &typeErr)` reconoce el tipo de error para decir qué campo falló.

## Un canal con búfer como semáforo

argon2id usa 19 MiB por hash. Para que 50 intentos simultáneos no pidan 50 × 19 MiB, `Hasher` deja correr como mucho
4 a la vez (`backend/internal/auth/password.go`):

```go
sem := make(chan struct{}, 4)       // búfer de 4

select {
case sem <- struct{}{}:              // hay lugar: entra
case <-ctx.Done():                  // el cliente se fue: se rinde
	return ctx.Err()
}
defer func() { <-sem }()            // al terminar, libera su lugar
```

- Meter a un canal con búfer lleno **bloquea** hasta que alguien saque: eso es la espera.
- `struct{}` no ocupa memoria; solo importa cuántos hay.
- Si los dos casos de un `select` están listos a la vez, Go elige **uno al azar**. Por eso `acquire` revisa primero
  `ctx.Err()`: con el contexto ya cancelado no empieza un trabajo caro.

## Estado compartido: `sync.Mutex`

El límite por IP (`ratelimit.go`) es un mapa que usan muchas goroutines a la vez (una por petición). Un mapa de Go
**no** se puede escribir desde dos goroutines al mismo tiempo; el `-race` de las pruebas lo detectaría. Un candado lo
protege:

```go
l.mu.Lock()
defer l.mu.Unlock()
w := l.counts[ip]
```

- El valor cero de un `sync.Mutex` ya sirve: no hay que crearlo.
- Borrar de un mapa **mientras se recorre** con `range` está permitido por la especificación del lenguaje (comprobado
  con un programa: de 1 000 llaves, borrar las pares deja exactamente 500).

## Una goroutine que sabe terminar

```go
go limiter.Run(ctx)

func (l *IPLimiter) Run(ctx context.Context) {
	ticker := time.NewTicker(l.window)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return            // el servidor se apaga: la goroutine termina
		case <-ticker.C:
			l.sweep()
		}
	}
}
```

Toda goroutine que se lanza necesita una forma de terminar; si no, queda viva para siempre (una fuga). Aquí termina
cuando se cancela el contexto del servidor (Ctrl+C o SIGTERM).

## Criptografía: lo justo de cada paquete

- **`crypto/rand`**: bytes al azar imposibles de adivinar (sales y tokens). Desde Go 1.24, `rand.Read` nunca devuelve
  error: si el sistema operativo no pudiera dar bytes, detiene el programa. `rand.Text()` da un texto al azar de al
  menos 128 bits (el id de petición).
- **`crypto/sha256`**: la huella de un token. Un hash rápido basta porque el token tiene 256 bits al azar.
- **`golang.org/x/crypto/argon2`**: el hash de una contraseña, lento y con mucha memoria a propósito, porque las
  contraseñas las escogen personas y se pueden adivinar probando.
- **`crypto/subtle.ConstantTimeCompare`**: compara dos hashes tardando lo mismo sin importar dónde difieren; un `==`
  terminaría en el primer byte distinto y daría pistas por el tiempo.
- **`golang.org/x/text/unicode/norm`**: normaliza la contraseña a NFC, porque «é» se puede escribir como un carácter o
  como «e» más un acento, y un celular y una computadora pueden mandar formas distintas.

## Incluir un archivo en el binario: `//go:embed`

```go
//go:embed common-passwords.txt
var commonPasswordsText string
```

El compilador lee el archivo y lo pone en la variable: el binario no depende de que el archivo exista en el servidor.
Hace falta importar `embed` (con `_` si no se usa nada más del paquete).

## Incrustar un tipo para reemplazar un método

La prueba del servicio necesita contar cuántas veces se verifica una contraseña:

```go
type countingHasher struct {
	*auth.Hasher       // incrustado: countingHasher tiene todos sus métodos
	verifies int
}

func (c *countingHasher) Verify(ctx context.Context, pw, enc string) (bool, bool, error) {
	c.verifies++
	return c.Hasher.Verify(ctx, pw, enc)
}
```

Un campo sin nombre es un tipo **incrustado**: sus métodos se vuelven de `countingHasher`. Definir `Verify` reemplaza
solo ese; `Hash` sigue siendo el del `Hasher`. Como `Service` pide la interfaz `PasswordHasher`, acepta cualquiera de
los dos.

## Probar HTTP sin red: `httptest`

```go
req := httptest.NewRequest(http.MethodPost, "/v1/auth/login", strings.NewReader(body))
rec := httptest.NewRecorder()
router.ServeHTTP(rec, req)
// rec.Code, rec.Header(), rec.Body, rec.Result().Cookies()
```

`NewRecorder` es un `ResponseWriter` que guarda todo. Las pruebas de `httpapi` además guardan cada respuesta en
`contracts/fixtures/responses/` (con la bandera `go test ./internal/httpapi -update`) y el `test` de los contratos
las valida contra `openapi.yaml`.

## Medir: `testing.B` y `b.Loop`

```go
func BenchmarkHashWithDefaultParams(b *testing.B) {
	for b.Loop() { ... }
}
```

`go test ./internal/auth -bench HashWithDefault -run '^$'` lo corre (`-run '^$'` no corre ninguna prueba normal).
`b.Loop` (Go 1.24) repite el cuerpo las veces necesarias para una medida estable. En la Mac de desarrollo (Apple M4)
un hash con los parámetros de fábrica tarda unos 18 ms y usa unos 19 MB.
