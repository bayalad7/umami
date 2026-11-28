# 28 nov 2026 · Cierre del sprint 0.2

**Sesión:** 0.2.6 · **Área:** docs, ui

## Qué se hizo

Se revisó el checklist del sprint 0.2 (Marca y sistema de diseño) contra el repositorio. Todas las tareas tienen
evidencia:

| Tarea | Evidencia |
|---|---|
| Brief de marca y estudio de referentes | `ux/marca.md`, `ux/referentes.md`; bitácora del 27 nov «Brief de marca» |
| Logo elegido y refinado | 17 archivos en `packages/ui/src/brand/`: isotipo, logotipo horizontal (principal) y apilado (secundario), favicons e ícono de app en SVG y PNG; `scripts/logotipo.py`; `ux/marca.md` §Resultado |
| Tokens con contraste revisado | `tokens.css` (OKLCH, tres temas), ADR-0019, `contrast.mjs` con 161 de 161 parejas |
| `packages/ui` | `Button`, `IconButton`, `StatusBadge`, `Money`, `Logo`, `Icon`; vista previa en tres temas; ADR-0020 |
| Patrones por rol y voz | `apps/bocetos` (11 pantallas), `ux/pantallas.md`, «Voz y textos» en `ux/sistema-diseno.md` |
| Artifact oficial | Design System «Umami UI» en claude.ai, con su URL en `ux/sistema-diseno.md` |

El sprint 0.2 se reabrió una vez: el primer `/cerrar-sprint 0.2` encontró que faltaba el logotipo con el nombre.
Benjamín hizo la búsqueda en el IMPI (P-003) y el logotipo se terminó dentro de la 0.2.2.

## Mediciones

- **Pruebas:** 39 en `@umami/ui` (Vitest, 0.6 s); Go sin cambios en este sprint (6 funciones, 25 casos).
- **Contraste:** 161 parejas texto/fondo, todas pasan (texto 4.5:1; 7:1 en cocina; bordes 3:1).
- **Cobertura de TypeScript:** no medida; el paquete no tiene todavía la herramienta de cobertura (se puede agregar
  con `@vitest/coverage-v8` cuando haga falta).
- **Tamaño de paquetes web:**
  - `@umami/ui` compilado: 56 KB de JavaScript sin minificar (lo minifica cada app);
  - vista previa: 280 KB de JS (90 KB gzip) y 21 KB de CSS (5 KB gzip);
  - bocetos: 314 KB de JS (99 KB gzip) y 25 KB de CSS (6 KB gzip);
  - fuente Atkinson recortada: 32 KB; bundle del Design System: 270 KB (lleva React 19).
- **Código:** unos 2 600 renglones de TypeScript en `packages/ui/src` y `apps/bocetos/src` (sin pruebas), con
  comentarios en nivel máximo.
- **Commits del sprint:** 6 en `develop`; CI en verde en todos.

## Decisiones

- **Nombre:** «Umami» es nombre interno; el comercial se decide antes de la fase 4 con un especialista (P-030), porque
  UMMAMI (clase 42) bloquea el registro para software.
- **Artifacts:** solo cuando sea muy importante que algo quede guardado (regla en `CLAUDE.md`).
- **Bocetos** en `apps/bocetos` (código) y `docs/src/ux/bocetos/` (capturas).
- **Generadores en el repo**, no en carpetas temporales: `tokens.mjs`, `design-system.mjs`, `logotipo.py`,
  `capturas.sh`.

## Ajustes al sprint 0.3 (aprobados y escritos en `prompts.md`)

1. **0.3.1:** los bocetos (`ux/pantallas.md`) se usan como apoyo en la entrevista; los casos de uso se redactan con la
   guía de voz.
2. **0.3.2:** incluye P-023 (situaciones 1 a 7 de los referentes) y decide si «retrasado» es un estado o una condición
   de tiempo; si es condición, propone cómo ajustar `StatusBadge` y los bocetos.
3. **0.3.3:** el menú se lee de `menu-default.json` del repo público `bayalad7/el-machin` (comprobado con `gh api`).
4. **0.3.4:** toda herramienta nueva de contratos va con versión exacta, respeta la espera de pnpm y se registra en el
   ADR-0017.

## Revisión con Benjamín

- **Go:** cómodo (no se tocó en este sprint). El nivel de comentarios sigue en máximo por lo que viene en la fase 1.
- **TypeScript y React:** cómodo con los dos paquetes comentados línea por línea; el nivel sigue en máximo.
- **Ritmo:** bien; el plan y las duraciones se quedan igual.

## Verificación

- `gofmt -l backend` vacío; `go vet` y `go test` sin errores; `pnpm turbo run lint test build` (5 tareas) en verde;
  `mdbook build docs` sin errores; CI del commit `5c6f38b` en verde.

## Pendientes

- Cerrados en el sprint: P-003, P-018, P-022, P-025, P-026.
- Abiertos que nacieron en el sprint: P-023 (0.3.2), P-024 (1.4.1), P-027, P-028 y P-029 (1.3.1), P-030 (fase 4).
