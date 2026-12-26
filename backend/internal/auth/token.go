package auth

import (
	"crypto/rand"     // Los 32 bytes al azar del token.
	"crypto/sha256"   // La huella que se guarda en la base.
	"encoding/base64" // El token en texto: base64url sin relleno.
	"encoding/hex"    // La huella en hexadecimal (64 caracteres).
	"strings"         // Prefijo y normalización del correo.
)

// Los prefijos de los tokens (ADR-0026 §1): dicen qué es un token con solo verlo, y permiten que el secret
// scanning de GitHub o un revisor reconozcan uno filtrado.
const (
	PrefixSession = "ums_"
	// PrefixInvitation es el del enlace de una invitación por correo (CU-040, sesión 1.3.4).
	PrefixInvitation = "umi_"
	// PrefixTracking es el del enlace de seguimiento de un pedido. Es el único que no crea el servidor: lo genera el
	// celular del cliente y lo manda con el pedido (ADR-0033, sesión 1.4.6).
	PrefixTracking = "umr_"
)

// tokenBytes son los bytes al azar de un token: 256 bits, el doble de lo que pide OWASP para un token propio.
const tokenBytes = 32

// tokenLen es el largo del token sin prefijo: 32 bytes en base64 sin relleno son 43 caracteres.
var tokenLen = base64.RawURLEncoding.EncodedLen(tokenBytes)

// NewToken crea un token con ese prefijo y devuelve el token (para entregarlo una sola vez) y su huella (para
// guardarla). El servidor nunca guarda el token.
func NewToken(prefix string) (token, hash string) {
	b := make([]byte, tokenBytes)
	_, _ = rand.Read(b) // Nunca devuelve error (documentado desde Go 1.24); ver Hasher.Hash.
	token = prefix + base64.RawURLEncoding.EncodeToString(b)
	return token, HashToken(token)
}

// HashToken devuelve la huella SHA-256 de un token en hexadecimal (64 caracteres).
//
// Un hash rápido basta: el token tiene 256 bits al azar, así que no se puede adivinar probando (OWASP Session
// Management: «A fast hash is sufficient for these random verifiers»). Las contraseñas, en cambio, las escoge una
// persona y por eso llevan argon2id.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token)) // Sum256 devuelve un arreglo de 32 bytes.
	return hex.EncodeToString(sum[:])   // sum[:] convierte el arreglo en slice.
}

// WellFormed dice si el texto parece un token con ese prefijo (largo y alfabeto correctos). Sirve para rechazar
// basura sin consultar la base.
func WellFormed(prefix, token string) bool {
	rest, ok := strings.CutPrefix(token, prefix) // CutPrefix quita el prefijo y dice si estaba.
	if !ok || len(rest) != tokenLen {
		return false
	}
	_, err := base64.RawURLEncoding.DecodeString(rest)
	return err == nil
}

// EmailHash es la huella del correo normalizado (sin espacios a los lados, en minúsculas) para contar los
// intentos fallidos sin guardar el correo en claro (login_attempts, auth_events).
func EmailHash(email string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(email))))
	return hex.EncodeToString(sum[:])
}
