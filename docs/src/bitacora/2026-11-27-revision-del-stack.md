# 27 nov 2026 · Revisión y aceptación del stack

**Sesión:** 0.1.1 · **Área:** docs

## Qué se hizo

- Se verificaron en fuentes oficiales las versiones vigentes de cada tecnología (tabla en el ADR-0017) y se resumió
  cada ADR con el caso en que sería una mala decisión.
- Se encontraron seis huecos y se corrigieron en los ADR: RLS sin `FORCE` no aplica al dueño de las tablas (0011),
  falta de librería de WebSocket (0006), Wails v3 ya estable (0008), cómo generar UUIDv7 (0013), PostgreSQL de
  desarrollo sin contraseña sin ADR que lo respalde (0015) y falta de tabla de versiones (0017).
- Se corrigió un error propio del ADR-0017: River se fijaba en la sesión 1.5.1, pero se usa por primera vez en la 2.6.2.
- Los 17 ADR pasaron a **Aceptado** y la tabla «Stack» de `CLAUDE.md` quedó igual que ellos.
- Los prompts de 0.1.3 (cita ADR-0015), 0.1.4 (permisos mínimos del CI) y 1.1.1 (roles de la base) recogen las
  reglas nuevas.

## Decisiones

- **PostgreSQL 19** (salió el 2026-11-19), no la 18: producción llega en unos tres meses y no habrá que migrar pronto.
- **River con versión fijada**, aunque siga en 0.x; `coder/websocket` para WebSocket.
- **PostgreSQL sin contraseña solo en desarrollo**, en `127.0.0.1:5434`; la API usa el rol limitado `umami_app`.
- **Repositorio público** (Actions sin límite). Benjamín preguntó si privado limitaría Actions: el plan Free da 2 000
  minutos al mes en repositorios privados, y Umami usaría unos 400 a 800; se eligió público de todos modos y se
  agregaron protecciones al ADR-0014.
- **Orden de fases sin cambios:** pedidos en línea, punto de venta, integraciones.
- Wails v3.0.0 es estable desde el 2026-10-26; su soporte móvil sigue experimental y no se usa.

## Verificación

- `mdbook build docs` sin errores. No hay código ni pruebas en esta sesión.
- Las versiones salen de búsquedas web; las de React 19.3.x, Expo SDK 58 y la fecha exacta de Node 26 LTS vienen en
  parte de fuentes secundarias. Se confirman con el número exacto al instalar (sesión 0.1.2, ADR-0017).

## Pendientes

- Cerrado: P-001.
- Nuevos: P-009 (secret scanning, Benjamín), P-010, P-011 y P-012; agendados P-013 y P-014.
