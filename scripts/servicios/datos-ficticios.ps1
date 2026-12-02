# Carga datos FICTICIOS en la base de desarrollo con backend/cmd/sampledata y recorre los flujos reales de la API.
# Equivale a datos-ficticios.sh (sin probar en Windows todavía: P-017).
# Uso: powershell -ExecutionPolicy Bypass -File scripts\servicios\datos-ficticios.ps1
# Cada corrida crea empresas y personas NUEVAS; no borra nada. Todo es inventado.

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
foreach ($var in 'DATABASE_URL', 'ADMIN_DATABASE_URL', 'MIGRATIONS_DATABASE_URL') {
  if (-not [Environment]::GetEnvironmentVariable($var, 'Process')) {
    Write-Error "Falta $var en tu .env. Cópiala de .env.example."
    exit 1
  }
}
# Los datos se crean pasando por Row Level Security, igual que la API: con umami_app.
if ($env:DATABASE_URL -notmatch '://umami_app[@:]') {
  Write-Error 'DATABASE_URL no usa el usuario umami_app. Copia la línea DATABASE_URL de .env.example a tu .env.'
  exit 1
}

docker info *> $null
if ($LASTEXITCODE -ne 0) {
  Write-Error 'Docker no está corriendo. Abre Docker Desktop, espera a que arranque y vuelve a intentar.'
  exit 1
}
docker compose up -d --wait db
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

go run ./backend/cmd/migrate bootstrap
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
go run ./backend/cmd/migrate up
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host 'Cargando datos ficticios y recorriendo los flujos...'
go run ./backend/cmd/sampledata
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
