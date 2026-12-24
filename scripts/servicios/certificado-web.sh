#!/usr/bin/env bash
# Genera el certificado HTTPS de desarrollo de apps/web (https://localhost:5180) y de apps/pedidos
# (https://localhost:5181) con mkcert.
#
# Uso (una vez por computadora):
#   brew install mkcert        # en macOS; en Linux, el paquete «mkcert» de tu distribución
#   mkcert -install            # crea tu autoridad local y la agrega a los certificados de confianza (pide tu contraseña)
#   scripts/servicios/certificado-web.sh
#
# Por qué: la cookie de la sesión lleva el prefijo __Host- (ADR-0026 §7) y el service worker de la PWA solo se registra
# con un certificado en el que el navegador confía. mkcert crea uno que tu navegador acepta sin advertencias.
#
# Qué deja: apps/web/.certs/localhost.pem y localhost-key.pem (para localhost, 127.0.0.1 y ::1), y una copia en
# apps/pedidos/.certs/ (desde la 1.4.1: es el mismo certificado, las dos apps son localhost). Esas carpetas NO se suben
# a git (.gitignore): la llave privada es solo de tu computadora. Si las borras, vuelve a correr este script.
set -euo pipefail
cd "$(dirname "$0")/../.."

if ! command -v mkcert >/dev/null 2>&1; then
  echo "No encontré mkcert. Instálalo (macOS: brew install mkcert), corre «mkcert -install» y vuelve a intentarlo." >&2
  exit 1
fi

# mkcert -CAROOT dice dónde está la autoridad local; si no existe su certificado, falta «mkcert -install».
if [ ! -f "$(mkcert -CAROOT)/rootCA.pem" ]; then
  echo "mkcert está instalado pero falta su autoridad local: corre «mkcert -install» (pide tu contraseña)." >&2
  exit 1
fi

mkdir -p apps/web/.certs
mkcert -cert-file apps/web/.certs/localhost.pem -key-file apps/web/.certs/localhost-key.pem localhost 127.0.0.1 ::1
# La misma pareja para apps/pedidos. `cp -p` conserva los permisos: la llave sigue legible solo para ti.
mkdir -p apps/pedidos/.certs
cp -p apps/web/.certs/localhost.pem apps/web/.certs/localhost-key.pem apps/pedidos/.certs/
echo "Listo: apps/web/.certs/ y apps/pedidos/.certs/."
echo "Ahora: pnpm --filter @umami/web dev → https://localhost:5180 y pnpm --filter @umami/pedidos dev → https://localhost:5181"
