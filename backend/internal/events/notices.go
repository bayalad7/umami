package events

import "uuid" // Ids.

// NoticeKind es de qué trata un aviso entre servidores.
type NoticeKind string

// Los avisos que hay.
const (
	// NoticeEvents: la empresa ID tiene eventos nuevos.
	NoticeEvents NoticeKind = "events"
	// NoticeSession, NoticeUser y NoticeDevice: se cerraron sesiones; hay que revisar la ID, o las de esa persona o ese
	// dispositivo.
	NoticeSession NoticeKind = "session"
	NoticeUser    NoticeKind = "user"
	NoticeDevice  NoticeKind = "device"
)

// Notice es un aviso de que algo cambió, de otro servidor o de este mismo. No lleva los datos, solo qué volver a leer: así no
// importa si llega dos veces, y si se pierde uno basta con leer de todos modos.
type Notice struct {
	Kind NoticeKind
	ID   uuid.UUID
}
