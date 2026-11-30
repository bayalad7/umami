#!/usr/bin/env bash
# Funciones compartidas por levantar.sh y probar-go.sh. No se corre solo: se carga con
#   source scripts/servicios/cargar-env.sh
# Ver docs/src/desarrollo/entorno/servicios.md

# cargar_env exporta las variables de .env (lo crea a partir de .env.example si falta).
# NO se ejecuta el archivo con «. ./.env»: eso interpretaría &, $ o espacios como código de shell (una
# URL con «&» rompería la línea). Se lee línea por línea y cada CLAVE=valor se exporta tal cual, igual
# que lo hace levantar.ps1.
cargar_env() {
  if [ ! -f .env ]; then
    cp .env.example .env
    echo "Se creó .env a partir de .env.example."
  fi
  local line key value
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
}

# requerir_variables revisa que existan las variables que se agregaron a .env.example después de
# que copiaste tu .env (sesión 1.1.1). Si falta alguna, dice cuál y cómo arreglarlo.
requerir_variables() {
  local faltan=() var
  for var in "$@"; do
    if [ -z "${!var:-}" ]; then
      faltan+=("$var")
    fi
  done
  if [ "${#faltan[@]}" -gt 0 ]; then
    echo "Faltan variables en tu .env: ${faltan[*]}" >&2
    echo "Cópialas de .env.example (o borra .env para que se cree de nuevo) y vuelve a intentar." >&2
    exit 1
  fi
}

# levantar_postgres revisa que Docker corra y levanta PostgreSQL. --wait espera a que el chequeo de
# salud diga que acepta conexiones.
levantar_postgres() {
  if ! docker info >/dev/null 2>&1; then
    echo "Docker no está corriendo. Abre Docker Desktop, espera a que arranque y vuelve a intentar." >&2
    exit 1
  fi
  echo "Levantando PostgreSQL..."
  docker compose up -d --wait db
}

# preparar_base crea los roles (si faltan) y aplica las migraciones pendientes (ADR-0011 y ADR-0025).
preparar_base() {
  requerir_variables ADMIN_DATABASE_URL MIGRATIONS_DATABASE_URL
  echo "Preparando roles y migraciones..."
  go run ./backend/cmd/migrate bootstrap
  go run ./backend/cmd/migrate up
}
