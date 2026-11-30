# Ver y escribir la documentación

La documentación de Umami es un libro de [mdBook](https://rust-lang.github.io/mdBook/) en español: los archivos
Markdown viven en `docs/src/` y mdBook los convierte en un sitio con índice, buscador y diagramas. Esta página explica
cómo verla en tu computadora y qué cuidar al escribirla.

## Antes de la primera vez

Necesitas dos programas, con las versiones de [Instalación](instalacion.md):

| Programa | Versión | Para qué |
|---|---|---|
| `mdbook` | 0.5.4 | Convierte `docs/src/` en el sitio |
| `mdbook-mermaid` | 0.17.1 | Dibuja los diagramas Mermaid (máquinas de estado, modelo de datos; ADR-0021) |

Comprueba que los dos responden:

```bash
mdbook --version            # mdbook v0.5.4
mdbook-mermaid --version    # mdbook-mermaid 0.17.1
```

> **En macOS, Homebrew no tiene `mdbook-mermaid`.** `brew install mdbook` sí funciona, pero
> `brew install mdbook-mermaid` falla. Sigue el paso 2 de macOS de [Instalación](instalacion.md#macos-apple-silicon-o-intel).

## Ver la documentación (modo desarrollo)

Desde la raíz del repositorio:

```bash
mdbook serve docs --open
```

- Abre el sitio en **<http://localhost:3000>** (`--open` lanza el navegador).
- **Se recarga solo:** al guardar un `.md` de `docs/src/`, mdBook vuelve a armar el sitio y la página se actualiza.
- Se detiene con **Ctrl+C** en la terminal.
- Si el puerto 3000 está ocupado (otra app ya lo usa), elige otro: `mdbook serve docs --open -p 3001`.
- Solo escucha en tu computadora (`localhost`). Para verla desde una tablet en la misma red:
  `mdbook serve docs -n 0.0.0.0` y abre `http://<ip-de-tu-computadora>:3000`. Apágalo al terminar.

## Armar el sitio sin servidor

```bash
mdbook build docs
```

Deja el sitio en `docs/book/` (se abre `docs/book/index.html`). Es lo mismo que corre el job «Documentación (mdBook)»
del CI en cada push: si `mdbook build docs` falla en tu computadora, fallará en el CI.

`docs/book/` es **salida generada**: está en `.gitignore` y nunca se sube. Se puede borrar sin miedo
(`rm -rf docs/book` o `mdbook clean docs`).

**Hoy la documentación no se publica en internet**: el CI solo comprueba que se arme. Para leerla, se levanta en local
o se leen los `.md` directo en GitHub (ahí los diagramas Mermaid también se dibujan).

## Escribir una página nueva

1. Crea el archivo `.md` en la carpeta que le toca dentro de `docs/src/` (por ejemplo `docs/src/conceptos/`).
2. **Agrégalo a `docs/src/SUMMARY.md`.** mdBook solo muestra las páginas que están en ese índice; un archivo que no
   aparece ahí no sale en el sitio ni en el buscador.
3. Si la carpeta tiene su `README.md` con una lista de páginas (como `desarrollo/README.md`), agrégalo también ahí.
4. Los enlaces entre páginas son **relativos y al `.md`** (`[Estados](../conceptos/estados.md)`); mdBook los cambia a
   `.html` al armar el sitio.
5. Para un diagrama, usa un bloque ` ```mermaid `; para revisarlo, mira la página con `mdbook serve`.

Las reglas de qué se documenta y dónde (ADRs, conceptos, casos de uso, bitácora) están en `CLAUDE.md`, «Reglas de
documentación».

## Archivos de configuración

| Archivo | Qué es |
|---|---|
| `docs/book.toml` | Configuración del libro: título, idioma, tema y el preprocesador `mermaid` |
| `docs/mermaid.min.js` y `docs/mermaid-init.js` | Mermaid 11.6.0, escritos por `mdbook-mermaid install docs` (ADR-0021). Son de terceros: no se editan a mano y Prettier los ignora |
| `docs/src/SUMMARY.md` | El índice del libro |

## Si algo falla

| Síntoma | Causa | Qué hacer |
|---|---|---|
| ``The command `mdbook-mermaid` wasn't found, is the `mermaid` preprocessor installed?`` | `mdbook-mermaid` no está instalado o no está en el `PATH` | Instálalo ([Instalación](instalacion.md)) y abre una terminal nueva. No pongas `optional = true` en `book.toml`: los diagramas desaparecerían sin aviso |
| `mdbook-mermaid: command not found` justo después de instalarlo | La carpeta donde lo pusiste no está en el `PATH` | Agrega la carpeta al `PATH` (paso 2 de macOS en [Instalación](instalacion.md)) y abre una terminal nueva |
| `Address already in use` | El puerto 3000 ya está ocupado | `mdbook serve docs --open -p 3001` |
| Una página nueva no aparece | No está en `SUMMARY.md` | Agrégala al índice |
| Un diagrama se ve como texto | El bloque no dice ` ```mermaid ` o tiene un error de sintaxis | Revisa el bloque; el [editor de Mermaid](https://mermaid.live) muestra dónde está el error |
