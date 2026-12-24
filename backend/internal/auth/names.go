package auth

import (
	"strings"      // Quitar los espacios de las orillas y recorrer el texto.
	"unicode"      // Reconocer espacios y caracteres de control de cualquier alfabeto.
	"unicode/utf8" // Contar caracteres (no bytes).
)

// Este archivo revisa los textos cortos que escribe una persona y que después se ven en pantalla: su nombre y el de un
// dispositivo.

// cleanName deja un nombre listo para guardarse: le quita los espacios de las orillas y dice si sirve, es decir, si
// tiene de 1 a maxChars caracteres y ninguno de control.
//
// Por qué: «   » pasaba la revisión de «al menos un carácter» y en la tablet se veía un botón sin nombre; y un carácter
// de control (el nulo, un salto de línea pegado por error) rompe un ticket, o PostgreSQL lo rechaza y la API respondía
// 500 en lugar de decir qué dato está mal (revisión de la 1.3.4).
//
// Concepto de Go — varios valores de retorno: la función devuelve el texto limpio y un bool; quien la llama revisa el
// bool antes de usar el texto.
func cleanName(name string, maxChars int) (string, bool) {
	name = strings.TrimSpace(name)
	n := utf8.RuneCountInString(name)
	// ContainsFunc recorre el texto y llama a la función con cada carácter, hasta que una vez responda true.
	return name, n >= 1 && n <= maxChars && !strings.ContainsFunc(name, unicode.IsControl)
}

// isSpaceOrControl dice si un carácter es un espacio (de cualquier tipo: también el «espacio duro» U+00A0 que llega al
// copiar un correo de WhatsApp o de una página) o de control.
func isSpaceOrControl(r rune) bool {
	return unicode.IsSpace(r) || unicode.IsControl(r)
}
