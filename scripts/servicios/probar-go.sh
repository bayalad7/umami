#!/usr/bin/env bash
# Corre todas las pruebas de Go, incluidas las que usan PostgreSQL.
# Uso: scripts/servicios/probar-go.sh [argumentos de go test]   (por ejemplo: -run TestCompany -v)
#
# Usa el PostgreSQL de desarrollo (no crea contenedores ni volúmenes nuevos en Docker): cada prueba
# crea su propia base desechable (umami_test_…) y la borra al terminar, así que la base «umami» no
# se toca. Ver docs/src/desarrollo/entorno/servicios.md §Pruebas con base de datos.
set -euo pipefail
cd "$(dirname "$0")/../.."
source scripts/servicios/cargar-env.sh

cargar_env
levantar_postgres
# Los roles los crea cada prueba al preparar su base (storetest corre roles.sql).
requerir_variables UMAMI_TEST_DATABASE_URL

# -race: detecta accesos simultáneos a memoria (igual que el CI). -count=1: no usa resultados
# guardados de corridas anteriores, porque la base pudo cambiar. "$@" pasa los argumentos extra.
go test -race -count=1 ./backend/... "$@"
