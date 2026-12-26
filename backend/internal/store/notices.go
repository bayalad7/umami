package store

import (
	"context" // Dejar de escuchar.
	"fmt"     // Mensajes con contexto.
	"strings" // Partir el texto del aviso.

	"uuid" // Ids.

	"github.com/bayalad7/umami/backend/internal/events"
)

// Los avisos entre servidores (ADR-0034): un servidor hace un cambio y los demás se enteran por PostgreSQL. LISTEN y NOTIFY
// vienen con la base: no hace falta otro servicio.
//
// Estos son los canales de PostgreSQL por los que viajan. Qué dice cada aviso está en events.Notice.
const (
	eventsChannel   = "umami_events"   // Lo que manda NotifyEvents (queries/events.sql).
	sessionsChannel = "umami_sessions" // Lo que mandan las funciones que cierran sesiones.
)

// sessionNotice, userNotice y deviceNotice son los textos de los avisos de sesiones: «session:<id>».
func sessionNotice(id uuid.UUID) string { return string(events.NoticeSession) + ":" + id.String() }
func userNotice(id uuid.UUID) string    { return string(events.NoticeUser) + ":" + id.String() }
func deviceNotice(id uuid.UUID) string  { return string(events.NoticeDevice) + ":" + id.String() }

// parseNotice lee un aviso. Los de eventos son «<empresa>:<último número>»; el número no se usa: se lee desde el último que
// ya se tiene.
func parseNotice(channel, payload string) (events.Notice, bool) {
	first, second, _ := strings.Cut(payload, ":")
	kind, id := events.NoticeKind(first), second
	if channel == eventsChannel {
		kind, id = events.NoticeEvents, first
	}
	parsed, err := uuid.Parse(id)
	return events.Notice{Kind: kind, ID: parsed}, err == nil
}

// Listen escucha los avisos hasta que ctx se cancele o se pierda la conexión; entonces devuelve el error. Usa una
// conexión propia todo ese tiempo, además de las del pool: cuenta para el máximo de conexiones de PostgreSQL.
//
// ready se llama cuando ya está escuchando. Quien llama tiene que volver a leer todo en ese momento: lo que pasó mientras
// nadie escuchaba no se avisa después. handle se llama por cada aviso, uno a la vez, y no debe tardar.
func (s *Store) Listen(ctx context.Context, ready func(), handle func(events.Notice)) error {
	conn, err := s.pool.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("store: tomar una conexión para escuchar: %w", err)
	}
	// La conexión no regresa al pool: seguiría suscrita, y juntaría avisos que nadie lee. Hijack la saca de él, y al terminar
	// se cierra.
	raw := conn.Hijack()
	defer raw.Close(context.WithoutCancel(ctx)) //nolint:errcheck // Ya no se va a usar: si falla al cerrarse, no hay nada que hacer.
	for _, channel := range []string{eventsChannel, sessionsChannel} {
		if _, err := raw.Exec(ctx, "LISTEN "+channel); err != nil {
			return fmt.Errorf("store: escuchar %s: %w", channel, err)
		}
	}
	ready()
	for {
		n, err := raw.WaitForNotification(ctx)
		if err != nil {
			return fmt.Errorf("store: esperar un aviso: %w", err)
		}
		if notice, ok := parseNotice(n.Channel, n.Payload); ok {
			handle(notice)
		}
	}
}
