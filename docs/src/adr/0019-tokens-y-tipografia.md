# ADR-0019: Tokens en OKLCH con `light-dark()` y tipografía Atkinson Hyperlegible Next

- **Estado:** Aceptado — sesión 0.2.3
- **Fecha:** 2026-11-27

## Contexto

El ADR-0010 pide tokens en `packages/ui/src/styles/tokens.css` como fuente única. Faltaba decidir:

- **En qué espacio de color** se escriben, cómo conviven claro y oscuro, y cómo se hace el tema de alto contraste
  para cocina.
- **Qué tipografía** usa la interfaz. Tiene que traer cifras tabulares para la caja y la cocina, todos los caracteres
  del español y una licencia que permita alojarla. Y tiene que leerse a un metro, de pie y con prisa.
- **Dónde vive la fuente.** El escritorio (Wails, ADR-0008) y el modo sin conexión no pueden depender de un servicio
  externo.

## Decisión

1. **Los colores van en OKLCH.** Claro y oscuro se escriben juntos con `light-dark(claro, oscuro)`, sobre
   `color-scheme`:
   - Por omisión siguen al sistema; `data-theme="light"` o `"dark"` los fijan.
   - El tema de cocina (`data-theme="kitchen"`) es siempre oscuro, con valores propios y texto a 7:1 o más.
2. **Los colores se nombran por función:** superficies, tinta, acento, bordes y seis estados de operación. Cada estado
   tiene sólido, tinta sobre el sólido, fondo suave y texto. Los estados del sistema (éxito, aviso, error e
   información) reutilizan los de operación.
   *Nota (sesión 1.3.4):* «retrasado» se volvió una condición que se suma a un estado (`conceptos/estados.md`): hoy
   son cinco estados de operación y una condición, con los mismos tokens `status-late*` y su propia insignia
   (`LateBadge`). Los tokens no cambiaron.
3. **El contraste se comprueba con `packages/ui/scripts/contrast.mjs`**, un script de Node sin dependencias que lee
   el CSS real y falla si alguna pareja no llega a su mínimo:
   - 4.5:1 para texto en claro y oscuro, y 7:1 en cocina;
   - 3:1 para bordes e indicadores.
   - Hay una sola excepción, documentada en `ux/sistema-diseno.md`.
4. **Tipografía: Atkinson Hyperlegible Next** (versión 2.001, licencia SIL OFL 1.1), con un solo archivo variable de
   pesos 200 a 800.
   - Se recorta a los caracteres del español y del latín básico, y queda en woff2 de 32 KB.
   - Se aloja en `packages/ui/src/fonts/` junto con su licencia (`OFL.txt`). No se carga de Google Fonts.
   - El recorte es una modificación, y la OFL la permite si la licencia acompaña al archivo. Atkinson Hyperlegible
     Next **no tiene nombre reservado** (su `OFL.txt` no declara «Reserved Font Name»), así que la versión recortada
     puede seguir llamándose igual.

## Alternativas consideradas

| Opción | A favor | En contra |
|---|---|---|
| **OKLCH + `light-dark()` (elegida)** | Misma luminosidad se ve igual de clara en cualquier tono; un color se define una vez para los dos temas | Navegadores recientes: `light-dark()` desde Chrome 123, Firefox 120 y Safari 17.5; `oklch()` desde Chrome 111, Firefox 113 y Safari 15.4 (ver nota). React Native no lo entiende |
| Hex o HSL con variables por tema | Compatible con todo | HSL no es uniforme a la vista: el mismo «50 %» de amarillo y de azul se ven muy distintos; dos bloques que mantener |
| **Atkinson Hyperlegible Next (elegida)** | Hecha para que las letras no se confundan (I, l y 1; O y 0 con diagonal); ancha y cálida; la más ligera | Menos glifos que Inter (392); no tiene tamaño óptico |
| Inter | La más completa (2 933 glifos), tamaño óptico, muy probada | La más usada en software: poca personalidad; 92 KB recortada |
| IBM Plex Sans | Cifras tabulares de origen; carácter técnico | 67 KB; nombre reservado «Plex» en la licencia (no se puede renombrar una versión modificada) |
| Public Sans | Sobria y ligera (25 KB) | Neutra hasta lo genérico; menos clara a distancia |
| Cargar la fuente de Google Fonts | Nada que alojar | No funciona sin internet ni en el escritorio; manda datos de cada visita a un tercero |

**Nota sobre navegadores:** las versiones salen de los datos de compatibilidad de MDN
(<https://github.com/mdn/browser-compat-data>, archivo `css/types/color.json`, consultado el 2026-11-27). Las
tablets y computadoras de El Machín necesitan un navegador o WebView igual o más nuevo; Wails v3 usa WebKit en
macOS y WebView2 (Chromium) en Windows.

Todas las fuentes se revisaron en sus archivos, con fontTools: licencia, cifras tabulares (`tnum`) y los caracteres
ñ, á, é, í, ó, ú, ü, ¿, ¡, «, », $ y €.

## Consecuencias

- **Positivas:**
  - Un color se cambia en un solo lugar, y el script dice de inmediato si rompe el contraste.
  - La cocina tiene su propio tema de alto contraste.
  - La fuente funciona sin conexión.
- **Negativas / costos:**
  - React Native (Expo, ADR-0009) no entiende OKLCH ni `light-dark()`. Cuando la sesión 0.2.4 exporte los tokens
    como objeto de TypeScript, tiene que incluir el valor en hexadecimal de cada tema.
  - El recorte de la fuente deja fuera alfabetos que no son latinos. Si algún día hace falta, se vuelve a recortar
    con más rangos.
- **Qué tendríamos que hacer para revertirla:**
  - Cambiar los valores de `tokens.css` a otro formato; los nombres de los tokens no cambian.
  - Para la fuente, reemplazar el archivo y el nombre en `--font-sans`.
