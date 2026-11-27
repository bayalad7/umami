#!/usr/bin/env bash
# macOS: doble clic en Finder abre Terminal y detiene los servicios (ver detener.sh).
exec "$(dirname "$0")/detener.sh"
