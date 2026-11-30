package store

import (
	"context"      // Cancelación de las operaciones con la base.
	"database/sql" // database/sql: la interfaz genérica de bases de datos de Go; goose trabaja con ella.
	"embed"        // embed: mete archivos dentro del binario al compilar.
	"errors"       // errors.New y errors.Join.
	"fmt"          // fmt.Errorf con %w.
	"io/fs"        // fs.Sub: ver solo una carpeta de los archivos incrustados.

	"github.com/jackc/pgx/v5" // pgx.Connect: una sola conexión (sin pool) para crear los roles.

	// Al importar stdlib, pgx se registra como controlador «pgx» de database/sql. El guion bajo
	// (_) importa el paquete solo por ese efecto: no usamos nada de él por nombre.
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/pressly/goose/v3"      // goose: aplica las migraciones en orden (ADR-0025).
	"github.com/pressly/goose/v3/lock" // lock: impide que dos procesos migren a la vez.
)

// La directiva //go:embed (sin espacio después de //) le dice al compilador que copie esos archivos
// dentro del binario. Así `migrate` y las pruebas no dependen de la carpeta desde la que se corran.
//
// embed.FS es un sistema de archivos de solo lectura con los archivos incrustados.
//
//go:embed migrations/*.sql
var migrationsFS embed.FS

// Con una variable string, //go:embed guarda el contenido del archivo como texto.
//
//go:embed bootstrap/roles.sql
var rolesSQL string

// Bootstrap crea los roles umami_owner y umami_app y les da acceso a la base (bootstrap/roles.sql).
//
// Se conecta con adminURL, que debe ser de un rol que pueda crear roles (en desarrollo, el usuario
// de Docker; en producción, el administrador de PostgreSQL). Se puede correr varias veces: solo
// crea lo que falta. No pone contraseñas (ver el comentario de roles.sql).
func Bootstrap(ctx context.Context, adminURL string) error {
	if adminURL == "" {
		return errors.New("store: falta la URL de administración (ADMIN_DATABASE_URL)")
	}
	// pgx.Connect abre UNA conexión: para un archivo que se corre una vez no hace falta un pool.
	conn, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		return fmt.Errorf("store: no se pudo conectar como administrador: %w", err)
	}
	// Cerramos la conexión al salir. Close devuelve un error que aquí no cambia nada (ya terminamos),
	// así que lo descartamos a propósito con _ =.
	defer func() { _ = conn.Close(ctx) }()

	// Exec sin parámetros manda el texto completo de una vez, así que acepta varias sentencias.
	if _, err := conn.Exec(ctx, rolesSQL); err != nil {
		return fmt.Errorf("store: no se pudieron crear los roles: %w", err)
	}
	return nil
}

// Migrator aplica y revierte las migraciones de migrations/ con goose (ADR-0025).
//
// Se conecta con el rol dueño de las tablas (umami_owner, MIGRATIONS_DATABASE_URL), nunca con el de
// la API: si la API pudiera cambiar el esquema, también podría apagar Row Level Security.
type Migrator struct {
	db       *sql.DB
	provider *goose.Provider
}

// NewMigrator abre la conexión del dueño y prepara goose con las migraciones incrustadas.
// Quien lo llama debe cerrarlo con Close.
func NewMigrator(ownerURL string) (*Migrator, error) {
	if ownerURL == "" {
		return nil, errors.New("store: falta la URL de migraciones (MIGRATIONS_DATABASE_URL)")
	}
	// sql.Open no se conecta todavía: solo prepara el controlador «pgx» con la URL.
	db, err := sql.Open("pgx", ownerURL)
	if err != nil {
		return nil, fmt.Errorf("store: la URL de migraciones no es válida: %w", err)
	}

	// fs.Sub devuelve la carpeta migrations/ como raíz: goose ve «00001_currencies.sql», no
	// «migrations/00001_currencies.sql».
	sub, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		return nil, errors.Join(fmt.Errorf("store: no se encontraron las migraciones: %w", err), db.Close())
	}

	// El candado de sesión usa un «advisory lock» de PostgreSQL: si dos procesos arrancan a la vez
	// (dos copias de la API en un despliegue), uno espera a que el otro termine de migrar.
	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return nil, errors.Join(fmt.Errorf("store: no se pudo preparar el candado de migraciones: %w", err), db.Close())
	}

	provider, err := goose.NewProvider(goose.DialectPostgres, db, sub, goose.WithSessionLocker(locker))
	if err != nil {
		return nil, errors.Join(fmt.Errorf("store: no se pudo preparar goose: %w", err), db.Close())
	}
	return &Migrator{db: db, provider: provider}, nil
}

// Up aplica todas las migraciones pendientes, en orden. Si no hay pendientes, no hace nada.
// Devuelve cuántas aplicó.
func (m *Migrator) Up(ctx context.Context) (int, error) {
	results, err := m.provider.Up(ctx)
	if err != nil {
		return len(results), fmt.Errorf("store: falló una migración: %w", err)
	}
	return len(results), nil
}

// Down revierte la última migración aplicada (solo una). Sirve en desarrollo y en las pruebas;
// en producción no se baja el esquema: se escribe una migración nueva que corrige.
func (m *Migrator) Down(ctx context.Context) error {
	if _, err := m.provider.Down(ctx); err != nil {
		return fmt.Errorf("store: no se pudo revertir la última migración: %w", err)
	}
	return nil
}

// MigrationState es el estado de una migración: su número, su archivo y si ya se aplicó.
type MigrationState struct {
	Version int64
	File    string
	Applied bool
}

// Status lista todas las migraciones, aplicadas o pendientes, en orden.
func (m *Migrator) Status(ctx context.Context) ([]MigrationState, error) {
	statuses, err := m.provider.Status(ctx)
	if err != nil {
		return nil, fmt.Errorf("store: no se pudo leer el estado de las migraciones: %w", err)
	}
	// make crea un slice vacío con espacio para len(statuses) elementos: append no tendrá que crecerlo.
	out := make([]MigrationState, 0, len(statuses))
	for _, st := range statuses {
		out = append(out, MigrationState{
			Version: st.Source.Version,
			File:    st.Source.Path,
			Applied: st.State == goose.StateApplied,
		})
	}
	return out, nil
}

// Close cierra la conexión del dueño.
func (m *Migrator) Close() error {
	// provider.Close cierra también el *sql.DB que le pasamos.
	return m.provider.Close()
}
