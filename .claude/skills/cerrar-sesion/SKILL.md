---
name: cerrar-sesion
description: Cierra una sesión de trabajo de Umami. Corre las verificaciones, actualiza bitácora, pendientes, CHANGELOG y el Estado de CLAUDE.md, y propone el mensaje de commit.
argument-hint: "[nota opcional para la bitácora]"
model: sonnet
effort: medium
disable-model-invocation: true
---

# Cerrar la sesión de trabajo

Responde siempre en español.

## Contexto

- Fecha de hoy: !`date +%F`
- Rama actual: !`git branch --show-current 2>/dev/null || true`
- Archivos cambiados:
!`git status --short 2>/dev/null || true`
- Commits de develop que aún no se suben:
!`git log --oneline origin/develop..HEAD 2>/dev/null || true`

Nota de Benjamín para la bitácora (puede venir vacía): $ARGUMENTS

## Qué hacer

1. **Verificaciones.** Corre las que apliquen, en este orden:
   - Go (si existe `backend/`): `gofmt -l backend` (vacío; si lista archivos, `gofmt -w` y avisa), `go vet ./backend/...`, `go test ./backend/...`;
   - código de sqlc (si cambió `backend/internal/store/queries/` o `migrations/`, aunque sea un comentario):
     `(cd backend/internal/store && sqlc diff)` sin diferencias; si las hay, `sqlc generate` y avisa. El CI lo revisa;
   - TypeScript (si existe `package.json` con workspaces): `pnpm turbo lint test build --filter=...[HEAD]` o, si no aplica, en los paquetes tocados;
   - contratos (si cambió `contracts/`): la validación definida en `contracts/README.md`;
   - documentación (si cambió `docs/`): `mdbook build docs`.

   **Si algo falla, detente aquí:** explica la falla y pregunta si se arregla ahora o se cierra con el pendiente
   anotado. No ocultes fallas.
2. **Documentación del código.** Todo lo exportado que se agregó o cambió tiene comentario de documentación.
   **Datos ficticios:** si la sesión agregó o cambió un flujo de la API, comprueba que `backend/cmd/sampledata` tiene
   su escena (por la API, con lo esperado de cada paso y su prueba) y que `docs/src/desarrollo/entorno/datos-ficticios.md`
   tiene su fila en «Escenas» (`CLAUDE.md`, «Datos ficticios»). Si falta, dilo y pregunta si se agrega ahora o va a
   pendientes.
   **Conceptos y diagramas** (`CLAUDE.md`, regla de documentación 11): si la sesión agregó o cambió una funcionalidad,
   revisa `docs/src/conceptos/` (arquitectura, recorrido de una petición, permisos, flujos y ciclos de vida, estados,
   modelo de datos y «Qué existe hoy en la base», glosario) y actualiza el texto y los diagramas Mermaid que quedaron
   viejos; si un flujo nuevo se entiende mejor con un diagrama, agrégalo. Di qué documentos y diagramas cambiaste.
   **Espejo del esquema:** si la sesión agregó una migración, comprueba que `backend/internal/store/schema/schema.sql`
   y la sección «El esquema actual (generado)» de `docs/src/desarrollo/entorno/base-de-datos.md` están regenerados
   (`go test ./backend/internal/store -run TestSchemaSnapshot` pasa sin `-update`) y que la tabla de migraciones de
   «Qué existe hoy en la base» (`conceptos/modelo-de-datos.md`) tiene la nueva.
3. **Bitácora.** Un archivo **por tema** en `docs/src/bitacora/<fecha>-<tema>.md` (tema corto, minúsculas, sin acentos,
   con guiones), con el formato de `docs/src/bitacora/README.md`: título `# <día> <mes abreviado> <año> · <Tema>`,
   línea `**Sesión:** … · **Área:** …` y secciones «Qué se hizo», «Decisiones», «Verificación» y «Pendientes»
   (solo ids). Agrega la fila arriba de la tabla del índice y la entrada en `docs/src/SUMMARY.md` bajo su mes (la
   más reciente primero; crea el mes si no existe). Escribe solo lo que realmente pasó; incluye la nota de Benjamín.
4. **Pendientes** (`docs/src/pendientes.md`), **obligatorio en cada cierre**:
   - todo lo que quedó abierto (tareas a medias, datos que faltan, valores supuestos, decisiones aplazadas, hallazgos
     de `/revisar` no corregidos) entra en «Abiertos» con el siguiente id `P-NNN` libre y todas las columnas llenas;
   - lo que solo se puede hacer en cierta sesión pasa a «Agendados» **solo si** ya quedó escrito en su prompt;
   - lo resuelto pasa a «Cerrados» con fecha y cómo; nunca se borra una fila ni se reutiliza un id;
   - sin datos personales de clientes.
   Antes de seguir, revisa la conversación completa: nada pendiente puede quedar solo en el chat.
5. **CHANGELOG.md.** En «[Sin publicar]», lo que cambió para el producto o el proyecto (Agregado / Cambiado / Corregido).
6. **CLAUDE.md, sección «Estado».** Fase, sprint, última sesión, siguiente sesión sugerida y pendientes de Benjamín.
   No cambies otras secciones sin preguntar.
7. **Plan.** Marca con `[x]` en `docs/src/plan.md` solo las tareas realmente terminadas.
8. **Mensaje de commit** con el formato de `docs/src/desarrollo/flujo/ramas-y-commits.md`
   (`área: descripción en presente`, viñetas en el cuerpo). **No hagas commit ni push**: muestra los comandos
   `git add -A`, `git commit` y `git push`.
9. Termina con un resumen de 3 líneas: qué se logró, qué quedó pendiente (ids nuevos y cerrados) y la siguiente sesión.
