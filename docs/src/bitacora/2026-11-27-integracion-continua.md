# 27 nov 2026 · Integración continua

**Sesión:** 0.1.4 · **Área:** infra, docs

## Qué se hizo

- **`.github/workflows/ci.yml`** con siete jobs: `cambios` (detecta qué partes cambiaron con `git diff`, en shell y sin
  acciones de terceros), `go`, `docker`, `typescript`, `contratos`, `docs` y `ci-ok` (un solo resultado final). Corre en
  push a `develop` y `main`, en `pull_request` y a mano (`workflow_dispatch`). Un cambio al propio CI, una rama nueva
  o una ejecución manual revisan todo.
- **`.github/workflows/release.yml`**: con una etiqueta `vX.Y.Z` valida que esté en `main` y que el CHANGELOG tenga la
  sección de la versión, corre las pruebas, publica `ghcr.io/bayalad7/umami/api` (X.Y.Z, X.Y y latest) y crea el
  Release con las notas del CHANGELOG.
- **Seguridad (repositorio público, ADR-0014):** permisos de solo lectura por omisión, `pull_request` y nunca
  `pull_request_target`, sin secretos en los archivos, valores del evento pasados como variables de entorno y la acción
  de terceros `pnpm/action-setup` fijada por SHA completo (v6.1.1).
- **Dependabot:** se activaron las *alertas* con `gh api` (sin *security updates*, que abren pull requests).
- Se actualizaron el ADR-0014 y la guía [ramas-y-commits.md](../desarrollo/flujo/ramas-y-commits.md) (sección CI y
  qué hace la etiqueta de versión).

## Decisiones

- **Dependabot solo con alertas** (opción a): se revisan en cada `/cerrar-sprint` y el arreglo es un commit en
  `develop`; las actualizaciones de seguridad quedan fuera porque este proyecto no usa pull requests.
- **Detección de cambios propia en shell** en lugar de una acción de terceros: una dependencia menos que vigilar en un
  repositorio público.
- **Validación de contratos pendiente:** el job `contratos` solo avisa que no hay contratos; si algún día existen
  `contracts/*.yaml` sin paso de validación, **falla a propósito**. La herramienta se elige en la sesión 0.3.4.

## Verificación

- `actionlint` v1.7.12 sin hallazgos. La detección de cambios se probó localmente con 10 conjuntos de archivos en un
  repositorio de git de prueba (Go, docs, TypeScript, YAML, contratos, el propio CI, rama nueva, commit anterior
  inexistente).
- **CI en verde en GitHub** con el push de la sesión: los siete jobs en `success`, 0 avisos (ejecución 46086620416,
  unos 2 minutos; Docker, el más largo, 87 s).
- `gofmt`, `go vet`, `go test`, `pnpm lint/test/build`, `pnpm format:check` y `mdbook build docs` sin errores.
- **No verificado:** `release.yml` (solo corre con una etiqueta; la primera, `v0.1.0`, llega al cerrar la fase 1).
  Tampoco se probó con `shellcheck` (no está instalado): `actionlint` no revisó los scripts de shell de los workflows.

## Pendientes

- Cerrados: P-013 y P-019.
- Nuevo: P-020 (agendado: visibilidad del paquete de ghcr.io en `v0.1.0`).
