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

	// PINIdle es el tiempo sin uso tras el cual vence una sesión de PIN en tablet, caja o celular: vuelve a la lista
	// del personal. En una pantalla de cocina o barra no vence por inactividad.
	PINIdle time.Duration
	// PINAbsolute es la vida máxima de una sesión de PIN: un turno.
	PINAbsolute time.Duration
	// PINLockAfter es cuántos PIN fallidos seguidos bloquean el PIN; PINLockFirst, el primer bloqueo (se duplica).
	PINLockAfter int
	PINLockFirst time.Duration
	// PINDisableAfter es cuántos fallidos seguidos deshabilitan el PIN hasta que el administrador ponga otro (NIST: ≤ 10).
	PINDisableAfter int
	// DeviceFailureWindow y DeviceMaxFailures: tantos PIN fallidos en esa ventana, sumando a todos, pausan el
	// dispositivo DevicePause (para que no se pruebe el mismo PIN con cada nombre).
	DeviceFailureWindow time.Duration
	DeviceMaxFailures   int
	DevicePause         time.Duration
	// PairingCodeTTL es cuánto dura un código de emparejamiento.
	PairingCodeTTL time.Duration
	// DeviceIdleExpiry es cuánto puede pasar un dispositivo sin conectarse antes de que su token deje de servir.
	DeviceIdleExpiry time.Duration
	// InvitationTTL es cuánto dura el enlace de una invitación por correo (ADR-0026 §4: 7 días).
	InvitationTTL time.Duration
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

	PINIdle:             15 * time.Minute,
	PINAbsolute:         12 * time.Hour,
	PINLockAfter:        5,
	PINLockFirst:        5 * time.Minute,
	PINDisableAfter:     10,
	DeviceFailureWindow: 15 * time.Minute,
	DeviceMaxFailures:   20,
	DevicePause:         5 * time.Minute,
	PairingCodeTTL:      10 * time.Minute,
	DeviceIdleExpiry:    30 * 24 * time.Hour,
	InvitationTTL:       7 * 24 * time.Hour,
}

// pinLockFor dice cuánto bloquear el PIN después de failed fallidos seguidos; 0 si todavía no toca. Con los valores
// de fábrica: 5 → 5 min, 6 → 10, 7 → 20, 8 → 40, 9 → 80. A los 10 ya no se bloquea: se deshabilita.
func (p Policy) pinLockFor(failed int) time.Duration {
	if failed < p.PINLockAfter {
		return 0
	}
	d := p.PINLockFirst
	for i := p.PINLockAfter; i < failed && i < p.PINDisableAfter; i++ {
		d *= 2
	}
	return d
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
