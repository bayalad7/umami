package auth

import (
	"crypto/rand"   // Los 40 bits al azar del código de emparejamiento.
	"crypto/sha256" // La huella del código.
	"encoding/hex"  // La huella en hexadecimal.
	"errors"        // Errores con nombre.
	"fmt"           // Mensajes.
	"regexp"        // El formato del PIN.
	"strings"       // Normalizar el código.
	"time"          // RetryAfter.
)

// PrefixDevice es el prefijo del token de un dispositivo emparejado (ADR-0026 §1).
const PrefixDevice = "umd_"

// Los errores de dispositivos y PIN. httpapi los traduce a los códigos del contrato.
var (
	// ErrInvalidPIN: el PIN no coincide, la persona no trabaja en la sucursal del dispositivo o no tiene PIN. Es el
	// mismo error a propósito: no se revela quién tiene PIN.
	ErrInvalidPIN = errors.New("auth: el PIN no es correcto")
	// ErrPINDisabled: el PIN se deshabilitó por 10 fallidos seguidos; el administrador tiene que poner otro.
	ErrPINDisabled = errors.New("auth: el PIN está deshabilitado")
	// ErrInvalidPairingCode: el código no existe, ya se usó o venció (el mismo error en los tres casos).
	ErrInvalidPairingCode = errors.New("auth: el código de emparejamiento no sirve")
	// ErrNotFound: el dispositivo o la persona no existe en esa sucursal (o es de otra empresa).
	ErrNotFound = errors.New("auth: no existe en esta sucursal")
	// ErrDeviceArchived: el dispositivo se dio de baja y no se puede volver a emparejar.
	ErrDeviceArchived = errors.New("auth: el dispositivo está dado de baja")
)

// PINLockedError dice que el PIN de la persona está bloqueado por intentos y cuánto falta.
type PINLockedError struct{ RetryAfter time.Duration }

// Error cumple la interfaz error.
func (e *PINLockedError) Error() string {
	return fmt.Sprintf("auth: PIN bloqueado; espera %s", e.RetryAfter.Round(time.Second))
}

// DevicePausedError dice que el dispositivo no acepta PIN por demasiados fallidos (de cualquier persona).
type DevicePausedError struct{ RetryAfter time.Duration }

// Error cumple la interfaz error.
func (e *DevicePausedError) Error() string {
	return fmt.Sprintf("auth: dispositivo pausado; espera %s", e.RetryAfter.Round(time.Second))
}

// pinFormat son de 4 a 6 dígitos (CU-023).
var pinFormat = regexp.MustCompile(`^[0-9]{4,6}$`)

// commonPINs son PIN que se adivinan primero aunque no sean una secuencia ni un dígito repetido.
var commonPINs = map[string]bool{"1212": true, "2580": true, "0852": true, "1004": true, "6969": true, "1122": true,
	"2000": true, "1313": true, "4545": true, "5683": true, "121212": true, "112233": true, "159753": true}

// ValidateNewPIN revisa un PIN nuevo: 4 a 6 dígitos (PIN_INVALID_FORMAT) y no trivial (PIN_TOO_SIMPLE): ni un dígito
// repetido (0000), ni una secuencia hacia arriba o hacia abajo (1234, 9876), ni uno de la lista común. field es la
// ruta del campo en la petición, para el error. Devuelve nil si sirve.
func ValidateNewPIN(field, pin string) *FieldError {
	if !pinFormat.MatchString(pin) {
		return &FieldError{field, "PIN_INVALID_FORMAT", "El PIN tiene que tener de 4 a 6 dígitos, solo números."}
	}
	if isTrivialPIN(pin) {
		return &FieldError{field, "PIN_TOO_SIMPLE", "Ese PIN es muy fácil de adivinar. Elige otro que no sea una secuencia ni un número repetido."}
	}
	return nil
}

// isTrivialPIN dice si el PIN es un dígito repetido, una secuencia de +1 o −1 en cada dígito, o uno común.
func isTrivialPIN(pin string) bool {
	if commonPINs[pin] || strings.Trim(pin, pin[:1]) == "" {
		return true
	}
	up, down := true, true
	for i := 1; i < len(pin); i++ {
		// Restar dos bytes de dígitos ASCII da la diferencia entre los dígitos: '5' - '4' = 1.
		d := int(pin[i]) - int(pin[i-1])
		up = up && d == 1
		down = down && d == -1
	}
	return up || down
}

// crockford es el alfabeto Crockford base32: sin I, L, O ni U, para que no se confundan al dictarlo o escribirlo.
const crockford = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

// NewPairingCode crea un código de emparejamiento de 8 caracteres (40 bits al azar) y lo devuelve como se muestra
// («K7QX-3M9P») y su huella (para guardarla). El servidor nunca guarda el código.
func NewPairingCode() (display, hash string) {
	b := make([]byte, 5) // 5 bytes = 40 bits = 8 caracteres de base32.
	_, _ = rand.Read(b)  // Nunca devuelve error (documentado desde Go 1.24); ver Hasher.Hash.
	var sb strings.Builder
	// Se toman los 40 bits de 5 en 5: cada grupo de 5 bits es un número de 0 a 31, un carácter del alfabeto.
	bits := uint64(b[0])<<32 | uint64(b[1])<<24 | uint64(b[2])<<16 | uint64(b[3])<<8 | uint64(b[4])
	for i := 7; i >= 0; i-- {
		sb.WriteByte(crockford[(bits>>(5*uint(i)))&31])
	}
	code := sb.String()
	return code[:4] + "-" + code[4:], hashPairingCode(code)
}

// NormalizePairingCode convierte lo que escribió la persona a la forma guardada: mayúsculas, sin guion ni espacios, y
// O → 0, I y L → 1 (Crockford). Devuelve false si no son 8 caracteres del alfabeto.
func NormalizePairingCode(input string) (string, bool) {
	r := strings.NewReplacer("-", "", " ", "", "O", "0", "I", "1", "L", "1")
	code := r.Replace(strings.ToUpper(strings.TrimSpace(input)))
	if len(code) != 8 || strings.Trim(code, crockford) != "" {
		return "", false
	}
	return code, true
}

// hashPairingCode es la huella SHA-256 (hexadecimal) del código normalizado.
func hashPairingCode(normalized string) string {
	sum := sha256.Sum256([]byte(normalized))
	return hex.EncodeToString(sum[:])
}
