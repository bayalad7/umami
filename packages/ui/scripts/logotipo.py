"""logotipo.py — genera el logotipo oficial de Umami: isotipo + «umami» convertido a trazos (sesión 0.2.2).

Uso (desde la raíz del repo; necesita Python 3 con fontTools y brotli: `pip install fonttools brotli`):

    python3 packages/ui/scripts/logotipo.py

Escribe:
- packages/ui/src/brand/logotipo-{claro,oscuro,mono-negro,mono-blanco}.svg           (horizontal, el principal)
- packages/ui/src/brand/logotipo-apilado-{claro,oscuro,mono-negro,mono-blanco}.svg   (apilado, secundario)
- packages/ui/src/logotype-paths.ts   (los mismos trazos para el componente <Logo>)

Cómo funciona: toma Atkinson Hyperlegible Next (la fuente del sistema, ADR-0019) en peso 700, saca el contorno de
cada letra de «umami» y lo coloca junto al isotipo (cinco círculos). Así el logotipo no depende de tener la fuente
instalada: es un dibujo.

Por qué Python: fontTools (Python) es la herramienta estándar para leer contornos de fuentes. Este script solo se
corre si cambia el logotipo; su salida (SVG y TS) es la que vive en el repo.
"""

import os

from fontTools.pens.svgPathPen import SVGPathPen
from fontTools.pens.transformPen import TransformPen
from fontTools.ttLib import TTFont
from fontTools.varLib import instancer

UI = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
FONT = os.path.join(UI, "src/fonts/AtkinsonHyperlegibleNext-Variable.woff2")
BRAND = os.path.join(UI, "src/brand")

# Colores de marca (los mismos de los SVG del isotipo; ver ux/sistema-diseno.md §Logo).
INK, PITAYA, GRIS = "#16213A", "#D6336C", "#EFEDEA"
# Centro (x, y) y radio de los cinco puntos, en una caja de 64 × 64. El primero es el punto de acento.
DOTS = [(32, 13.5, 8.5), (49.1, 26.4, 6.5), (42.6, 46.6, 6.5), (21.4, 46.6, 6.5), (14.9, 26.4, 6.5)]
TEXT = "umami"
WEIGHT = 700
BASE = 53.1  # base del isotipo: la línea base del texto horizontal se alinea aquí


def text_path(font, size, x0, baseline):
    """Contorno de TEXT en coordenadas SVG (tamaño `size` por em, desde x0 y la línea base). Regresa (d, ancho)."""
    gs, cmap, upm, hmtx = font.getGlyphSet(), font.getBestCmap(), font["head"].unitsPerEm, font["hmtx"]
    k, x, parts = size / upm, x0, []
    for ch in TEXT:
        g = cmap[ord(ch)]
        pen = SVGPathPen(gs, ntos=lambda v: f"{v:.2f}".rstrip("0").rstrip("."))
        gs[g].draw(TransformPen(pen, (k, 0, 0, -k, x, baseline)))  # escala y voltea Y (SVG mide hacia abajo)
        parts.append(pen.getCommands())
        x += hmtx[g][0] * k
    return " ".join(parts), x - x0


def dots(ink, accent, dx=0.0):
    return "".join(
        f'<circle cx="{dx + x:.2f}" cy="{y:.2f}" r="{r:.2f}" fill="{accent if i == 0 else ink}"/>'
        for i, (x, y, r) in enumerate(DOTS)
    )


def svg(w, h, body, title):
    return (f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {w:.2f} {h:.2f}" role="img" aria-label="{title}">\n'
            f"  <title>{title}</title>\n  {body}\n</svg>\n")


VARIANTS = {
    "claro": (INK, PITAYA, INK, "para fondo claro"),
    "oscuro": (GRIS, PITAYA, GRIS, "para fondo oscuro"),
    "mono-negro": ("#000000", "#000000", "#000000", "a una tinta, negro"),
    "mono-blanco": ("#FFFFFF", "#FFFFFF", "#FFFFFF", "a una tinta, blanco"),
}


def main():
    font = instancer.instantiateVariableFont(TTFont(FONT), {"wght": WEIGHT})
    x_height = font["OS/2"].sxHeight / font["head"].unitsPerEm

    # Horizontal (principal): altura x del texto = 30 unidades; separación de 14 desde el isotipo.
    h_x0 = 55.6 + 14
    h_d, h_width = text_path(font, 30 / x_height, h_x0, BASE)
    h_w, h_h = h_x0 + h_width + 8.4, 58.1

    # Apilado (secundario): isotipo arriba, texto centrado abajo con altura x de 22.
    s_size = 22 / x_height
    _, s_width = text_path(font, s_size, 0, 0)
    s_w = max(64.0, s_width + 16)
    s_iso_dx = (s_w - 64) / 2
    s_base = 53.1 + 12 + 22
    s_d, _ = text_path(font, s_size, (s_w - s_width) / 2, s_base)
    s_h = s_base + 8

    for var, (ink, acc, txt, label) in VARIANTS.items():
        open(os.path.join(BRAND, f"logotipo-{var}.svg"), "w").write(
            svg(h_w, h_h, dots(ink, acc) + f'<path d="{h_d}" fill="{txt}"/>', f"Umami (logotipo {label})"))
        open(os.path.join(BRAND, f"logotipo-apilado-{var}.svg"), "w").write(
            svg(s_w, s_h, dots(ink, acc, s_iso_dx) + f'<path d="{s_d}" fill="{txt}"/>',
                f"Umami (logotipo apilado {label})"))

    ts = f"""// GENERADO por packages/ui/scripts/logotipo.py a partir de la fuente Atkinson Hyperlegible Next (peso {WEIGHT}).
// NO se edita a mano: si cambia el logotipo, se corre el script de nuevo.

/** Trazos de «umami» y medidas del logotipo horizontal (principal), en unidades de su viewBox. */
export const horizontalLogotype = {{
  width: {h_w:.2f},
  height: {h_h:.2f},
  text: '{h_d}',
}} as const;

/** Trazos de «umami» y medidas del logotipo apilado (secundario). `isoDx` centra el isotipo arriba. */
export const stackedLogotype = {{
  width: {s_w:.2f},
  height: {s_h:.2f},
  isoDx: {s_iso_dx:.2f},
  text: '{s_d}',
}} as const;
"""
    open(os.path.join(UI, "src/logotype-paths.ts"), "w").write(ts)
    print("ok: 8 SVG en src/brand/ y src/logotype-paths.ts")


if __name__ == "__main__":
    main()
