---
name: sesion
description: Ejecuta una sesión de la biblioteca docs/src/prompts.md por su número (por ejemplo 0.1.2). Siempre empieza proponiendo un plan y espera aprobación antes de escribir código.
argument-hint: "[número de sesión, ej. 0.1.2]"
arguments: [numero]
disable-model-invocation: true
---

# Ejecutar la sesión $numero

Responde siempre en español. Sigue todas las reglas de `CLAUDE.md`.

## Rama actual

!`git branch --show-current 2>/dev/null || echo "(sin git)"`

## Qué hacer

1. **Encuentra la sesión.** En `docs/src/prompts.md` busca el encabezado que empieza exactamente con `### $numero `
   y lee completa esa sección, hasta el siguiente encabezado `###`, `##` o `#`.
   - Si no existe, dilo, muestra los números más cercanos que sí existen y detente.
   - Si `$numero` está vacío, pide el número y detente.
2. **Revisa los requisitos** antes de hacer nada:
   - **Pendientes:** en «Abiertos» y «Agendados» de `docs/src/pendientes.md`, los que tienen esta sesión en «Cuándo»;
     inclúyelos en el plan.
   - **Necesitas:** confirma que existe lo que pide. Si falta algo, dilo y detente.
   - **Rama:** todo se trabaja en `develop`. Si la rama no es `develop` (y ya hay git), pide cambiar y espera.
   - **Modelo:** si el sugerido es distinto al actual, menciónalo en una línea.
3. **Si el prompt de la sesión es una o más skills** (por ejemplo `/cerrar-sprint 0.1`), no las imites: dile a
   Benjamín que las ejecute él, en orden, y detente.
4. **Propón el plan, sin modificar archivos todavía:**
   - qué vas a hacer, paso a paso, y qué archivos vas a crear o cambiar;
   - si es un flujo nuevo, qué caso `CU-NNN` lo respalda; si cambia la API o los eventos, el cambio de `contracts/`
     va primero (regla 9);
   - qué pruebas vas a escribir (incluidas las de separación por empresa si hay consultas nuevas);
   - qué documentación vas a escribir o actualizar (guía, conceptos, ADR, UX);
   - qué conceptos nuevos de Go o TypeScript aparecerán y cómo los vas a explicar;
   - qué dependencias nuevas harían falta (cada una con ADR).
5. **Espera la aprobación explícita de Benjamín.** No escribas código antes.
6. **Implementa en pasos chicos.** Después de cada paso importante corre las verificaciones de `CLAUDE.md` que
   apliquen. Comenta el código con el nivel que indica «Estado».
7. **Al terminar**, compara contra «Terminada cuando» y di qué se cumplió, qué no y por qué. Recuerda que puede
   correr `/revisar` y después `/cerrar-sesion`.
