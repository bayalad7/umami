# Carga un menú en la base de desarrollo con backend/cmd/seed. Equivale a semilla.sh (sin probar en Windows todavía:
# P-017).
# Uso: powershell -ExecutionPolicy Bypass -File scripts\servicios\semilla.ps1 [argumentos de seed]
# Sin argumentos carga el menú de El Machín. Cada corrida crea una empresa NUEVA.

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
# La semilla pasa por Row Level Security igual que la API: tiene que conectarse con umami_app.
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

if ($args.Count -eq 0) {
  $seedArgs = @('--catalog', 'contracts/examples/pricing/el-machin/catalog.json', '--company', 'Mariscos El Machín', '--branch', 'Matriz', '--folio', 'MACH', '--ordering', 'contracts/examples/ordering/el-machin.json', '--delivery', 'contracts/examples/delivery/el-machin.json')
  # La ubicación real vive en docs/datos/ (no se sube a git); sin ella, la semilla usa el punto inventado del ejemplo y avisa.
  if (Test-Path 'docs/datos/el-machin-ubicacion.json') { $seedArgs += @('--origin', 'docs/datos/el-machin-ubicacion.json') }
} else {
  $seedArgs = $args
}
Write-Host 'Cargando el menú...'
go run ./backend/cmd/seed @seedArgs
exit $LASTEXITCODE
