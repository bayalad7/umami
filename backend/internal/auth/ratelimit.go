package auth

import (
	"context"   // Detener la limpieza al apagar el servidor.
	"net/netip" // La IP como llave del mapa (netip.Addr se puede comparar con ==).
	"sync"      // sync.Mutex: un candado para el mapa compartido.
	"time"      // Ventanas y esperas.
)

// IPLimiter cuenta las peticiones de cada IP en una ventana fija y rechaza las que pasan del límite
// (ADR-0026 §9: 30 por minuto en las rutas de autenticación).
//
// Cómo funciona: un mapa de IP a {inicio de su ventana, cuántas lleva}. Al llegar una petición, si la ventana de
// esa IP ya pasó, empieza otra; si no, suma una. Muchas goroutines (una por petición) usan el mismo mapa a la
// vez, así que un sync.Mutex lo protege: Lock antes de leer o escribir y Unlock al terminar. Run borra cada tanto
// las ventanas viejas para que el mapa no crezca sin fin.
//
// Por qué en memoria: es un solo servidor (ADR-0002) y el límite por IP solo frena ráfagas; el límite que importa
// (por correo) vive en la base y sobrevive a un reinicio.
type IPLimiter struct {
	limit  int
	window time.Duration
	now    func() time.Time

	mu     sync.Mutex // Protege counts. El valor cero de un Mutex ya sirve: no hay que crearlo.
	counts map[netip.Addr]ipWindow
}

// ipWindow es la ventana actual de una IP.
type ipWindow struct {
	start time.Time
	count int
}

// NewIPLimiter crea un limitador de limit peticiones por ventana.
func NewIPLimiter(limit int, window time.Duration, now func() time.Time) *IPLimiter {
	return &IPLimiter{limit: limit, window: window, now: now, counts: map[netip.Addr]ipWindow{}}
}

// Allow dice si esa IP puede hacer otra petición; si no, cuánto falta para que empiece su siguiente ventana.
// Una IP inválida (no se pudo leer) comparte una sola cuenta: se limita igual.
func (l *IPLimiter) Allow(ip netip.Addr) (bool, time.Duration) {
	now := l.now()
	l.mu.Lock()
	defer l.mu.Unlock() // Unlock corre al salir, pase lo que pase.
	w := l.counts[ip]   // Si la IP no está, w es el valor cero: start vacío y count 0.
	if now.Sub(w.start) >= l.window {
		w = ipWindow{start: now}
	}
	if w.count >= l.limit {
		return false, w.start.Add(l.window).Sub(now)
	}
	w.count++
	l.counts[ip] = w
	return true, 0
}

// Run borra las ventanas vencidas cada window hasta que ctx se cancele (al apagar el servidor). Se llama en su
// propia goroutine: `go limiter.Run(ctx)`.
func (l *IPLimiter) Run(ctx context.Context) {
	ticker := time.NewTicker(l.window) // Manda la hora por ticker.C cada window.
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return // El servidor se apaga: la goroutine termina y no queda colgada.
		case <-ticker.C:
			l.sweep()
		}
	}
}

// sweep borra las ventanas que ya terminaron.
func (l *IPLimiter) sweep() {
	now := l.now()
	l.mu.Lock()
	defer l.mu.Unlock()
	for ip, w := range l.counts {
		if now.Sub(w.start) >= l.window {
			delete(l.counts, ip) // Borrar del mapa mientras se recorre está permitido en Go.
		}
	}
}
