package auth

import "time" // Duraciones de las sesiones y los bloqueos.

// Policy son las duraciones y los límites de la autenticación (ADR-0026 §1 y §9).
//
// Son valores de fábrica: P-035 los confirma con la operación real, y más adelante serán configurables por empresa.
// Están en un struct (y no en constantes sueltas) para que las pruebas usen otros sin cambiar el código.
type Policy struct {
	// PasswordIdle es el tiempo sin uso tras el cual vence una sesión con contraseña (NIST AAL2: ≤ 1 h).
	PasswordIdle time.Duration
	// PasswordAbsolute es la vida máxima de una sesión con contraseña: un día de operación.
	PasswordAbsolute time.Duration
	// TouchEvery es cada cuánto, como mucho, se registra el uso de una sesión: no se escribe en cada petición.
	TouchEvery time.Duration
	// LockAfter es cuántos fallidos seguidos de un correo activan el bloqueo.
	LockAfter int
	// LockFirst es el primer bloqueo; cada fallido más lo duplica, hasta LockMax.
	LockFirst time.Duration
	// LockMax es el bloqueo más largo. No hay bloqueo permanente: dejaría a un atacante bloquear al dueño.
	LockMax time.Duration
}

// DefaultPolicy son los valores del ADR-0026: contraseña 1 h sin uso y 12 h en total; bloqueo a los 5 fallidos
// de 1 minuto, duplicándose hasta 15.
var DefaultPolicy = Policy{
	PasswordIdle:     time.Hour,
	PasswordAbsolute: 12 * time.Hour,
	TouchEvery:       time.Minute,
	LockAfter:        5,
	LockFirst:        time.Minute,
	LockMax:          15 * time.Minute,
}

// lockFor dice cuánto bloquear después de failed fallidos seguidos; 0 si todavía no toca.
//
// Con los valores de fábrica: 5 → 1 min, 6 → 2, 7 → 4, 8 → 8, 9 o más → 15.
func (p Policy) lockFor(failed int) time.Duration {
	if failed < p.LockAfter {
		return 0
	}
	d := p.LockFirst
	// Se duplica una vez por cada fallido después del primero que bloquea, sin pasarse del máximo (el ciclo para
	// en cuanto llega, así que no hay desbordamiento aunque failed sea enorme).
	for i := p.LockAfter; i < failed && d < p.LockMax; i++ {
		d *= 2
	}
	return min(d, p.LockMax) // min es una función de Go (desde 1.21) que da el menor de sus argumentos.
}
