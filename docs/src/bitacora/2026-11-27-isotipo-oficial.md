# 27 nov 2026 · Isotipo oficial

**Sesión:** 0.2.2 (parcial) · **Área:** docs, ui

## Qué se hizo

- Benjamín decidió avanzar **sin el resultado del IMPI** (P-003): se dibujaron solo los isotipos, no el logotipo.
- Se dibujaron en SVG y se compararon, en un artifact con recomendación de Claude, tres rondas:
  1. Las tres rutas del brief (cinco sabores, cuenco, profundidad).
  2. Tres rutas nuevas (la comanda, el vapor, la cuchara), a petición de Benjamín.
  3. Seis paletas para los cinco sabores, con contraste WCAG medido y distancia de tono contra los estados de cocina.
- Benjamín eligió **los cinco sabores en tinta y pitaya**. Los SVG oficiales quedaron en `packages/ui/src/brand/`:
  isotipo claro, oscuro, una tinta negro y blanco, favicons de 16 y 32 px e ícono de app.
- El mismo artifact se convirtió en la **página oficial de marca y sistema de diseño**
  (`docs/src/ux/sistema/index.html`): isotipo, colores y contraste, espacio libre, tamaños y lo que no se hace.
- Se escribió la sección «Logo» en `ux/sistema-diseno.md` y el resultado de la sesión en `ux/marca.md`.
- `/revisar` encontró seis puntos (ningún bloqueante); se corrigieron todos. A petición de Benjamín se **borraron todas
  las propuestas** del proyecto (41 archivos que nunca entraron a git); solo quedan el logo oficial y la página oficial.

## Decisiones

- **Isotipo elegido:** los cinco sabores, tinta `#16213A`, pitaya `#D6336C`, gris cálido `#EFEDEA` (tentativos hasta
  la 0.2.3, donde pasan a tokens en OKLCH).
- La recomendación de Claude no coincidió con la elección: en las rondas 1 a 3 recomendó el cuenco, la comanda y soya y
  turquesa. Benjamín prefirió tinta y pitaya, la única paleta cuyo acento pasa 3:1 tal cual en claro y en oscuro.
- El favicon de 16 px usa un dibujo simplificado; el de 32 px, el isotipo completo.
- Un solo artifact oficial que crece en las sesiones 0.2.3 a 0.2.5 (URL en `ux/sistema-diseno.md`).
- Las propuestas no se conservan; el registro de la decisión está en `ux/marca.md` §Resultado de la 0.2.2.

## Verificación

- `mdbook build docs` y `pnpm format:check` sin errores. Contrastes calculados con un script: tinta sobre gris cálido
  13.7:1, pitaya sobre gris cálido 4.0:1, pitaya sobre tinta 3.5:1. Las páginas se revisaron renderizadas.
- La sesión no cumple del todo su criterio: falta el logotipo horizontal.

## Pendientes

- Nuevo: P-025 (logotipo con el nombre y PNG del ícono de app; antes de la 0.2.4).
- P-003 sigue abierto (de Benjamín) y ahora bloquea P-025, no el isotipo.
- Riesgo para la 0.2.3: la pitaya está a 25° de tono del rojo tentativo de «cancelado»; P-022 sigue agendado en la 0.2.3.
