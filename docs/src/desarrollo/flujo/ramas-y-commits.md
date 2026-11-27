# Ramas, commits y versiones

Decisión y razones en el [ADR-0014](../../adr/0014-ramas-ci-y-versiones.md).

## Las dos ramas

| Rama | Para qué | Quién escribe |
|---|---|---|
| `develop` | Todo el trabajo diario; siempre compila y pasa pruebas | Commits directos + `git push` |
| `main` | Solo versiones oficiales con etiqueta `vX.Y.Z` | Nadie directo |

## Mensajes de commit

Formato: **`área: descripción en presente`**, en español y en minúsculas.

| Área | Cuándo |
|---|---|
| `api` | `backend/internal/httpapi`, `backend/cmd/` |
| `dominio` | Paquetes de dominio en `backend/internal/` (catálogo, órdenes, cocina, caja…) |
| `bd` | `backend/internal/store` (migraciones, consultas) |
| `contratos` | `contracts/` |
| `web`, `pedidos`, `escritorio`, `movil` | `apps/web`, `apps/pedidos`, `apps/desktop`, `apps/mobile` |
| `ui` | `packages/ui` |
| `paquetes` | `packages/api-client`, `packages/domain` |
| `docs` | `docs/`, `README.md`, `CHANGELOG.md`, `CLAUDE.md` |
| `infra` | Docker, `scripts/`, `.github/`, configuración del monorepo |

Reglas: un tema por commit; la descripción dice qué cambia; si viene de un ADR o pendiente se menciona
(`docs: acepta el stack (ADR-0001 a 0017, P-001)`); nunca se suben `.env` ni `docs/datos/`.

## Liberar una versión

Al cumplir el criterio de terminado de una fase:

1. En `CHANGELOG.md`, `## [Sin publicar]` pasa a `## [X.Y.Z] - AAAA-MM-DD`; commit y push en `develop`.
2. `git switch main && git pull && git merge --ff-only develop && git push origin main`
3. `git tag -a vX.Y.Z -m "vX.Y.Z" && git push origin vX.Y.Z && git switch develop`
