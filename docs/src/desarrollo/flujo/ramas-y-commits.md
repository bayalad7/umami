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

## Integración continua (CI)

Cada push a `develop` o `main` corre [`.github/workflows/ci.yml`](https://github.com/bayalad7/umami/actions)
en las máquinas de GitHub. Revisa **solo lo que cambió**:

| Job | Qué revisa | Corre si cambió |
|---|---|---|
| Go | `gofmt -l` vacío, `go vet`, `go test -race` | `backend/`, `go.work` |
| Imagen Docker | Que el Dockerfile construya para amd64 y arm64 (no publica) | `backend/` |
| TypeScript | `pnpm format:check`, `lint`, `test` y `build` con Turbo | `apps/`, `packages/`, configuración de TS o cualquier YAML/JSON/CSS |
| Contratos | Validación de `contracts/*.yaml` (se completa en la sesión 0.3.4) | `contracts/` |
| Documentación | `mdbook build docs` | `docs/` |
| **CI completo** | Junta todo: verde si nada falló (lo que no corrió cuenta como bien) | Siempre |

Un cambio al propio CI, la primera vez que se sube una rama o una ejecución manual (pestaña Actions → CI →
«Run workflow») revisan todo.

Antes del push corre lo mismo en local (ver «Comandos» en `CLAUDE.md`). Si el CI queda en rojo:

```bash
gh run list --limit 5            # las últimas ejecuciones
gh run view --log-failed         # solo los pasos que fallaron de la última
gh run watch                     # seguir en vivo la ejecución en curso
```

Se corrige con **otro commit** en `develop`; no se reescribe la historia.

**Dependabot** solo manda alertas (no abre pull requests, ADR-0014). Se revisan en cada `/cerrar-sprint` en
GitHub → Security → Dependabot, o con `gh api repos/bayalad7/umami/dependabot/alerts`.

## Liberar una versión

Al cumplir el criterio de terminado de una fase:

1. En `CHANGELOG.md`, `## [Sin publicar]` pasa a `## [X.Y.Z] - AAAA-MM-DD`; commit y push en `develop`.
2. `git switch main && git pull && git merge --ff-only develop && git push origin main`
3. `git tag -a vX.Y.Z -m "vX.Y.Z" && git push origin vX.Y.Z && git switch develop`

La etiqueta dispara `.github/workflows/release.yml`: comprueba que el commit esté en `main`, que el CHANGELOG tenga
`## [X.Y.Z]` y que pasen las pruebas; publica la imagen `ghcr.io/bayalad7/umami/api:X.Y.Z` (también `X.Y` y
`latest`) y crea el Release en GitHub con las notas de esa versión.
