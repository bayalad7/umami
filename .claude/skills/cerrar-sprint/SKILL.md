---
name: cerrar-sprint
description: Cierra un sprint de Umami. Verifica con evidencia el checklist del sprint en el plan, marca lo terminado, actualiza el Estado y dice si se puede pasar al siguiente sprint o fase.
argument-hint: "[número de sprint, ej. 0.1]"
arguments: [sprint]
model: opus
effort: high
disable-model-invocation: true
---

# Cerrar el sprint $sprint

Responde siempre en español. Aplica la regla de oro de `docs/src/plan.md`: no se pasa a la siguiente fase sin
cumplir el criterio de terminado de la actual.

## Contexto

- Fecha de hoy: !`date +%F`
- Rama actual: !`git branch --show-current 2>/dev/null || true`
- Cambios sin commit:
!`git status --short 2>/dev/null || true`

## Qué hacer

1. Si el número de sprint está vacío, pregúntalo y detente.
2. En `docs/src/plan.md`, busca `### Sprint $sprint` (o, en la fase 3, la línea del bloque `$sprint`) y lee su checklist.
3. Corre las verificaciones de `CLAUDE.md` que apliquen:
   - Go (si existe `backend/`): `gofmt -l backend` (vacío; si lista archivos, `gofmt -w` y avisa), `go vet ./backend/...`, `go test ./backend/...`;
   - TypeScript (si existe `package.json` con workspaces): `pnpm turbo lint test build --filter=...[HEAD]` o, si no aplica, en los paquetes tocados;
   - contratos (si cambió `contracts/`): la validación definida en `contracts/README.md`;
   - documentación (si cambió `docs/`): `mdbook build docs`.
   Si algo falla, el sprint **no** se puede cerrar: dilo y detente.
4. Para **cada** tarea del checklist busca evidencia concreta (archivo, prueba, caso de uso, ADR, bitácora) y
   presenta una tabla `| Tarea | ¿Terminada? | Evidencia |`. Solo cuenta como terminada si la evidencia existe.
5. Si falta algo, lista qué falta y qué sesión de `docs/src/prompts.md` lo cubre. No cierres el sprint y detente.
6. Si todo está terminado:
   - marca con `[x]` las tareas del sprint en `docs/src/plan.md`;
   - actualiza «Estado» de `CLAUDE.md`: sprint siguiente y su primera sesión;
   - agrega a la bitácora de hoy una sección «Cierre del sprint $sprint» con lo logrado y mediciones relevantes
     (pruebas, cobertura, tiempos de respuesta, tamaño de paquetes web);
   - revisa las sesiones del sprint siguiente en `prompts.md` y propón ajustes con lo aprendido;
   - si es el **último sprint de una fase**, revisa el «Criterio de terminado» de la fase punto por punto con
     evidencia y di claramente si la fase está terminada.
7. Pregunta a Benjamín qué tan cómodo se siente con Go, TypeScript y el ritmo del plan; anota su respuesta en la bitácora.
8. Propón el mensaje de commit. No hagas el commit tú.
