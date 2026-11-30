#!/usr/bin/env bash
# Levanta el entorno de desarrollo de Umami: PostgreSQL en Docker, roles y migraciones, y la API con
# `go run`.
# Uso: scripts/servicios/levantar.sh   (o Cmd/Ctrl+Shift+B en VS Code, o doble clic en levantar.command)
# Ctrl+C detiene la API; PostgreSQL sigue corriendo hasta que corras detener.sh.
# Ver docs/src/desarrollo/entorno/servicios.md

# -e: termina si un comando falla. -u: error si se usa una variable sin valor. pipefail: un error en
# cualquier parte de una tubería cuenta como error.
set -euo pipefail

# Siempre trabajamos desde la raíz del repositorio, sin importar desde dónde se llamó el script.
cd "$(dirname "$0")/../.."
# Funciones compartidas: cargar_env, levantar_postgres y preparar_base.
source scripts/servicios/cargar-env.sh

# 1. Variables de .env (se crea a partir de .env.example si falta). Va primero: Docker Compose lee
#    de ahí cómo crear PostgreSQL (sin contraseña en desarrollo).
cargar_env

# 2. Docker y PostgreSQL.
levantar_postgres

# 3. Roles y migraciones: crea lo que falte y aplica lo pendiente; si ya está, no hace nada.
preparar_base

# 4. La API. exec reemplaza este script por go run, así Ctrl+C le llega directo a la API.
echo "Levantando la API en http://localhost:${PORT:-8090}/health (Ctrl+C para detenerla)..."
exec go run ./backend/cmd/api
