#!/usr/bin/env bash
# Levanta el entorno de desarrollo de Umami: PostgreSQL en Docker y la API con `go run`.
# Uso: scripts/servicios/levantar.sh   (o Cmd/Ctrl+Shift+B en VS Code, o doble clic en levantar.command)
# Ctrl+C detiene la API; PostgreSQL sigue corriendo hasta que corras detener.sh.
# Ver docs/src/desarrollo/entorno/servicios.md

# -e: termina si un comando falla. -u: error si se usa una variable sin valor. pipefail: un error en
# cualquier parte de una tubería cuenta como error.
set -euo pipefail

# Siempre trabajamos desde la raíz del repositorio, sin importar desde dónde se llamó el script.
cd "$(dirname "$0")/../.."

# 1. Docker tiene que estar corriendo.
if ! docker info >/dev/null 2>&1; then
  echo "Docker no está corriendo. Abre Docker Desktop, espera a que arranque y vuelve a intentar." >&2
  exit 1
fi

# 2. .env con los valores de desarrollo (se crea a partir de .env.example si falta).
if [ ! -f .env ]; then
  cp .env.example .env
  echo "Se creó .env a partir de .env.example."
fi

# 3. PostgreSQL. --wait espera a que el chequeo de salud diga que acepta conexiones.
echo "Levantando PostgreSQL..."
docker compose up -d --wait db

# 4. Variables de .env para la API. NO se ejecuta el archivo con «. ./.env»: eso interpretaría
#    &, $ o espacios como código de shell (una URL con «&» rompería la línea). Se lee línea por línea
#    y cada CLAVE=valor se exporta tal cual, igual que lo hace levantar.ps1.
while IFS= read -r line || [ -n "$line" ]; do
  line="${line%$'\r'}"                      # quita el fin de línea de Windows (CRLF) si lo hay
  if [[ "$line" =~ ^[[:space:]]*([A-Za-z_][A-Za-z0-9_]*)=(.*)$ ]]; then
    key="${BASH_REMATCH[1]}"
    value="${BASH_REMATCH[2]}"
    # Quita comillas que envuelven todo el valor ("..." o '...'), como hace Docker Compose.
    if [[ "$value" =~ ^\"(.*)\"$ || "$value" =~ ^\'(.*)\'$ ]]; then
      value="${BASH_REMATCH[1]}"
    fi
    export "$key=$value"
  fi
done < .env

# 5. La API. exec reemplaza este script por go run, así Ctrl+C le llega directo a la API.
echo "Levantando la API en http://localhost:${PORT:-8090}/health (Ctrl+C para detenerla)..."
exec go run ./backend/cmd/api
