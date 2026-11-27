#!/usr/bin/env bash
# Detiene el entorno de desarrollo de Umami: apaga PostgreSQL (y la API si corría en Docker).
# Los datos se conservan en el volumen umami_db-data.
# Uso: scripts/servicios/detener.sh   (o la tarea «Detener servicios» de VS Code, o detener.command)
# Ver docs/src/desarrollo/entorno/servicios.md

set -euo pipefail
cd "$(dirname "$0")/../.."

if ! docker info >/dev/null 2>&1; then
  echo "Docker no está corriendo: no hay nada que detener."
  exit 0
fi

# --profile api incluye el contenedor de la API si se levantó con Docker.
docker compose --profile api down
echo "Servicios detenidos. Los datos de PostgreSQL se conservan."
