# Flujo con Claude Code

Tú diriges y revisas; Claude Code escribe, documenta y prueba. Cada sesión tiene una meta pequeña, se trabaja
directo en `develop` y termina con la bitácora actualizada.

## Ciclo de una sesión

```text
git switch develop && git pull
claude
/model <modelo de la sesión>          ← el que dice prompts.md
/iniciar-sesion                       ← dónde vamos, pendientes, siguiente sesión
/sesion <número>                      ← propone plan; tú lo apruebas antes de que escriba código
... trabajo en pasos chicos ...
/revisar                              ← opcional, antes de cerrar
/cerrar-sesion                        ← verificaciones, bitácora, pendientes, CHANGELOG, Estado
git add -A && git commit -m "…" && git push
```

## Skills del proyecto

| Skill | Qué hace |
|---|---|
| `/iniciar-sesion [meta]` | Lee CLAUDE.md, plan, pendientes y la última bitácora; dice dónde vamos |
| `/sesion <número>` | Ejecuta la sesión de `prompts.md`, empezando por un plan |
| `/revisar [enfoque]` | Revisión de código como ingeniero senior, sin modificar archivos |
| `/cerrar-sesion [nota]` | Verificaciones, bitácora, pendientes, CHANGELOG, Estado y mensaje de commit |
| `/cerrar-sprint <sprint>` | Verifica con evidencia el checklist del sprint y dice si se puede avanzar |
| `/explicar <algo>` | Explica un archivo, función, error o concepto con el código real |
| `/nuevo-adr <título>` | Crea un ADR desde la plantilla |
| `/cambiar-contrato <cambio>` | Cambia primero `contracts/` y se detiene antes del código |
| `/buscador <tema>` | Investiga con fuentes (SAT/CFDI, plataformas, pasarelas, hardware) |

## Reglas que no se negocian

- **No aceptes código que no entiendes.** Pide `/explicar`.
- **Nada sin pruebas ni documentación.**
- **Ninguna dependencia nueva sin ADR.**
- **Sesiones cortas** y `/clear` entre tareas distintas.
- **El repo es la memoria:** lo que no está en el repo no existe para la siguiente sesión.

## Modelos

Regla general: **Opus para pensar, Sonnet para construir, Haiku para lo mecánico**, Fable solo si un problema difícil
se atora. `/model opusplan` hace que Opus planee y Sonnet ejecute. El esfuerzo se cambia con `/effort`.
La tabla por sprint está en el [plan](../../plan.md#qué-modelo-usar-en-cada-paso).
