// Package authtest tiene ayudas para probar la autenticación sin PostgreSQL: un repositorio en memoria, un reloj
// que se adelanta a mano y parámetros de argon2id baratos.
//
// Solo lo importan las pruebas (de auth y de httpapi). La versión de verdad, contra PostgreSQL, se prueba en
// internal/store/auth_test.go con las mismas reglas.
package authtest

import (
	"context" // Firma de auth.Repository.
	"slices"  // Ordenar y copiar listas.
	"strings" // Correos sin importar mayúsculas.
	"sync"    // Candado: las pruebas de httpapi pueden llamar desde varias goroutines.
	"time"    // Instantes.

	"uuid" // Ids.

	"github.com/bayalad7/umami/backend/internal/auth"
)

// CheapParams son parámetros de argon2id baratos (64 KiB, 1 pasada): las pruebas corren en milisegundos. Nunca
// se usan fuera de las pruebas.
var CheapParams = auth.PasswordParams{Memory: 64, Time: 1, Threads: 1, SaltLen: 16, KeyLen: 32}

// Clock es un reloj de prueba: empieza en una hora fija y avanza solo cuando la prueba llama Advance.
type Clock struct {
	mu sync.Mutex
	t  time.Time
}

// NewClock crea un reloj en esa hora.
func NewClock(t time.Time) *Clock { return &Clock{t: t} }

// Now es la hora actual del reloj; se pasa como `clock.Now` donde se espera un func() time.Time.
func (c *Clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

// Advance adelanta el reloj.
func (c *Clock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

// Person es una persona del repositorio en memoria.
type Person struct {
	ID           uuid.UUID
	Name         string
	Email        string // "" = solo entra con PIN.
	PasswordHash string // "" = sin contraseña.
	Archived     bool
	// Companies son las empresas donde tiene asignación activa, en orden.
	Companies []auth.CompanyRef
	// Branches son sus sucursales por empresa.
	Branches map[uuid.UUID][]auth.SessionBranch
}

// Memory cumple auth.Repository y auth.BranchSource en memoria, con las mismas reglas que las funciones de
// PostgreSQL (correo sin importar mayúsculas, personas archivadas invisibles, sesiones que no se borran).
type Memory struct {
	mu       sync.Mutex
	people   map[uuid.UUID]*Person
	sessions map[string]*auth.StoredSession // Por huella del token.
	attempts map[string]auth.LoginState
	// Events es el registro de accesos, en orden.
	Events []auth.Event
}

// Esto falla al compilar si Memory deja de cumplir las interfaces.
var (
	_ auth.Repository   = (*Memory)(nil)
	_ auth.BranchSource = (*Memory)(nil)
)

// NewMemory crea un repositorio vacío.
func NewMemory() *Memory {
	return &Memory{
		people:   map[uuid.UUID]*Person{},
		sessions: map[string]*auth.StoredSession{},
		attempts: map[string]auth.LoginState{},
	}
}

// AddPerson agrega una persona (se guarda un puntero: la prueba puede cambiarla después, por ejemplo archivarla).
func (m *Memory) AddPerson(p *Person) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.people[p.ID] = p
}

// SessionCount cuenta las sesiones abiertas de una persona.
func (m *Memory) SessionCount(userID uuid.UUID) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, s := range m.sessions {
		if s.UserID == userID && s.RevokedAt == nil {
			n++
		}
	}
	return n
}

// EventKinds devuelve los tipos de evento registrados, en orden.
func (m *Memory) EventKinds() []auth.EventKind {
	m.mu.Lock()
	defer m.mu.Unlock()
	kinds := make([]auth.EventKind, 0, len(m.Events))
	for _, e := range m.Events {
		kinds = append(kinds, e.Kind)
	}
	return kinds
}

// active devuelve la persona si existe y no está archivada. Se llama con el candado tomado.
func (m *Memory) active(id uuid.UUID) (*Person, bool) {
	p, ok := m.people[id]
	return p, ok && !p.Archived
}

// byEmail busca a la persona activa con ese correo. Se llama con el candado tomado.
func (m *Memory) byEmail(email string) (*Person, bool) {
	for _, p := range m.people {
		if p.Email != "" && strings.EqualFold(p.Email, email) && !p.Archived {
			return p, true
		}
	}
	return nil, false
}

// FindLogin cumple auth.Repository.
func (m *Memory) FindLogin(_ context.Context, email string) (auth.LoginRecord, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.byEmail(email)
	if !ok || p.PasswordHash == "" {
		return auth.LoginRecord{}, false, nil
	}
	return auth.LoginRecord{UserID: p.ID, PasswordHash: p.PasswordHash}, true, nil
}

// UserInfo cumple auth.Repository.
func (m *Memory) UserInfo(_ context.Context, userID uuid.UUID) (auth.UserInfo, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.active(userID)
	if !ok {
		return auth.UserInfo{}, false, nil
	}
	info := auth.UserInfo{ID: p.ID, Name: p.Name}
	if p.Email != "" {
		email := p.Email
		info.Email = &email
	}
	return info, true, nil
}

// UserCompanies cumple auth.Repository.
func (m *Memory) UserCompanies(_ context.Context, userID uuid.UUID) ([]auth.CompanyRef, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.people[userID]
	if !ok {
		return []auth.CompanyRef{}, nil
	}
	return slices.Clone(p.Companies), nil // Una copia: quien la reciba no cambia la de la persona.
}

// SessionBranches cumple auth.BranchSource.
func (m *Memory) SessionBranches(_ context.Context, companyID, userID uuid.UUID) ([]auth.SessionBranch, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.active(userID)
	if !ok {
		return []auth.SessionBranch{}, nil
	}
	return slices.Clone(p.Branches[companyID]), nil
}

// CreateSession cumple auth.Repository.
func (m *Memory) CreateSession(_ context.Context, n auth.NewSession) (uuid.UUID, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	id := uuid.NewV7()
	m.sessions[n.TokenHash] = &auth.StoredSession{
		ID: id, Kind: n.Kind, UserID: n.UserID, CompanyID: n.CompanyID, CreatedAt: n.Now, LastUsedAt: n.Now,
		IdleTimeout: n.IdleTimeout, ExpiresAt: n.ExpiresAt,
	}
	return id, nil
}

// SessionByToken cumple auth.Repository.
func (m *Memory) SessionByToken(_ context.Context, tokenHash string) (auth.StoredSession, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.sessions[tokenHash]
	if !ok {
		return auth.StoredSession{}, false, nil
	}
	out := *s // Una copia del struct.
	p := m.people[s.UserID]
	out.UserArchived = p == nil || p.Archived
	return out, true, nil
}

// find busca una sesión por su id. Se llama con el candado tomado.
func (m *Memory) find(id uuid.UUID) *auth.StoredSession {
	for _, s := range m.sessions {
		if s.ID == id {
			return s
		}
	}
	return nil
}

// TouchSession cumple auth.Repository.
func (m *Memory) TouchSession(_ context.Context, sessionID uuid.UUID, now time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s := m.find(sessionID); s != nil && s.RevokedAt == nil && s.LastUsedAt.Before(now) {
		s.LastUsedAt = now
	}
	return nil
}

// RevokeSession cumple auth.Repository.
func (m *Memory) RevokeSession(_ context.Context, sessionID uuid.UUID, _ auth.RevokeReason, now time.Time) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := m.find(sessionID)
	if s == nil || s.RevokedAt != nil {
		return false, nil
	}
	s.RevokedAt = &now
	return true, nil
}

// RevokeUserSessions cumple auth.Repository.
func (m *Memory) RevokeUserSessions(_ context.Context, userID uuid.UUID, _ auth.RevokeReason, except *uuid.UUID, now time.Time) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, s := range m.sessions {
		if s.UserID == userID && s.RevokedAt == nil && (except == nil || s.ID != *except) {
			s.RevokedAt = &now
			n++
		}
	}
	return n, nil
}

// LoginState cumple auth.Repository.
func (m *Memory) LoginState(_ context.Context, emailHash string) (auth.LoginState, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.attempts[emailHash], nil
}

// RecordLoginFailure cumple auth.Repository.
func (m *Memory) RecordLoginFailure(_ context.Context, emailHash string, _ time.Time) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.attempts[emailHash]
	st.FailedCount++
	m.attempts[emailHash] = st
	return st.FailedCount, nil
}

// LockLogin cumple auth.Repository.
func (m *Memory) LockLogin(_ context.Context, emailHash string, until, _ time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.attempts[emailHash]
	st.LockedUntil = &until
	m.attempts[emailHash] = st
	return nil
}

// ResetLoginFailures cumple auth.Repository.
func (m *Memory) ResetLoginFailures(_ context.Context, emailHash string, _ time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.attempts, emailHash)
	return nil
}

// PasswordHash cumple auth.Repository.
func (m *Memory) PasswordHash(_ context.Context, userID uuid.UUID) (string, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.active(userID)
	if !ok || p.PasswordHash == "" {
		return "", false, nil
	}
	return p.PasswordHash, true, nil
}

// SetPassword cumple auth.Repository.
func (m *Memory) SetPassword(_ context.Context, userID uuid.UUID, hash string, _ time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if p, ok := m.people[userID]; ok {
		p.PasswordHash = hash
	}
	return nil
}

// UserIDByEmail cumple auth.Repository.
func (m *Memory) UserIDByEmail(_ context.Context, email string) (uuid.UUID, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.byEmail(email)
	if !ok {
		return uuid.UUID{}, false, nil
	}
	return p.ID, true, nil
}

// RecordEvent cumple auth.Repository.
func (m *Memory) RecordEvent(_ context.Context, e auth.Event) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Events = append(m.Events, e)
	return nil
}
