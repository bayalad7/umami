package storefront

import (
	"math"    // math.Pow: la luminancia de un color.
	"strconv" // strconv.ParseUint: los canales de un color #rrggbb.
	"strings" // Minúsculas.
)

// BrandMode dice qué hace la página de pedidos con el color del restaurante.
type BrandMode string

// Los modos del color del restaurante (contracts/examples/brand-color/README.md).
const (
	// BrandSolid llena el encabezado con el color y escribe encima blanco o tinta, el que se lea.
	BrandSolid BrandMode = "solid"
	// BrandDecorative usa el color solo de adorno (una franja): no se lee bien de fondo.
	BrandDecorative BrandMode = "decorative"
	// BrandNone deja la página de Umami tal cual: no hay color o está mal escrito.
	BrandNone BrandMode = "none"
)

// Las reglas de contraste (WCAG 2.2), las mismas de restaurantTheme() en @umami/ui.
const (
	// MinTextContrast es el contraste mínimo del texto sobre el color (texto normal, criterio 1.4.3).
	MinTextContrast = 4.5
	// MinUIContrast es el contraste mínimo del color contra el lienzo para que se distinga (criterio 1.4.11).
	MinUIContrast = 3.0
)

// Los colores de Umami contra los que se mide, del tema claro (la página de pedidos usa siempre el claro). Son los
// valores de packages/ui/src/tokens.ts, que sale de tokens.css; theme_test.go comprueba que no se separen.
const (
	// OnAccentLight es color-on-accent: el blanco que va sobre un color de acento.
	OnAccentLight = "#FFFFFF"
	// InkLight es color-ink: la tinta.
	InkLight = "#16213A"
	// CanvasLight es color-surface-canvas: el fondo de la página.
	CanvasLight = "#F5F3F0"
)

// Theme es lo que decide ThemeFor: el modo y, para pintarlo, el color en minúsculas y el texto que va encima.
type Theme struct {
	// Mode es el modo.
	Mode BrandMode
	// Color es el color del restaurante en minúsculas (#rrggbb); vacío con BrandNone.
	Color string
	// OnBrand es el texto que va sobre el color (OnAccentLight o InkLight); vacío si no es BrandSolid.
	OnBrand string
}

// ThemeFor decide qué hace la página con el color del restaurante (situación 8 de ux/referentes.md).
//
// Cómo funciona: elige entre el blanco y la tinta el que tenga más contraste sobre el color. Si ese texto llega a 4.5:1
// y el color se distingue del lienzo a 3:1, llena el encabezado (BrandSolid); si no, solo adorna (BrandDecorative).
// Sin color o con uno que no es #rrggbb, BrandNone.
//
// Por qué así: es la misma regla que restaurantTheme() de @umami/ui, y las dos pasan los mismos casos
// (contracts/examples/brand-color/cases.json). La API escribe la primera vista de la página en HTML (ADR-0029 §4) y
// React la reemplaza al cargar: si decidieran distinto, el encabezado cambiaría de color frente al cliente.
func ThemeFor(brandColor *string) Theme {
	if brandColor == nil || !isHexColor(*brandColor) {
		return Theme{Mode: BrandNone}
	}
	color := strings.ToLower(*brandColor)
	// El primero gana los empates, como en restaurantTheme() (reduce con «mayor que», no «mayor o igual»).
	onBrand := OnAccentLight
	if ContrastRatio(color, InkLight) > ContrastRatio(color, onBrand) {
		onBrand = InkLight
	}
	readable := ContrastRatio(color, onBrand) >= MinTextContrast
	visible := ContrastRatio(color, CanvasLight) >= MinUIContrast
	if readable && visible {
		return Theme{Mode: BrandSolid, Color: color, OnBrand: onBrand}
	}
	return Theme{Mode: BrandDecorative, Color: color}
}

// ContrastRatio es el contraste entre dos colores #rrggbb según WCAG 2.2: (la luminancia mayor + 0.05) / (la menor +
// 0.05). Va de 1 (iguales) a 21 (negro y blanco) y no depende del orden. Recibe colores ya revisados con isHexColor.
//
// Aquí sí hay float64: el contraste es una medida, no dinero, y se compara contra umbrales (4.5, 3), igual que en
// TypeScript, donde todo número es float64.
func ContrastRatio(a, b string) float64 {
	la, lb := luminance(a), luminance(b)
	if la < lb {
		la, lb = lb, la // Intercambio en una línea: Go asigna los dos lados a la vez.
	}
	return (la + 0.05) / (lb + 0.05)
}

// luminance es la luminancia relativa de un color #rrggbb (WCAG 2.2): cada canal pasa de sRGB a lineal y se suman
// con su peso (el verde pesa más porque el ojo lo ve más claro).
func luminance(hex string) float64 {
	weights := [3]float64{0.2126, 0.7152, 0.0722}
	total := 0.0
	for i, w := range weights {
		// hex[1+2i : 3+2i] son las dos cifras del canal i; ParseUint(…, 16, 8) las lee en base 16 (cabe en un byte).
		v, err := strconv.ParseUint(hex[1+2*i:3+2*i], 16, 8)
		if err != nil {
			return 0 // No pasa: isHexColor ya lo revisó. Un color ilegible cuenta como negro.
		}
		c := float64(v) / 255
		if c <= 0.04045 {
			c /= 12.92
		} else {
			c = math.Pow((c+0.055)/1.055, 2.4)
		}
		total += w * c
	}
	return total
}

// isHexColor dice si s es un color #rrggbb (mayúsculas o minúsculas), la única forma que guarda Umami.
func isHexColor(s string) bool {
	if len(s) != 7 || s[0] != '#' {
		return false
	}
	for _, r := range s[1:] {
		if !strings.ContainsRune("0123456789abcdefABCDEF", r) {
			return false
		}
	}
	return true
}
