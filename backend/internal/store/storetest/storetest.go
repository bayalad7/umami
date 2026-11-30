// Package storetest da a cada prueba su propia base de datos de PostgreSQL, ya migrada, con los
// mismos roles que en producción (ADR-0011).
//
// Cómo funciona: New lee UMAMI_TEST_DATABASE_URL (la URL de un rol administrador del PostgreSQL de
// prueba), crea una base nueva con nombre al azar, corre roles.sql y las migraciones, y abre:
//
//   - App: el pool del rol limitado umami_app, el mismo que usará la API. Las pruebas de separación
//     usan este, porque es el que Row Level Security debe frenar.
//   - Admin: un pool del administrador. Es superusuario y se salta RLS: sirve para comprobar que una
//     fila SÍ existe aunque umami_app no la vea. Nunca se usa para lo que se está probando.
//
// Al terminar la prueba, t.Cleanup cierra las conexiones y borra la base.
//
// Por qué así: una base por prueba hace que ninguna prueba dependa del orden ni de lo que dejó otra,
// y permite probar «migrar hacia abajo» sin romper a las demás. Crear una base vacía en PostgreSQL
// tarda unas décimas de segundo.
//
// Sin UMAMI_TEST_DATABASE_URL la prueba se salta en tu computadora, pero FALLA en el CI (donde
// GitHub define CI=true): así una configuración rota del CI no deja pasar pruebas sin correrlas.
package storetest

import (
	"context"     // Contexto de las operaciones con la base.
	"crypto/rand" // rand.Text: texto al azar para el nombre de la base.
	"net/url"     // Cambiar usuario y base de una URL de PostgreSQL.
	"os"          // Leer UMAMI_TEST_DATABASE_URL y CI.
	"strings"     // strings.ToLower: PostgreSQL guarda los nombres en minúsculas.
	"testing"     // testing.TB: lo que tienen en común una prueba (T) y un benchmark (B).

	"github.com/jackc/pgx/v5"         // pgx.Identifier: poner comillas a un nombre de base de forma segura.
	"github.com/jackc/pgx/v5/pgxpool" // Pools de conexiones.

	"github.com/bayalad7/umami/backend/internal/store"
)

// EnvURL es la variable con la URL del administrador del PostgreSQL de prueba.
const EnvURL = "UMAMI_TEST_DATABASE_URL"

// DB es la base de datos de una prueba.
type DB struct {
	// Name es el nombre de la base creada para esta prueba.
	Name string
	// AdminURL, OwnerURL y AppURL apuntan a esta base con cada uno de los tres roles.
	AdminURL, OwnerURL, AppURL string
	// Admin es un pool del administrador (se salta RLS). Solo para preparar o comprobar.
	Admin *pgxpool.Pool
	// App es el pool del rol de la API (umami_app). Lo que se prueba va por aquí.
	App *pgxpool.Pool
	// Store es store.New(App): el acceso que usarán los dominios.
	Store *store.Store
}

// New crea una base de prueba vacía, con los roles y las migraciones aplicadas.
//
// Recibe testing.TB para poder llamar t.Helper, t.Skip, t.Fatal y t.Cleanup. Si algo falla, la
// prueba se detiene con un mensaje claro (t.Fatalf): en las pruebas no se devuelve el error.
func New(t testing.TB) *DB {
	db := NewEmpty(t)
	m, err := store.NewMigrator(db.OwnerURL)
	if err != nil {
		t.Fatalf("storetest: %v", err)
	}
	// t.Context() (Go 1.24+) es un contexto que se cancela cuando termina la prueba.
	if _, err := m.Up(t.Context()); err != nil {
		t.Fatalf("storetest: migraciones: %v", err)
	}
	if err := m.Close(); err != nil {
		t.Fatalf("storetest: cerrar el migrador: %v", err)
	}

	db.App = openPool(t, db.AppURL)
	db.Store = store.New(db.App)
	return db
}

// NewEmpty crea la base y los roles, pero SIN migraciones y sin el pool de la API. Lo usan las
// pruebas que aplican y revierten las migraciones ellas mismas.
func NewEmpty(t testing.TB) *DB {
	// t.Helper marca esta función como ayudante: si falla, el error señala la línea de la prueba
	// que la llamó, no una línea de aquí.
	t.Helper()

	base := os.Getenv(EnvURL)
	if base == "" {
		if os.Getenv("CI") != "" {
			t.Fatalf("storetest: falta %s en el CI; las pruebas de base de datos no pueden saltarse ahí", EnvURL)
		}
		t.Skipf("storetest: sin %s; corre las pruebas con scripts/servicios/probar-go.sh", EnvURL)
	}

	ctx := t.Context()
	// rand.Text da 26 letras y dígitos al azar (base32): dos pruebas nunca usan la misma base.
	name := "umami_test_" + strings.ToLower(rand.Text())

	// Creamos la base conectados a la base de la URL (normalmente «umami» o «postgres»).
	admin, err := pgx.Connect(ctx, base)
	if err != nil {
		t.Fatalf("storetest: no se pudo conectar a %s: %v", EnvURL, err)
	}
	// pgx.Identifier{name}.Sanitize() pone el nombre entre comillas dobles: así no se puede
	// interpretar como SQL. CREATE DATABASE no acepta parámetros ($1), por eso hace falta.
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{name}.Sanitize()); err != nil {
		t.Fatalf("storetest: crear la base %s: %v", name, err)
	}
	if err := admin.Close(ctx); err != nil {
		t.Fatalf("storetest: cerrar la conexión: %v", err)
	}

	db := &DB{
		Name:     name,
		AdminURL: withUserAndDB(t, base, "", name),
		OwnerURL: withUserAndDB(t, base, "umami_owner", name),
		AppURL:   withUserAndDB(t, base, "umami_app", name),
	}

	// t.Cleanup registra una función que corre al terminar la prueba (aunque falle). Las funciones
	// registradas corren en orden inverso: esta, la primera, corre al final, después de cerrar los pools.
	t.Cleanup(func() {
		// La prueba ya terminó y su contexto está cancelado: usamos uno nuevo para limpiar.
		ctx := context.Background()
		conn, err := pgx.Connect(ctx, base)
		if err != nil {
			t.Errorf("storetest: no se pudo borrar la base %s: %v", name, err)
			return
		}
		// Si Close falla al final de la limpieza no hay nada que hacer: lo descartamos a propósito.
		defer func() { _ = conn.Close(ctx) }()
		// WITH (FORCE) desconecta a quien siga conectado (PostgreSQL 13+).
		if _, err := conn.Exec(ctx, "DROP DATABASE "+pgx.Identifier{name}.Sanitize()+" WITH (FORCE)"); err != nil {
			t.Errorf("storetest: borrar la base %s: %v", name, err)
		}
	})

	if err := store.Bootstrap(ctx, db.AdminURL); err != nil {
		t.Fatalf("storetest: %v", err)
	}
	db.Admin = openPool(t, db.AdminURL)
	return db
}

// openPool abre un pool y lo cierra al terminar la prueba.
func openPool(t testing.TB, rawURL string) *pgxpool.Pool {
	t.Helper()
	pool, err := store.Open(t.Context(), rawURL)
	if err != nil {
		t.Fatalf("storetest: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// withUserAndDB devuelve rawURL con otro usuario (si user no está vacío) y otra base. Conserva el
// host, el puerto y las opciones (sslmode). Los roles de prueba no tienen contraseña (trust).
func withUserAndDB(t testing.TB, rawURL, user, dbName string) string {
	t.Helper()
	u, err := url.Parse(rawURL)
	if err != nil {
		t.Fatalf("storetest: %s no es una URL válida: %v", EnvURL, err)
	}
	if user != "" {
		u.User = url.User(user)
	}
	u.Path = "/" + dbName
	return u.String()
}
