# Genera el certificado HTTPS de desarrollo de apps/web (:5180) y apps/pedidos (:5181) con mkcert. Equivale a
# certificado-web.sh (sin probar en Windows todavía: P-017).
#
# Uso (una vez por computadora):
#   winget install FiloSottile.mkcert     # o: choco install mkcert
#   mkcert -install                       # agrega la autoridad local a los certificados de confianza
#   powershell -ExecutionPolicy Bypass -File scripts\servicios\certificado-web.ps1
#
# Deja apps\web\.certs\localhost.pem y localhost-key.pem, con una copia en apps\pedidos\.certs\; NO se suben a git.

$ErrorActionPreference = 'Stop'
Set-Location (Join-Path $PSScriptRoot '..\..')

if (-not (Get-Command mkcert -ErrorAction SilentlyContinue)) {
  Write-Error 'No encontré mkcert. Instálalo (winget install FiloSottile.mkcert), corre «mkcert -install» y vuelve a intentarlo.'
  exit 1
}
if (-not (Test-Path (Join-Path (mkcert -CAROOT) 'rootCA.pem'))) {
  Write-Error 'mkcert está instalado pero falta su autoridad local: corre «mkcert -install».'
  exit 1
}

New-Item -ItemType Directory -Force -Path 'apps\web\.certs' | Out-Null
mkcert -cert-file 'apps\web\.certs\localhost.pem' -key-file 'apps\web\.certs\localhost-key.pem' localhost 127.0.0.1 ::1
# La misma pareja para apps/pedidos (desde la 1.4.1: las dos apps son localhost).
New-Item -ItemType Directory -Force -Path 'apps\pedidos\.certs' | Out-Null
Copy-Item 'apps\web\.certs\localhost.pem', 'apps\web\.certs\localhost-key.pem' -Destination 'apps\pedidos\.certs\'
Write-Host 'Listo: apps\web\.certs\ y apps\pedidos\.certs\.'
Write-Host 'Ahora: pnpm --filter @umami/web dev -> https://localhost:5180 y pnpm --filter @umami/pedidos dev -> https://localhost:5181'
