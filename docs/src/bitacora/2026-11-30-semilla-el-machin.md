# 30 nov 2026 · Semilla: el menú de El Machín

**Sesión:** 1.1.4 · **Área:** bd, dominio, contratos, docs

## Qué se hizo

- **Contrato:** cada presentación de los catálogos de ejemplo trae `unit` (`size`, `piece` o `unit`), que exige la
  columna `variants.unit`. En El Machín sale del menú original con `build-catalog.mjs`; en la taquería ficticia se
  escribió a mano. `verify.mjs` revisa que exista, y `--menu` sigue reproduciendo las 150 combinaciones del menú original.
- **`internal/catalog/catalogfile` (nuevo):** lee el formato de `catalog.json` y de sus casos, arma un `catalog.Menu` y
  corre un caso contra un menú. Lo usan la semilla, las pruebas de `catalog` y las de `store`. Para evitar un ciclo de
  importación, `examples_test.go`, `rules_test.go` y `validate_test.go` pasaron a ser pruebas externas
  (`package catalog_test`).
- **`store.ImportCatalog`:** carga en una sola transacción la empresa (si es nueva), las sucursales con sus tres
  estaciones (frío 20 min, caliente 20 min, barra 10 min), el perfil «IVA 16 %» con su renglón de `c_TasaOCuota`, el menú
  completo, los ajustes de cada sucursal y la versión 1 del menú. Valida antes de escribir y otra vez al final; si algo no
  cuadra, no queda nada guardado. Se niega si la empresa ya tiene menú, archivado o no.
- **`scripts/servicios/semilla.sh` y `semilla.ps1`** (después del cierre, a pedido de Benjamín): `go run` no lee `.env`,
  y su primera corrida falló con «la URL de PostgreSQL está vacía». El script lee `.env` como los demás, prepara la base
  y se niega si `DATABASE_URL` no usa `umami_app`. Se probó en una copia del repositorio con una base desechable: con un
  `.env` viejo se niega, sin argumentos carga El Machín y con argumentos, la taquería.
- **`backend/cmd/seed`:** el comando que lo corre. Se conecta como `umami_app`, así que pasa por Row Level Security. Cada
  corrida crea una empresa nueva.
- **Pruebas:**
  - los 74 casos de precio y de opciones ofrecidas de los dos negocios pasan contra el menú cargado **desde la base**,
    que es el criterio de terminado;
  - todo o nada: reglas duplicadas, una presentación mal escrita y una presentación sin `unit` se reportan en español y
    no dejan nada;
  - importar dos veces se niega, también con el menú archivado;
  - `seed` completo contra una base de prueba, sus argumentos y los prefijos de folio.
- **Documentación:** la sección «Semilla» de `pilotos/el-machin.md`, «Cargar un menú» en `base-de-datos.md`, el README de
  los casos, los comandos de `CLAUDE.md` y el capítulo `aprendizaje/go/04-comandos-y-paquetes.md`.
- **Revisión (`/revisar`), sin bloqueantes ni importantes; se corrigieron los seis menores:**
  - validar antes de escribir, con los nombres de las piezas;
  - la prueba de `seed` contra la base;
  - contar también lo archivado;
  - el nombre del perfil con la tasa exacta (`catalog.FormatPercent`);
  - los prefijos de folio válidos y sin repetir;
  - anotar el formato de la versión guardada en P-059.

## Decisiones

- **`unit` en el contrato** y no inventado en la semilla: el menú original es la fuente de la clase de cada presentación.
  Cada michelada es `unit`, porque se vende de una en una.
- **La semilla pasa por `ImportCatalog`**, el mismo camino que usará el editor del menú, y no por SQL a mano.
- **El día de operación empieza a las 05:00** por omisión (`--day-start`). Es un valor supuesto, anotado en P-061.
- **No se cargó la semilla en la base de desarrollo** de Benjamín: eso deja datos permanentes. La corre él con el comando
  de `pilotos/el-machin.md`.
- **`menu-default.json` no se copió** al repositorio: se leyó del repositorio público, en una carpeta temporal.

## Verificación

- `gofmt -l backend` vacío; `go vet ./backend/...` y `go test -race -count=1 ./backend/...` pasan contra `umami-db-1`,
  sin bases `umami_test_…` huérfanas. `sqlc diff` limpio.
- `pnpm --filter @umami/contracts test` (81 casos, 296 comprobaciones), `verify.mjs --menu` (150 combinaciones),
  `pnpm format:check` y `mdbook build docs` sin errores.
- El comando `seed` se probó de punta a punta en una base desechable, ya borrada: El Machín (16 productos, 77 reglas, 116
  condiciones, 3 estaciones, 3 avisos a propósito) y la taquería (2 sucursales, 6 estaciones).
- Dos errores míos que las pruebas encontraron: el prefijo de folio salía en minúsculas, y la prueba de «todo o nada»
  pasaba por la razón equivocada; ahora exige el código `AMBIGUOUS_RULES`.

## Nota de Benjamín

(Sin nota.)

## Pendientes

- **Nuevo:** P-061 (hora de inicio del día de operación).
- **Actualizado:** P-059 (formato de las versiones guardadas del menú).
- **Siguen:** P-052, P-053 y P-054 de Benjamín.
