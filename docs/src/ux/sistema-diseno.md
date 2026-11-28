# Sistema de diseño Umami UI

> Se construye en el sprint 0.2 (ADR-0010). Este documento crece en cada sesión del sprint y después es la
> referencia obligatoria para cualquier pantalla.

## Principios

1. **Primero la operación.** Una pantalla del personal se entiende en un vistazo a un metro de distancia.
2. **Tacto antes que ratón.** Objetivos táctiles de 48 px mínimo para el personal y 44 px para clientes;
   nada importante depende de pasar el cursor encima.
3. **Estados inconfundibles.** Pendiente, en preparación, listo, entregado, cancelado y retrasado tienen color,
   ícono y texto propios.
4. **Números que se leen.** Importes y tiempos con cifras tabulares y tamaño generoso.
5. **Claro y oscuro.** La cocina suele preferir oscuro y contraste alto; la caja, claro.

## Contenido (se llena en el sprint 0.2)

- Marca y logo (0.2.2) · Color y tokens (0.2.3) · Tipografía (0.2.3) · Espacio, radios y elevación (0.2.3)
- Componentes base (0.2.4) · Patrones por rol (0.2.5) · Voz y textos (0.2.5)

## Página oficial

El sistema de diseño se presenta en un **artifact** (página privada en claude.ai) que crece durante el sprint 0.2:

| Sesión | Qué tiene el artifact |
|---|---|
| 0.2.2 | Comparación de las tres rutas de logo con la recomendación de Claude; al elegir Benjamín, pasa a mostrar el logo oficial |
| 0.2.3 | Paleta, estados de operación, tipografía, espacios y tabla de contraste |
| 0.2.4 | Componentes de `@umami/ui` en claro, oscuro y alto contraste |
| 0.2.5 | Patrones por rol y guía de voz |

- **Fuente:** `docs/src/ux/sistema/index.html` (la comparación original se conserva en
  `docs/src/ux/marca/propuestas/index.html`).
- **URL del artifact:** se anota aquí en la 0.2.2. Cada sesión **actualiza este artifact**; no crea otro.
- **Fuente de verdad:** la página muestra el sistema, no lo define. Los valores viven en
  `packages/ui/src/styles/tokens.css` y los componentes en `packages/ui`; si la página y el código difieren, manda
  el código y la página se corrige.
