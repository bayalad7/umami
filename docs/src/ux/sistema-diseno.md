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

## Logo

Elegido por Benjamín en la sesión 0.2.2: la ruta **«Los cinco sabores»** con la paleta **tinta y pitaya**. Por ahora
es solo el **isotipo**; el logotipo con el nombre escrito espera la búsqueda de la marca en el IMPI (P-003, P-025).

**Idea:** cinco puntos en círculo; cuatro iguales y el de arriba, más grande y de color pitaya, es el umami. Son las
cinco partes del restaurante que Umami une: cliente, sala, cocina, caja y administración.

### Archivos (`packages/ui/src/brand/`)

| Archivo | Uso |
|---|---|
| `isotipo-claro.svg` | Sobre fondos claros: puntos en tinta, quinto punto en pitaya |
| `isotipo-oscuro.svg` | Sobre fondos oscuros: puntos en gris cálido, quinto punto en pitaya |
| `isotipo-mono-negro.svg` | A una tinta: ticket térmico, sellos, documentos en blanco y negro |
| `isotipo-mono-blanco.svg` | A una tinta sobre fondos oscuros o fotos |
| `favicon-16.svg` | Versión simplificada para 16 a 23 px: puntos más grandes y más juntos |
| `favicon-32.svg` | Isotipo completo a 32 px |
| `icono-app.svg` | Ícono de app y de PWA: fondo tinta a sangre, dibujo en el 62 % central (zona segura) |

### Colores del isotipo (tentativos hasta la 0.2.3)

| Nombre | Valor | Función | Contraste |
|---|---|---|---|
| Tinta | `#16213A` | Base del isotipo, texto de marca, fondo oscuro | 13.7:1 sobre gris cálido |
| Pitaya | `#D6336C` | Acento: solo el quinto punto y detalles; nunca un estado | 4.0:1 sobre gris cálido, 3.5:1 sobre tinta |
| Gris cálido | `#EFEDEA` | Superficie clara y puntos del isotipo en oscuro | — |

Mínimos usados: 4.5:1 para texto y 3:1 para gráficos (WCAG 2.2). En la 0.2.3 estos valores pasan a `tokens.css` en
OKLCH. **Riesgo:** la pitaya está a 25° de tono del rojo tentativo de «cancelado»; ese estado tendrá otro tono y
siempre ícono y texto.

### Tamaños mínimos y espacio libre

| Dónde | Tamaño | Versión |
|---|---|---|
| Pantallas, encabezados, documentos | 24 px o más | Isotipo completo |
| Pestaña del navegador, listas | 16 a 23 px | Favicon simplificado (`favicon-16.svg`) |
| Ticket térmico | 6 mm o más | A una tinta, negro |
| Ícono de app | Lo define el sistema | `icono-app.svg` |

Alrededor del isotipo queda libre, como mínimo, el **diámetro del punto de acento** (17 de 64 unidades).

### Lo que no se hace

- Girarlo, estirarlo o aplastarlo.
- Cambiar el color del punto de acento, o pintar los cinco puntos de acento.
- Separar, mover o cambiar el tamaño de los puntos.
- Ponerlo sobre un fondo con poco contraste (por debajo de 3:1); en ese caso se usa la versión a una tinta.
- Agregarle sombras, contornos, degradados o efectos.
- Usar la pitaya para comunicar un estado de operación.

## Página oficial

El sistema de diseño se presenta en un **artifact** (página privada en claude.ai) que crece durante el sprint 0.2:

| Sesión | Qué tiene el artifact |
|---|---|
| 0.2.2 | Comparación de las rutas de logo con la recomendación de Claude (tres rondas); al elegir Benjamín, pasó a mostrar el isotipo oficial, sus colores, su uso y lo que no se hace |
| 0.2.3 | Paleta, estados de operación, tipografía, espacios y tabla de contraste |
| 0.2.4 | Componentes de `@umami/ui` en claro, oscuro y alto contraste |
| 0.2.5 | Patrones por rol y guía de voz |

- **Fuente:** `docs/src/ux/sistema/index.html`. Las propuestas de logo se borraron al elegir; el registro de la
  decisión está en `ux/marca.md` §Resultado de la 0.2.2.
- **URL del artifact:** <https://claude.ai/artifact/Vp1KQ3ucg7VKrAdtzDwy8n> (privado; se comparte desde su menú). Cada
  sesión **actualiza este artifact** con esa URL; no crea otro.
- **Fuente de verdad:** la página muestra el sistema, no lo define. Los valores viven en
  `packages/ui/src/styles/tokens.css` y los componentes en `packages/ui`; si la página y el código difieren, manda
  el código y la página se corrige.
