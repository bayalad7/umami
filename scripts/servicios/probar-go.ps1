# Corre todas las pruebas de Go, incluidas las que usan PostgreSQL. Equivale a probar-go.sh (sin
# probar en Windows todavía: P-017).
# Uso: powershell -ExecutionPolicy Bypass -File scripts\servicios\probar-go.ps1 [argumentos de go test]
#
# Usa el PostgreSQL de desarrollo: cada prueba crea su propia base desechable (umami_test_…) y la borra
# al terminar. Ver docs/src/desarrollo/entorno/servicios.md §Pruebas con base de datos.

$ErrorActionPreference = 'Stop'
Set-Location (Join-Path $PSScriptRoot '..\..')

if (-not (Test-Path '.env')) {
  Copy-Item '.env.example' '.env'
  Write-Host 'Se creó .env a partir de .env.example.'
}
Get-Content '.env' | ForEach-Object {
  if ($_ -match '^\s*([A-Za-z_][A-Za-z0-9_]*)=(.*)$') {
    $key = $Matches[1]
    $value = $Matches[2]
    if ($value -match '^"(.*)"$' -or $value -match "^'(.*)'$") { $value = $Matches[1] }
    [Environment]::SetEnvironmentVariable($key, $value, 'Process')
  }
}
if (-not $env:UMAMI_TEST_DATABASE_URL) {
  Write-Error 'Falta UMAMI_TEST_DATABASE_URL en tu .env. Cópiala de .env.example.'
  exit 1
}

docker info *> $null
if ($LASTEXITCODE -ne 0) {
  Write-Error 'Docker no está corriendo. Abre Docker Desktop, espera a que arranque y vuelve a intentar.'
  exit 1
}
docker compose up -d --wait db
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

# Sin -race: el detector de carreras puede pedir herramientas extra en Windows, y el CI ya lo corre.
# -count=1: no usa resultados guardados, porque la base pudo cambiar.
go test -count=1 ./backend/... @args
exit $LASTEXITCODE
