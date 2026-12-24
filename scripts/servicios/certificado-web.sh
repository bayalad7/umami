#!/usr/bin/env bash
# Genera el certificado HTTPS de desarrollo de apps/web (https://localhost:5180) con mkcert.
#
# Uso (una vez por computadora):
#   brew install mkcert        # en macOS; en Linux, el paquete «mkcert» de tu distribución
#   mkcert -install            # crea tu autoridad local y la agrega a los certificados de confianza (pide tu contraseña)
#   scripts/servicios/certificado-web.sh
#
# Por qué: la cookie de la sesión lleva el prefijo __Host- (ADR-0026 §7) y el service worker de la PWA solo se registra
# con un certificado en el que el navegador confía. mkcert crea uno que tu navegador acepta sin advertencias.
#
# Qué deja: apps/web/.certs/localhost.pem y localhost-key.pem (para localhost, 127.0.0.1 y ::1). Esa carpeta NO se sube
# a git (.gitignore): la llave privada es solo de tu computadora. Si la borras, vuelve a correr este script.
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
echo "Listo: apps/web/.certs/. Ahora: pnpm --filter @umami/web dev → https://localhost:5180"
