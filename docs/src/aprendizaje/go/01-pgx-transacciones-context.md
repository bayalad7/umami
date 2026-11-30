# PostgreSQL desde Go: pgx, transacciones y context

Este capítulo explica las piezas de Go que aparecen en `backend/internal/store/` (sesión 1.1.1). Cada ejemplo viene
del código real; los comentarios de los archivos dicen lo mismo línea por línea.

## `context.Context`: cuánto puede durar algo

Toda función que habla con la base recibe como primer argumento un `ctx context.Context`:

```go
func Open(ctx context.Context, databaseURL string) (*pgxpool.Pool, error)
```

Un contexto lleva dos cosas a través de las llamadas: **una señal de cancelación** y, si se le pone, **un tiempo
límite**. Si el contexto se cancela (el cliente cerró la conexión, se presionó Ctrl+C, venció el tiempo), pgx deja de
esperar a PostgreSQL y la función regresa con un error.

- `context.Background()` es el contexto vacío: nunca se cancela. Es el punto de partida.
- `signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)` (en `cmd/migrate`) crea uno que se cancela con Ctrl+C.
- En las pruebas, `t.Context()` da uno que se cancela cuando la prueba termina.

La convención de Go es pasarlo siempre como **primer argumento** y nunca guardarlo dentro de un struct.

## pgx y el pool de conexiones

**pgx** es la librería que habla el protocolo de PostgreSQL. Tiene dos formas de conectarse:

| Forma | Qué es | Dónde la usamos |
|---|---|---|
| `pgx.Connect` | Una sola conexión | `store.Bootstrap`, que corre un archivo una vez |
| `pgxpool.Pool` | Un grupo de conexiones que se reparten | La API y las pruebas (`store.Open`) |

Abrir una conexión a PostgreSQL cuesta (red, autenticación, un proceso nuevo del lado del servidor). Un **pool**
mantiene varias abiertas y las presta: cada consulta toma una, la usa y la devuelve. Así, cien peticiones al mismo
tiempo no abren cien conexiones nuevas.

`store.Open` hace tres pasos: `pgxpool.ParseConfig` (lee la URL; si está mal escrita, falla aquí), `NewWithConfig`
(crea el pool, que todavía no abre conexiones) y `Ping` (abre una de verdad para saber ya si la base responde).

## Transacciones

Una **transacción** agrupa varias operaciones para que pasen todas o ninguna. Con pgx:

```go
tx, err := s.pool.Begin(ctx)   // empieza; tx tiene Exec, Query y QueryRow como el pool
// ... consultas con tx ...
err = tx.Commit(ctx)           // confirma: los cambios quedan
// o
err = tx.Rollback(ctx)         // deshace: como si nada hubiera pasado
```

Mientras dura, todas las consultas van por **la misma conexión**. Por eso `set_config('app.company_id', $1, true)`
funciona: el tercer argumento (`true`) hace que la empresa declarada valga solo hasta el `Commit` o el `Rollback`.
Cuando la conexión regresa al pool ya no tiene empresa, y la siguiente petición empieza de cero
(`TestCompanyDeclarationEndsWithTransaction` lo comprueba).

Un detalle de PostgreSQL: si una consulta falla **dentro** de una transacción, las siguientes fallan también hasta que
se haga `Rollback`. Por eso, en las pruebas, la consulta que debe fallar es la última de su transacción.

## Funciones como argumento (cierres)

`InCompany` recibe una función:

```go
func (s *Store) InCompany(ctx context.Context, companyID uuid.UUID, fn func(q *sqlcgen.Queries) error) (err error)
```

Quien la llama escribe esa función en el momento, sin nombre (función anónima), y adentro puede usar las variables
que tenga alrededor (`ctx`, `companyID`…). A eso se le llama **cierre** (*closure*):

```go
err := st.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
	_, err := q.RenameBranch(ctx, sqlcgen.RenameBranchParams{CompanyID: companyID, ID: branchID, Name: "Matriz"})
	return err
})
```

Así `InCompany` controla lo de antes (abrir la transacción, declarar la empresa) y lo de después (confirmar o
deshacer), y quien llama solo escribe lo de en medio. No hay forma de llegar a `q` sin pasar por la declaración de la
empresa.

## `defer` y un resultado con nombre

`defer` programa una llamada para cuando la función termine, salga por donde salga: con `return`, con error o con
`panic` (un error grave que detiene la función, por ejemplo leer fuera de un slice):

```go
func (s *Store) InCompany(...) (err error) {
	tx, err := s.pool.Begin(ctx)
	// ...
	defer func() {
		if rbErr := tx.Rollback(ctx); rbErr != nil && !errors.Is(rbErr, pgx.ErrTxClosed) {
			err = errors.Join(err, rbErr)
		}
	}()
```

El `Rollback` se intenta **siempre**. Si ya hubo `Commit`, la transacción está cerrada y `Rollback` devuelve
`pgx.ErrTxClosed`, que se ignora. Si no hubo `Commit` (porque `fn` devolvió un error o hizo `panic`), deshace todo y
la conexión regresa limpia al pool.

Por qué no basta con «si hubo error, deshaz»: durante un `panic` la función no llega a ningún `return`, así que `err`
sigue en `nil`. Un `defer` que solo deshiciera con `err != nil` dejaría la transacción abierta y la conexión fuera del
pool para siempre. `net/http` atrapa el `panic` de cada petición para que el servidor siga vivo, así que nadie se
enteraría hasta que el pool se quedara sin conexiones (`TestInCompanyRollsBackWhenFnPanics` lo comprueba).

La firma dice `(err error)`: el resultado **tiene nombre**. Eso permite que la función diferida lea el error con el
que va a salir `InCompany` y, si hace falta, le sume otro (`errors.Join`).

## Errores: centinelas y `errors.As`

Un **error centinela** es una variable de paquete con un error fijo:

```go
var ErrNoCompany = errors.New("store: no se indicó la empresa (company_id vacío)")
```

Quien llama lo reconoce con `errors.Is(err, store.ErrNoCompany)`, aunque el error venga envuelto con `%w`.

Los errores de PostgreSQL llegan como `*pgconn.PgError`, que trae el código **SQLSTATE** (`42501` falta de permiso,
`23503` llave foránea). Para sacarlo de un error envuelto se usa `errors.As`, que busca un error de ese tipo en la
cadena:

```go
var pgErr *pgconn.PgError
if errors.As(err, &pgErr) {
	return pgErr.Code
}
```

## sqlc: SQL que se vuelve Go

Las consultas se escriben en SQL normal en `queries/*.sql`, cada una con un nombre y un tipo de resultado:

```sql
-- name: GetBranch :one
-- Una sucursal de la empresa; pgx.ErrNoRows si no existe o es de otra empresa.
SELECT ... FROM branches WHERE company_id = $1 AND id = $2;
```

`sqlc generate` lee las migraciones (para conocer las tablas) y las consultas, y escribe en `sqlcgen/` una función
`GetBranch(ctx, GetBranchParams) (Branch, error)` con tipos de Go. `:one` devuelve una fila (o `pgx.ErrNoRows`),
`:many` una lista, `:execrows` cuántas filas cambió. Las columnas que pueden ser nulas llegan como tipos de
`pgtype` (`pgtype.Text`, con `Valid` en `false` si es nula).

## `embed`: archivos dentro del binario

```go
//go:embed migrations/*.sql
var migrationsFS embed.FS
```

La directiva `//go:embed` (pegada a `//`, sin espacio) hace que el compilador copie esos archivos **dentro** del
ejecutable. `migrate` y las pruebas los leen de ahí, sin importar desde qué carpeta se corran. Con una variable
`string`, `//go:embed` guarda el contenido del archivo como texto (`rolesSQL`).

## Importar solo por su efecto: `_`

```go
import _ "github.com/jackc/pgx/v5/stdlib"
```

El guion bajo importa el paquete sin usarlo por nombre. Ese paquete, al cargarse, registra a pgx como controlador
`"pgx"` de `database/sql`, que es lo que goose necesita para `sql.Open("pgx", url)`.

## Pruebas con base de datos

`storetest.New(t)` da a cada prueba su propia base. Usa tres herramientas de `testing`:

- `t.Helper()`: marca una función como ayudante; si falla, Go señala la línea de la prueba que la llamó.
- `t.Cleanup(func(){...})`: registra algo que corre al terminar la prueba, pase o falle. Corren en **orden inverso**
  al registro: por eso los pools se cierran antes de borrar la base.
- `t.Skipf(...)`: salta la prueba con un motivo. Se usa cuando falta `UMAMI_TEST_DATABASE_URL`, salvo en el CI, donde
  `t.Fatalf` la hace fallar.

Y `package store_test` (con `_test`) es un paquete aparte: las pruebas solo ven lo exportado de `store`, igual que el
resto del backend.
