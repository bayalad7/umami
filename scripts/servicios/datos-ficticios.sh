#!/usr/bin/env bash
# Carga datos FICTICIOS en la base de desarrollo (umami) con backend/cmd/sampledata y recorre los flujos reales de la
# API por HTTPS, para ver qué guarda Umami: lee tu .env, levanta PostgreSQL, prepara roles y migraciones, y corre el
# comando. Al final imprime lo que respondió la API y lo que quedó en cada tabla.
#
# Uso:
#   scripts/servicios/datos-ficticios.sh
#
# Cada corrida crea empresas y personas NUEVAS (con la fecha y hora en el nombre); no borra nada. Todo es inventado y
# los correos usan el dominio reservado .example. Ver servicios.md §Datos ficticios.
set -euo pipefail
cd "$(dirname "$0")/../.."
source scripts/servicios/cargar-env.sh

cargar_env
levantar_postgres
requerir_variables DATABASE_URL MIGRATIONS_DATABASE_URL

# Igual que la API: los datos se crean con el rol limitado umami_app, pasando por Row Level Security.
if [[ "$DATABASE_URL" != *"://umami_app@"* && "$DATABASE_URL" != *"://umami_app:"* ]]; then
  echo "DATABASE_URL no usa el usuario umami_app. Copia la línea DATABASE_URL de .env.example a tu .env." >&2
  exit 1
fi

preparar_base

echo "Cargando datos ficticios y recorriendo los flujos..."
go run ./backend/cmd/sampledata
