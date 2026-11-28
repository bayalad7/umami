# 27 nov 2026 · Brief de marca y referentes

**Sesión:** 0.2.1 · **Área:** docs

## Qué se hizo

- El agente `investigador-restaurantero` estudió siete sistemas (Soft Restaurant, Parrot, Poster, Toast, Square,
  Lightspeed y Loyverse) en marca, pantalla de cocina, caja y web de pedidos. Resultado en
  [Referentes](../ux/referentes.md), con fuentes, lo que no se pudo verificar y 10 situaciones difíciles.
- Entrevista a Benjamín con preguntas de opción múltiple. Con sus respuestas se reescribió
  [Marca: brief](../ux/marca.md): personalidad («el encargado de confianza»), cómo debe sentirse cada público, lo que
  Umami no es, regla de marca blanca de la web de pedidos, lecciones de los referentes, tres rutas creativas con
  paleta tentativa y reglas de color.
- Se preparó la lista de búsqueda en MARCia y de dominios (P-003) y se anotó en `ux/marca.md` §Riesgos.
- `/revisar` encontró cinco puntos (ningún bloqueante) y se corrigieron todos.
- Se agregó al plan el flujo del artifact: comparación de logos con recomendación de Claude, elección de Benjamín y
  actualización del mismo artifact con el logo oficial y el sistema de diseño (0.2.2 a 0.2.5).

## Decisiones

- **Rutas aprobadas para dibujar en la 0.2.2:** los cinco sabores, el cuenco y la profundidad.
- **Paletas tentativas, una por ruta:** café-ciruela con coral-salmón; verde kombu con camarón; azul tinta con rosa
  pitaya. La paleta final se decide en la 0.2.3.
- **Umami en la web de pedidos:** una línea discreta en el pie, «Pedidos con Umami»; los planes de pago podrán
  quitarla (fase 4).
- **Un solo artifact** de marca y sistema de diseño que crece durante el sprint; su URL se anota en
  `ux/sistema-diseno.md` §Página oficial. Manda el código (`tokens.css`, `packages/ui`) sobre la página.
- Benjamín no descartó ningún estilo de entrada y quiere verlos en las propuestas.

## Verificación

- `mdbook build docs` y `pnpm format:check` sin errores. No hubo código, contratos ni dinero.

## Pendientes

- Nuevos: P-022 (verificar referentes; agendado en 0.2.3), P-023 (casos de uso, antes de 0.3.2), P-024 (antes de 1.4.1).
- Abierto de Benjamín: **P-003** (búsqueda de la marca en el IMPI), que **bloquea la 0.2.2**.
