# Levanta el entorno de desarrollo de Umami en Windows: PostgreSQL en Docker y la API con `go run`.
# Uso: powershell -ExecutionPolicy Bypass -File scripts\servicios\levantar.ps1   (o Ctrl+Shift+B en VS Code)
# Ctrl+C detiene la API; PostgreSQL sigue corriendo hasta que corras detener.ps1.
# Ver docs/src/desarrollo/entorno/servicios.md

# Termina al primer error.
$ErrorActionPreference = 'Stop'

# Raíz del repositorio, sin importar desde dónde se llamó.
Set-Location (Join-Path $PSScriptRoot '..\..')

# 1. Docker tiene que estar corriendo.
docker info *> $null
if ($LASTEXITCODE -ne 0) {
  Write-Error 'Docker no está corriendo. Abre Docker Desktop, espera a que arranque y vuelve a intentar.'
  exit 1
}

# 2. .env con los valores de desarrollo.
if (-not (Test-Path '.env')) {
  Copy-Item '.env.example' '.env'
  Write-Host 'Se creó .env a partir de .env.example.'
}

# 3. PostgreSQL, esperando a que acepte conexiones.
Write-Host 'Levantando PostgreSQL...'
docker compose up -d --wait db
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

# 4. Variables de .env para la API (solo líneas CLAVE=valor; se ignoran comentarios y vacías).
#    El valor se toma tal cual; solo se quitan comillas que lo envuelvan, igual que en levantar.sh.
Get-Content '.env' | ForEach-Object {
  if ($_ -match '^\s*([A-Za-z_][A-Za-z0-9_]*)=(.*)$') {
    $key = $Matches[1]
    $value = $Matches[2]
    if ($value -match '^"(.*)"$' -or $value -match "^'(.*)'$") { $value = $Matches[1] }
    [Environment]::SetEnvironmentVariable($key, $value, 'Process')
  }
}

# 5. La API.
$port = if ($env:PORT) { $env:PORT } else { '8090' }
Write-Host "Levantando la API en http://localhost:$port/health (Ctrl+C para detenerla)..."
go run ./backend/cmd/api
