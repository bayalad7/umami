// Package text revisa los textos que escribe una persona y que después se ven en pantalla o en un ticket: nombres
// (de un platillo, una categoría, una estación, una persona o un dispositivo) y descripciones.
//
// Cómo funciona: cada función quita los espacios de las orillas, cuenta los caracteres (no los bytes) y rechaza los
// caracteres de control. Devuelve el texto limpio y si sirve; quien la llama decide qué error responder.
//
// Por qué así: la misma regla vivía escondida en internal/auth y el menú solo contaba caracteres, de modo que «   »
// era un nombre válido y un nulo pegado por error llegaba hasta PostgreSQL, que respondía con un error 500 en lugar de
// decir qué dato está mal (P-083). Un paquete chico sin dependencias deja que auth, httpapi y quien venga usen la misma
// regla sin importarse entre sí.
package text

import (
	"strings"      // Quitar los espacios de las orillas y recorrer el texto.
	"unicode"      // Reconocer espacios y caracteres de control de cualquier alfabeto.
	"unicode/utf8" // Contar caracteres (no bytes).
)

// CleanName deja un nombre listo para guardarse: le quita los espacios de las orillas (también el «espacio duro»
// U+00A0 que llega al copiar de WhatsApp o de una página) y dice si sirve, es decir, si tiene de 1 a maxChars
// caracteres y ninguno de control (ni siquiera un salto de línea: un nombre ocupa una sola línea).
//
// Concepto de Go — varios valores de retorno: la función devuelve el texto limpio y un bool; quien la llama revisa el
// bool antes de usar el texto.
func CleanName(name string, maxChars int) (string, bool) {
	name = strings.TrimSpace(name)          // TrimSpace quita cualquier espacio Unicode de las dos orillas.
	n := utf8.RuneCountInString(name)       // Caracteres, no bytes: «ñ» ocupa dos bytes y cuenta como uno.
	return name, n >= 1 && n <= maxChars && // Al menos uno y no más del máximo…
		!strings.ContainsFunc(name, unicode.IsControl) // …y ninguno de control. ContainsFunc llama a la función con cada carácter.
}

// CleanText deja una descripción lista para guardarse: le quita los espacios de las orillas y dice si sirve, es decir,
// si tiene a lo sumo maxChars caracteres y ninguno de control salvo el salto de línea y el tabulador, que sí caben en
// un texto de varias líneas. Un texto vacío sirve: quien la llama decide si lo guarda como «sin descripción» (null).
func CleanText(s string, maxChars int) (string, bool) {
	s = strings.TrimSpace(s)
	return s, utf8.RuneCountInString(s) <= maxChars && !strings.ContainsFunc(s, isBadInText)
}

// isBadInText dice si un carácter no cabe en un texto de varias líneas: cualquiera de control menos \n y \t. El
// retorno de carro (\r) también se rechaza: las pantallas envían \n, y un \r suelto descuadra un ticket impreso.
func isBadInText(r rune) bool {
	return unicode.IsControl(r) && r != '\n' && r != '\t'
}
