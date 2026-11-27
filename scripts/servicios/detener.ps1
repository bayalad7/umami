# Detiene el entorno de desarrollo de Umami en Windows. Los datos de PostgreSQL se conservan.
# Uso: powershell -ExecutionPolicy Bypass -File scripts\servicios\detener.ps1
# Ver docs/src/desarrollo/entorno/servicios.md

$ErrorActionPreference = 'Stop'
Set-Location (Join-Path $PSScriptRoot '..\..')

docker info *> $null
if ($LASTEXITCODE -ne 0) {
  Write-Host 'Docker no está corriendo: no hay nada que detener.'
  exit 0
}

docker compose --profile api down
Write-Host 'Servicios detenidos. Los datos de PostgreSQL se conservan.'
