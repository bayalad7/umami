#!/usr/bin/env bash
# Carga un menú en la base de desarrollo con backend/cmd/seed: lee tu .env, levanta PostgreSQL, prepara roles y
# migraciones, y corre la semilla.
#
# Uso:
#   scripts/servicios/semilla.sh                      # el menú de El Machín (empresa nueva «Mariscos El Machín»)
#   scripts/servicios/semilla.sh --catalog contracts/examples/pricing/taqueria/catalog.json --company "Taquería de prueba"
#
# Con argumentos, se pasan tal cual a `go run ./backend/cmd/seed` (ver base-de-datos.md §Cargar un menú).
# OJO: cada corrida crea una empresa NUEVA; correrlo dos veces deja dos empresas con el mismo menú.
set -euo pipefail
cd "$(dirname "$0")/../.."
source scripts/servicios/cargar-env.sh

cargar_env
levantar_postgres
requerir_variables DATABASE_URL

# La semilla tiene que pasar por Row Level Security igual que la API: se conecta con el rol limitado umami_app. Si
# DATABASE_URL usa otro usuario (por ejemplo el administrador «umami», como en un .env de antes de la sesión 1.1.1),
# se detiene en lugar de cargar saltándose RLS.
if [[ "$DATABASE_URL" != *"://umami_app@"* && "$DATABASE_URL" != *"://umami_app:"* ]]; then
  echo "DATABASE_URL no usa el usuario umami_app. Copia la línea DATABASE_URL de .env.example a tu .env." >&2
  exit 1
fi

preparar_base

if [ "$#" -eq 0 ]; then
  set -- --catalog contracts/examples/pricing/el-machin/catalog.json \
    --company "Mariscos El Machín" --branch Matriz --folio MACH \
    --ordering contracts/examples/ordering/el-machin.json \
    --delivery contracts/examples/delivery/el-machin.json
  # La ubicación real del restaurante vive en docs/datos/ (no se sube a git). Si no está, la semilla usa el punto
  # inventado del ejemplo y lo avisa.
  if [ -f docs/datos/el-machin-ubicacion.json ]; then
    set -- "$@" --origin docs/datos/el-machin-ubicacion.json
  fi
fi
echo "Cargando el menú..."
go run ./backend/cmd/seed "$@"
