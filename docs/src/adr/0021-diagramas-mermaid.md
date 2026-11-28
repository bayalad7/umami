# ADR-0021: Diagramas con Mermaid en la documentación

- **Estado:** Aceptado — sesión 0.3.2
- **Fecha:** 2026-11-28

## Contexto

La sesión 0.3.2 escribe `conceptos/estados.md`, con una máquina de estados por entidad (orden, artículo, comanda,
cuenta, pago, entrega y turno), y lo que sigue (modelo de datos, arquitectura) también necesita diagramas. ADR-0016 eligió
mdBook, que no dibuja diagramas por sí solo. Los diagramas de texto se leen mal cuando una máquina tiene ocho estados y
doce transiciones. Benjamín prefirió Mermaid.

## Decisión

Usar **`mdbook-mermaid` 0.17.1**, el preprocesador de mdBook que convierte los bloques de código ` ```mermaid ` en
diagramas al abrir la página.

- **Versión:** 0.17.1 (14 ago 2026, más de dos semanas antes de usarla). Declara `mdbook-preprocessor 0.5`, la misma
  línea de mdBook 0.5.4 que usa el proyecto. Trae **Mermaid 11.6.0** dentro de `docs/mermaid.min.js` (2.6 MB).
- **En el repositorio:** `docs/book.toml` (preprocesador y `additional-js`), `docs/mermaid.min.js` y
  `docs/mermaid-init.js`, que escribe `mdbook-mermaid install docs`. Son archivos de terceros: `.prettierignore` los
  excluye. Para actualizar Mermaid se corre otra vez `mdbook-mermaid install docs` con la versión nueva del binario.
- **CI:** el job «Documentación» descarga el binario de Linux de la versión fijada y **comprueba su suma SHA-256**
  antes de usarlo; si no coincide, falla.
- **Aviso conocido:** `mdbook build` imprime «el preprocesador fue compilado contra mdbook 0.5.0 y se llama desde 0.5.4».
  Es una advertencia de versión menor, sin efecto: el libro se construye y los diagramas se dibujan. Desaparece cuando
  el preprocesador se actualice a la línea 0.5.4 o más nueva.
- **Instalación local:** el binario se descarga de los releases (Homebrew no lo tiene); `instalacion.md` lo explica para
  macOS, Windows y Linux.
- **Alcance:** solo la documentación. El libro se publica con los diagramas ya dibujados en el navegador de quien lo
  lee; ninguna app ni el backend dependen de Mermaid.

## Alternativas consideradas

| Opción | A favor | En contra |
|---|---|---|
| **`mdbook-mermaid` (elegida)** | Diagramas de texto versionados en git, se editan junto al documento; se ven bien en el libro (y GitHub también dibuja los bloques Mermaid de los `.md`); sin servicios externos | Una herramienta más que instalar (y en el CI); 2.6 MB de JavaScript de terceros en el repositorio |
| Diagramas de texto (ASCII) | Cero dependencias; se leen en cualquier lugar | Difíciles de mantener con muchos estados; sin flechas ni etiquetas claras |
| Imágenes (PNG/SVG) hechas a mano | Se ven igual en todas partes | No se versionan como texto, se desactualizan, hay que rehacerlas a cada cambio |
| Mermaid en el navegador desde una CDN | Sin archivos en el repositorio | Depende de internet y de un tercero al leer la documentación; versión no fijada |

## Consecuencias

- **Positivas:** un diagrama por entidad que se corrige con una línea de texto; el CI revisa que el libro compile con
  ellos; el diagrama y la tabla de transiciones viven en el mismo archivo.
- **Negativas / costos:** quien construya el libro necesita `mdbook-mermaid` en el `PATH`; si falta, `mdbook build`
  falla. Se actualiza a mano cuando salga una versión nueva de Mermaid.
- **Qué tendríamos que hacer para revertirla:** quitar `[preprocessor.mermaid]` y `additional-js` de `docs/book.toml`,
  borrar los dos JavaScript y el paso del CI, y pasar los diagramas a texto.
