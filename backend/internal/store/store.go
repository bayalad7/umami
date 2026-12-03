// Package store es el único paquete de Umami que habla con PostgreSQL (ADR-0003 y CLAUDE.md).
//
// Cómo funciona: Open abre un grupo de conexiones (pool) con pgx. Store envuelve ese pool y
// solo deja consultar de dos maneras:
//
//   - InCompany: dentro de una transacción que declara la empresa (app.company_id). Row Level
//     Security deja ver y escribir solo filas de esa empresa (ADR-0011).
//   - Global: sin empresa, para los catálogos globales (monedas del SAT). Ahí las tablas de
//     negocio no devuelven ninguna fila, porque RLS falla cerrada.
//
// Las consultas en sí están en queries/*.sql y sqlc las convierte en métodos de Go en sqlcgen/.
//
// Por qué así: si cada parte del código abriera su propia transacción, bastaría un olvido del
// «SET LOCAL» para que una consulta corriera sin empresa. Con InCompany, la única forma de llegar a
// las consultas de negocio ya trae la empresa declarada.
package store

import (
	"context" // context.Context: cancelación y tiempo límite de cada operación con la base.
	"errors"  // errors.New crea errores con nombre; errors.Join junta dos errores.
	"fmt"     // fmt.Errorf agrega contexto a un error sin perder el original (%w).
	"uuid"    // uuid.UUID: los identificadores de Umami (UUIDv7, ADR-0013). Librería estándar desde Go 1.27.

	// pgx: pgx.ErrTxClosed, el error de Rollback cuando la transacción ya se cerró.
	"github.com/jackc/pgx/v5"
	// pgxpool: grupo de conexiones a PostgreSQL que se reparten entre peticiones simultáneas.
	"github.com/jackc/pgx/v5/pgxpool"

	// sqlcgen: el código que genera sqlc a partir de queries/*.sql. No se edita a mano.
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
)

// ErrNoCompany se devuelve cuando se pide trabajar «como empresa» sin decir cuál.
//
// Es una variable de paquete con un error fijo («error centinela»): quien llama lo puede reconocer
// con errors.Is(err, store.ErrNoCompany) sin comparar textos.
var ErrNoCompany = errors.New("store: no se indicó la empresa (company_id vacío)")

// Open abre el pool de conexiones a la URL indicada y comprueba que PostgreSQL responde.
//
// La URL tiene la forma postgres://usuario:contraseña@host:puerto/base?sslmode=... y la API usa
// la del rol limitado umami_app (DATABASE_URL). Quien llama debe cerrar el pool con Close cuando
// termine (normalmente con defer pool.Close()).
func Open(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	if databaseURL == "" {
		return nil, errors.New("store: la URL de PostgreSQL está vacía (revisa DATABASE_URL)")
	}
	// ParseConfig lee la URL y la convierte en una configuración del pool. Si la URL está mal
	// escrita, el error lo dice aquí y no hasta la primera consulta.
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		// No incluimos la URL en el mensaje: podría traer la contraseña.
		return nil, fmt.Errorf("store: la URL de PostgreSQL no es válida: %w", err)
	}
	// NewWithConfig crea el pool, pero las conexiones se abren cuando hacen falta.
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("store: no se pudo crear el pool: %w", err)
	}
	// Ping abre una conexión de verdad: si la base no está o el usuario no existe, lo sabemos ya.
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("store: PostgreSQL no responde: %w", err)
	}
	return pool, nil
}

// Store es el acceso a PostgreSQL que usan los dominios.
//
// Es un struct con un campo sin exportar (pool, en minúscula): desde fuera del paquete nadie puede
// tomar el pool y saltarse InCompany.
type Store struct {
	pool *pgxpool.Pool
}

// New crea un Store sobre un pool ya abierto (ver Open). El pool lo sigue cerrando quien lo abrió.
func New(pool *pgxpool.Pool) *Store {
	// &Store{...} crea el struct y devuelve un puntero a él: todos comparten el mismo Store.
	return &Store{pool: pool}
}

// InCompany ejecuta fn dentro de una transacción que declara companyID como la empresa actual.
//
// Cómo funciona:
//  1. Abre una transacción (Begin).
//  2. Declara la empresa con set_config('app.company_id', ..., true). El true hace que el valor
//     dure solo esta transacción, igual que SET LOCAL; a diferencia de SET LOCAL, set_config
//     acepta el valor como parámetro ($1), así que no se arma SQL con texto.
//  3. Llama a fn con las consultas de sqlc atadas a esa transacción.
//  4. Si fn devuelve nil, confirma (Commit); si devuelve un error o hace panic, deshace todo (Rollback).
//
// Por qué así: Row Level Security solo deja ver filas de la empresa declarada. Al cerrar la
// transacción, la declaración desaparece y la conexión vuelve al pool sin empresa: la siguiente
// petición no hereda la empresa de la anterior.
//
// fn es una función que recibimos como argumento. Quien llama la escribe en el momento («función
// anónima» o cierre) y puede usar las variables que tenga alrededor:
//
//	err := st.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
//		_, err := q.RenameBranch(ctx, sqlcgen.RenameBranchParams{...})
//		return err
//	})
func (s *Store) InCompany(ctx context.Context, companyID uuid.UUID, fn func(q *sqlcgen.Queries) error) error {
	// La versión interna también da la transacción; aquí solo hacen falta las consultas de sqlc.
	return s.inCompanyTx(ctx, companyID, func(_ pgx.Tx, q *sqlcgen.Queries) error { return fn(q) })
}

// inCompanyTx es InCompany dando además la transacción (pgx.Tx), para llamar en ella una función de auth que sqlc no
// sabe tipar (por ejemplo, auth.set_pin al dar de alta al personal): así todo queda en una sola transacción. Solo la
// usa este paquete.
func (s *Store) inCompanyTx(ctx context.Context, companyID uuid.UUID, fn func(tx pgx.Tx, q *sqlcgen.Queries) error) (err error) {
	// uuid.Nil() es el UUID de puros ceros: nunca es una empresa real.
	if companyID == uuid.Nil() {
		return ErrNoCompany
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("store: no se pudo abrir la transacción: %w", err)
	}
	// defer corre esta función al salir de InCompany, pase lo que pase: con return normal, con
	// error o con panic (un error grave que detiene la función, por ejemplo leer fuera de un slice).
	// Por eso SIEMPRE intenta el Rollback:
	//   - Si ya hubo Commit, la transacción está cerrada: Rollback no hace nada y devuelve
	//     pgx.ErrTxClosed, que ignoramos.
	//   - Si no hubo Commit (fn falló, o hubo panic), deshace todo y la conexión vuelve al pool
	//     limpia. Sin esto, un panic dejaría la conexión fuera del pool con la transacción abierta,
	//     la empresa declarada y sus candados tomados; con varios, la API se quedaría sin conexiones.
	// Como la función tiene un resultado con nombre (err error, en la firma), aquí podemos sumar un
	// error de Rollback al que ya se iba a devolver.
	defer func() {
		if rbErr := tx.Rollback(ctx); rbErr != nil && !errors.Is(rbErr, pgx.ErrTxClosed) {
			err = errors.Join(err, fmt.Errorf("store: además falló el rollback: %w", rbErr))
		}
	}()

	// companyID.String() da el texto «xxxxxxxx-xxxx-…» que la función current_company_id() convierte a uuid.
	if _, err := tx.Exec(ctx, "SELECT set_config('app.company_id', $1, true)", companyID.String()); err != nil {
		return fmt.Errorf("store: no se pudo declarar la empresa: %w", err)
	}

	// sqlcgen.New acepta cualquier cosa que sepa ejecutar consultas (la interfaz DBTX); una
	// transacción de pgx la cumple, así que todas las consultas de fn corren dentro de tx.
	if err := fn(tx, sqlcgen.New(tx)); err != nil {
		return err // El defer de arriba hace el Rollback.
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("store: no se pudo confirmar la transacción: %w", err)
	}
	return nil
}

// Global ejecuta fn sin empresa declarada, para leer los catálogos globales (por ejemplo, las
// monedas del SAT). No abre transacción.
//
// Ojo: fn recibe todas las consultas, también las de negocio, y ahí RLS falla cerrada sin avisar.
// Una LECTURA de una tabla de empresa (por ejemplo ListBranches) devuelve una lista vacía, sin
// error; solo las ESCRITURAS fallan (permiso denegado). No se exponen datos de nadie, pero un
// «no hay sucursales» dentro de Global es un error del código, no un dato. Para datos de una
// empresa se usa siempre InCompany.
func (s *Store) Global(fn func(q *sqlcgen.Queries) error) error {
	// Cada consulta toma una conexión del pool y la devuelve al terminar.
	return fn(sqlcgen.New(s.pool))
}
