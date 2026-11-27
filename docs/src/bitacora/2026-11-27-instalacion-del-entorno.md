# 27 nov 2026 · Instalación del entorno

**Sesión:** 0.1.2 · **Área:** docs, infra

## Qué se hizo

- Se revisó la Mac de Benjamín (macOS 26.7.3, Apple Silicon): Git, Go, Docker, mdBook y `gh` ya estaban; Node 26.13.1
  estaba instalado con nvm pero `~/.zshrc` no lo cargaba, y faltaba pnpm.
- Se agregaron a `~/.zshrc` las líneas que cargan nvm (respaldo en `~/.zshrc.bak-umami-20261127`).
- Se instaló **pnpm 12.23.0** con `npm install -g`. **Sin Corepack:** Node 25 y posteriores ya no lo incluyen, y en
  Node 26 se reportaron fallas de pnpm 12 con versiones viejas de Corepack.
- Se arrancó Docker Desktop (estaba apagado) y se probó `hello-world`; la imagen se borró y el inventario de Docker
  quedó igual que al inicio (4 imágenes, 3 volúmenes, 2.78 GB).
- Se creó `.nvmrc` (26.13.1) y `.vscode/extensions.json` (8 extensiones).
- Se reescribió `docs/src/desarrollo/entorno/instalacion.md`: versiones fijadas, pasos por sistema, extensiones y la
  tabla «Verificación».
- Se actualizaron el ADR-0017 (Node y pnpm exactos) y los prompts 0.1.2 y 0.1.3 (sin Corepack; `packageManager`
  y elección del formateador de TypeScript en 0.1.3).

## Decisiones

- **pnpm 12 y no 11:** `npm` marca la 12.23.0 como `latest` y la prueba en una carpeta temporal fue correcta
  (ejecutable nativo arm64, instala paquetes). La búsqueda web la daba como candidata por una página vieja.
- **Sin Corepack:** la versión de pnpm del proyecto se fija en `packageManager` (sesión 0.1.3), que pnpm respeta solo.
- No hizo falta un ADR nuevo: la decisión cabe en el ADR-0017.

## Verificación

- `git`, `go` 1.27.4, `node` v26.13.1, `pnpm` 12.23.0, `docker compose` v5.7.0, `mdbook` 0.5.4 y `gh auth status`
  responden como dice la guía, en una terminal nueva de zsh.
- `mdbook build docs` sin errores. No hay código ni pruebas de Go o TypeScript todavía.
- **No verificado:** los pasos de Windows y Linux de la guía se escribieron sin probarlos en esas máquinas (P-016).

## Pendientes

- Nuevos: P-015 (comando `code`, Benjamín) y P-016 (probar la guía en Windows y Linux).
- Sigue abierto P-009 (secret scanning), que debe cerrarse antes de la sesión 0.1.3.
