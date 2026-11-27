# Pendientes

Registro vivo de **todo lo que quedó abierto**, con lo necesario para retomarlo sin depender de la memoria de una
conversación. Lo actualiza `/cerrar-sesion` al final de cada sesión y lo lee `/iniciar-sesion` al empezar.

Reglas:

- Cada pendiente tiene un id `P-NNN` que **no se reutiliza**. Nunca se borra: al resolverse pasa a «Cerrados» con
  la fecha y cómo se resolvió.
- Lo que no se puede hacer antes de cierta sesión pasa a «Agendados», **solo si** ya está escrito en el prompt de
  esa sesión. Agendado no es hecho.
- La bitácora solo cita los ids; el detalle vive aquí.
- Nada de datos personales de clientes: si hace falta, se apunta a `docs/datos/` (fuera de git).
- **Quién:** «Benjamín» (algo que solo tú puedes conseguir o decidir), «Claude» (trabajo de una sesión) o
  «Decisión» (hay que elegir antes de seguir).
- **Cuándo:** la sesión de `prompts.md` antes de la cual tiene que estar resuelto, o «cuando se pueda».

## Abiertos

| Id | Quién | Cuándo | Qué falta | Por qué importa | Cómo retomarlo | Origen |
|---|---|---|---|---|---|---|
| P-001 | Benjamín | 0.1.1 | Revisar y aceptar (o cambiar) los ADR 0001 a 0017, hoy en estado «Propuesto» | Todo el plan se apoya en ese stack | `/sesion 0.1.1` | 2026-11-27 · arranque |
| P-003 | Benjamín | 0.2.2 | Búsqueda de la marca «Umami» en el IMPI (MARCia) en clases 9, 42 y 43, y disponibilidad de dominios (`.mx`, `.com.mx`, `.app`) | Existe software llamado Umami (analítica web) y restaurantes con ese nombre; conviene saberlo antes de invertir en el logo | Buscar en marcia.impi.gob.mx; anotar el resultado en `ux/marca.md` §Riesgos; si hay conflicto, decidir un nombre compuesto (p. ej. «Umami POS») antes de 0.2.2 | 2026-11-27 · arranque |
| P-004 | Benjamín | 3.3.1 y 3.5.1 | Cuentas de El Machín en Rappi, Uber Eats y DiDi Food (y si ya tiene integración); cuentas de desarrollador de Apple y Google | Sin acceso no se puede integrar ni publicar | Reunir los datos de acceso en `docs/datos/` (no en git) | 2026-11-27 · arranque |
| P-005 | Benjamín | 3.1.1 | Constancia de situación fiscal, régimen y certificados CSD de la empresa que factura | Necesarios para timbrar CFDI | Guardar en `docs/datos/fiscal/` (fuera de git); nunca en el repo | 2026-11-27 · arranque |
| P-006 | Benjamín | 1.6.1 | Dominio para Umami y para la web de pedidos de El Machín; acceso SSH al VPS | Producción y HTTPS | Ver resultado de P-003; anotar el dominio elegido en `CLAUDE.md` | 2026-11-27 · arranque |
| P-007 | Benjamín | 1.5.4 | Aviso de privacidad y términos de uso para la web de pedidos (revisados por un abogado) | Se guardan teléfonos y domicilios de clientes (LFPDPPP) | Claude prepara un borrador en 1.5.4; Benjamín lo revisa con un abogado | 2026-11-27 · arranque |
| P-008 | Benjamín | 2.5.1 | Modelo y conexión (red o USB) de las impresoras térmicas y del cajón de El Machín | Define la estrategia de impresión | Fotos de la etiqueta de cada equipo en `docs/datos/hardware/` | 2026-11-27 · arranque |

## Agendados

| Id | Sesión | Qué |
|---|---|---|
| — | — | — |

## Cerrados

| Id | Fecha | Cómo se resolvió |
|---|---|---|
| P-002 | 2026-11-27 | El proyecto en Laravel se renombró a `bayalad7/umami-antiguo` (privado) y Umami se subió a `bayalad7/umami` con `main` y `develop`, igual que cargo-3d |
