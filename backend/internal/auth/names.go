package auth

import "unicode" // Reconocer espacios y caracteres de control de cualquier alfabeto.

// Este archivo guarda lo que auth necesita para revisar textos además de text.CleanName (que limpia los nombres de
// personas y dispositivos, y desde la 1.3.5 también los del menú).

// isSpaceOrControl dice si un carácter es un espacio (de cualquier tipo: también el «espacio duro» U+00A0 que llega al
// copiar un correo de WhatsApp o de una página) o de control. validEmail la usa: un correo no lleva ninguno.
func isSpaceOrControl(r rune) bool {
	return unicode.IsSpace(r) || unicode.IsControl(r)
}
