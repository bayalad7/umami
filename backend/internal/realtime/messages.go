package realtime

import (
	"bytes"         // Leer el mensaje de la app.
	"encoding/json" // Los mensajes viajan en JSON.
	"errors"        // Un error con nombre.
	"io"            // io.EOF.
	"time"          // La hora de cada mensaje.

	"uuid" // Ids.

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/events"
)

// Los mensajes del WebSocket, tal como los describe contracts/asyncapi.yaml.

type helloMessage struct {
	Type             string    `json:"type"` // hello
	ConnectionID     uuid.UUID `json:"connection_id"`
	ServerTime       time.Time `json:"server_time"`
	HeadSeq          *int64    `json:"head_seq"` // nil para un cliente: no ve el número de la empresa.
	HeartbeatSeconds int       `json:"heartbeat_seconds"`
}

type heartbeatMessage struct {
	Type       string    `json:"type"` // heartbeat
	ServerTime time.Time `json:"server_time"`
	HeadSeq    *int64    `json:"head_seq"`
}

type subscribedMessage struct {
	Type     string            `json:"type"` // subscribed
	Channels []string          `json:"channels"`
	Rejected []rejectedChannel `json:"rejected"`
}

// rejectedChannel es un canal que no se dio, y por qué (un ErrorCode del contrato).
type rejectedChannel struct {
	Channel string `json:"channel"`
	Code    string `json:"code"`
}

// Los motivos para no dar un canal.
const (
	codeForbidden        = "FORBIDDEN"
	codeValidationFailed = "VALIDATION_FAILED"
)

type resyncMessage struct {
	Type    string `json:"type"`   // resync_required
	Reason  string `json:"reason"` // gap_too_large
	HeadSeq int64  `json:"head_seq"`
}

type sessionEndedMessage struct {
	Type   string `json:"type"` // session_ended
	Reason string `json:"reason"`
}

// eventMessage es un evento para el personal (EventEnvelope del contrato).
type eventMessage struct {
	ID            uuid.UUID        `json:"id"`
	Type          events.Type      `json:"type"`
	Seq           int64            `json:"seq"`
	BranchID      *uuid.UUID       `json:"branch_id"`
	OccurredAt    time.Time        `json:"occurred_at"`
	ActorID       *uuid.UUID       `json:"actor_id"`
	AggregateType events.Aggregate `json:"aggregate_type"`
	AggregateID   uuid.UUID        `json:"aggregate_id"`
	Version       int              `json:"version"`
	Replayed      bool             `json:"replayed,omitempty"` // Solo aparece si es true.
	Data          json.RawMessage  `json:"data"`
}

func toEventMessage(e events.Stored, replayed bool) eventMessage {
	return eventMessage{ID: e.ID, Type: e.Type, Seq: e.Seq, BranchID: e.BranchID, OccurredAt: e.OccurredAt, ActorID: e.ActorID,
		AggregateType: e.Aggregate, AggregateID: e.AggregateID, Version: e.Version, Replayed: replayed, Data: e.Data}
}

// trackingMessage es lo que recibe un cliente: que su pedido cambió. Sin el número de la empresa ni ids internos.
type trackingMessage struct {
	ID         uuid.UUID    `json:"id"`
	Type       string       `json:"type"` // tracking.updated
	OccurredAt time.Time    `json:"occurred_at"`
	Version    int          `json:"version"`
	Data       trackingData `json:"data"`
}

type trackingData struct {
	Status   string `json:"status"`
	Revision int    `json:"revision"`
}

// subscribeMessage es lo único que manda la app.
type subscribeMessage struct {
	Type     string   `json:"type"`
	Channels []string `json:"channels"`
	// SinceSeq es el último número que la app conoce; nil si no pide lo perdido.
	SinceSeq *int64 `json:"since_seq"`
}

// maxChannels es cuántos canales caben en una suscripción (maxItems del contrato).
const maxChannels = 50

// errBadMessage: la app mandó algo que no es del contrato.
var errBadMessage = errors.New("realtime: el mensaje no es del contrato")

// parseSubscribe lee un mensaje de la app. Un campo que no se conoce también es un error: es más fácil encontrar un error de
// ortografía en la app que explicar por qué no reanuda.
func parseSubscribe(raw []byte) (subscribeMessage, error) {
	var m subscribeMessage
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil || m.Type != "subscribe" || len(m.Channels) == 0 || len(m.Channels) > maxChannels ||
		(m.SinceSeq != nil && *m.SinceSeq < 0) {
		return subscribeMessage{}, errBadMessage
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return subscribeMessage{}, errBadMessage // Venía algo más después del mensaje.
	}
	return m, nil
}

// endReason traduce por qué se cerró una sesión a los motivos del contrato, que son menos: a la pantalla le basta saber si
// salió ella, si la sacaron de todos lados, si venció, o si perdió el dispositivo o el acceso.
func endReason(r auth.RevokeReason) string {
	switch r {
	case auth.ReasonLoggedOutEverywhere, auth.ReasonPasswordChanged:
		return "logged_out_everywhere"
	case auth.ReasonDeviceRevoked:
		return "device_revoked"
	case auth.ReasonAccessRemoved:
		return "access_removed"
	case "":
		return "expired" // Nadie la cerró: venció.
	default: // Salió, entró otra persona, cambió de empresa o de PIN: en todos hay una sesión nueva o ninguna.
		return "logged_out"
	}
}
