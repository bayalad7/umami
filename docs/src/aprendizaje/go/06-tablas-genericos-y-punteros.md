# Tablas de funciones, genéricos y punteros compartidos: permisos, PIN y autorizaciones

La sesión 1.2.3 agregó los permisos por rol, los dispositivos con PIN y las autorizaciones del administrador. Este
capítulo explica las ideas de Go que aparecieron ahí por primera vez. Supone el capítulo 05 (handlers y middleware).

## Una tabla de rutas: structs con un campo que es una función

`backend/internal/httpapi/routes.go` declara **todas** las operaciones del contrato en una sola lista:

```go
type routeSpec struct {
	Method, Path string
	Access       accessKind
	Permission   identity.Permission
	LimitByIP    bool
	Since        string
	handler      func(h *handlers) http.HandlerFunc
}
```

El campo `handler` guarda una **función**: en Go, las funciones son valores y tienen tipo, igual que un `int`. Su tipo
aquí es «una función que recibe `*handlers` y devuelve un `http.HandlerFunc`». Como las rutas que todavía no se
implementan no lo llenan, su valor es el **valor cero de una función, `nil`**, y `NewRouter` las salta.

Leer la tabla en vez de registrar las rutas a mano tiene una ventaja: no puede existir una ruta sin permiso declarado,
y una prueba exporta la misma tabla a `contracts/fixtures/routes.json` para compararla con `openapi.yaml`.

## Funciones que devuelven funciones

`withDevices` recibe una función y devuelve **otra**:

```go
func withDevices(f func(h *handlers) http.HandlerFunc) func(h *handlers) http.HandlerFunc {
	return func(h *handlers) http.HandlerFunc {
		if h.devices == nil {
			return nil
		}
		return f(h)
	}
}
```

La función de adentro usa `f`, que es de la función de afuera: se dice que la **captura**. Cuando `withDevices` ya
terminó, la función devuelta sigue teniendo su `f`. Así, la tabla dice «esta ruta necesita el servicio de
dispositivos» sin repetir el `if` en cada fila.

## Patrones de ruta con parámetros: `r.PathValue`

Desde Go 1.22, `http.ServeMux` entiende patrones con método y parámetros: `"POST /v1/branches/{branch_id}/devices"`.
El handler lee el parámetro con `r.PathValue("branch_id")`, que devuelve el texto tal cual; por eso
`requirePermission` lo convierte con `uuid.Parse` y responde 404 si no es un UUID.

## Genéricos: una función para cualquier tipo de lista

Las listas de la API (dispositivos, personal, autorizaciones) se paginan igual. En vez de escribir la paginación tres
veces, `paginate` tiene un **parámetro de tipo**:

```go
func paginate[T any](h *handlers, w http.ResponseWriter, r *http.Request, items []T) (listJSON[T], bool)
```

`[T any]` dice: «`T` puede ser cualquier tipo». Al llamarla con un `[]deviceJSON`, Go **deduce** que `T` es
`deviceJSON` y no hace falta escribirlo. `listJSON[T]` es un tipo genérico: un struct cuyo campo `Data` es un `[]T`.
En las pruebas, `decode[T any]` hace lo mismo al leer respuestas; ahí sí se escribe el tipo
(`decode[sessionJSON](t, body)`), porque no hay ningún argumento del que Go pueda deducirlo.

## Errores que traen datos

Un PIN bloqueado no es solo «error»: la pantalla necesita saber cuánto esperar. `auth` define un tipo de error con un
campo:

```go
type PINLockedError struct{ RetryAfter time.Duration }

func (e *PINLockedError) Error() string { … }
```

Quien lo recibe lo busca con `errors.As`, pasando la **dirección** de una variable del mismo tipo:

```go
var locked *auth.PINLockedError
if errors.As(err, &locked) {
	// locked.RetryAfter dice cuánto esperar.
}
```

`errors.As` revisa la cadena de errores y, si encuentra uno de ese tipo, lo copia en `locked`. Los errores sin datos
(`ErrInvalidPIN`) siguen siendo variables que se comparan con `errors.Is`.

## «No hay» con el valor cero o con un puntero

Dos formas de decir que algo falta aparecen juntas:

- **El valor cero.** `DevicePrincipal.DeviceID` vale `uuid.Nil()` cuando la autorización se pide desde una sesión con
  contraseña, sin tablet; `devicePtr` lo revisa antes de contar fallidos en el dispositivo.
- **Un puntero que puede ser `nil`.** `PausedUntil *time.Time` es `nil` si el dispositivo no está pausado. Un
  `time.Time` sin puntero no serviría: su valor cero es una fecha válida (el año 1), no «no hay».

## `min`, una función integrada

`min` y `max` son funciones integradas desde Go 1.21: no se importan. La autorización las usa para que el bloqueo nunca
pase del máximo:

```go
lock := p.pinLockFor(min(failed, p.PINDisableAfter-1))
```

## Un puntero compartido: el error de las cookies

`httptest.Server.Client()` devuelve un `*http.Client`, un **puntero**, y es **el mismo cada vez** que se llama (en la
librería estándar, el método solo hace `return s.client`). En la 1.2.2, `cmd/sampledata` tomaba ese cliente para cada
persona del mundo ficticio y le ponía su caja de cookies (`Jar`). Como todas las «personas» apuntaban al mismo
cliente, la última caja de cookies reemplazaba a las anteriores y todas compartían la sesión. La escena de dispositivos
lo destapó con respuestas `401` inesperadas.

La corrección crea un cliente nuevo por persona y solo comparte lo que sí debe compartirse, la conexión con el
servidor:

```go
return &http.Client{Transport: f.srv.Client().Transport, Jar: jar}
```

La regla general: si una función devuelve un puntero, cambiar un campo cambia el valor para **todos** los que tengan
ese puntero. Antes de modificar algo que no creaste, revisa si es tuyo o compartido.

## Una función de PostgreSQL que se defiende sola

`auth.set_pin` (migración `00010`) es `SECURITY DEFINER`: corre con los permisos de su dueño y salta el RLS. Por eso
ahora revisa ella misma que la persona tenga una asignación activa en la empresa, con `plpgsql` y
`RAISE EXCEPTION … USING ERRCODE = 'check_violation'`. En Go eso llega como un error común de `pgx`: la prueba
`TestSetPINRefusesSomeoneOutsideTheCompany` comprueba que la llamada falla.
