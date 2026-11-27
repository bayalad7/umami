---
name: iniciar-sesion
description: Arranca una sesión de trabajo en Umami. Lee CLAUDE.md, el plan, los pendientes y la última bitácora, revisa el estado de git y resume dónde vamos antes de trabajar.
argument-hint: "[meta de la sesión, opcional]"
disable-model-invocation: true
---

# Iniciar sesión de trabajo

Vas a arrancar una sesión de trabajo en Umami. Responde siempre en español.

## Estado actual de git

- Rama actual: !`git branch --show-current 2>/dev/null || echo "(sin git)"`
- Cambios sin commit:
!`git status --short 2>/dev/null || true`
- Últimos commits:
!`git log --oneline -5 2>/dev/null || true`
- Últimas bitácoras: !`ls -1 docs/src/bitacora 2>/dev/null | sort | tail -3 || true`

## Meta que indicó Benjamín

$ARGUMENTS

(Si está vacío, Benjamín no indicó meta: pregúntasela al final.)

## Qué hacer

1. Lee completos `CLAUDE.md`, `docs/src/plan.md`, `docs/src/pendientes.md`, el índice `docs/src/bitacora/README.md`
   y las entradas de la bitácora de la fecha más reciente.
2. Responde con un resumen corto:
   - **Dónde vamos:** fase, sprint y última sesión terminada (según «Estado» de `CLAUDE.md` y la bitácora).
   - **Pendientes:** de «Abiertos» y «Agendados», primero los que **bloquean** la siguiente sesión (su «Cuándo» es esa
     sesión o una anterior), después los de Benjamín; cita cada uno con su id y su «Cómo retomarlo».
   - **Siguiente sesión sugerida:** el número de `docs/src/prompts.md` que sigue, con su modelo sugerido.
3. Avisa claramente si algo no cuadra:
   - Todo se trabaja en `develop`. Si la rama actual no es `develop` (y ya existe git), dile a Benjamín que cambie
     con `git switch develop`. No crees ramas.
   - Si hay cambios sin commit de una sesión anterior, pregunta qué hacer con ellos.
   - Si `CLAUDE.md`, el plan y la bitácora se contradicen, señálalo.
4. Si la meta de Benjamín no coincide con la siguiente sesión del plan, señálalo y pregunta si sigue con su meta.
5. Termina con una sola pregunta: con qué sesión o meta seguimos. No modifiques archivos en esta skill.
