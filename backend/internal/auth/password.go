package auth

import (
	"context"         // Esperar un lugar en el semáforo sin quedarse colgado si el cliente se va.
	"crypto/rand"     // La sal: bytes al azar imposibles de adivinar.
	"crypto/subtle"   // Comparar hashes en tiempo constante.
	_ "embed"         // //go:embed: incluir la lista de contraseñas comunes dentro del binario.
	"encoding/base64" // La sal y el hash en el formato PHC.
	"errors"          // Errores con nombre.
	"fmt"             // Armar y leer el texto PHC.
	"strings"         // Partir el texto PHC y comparar la lista.
	"unicode/utf8"    // Contar caracteres (no bytes) de la contraseña.

	"golang.org/x/crypto/argon2"     // argon2id (ADR-0026 §2).
	"golang.org/x/text/unicode/norm" // Normalización NFC de Unicode.
)

// PasswordParams son los parámetros de argon2id.
//
// Memory va en KiB (19 456 KiB = 19 MiB), Time es el número de pasadas sobre esa memoria y Threads, cuántos
// hilos usa. Son los que guarda el formato PHC junto al hash: un hash viejo se puede verificar aunque los
// parámetros de hoy sean otros.
type PasswordParams struct {
	Memory  uint32
	Time    uint32
	Threads uint8
	SaltLen uint32
	KeyLen  uint32
}

// DefaultPasswordParams es la primera configuración de OWASP (Password Storage Cheat Sheet, consultada el
// 2026-12-02): 19 MiB, 2 pasadas, 1 hilo; sal de 16 bytes y hash de 32 (ADR-0026 §2).
var DefaultPasswordParams = PasswordParams{Memory: 19 * 1024, Time: 2, Threads: 1, SaltLen: 16, KeyLen: 32}

// Las reglas de una contraseña nueva (NIST SP 800-63B-4 con un solo factor; ADR-0026 §2).
const (
	// MinPasswordLength es el mínimo de caracteres (no bytes): «ñ» cuenta como uno.
	MinPasswordLength = 15
	// MaxPasswordLength es el máximo. Sin él, alguien podría mandar un megabyte para hacer trabajar al servidor.
	MaxPasswordLength = 128
)

// ErrMalformedHash dice que el texto guardado no es un hash argon2id en formato PHC.
var ErrMalformedHash = errors.New("auth: el hash guardado no es argon2id en formato PHC")

// Hasher calcula y verifica hashes argon2id, con un límite de cuántos corren a la vez.
//
// Cómo funciona: sem es un canal con búfer usado como semáforo. Cada hash mete un valor antes de empezar (si el
// búfer está lleno, espera) y lo saca al terminar. Con capacidad 4, nunca hay más de 4 hashes juntos: 4 × 19 MiB
// de memoria como máximo, aunque lleguen 50 intentos de inicio de sesión a la vez. El capítulo 05 de la guía de
// Go lo explica.
//
// Por qué así: argon2id es caro a propósito (eso lo hace resistente a quien robe los hashes); sin límite, una
// ráfaga de intentos podría acabarse la memoria del servidor (ADR-0026 §2).
type Hasher struct {
	params PasswordParams
	sem    chan struct{} // struct{} no ocupa memoria: solo importa cuántos hay.
}

// NewHasher crea un Hasher con esos parámetros y ese máximo de hashes simultáneos (al menos 1).
func NewHasher(params PasswordParams, concurrency int) *Hasher {
	if concurrency < 1 {
		concurrency = 1
	}
	return &Hasher{params: params, sem: make(chan struct{}, concurrency)}
}

// acquire espera un lugar en el semáforo; si el contexto se cancela antes (el cliente se fue), se rinde.
//
// select espera al primero de los dos casos: poder meter un valor al canal, o que ctx.Done() se cierre. Si los dos
// están listos a la vez, select elige uno al azar; por eso primero se revisa ctx.Err(): con el contexto ya
// cancelado no se empieza un trabajo caro.
func (h *Hasher) acquire(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case h.sem <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// release libera el lugar: saca un valor del canal.
func (h *Hasher) release() { <-h.sem }

// Hash calcula el hash argon2id de una contraseña y lo devuelve en formato PHC:
// $argon2id$v=19$m=19456,t=2,p=1$<sal>$<hash>, con la sal y el hash en base64 sin relleno.
//
// La contraseña se normaliza a NFC antes: «é» se puede escribir como un carácter o como «e» más un acento, y un
// celular y una computadora pueden mandar formas distintas de la misma contraseña.
func (h *Hasher) Hash(ctx context.Context, password string) (string, error) {
	salt := make([]byte, h.params.SaltLen)
	// rand.Read siempre llena el slice y nunca devuelve error (desde Go 1.24 detiene el programa si el sistema
	// operativo no pudiera dar bytes al azar), así que su error no hace falta revisarlo.
	_, _ = rand.Read(salt) // Documentado: «It never returns an error, and always fills b entirely».
	key, err := h.derive(ctx, password, salt, h.params)
	if err != nil {
		return "", err
	}
	return encodePHC(h.params, salt, key), nil
}

// Verify compara una contraseña con un hash guardado. Devuelve si coincide y si el hash se hizo con parámetros
// distintos a los de hoy (needsRehash): en ese caso, quien llama guarda un hash nuevo ya que tiene la contraseña.
func (h *Hasher) Verify(ctx context.Context, password, encoded string) (ok, needsRehash bool, err error) {
	params, salt, want, err := decodePHC(encoded)
	if err != nil {
		return false, false, err
	}
	got, err := h.derive(ctx, password, salt, params)
	if err != nil {
		return false, false, err
	}
	// ConstantTimeCompare tarda lo mismo sin importar en qué byte difieren: no da pistas por el tiempo.
	ok = subtle.ConstantTimeCompare(got, want) == 1
	return ok, ok && params != h.params, nil
}

// derive calcula argon2id con el semáforo tomado.
func (h *Hasher) derive(ctx context.Context, password string, salt []byte, p PasswordParams) ([]byte, error) {
	if err := h.acquire(ctx); err != nil {
		return nil, err
	}
	defer h.release()
	return argon2.IDKey([]byte(norm.NFC.String(password)), salt, p.Time, p.Memory, p.Threads, p.KeyLen), nil
}

// b64 es base64 estándar SIN relleno (=), la que usa el formato PHC.
var b64 = base64.RawStdEncoding

// encodePHC arma el texto PHC.
func encodePHC(p PasswordParams, salt, key []byte) string {
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, p.Memory, p.Time, p.Threads, b64.EncodeToString(salt), b64.EncodeToString(key))
}

// decodePHC lee el texto PHC y devuelve sus parámetros, la sal y el hash.
func decodePHC(encoded string) (PasswordParams, []byte, []byte, error) {
	// "$argon2id$v=19$m=…$sal$hash" partido por "$" da: "", "argon2id", "v=19", "m=…", sal, hash.
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return PasswordParams{}, nil, nil, ErrMalformedHash
	}
	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return PasswordParams{}, nil, nil, ErrMalformedHash
	}
	var p PasswordParams
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &p.Memory, &p.Time, &p.Threads); err != nil {
		return PasswordParams{}, nil, nil, ErrMalformedHash
	}
	salt, err := b64.DecodeString(parts[4])
	if err != nil {
		return PasswordParams{}, nil, nil, ErrMalformedHash
	}
	key, err := b64.DecodeString(parts[5])
	if err != nil || len(key) == 0 {
		return PasswordParams{}, nil, nil, ErrMalformedHash
	}
	p.SaltLen = uint32(len(salt)) // Conversión de int a uint32: una longitud nunca es negativa.
	p.KeyLen = uint32(len(key))
	return p, salt, key, nil
}

// commonPasswordsText es el archivo common-passwords.txt, incluido en el binario al compilar.
//
// //go:embed es una directiva: el compilador lee el archivo y lo pone en esta variable. Así el binario no
// depende de que el archivo esté en el servidor.
//
//go:embed common-passwords.txt
var commonPasswordsText string

// commonPasswords son las líneas del archivo (sin comentarios ni vacías), en minúsculas, como conjunto.
var commonPasswords = func() map[string]bool {
	set := map[string]bool{}
	for _, line := range strings.Split(commonPasswordsText, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		set[strings.ToLower(norm.NFC.String(line))] = true
	}
	return set
}() // Los () del final llaman a la función en el momento: commonPasswords guarda el resultado.

// FieldError es un dato inválido, con el código del contrato (PASSWORD_TOO_SHORT…) y un mensaje en español.
type FieldError struct {
	Field   string
	Code    string
	Message string
}

// ValidationError junta los datos inválidos de una petición. Cumple la interfaz error.
type ValidationError struct {
	Fields []FieldError
}

// Error cumple la interfaz error.
func (e *ValidationError) Error() string {
	return fmt.Sprintf("auth: %d dato(s) inválido(s)", len(e.Fields))
}

// ValidateNewPassword revisa una contraseña nueva: de 15 a 128 caracteres, sin reglas de composición (NIST), que
// no sea de la lista de contraseñas comunes y que no sea un solo carácter repetido. field es el nombre del campo
// en la petición (new_password o password), para el error. Devuelve nil si sirve.
func ValidateNewPassword(field, password string) *FieldError {
	normalized := norm.NFC.String(password)
	n := utf8.RuneCountInString(normalized) // Caracteres, no bytes: «contraseña» tiene 10.
	switch {
	case n < MinPasswordLength:
		return &FieldError{field, "PASSWORD_TOO_SHORT",
			fmt.Sprintf("Usa al menos %d caracteres. Una frase sirve: «mariscos de la costa 2026».", MinPasswordLength)}
	case n > MaxPasswordLength:
		return &FieldError{field, "PASSWORD_TOO_LONG", fmt.Sprintf("Usa como máximo %d caracteres.", MaxPasswordLength)}
	case commonPasswords[strings.ToLower(normalized)] || isOneRepeatedRune(normalized):
		return &FieldError{field, "PASSWORD_TOO_COMMON",
			"Esa contraseña es muy común y fácil de adivinar. Escribe una frase que solo tú conozcas."}
	}
	return nil
}

// isOneRepeatedRune dice si el texto es un solo carácter repetido («aaaaaaaaaaaaaaa»).
func isOneRepeatedRune(s string) bool {
	first, _ := utf8.DecodeRuneInString(s) // El tamaño en bytes no hace falta.
	return strings.Trim(s, string(first)) == ""
}
