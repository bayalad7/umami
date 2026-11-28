#!/usr/bin/env bash
# capturas.sh — rehace las capturas de los bocetos en docs/src/ux/bocetos/ (sesión 0.2.5).
#
# Uso:   pnpm --filter @umami/bocetos capturas
# Pide:  Firefox instalado (en macOS lo busca en /Applications; en otro lugar, define FIREFOX=/ruta/a/firefox).
#
# Cómo funciona:
# 1. Compila los bocetos (vite build) y los sirve con `vite preview` en un puerto local.
# 2. Lee de src/screens.ts el id y el tamaño de cada pantalla (así la lista no se repite aquí).
# 3. Abre cada `#id` en Firefox sin ventana, a su tamaño real, y guarda la captura.
# 4. Apaga el servidor y borra el perfil temporal de Firefox, pase lo que pase.

set -euo pipefail

cd "$(dirname "$0")/.."
# Ruta ABSOLUTA: Firefox no entiende rutas relativas en --screenshot (no escribe nada y no avisa).
OUT="$(cd ../../docs/src/ux/bocetos && pwd)"
PORT=4320
FIREFOX="${FIREFOX:-/Applications/Firefox.app/Contents/MacOS/firefox}"

if [ ! -x "$FIREFOX" ]; then
  echo "No encontré Firefox en $FIREFOX. Define FIREFOX=/ruta/a/firefox." >&2
  exit 1
fi

# Perfil propio y temporal: así funciona aunque Firefox ya esté abierto.
PROFILE="$(mktemp -d)"
SERVER_PID=""
cleanup() {
  if [ -n "$SERVER_PID" ]; then kill "$SERVER_PID" 2>/dev/null || true; fi
  # Solo se borra la carpeta que creó mktemp en este script.
  if [ -n "$PROFILE" ] && [ -d "$PROFILE" ]; then rm -r "$PROFILE"; fi
}
trap cleanup EXIT

pnpm exec vite build >/dev/null
pnpm exec vite preview --port "$PORT" --strictPort >/dev/null 2>&1 &
SERVER_PID=$!
for _ in $(seq 1 20); do
  curl -s -o /dev/null "http://localhost:$PORT/" && break
  sleep 1
done

# «id ancho alto» por pantalla, sacado de src/screens.ts (constantes de dispositivo y cada `id` con su `device`).
node --input-type=module -e "
import { readFileSync } from 'node:fs';
const src = readFileSync('src/screens.ts', 'utf8');
const devices = Object.fromEntries(
  [...src.matchAll(/export const (\w+): Device = \{[^}]*width: (\d+), height: (\d+)/g)].map((m) => [m[1], [m[2], m[3]]]),
);
for (const m of src.matchAll(/id: '([\w-]+)',[\s\S]*?device: (\w+),/g)) {
  const [w, h] = devices[m[2]];
  console.log(m[1], w, h);
}
" | while read -r id width height; do
  # Se borra la captura anterior antes de tomar la nueva: si Firefox no escribe, el script falla en vez de dejar
  # una imagen vieja sin avisar.
  rm -f "$OUT/$id.png"
  "$FIREFOX" --headless --no-remote --profile "$PROFILE" \
    --screenshot "$OUT/$id.png" --window-size="$width,$height" "http://localhost:$PORT/#$id" >/dev/null 2>&1
  if [ ! -s "$OUT/$id.png" ]; then
    echo "No se pudo tomar la captura de $id" >&2
    exit 1
  fi
  echo "captura  $id  ($width × $height)"
done
