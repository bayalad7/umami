# Genera el certificado HTTPS de desarrollo de apps/web (https://localhost:5180) con mkcert. Equivale a
# certificado-web.sh (sin probar en Windows todavía: P-017).
#
# Uso (una vez por computadora):
#   winget install FiloSottile.mkcert     # o: choco install mkcert
#   mkcert -install                       # agrega la autoridad local a los certificados de confianza
#   powershell -ExecutionPolicy Bypass -File scripts\servicios\certificado-web.ps1
#
# Deja apps\web\.certs\localhost.pem y localhost-key.pem, que NO se suben a git.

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
Write-Host 'Listo: apps\web\.certs\. Ahora: pnpm --filter @umami/web dev -> https://localhost:5180'
