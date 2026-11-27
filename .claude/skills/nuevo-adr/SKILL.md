---
name: nuevo-adr
description: Crea un nuevo registro de decisión de arquitectura (ADR) en docs/src/adr/ a partir de la plantilla, con el número siguiente, y lo enlaza en el índice.
argument-hint: "[título de la decisión]"
disable-model-invocation: true
---

# Nuevo ADR: $ARGUMENTS

Responde siempre en español.

## ADR existentes

!`ls -1 docs/src/adr 2>/dev/null | sort || true`

## Qué hacer

1. Si el título está vacío, pídelo y detente.
2. Calcula el número siguiente: el mayor número de 4 dígitos de la lista, más uno.
3. Reúne la información. Si no está claro alguno de estos puntos, pregúntalo antes de escribir (todo en un mensaje):
   **Contexto**, **Decisión**, **Alternativas** (al menos 2, con a favor y en contra) y **Consecuencias**
   (positivas, negativas y cómo revertirla). Si la decisión depende de información actual (precios, versiones,
   requisitos del SAT, APIs de terceros), búscala y cita las fuentes con fecha.
4. Crea `docs/src/adr/NNNN-titulo-en-minusculas-con-guiones.md` siguiendo `docs/src/adr/plantilla.md`, con fecha de hoy
   y estado **Propuesto**.
5. Agrega el enlace en `docs/src/SUMMARY.md`, sección de ADR, en orden numérico.
6. Si reemplaza a otro, cambia el estado del anterior a «Reemplazado por ADR-NNNN» y enlázalos.
7. Muestra el ADR completo y pregunta si se acepta. Solo cuando Benjamín diga que sí, cambia a **Aceptado**. Si cambia
   el stack, actualiza también la tabla «Stack» de `CLAUDE.md`.
