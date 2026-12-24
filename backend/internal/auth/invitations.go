package auth

import (
	"context" // Cancelación de cada operación.
	"errors"  // Errores con nombre y errors.Is.
	"strings" // Revisar el correo y compararlo sin importar mayúsculas.
	"time"    // Instantes.

	"uuid" // Ids.

	"github.com/bayalad7/umami/backend/internal/text" // Limpiar y revisar los nombres que escribe una persona.
)

// Los errores de las invitaciones. httpapi los traduce a los códigos del contrato.
var (
	// ErrInvitationNotFound: el enlace no existe, ya se usó, venció, se reemplazó por otro, o su empresa o sucursal se
	// dieron de baja. Son el mismo error a propósito: quien tiene un enlace viejo no aprende nada de él.
	ErrInvitationNotFound = errors.New("auth: la invitación no existe o ya no sirve")
	// ErrInvitationForAnotherAccount: se quiso aceptar con una sesión que no es la del correo de la invitación (o con
	// una sesión de PIN, que no tiene correo).
	ErrInvitationForAnotherAccount = errors.New("auth: la invitación es para otro correo")
	// ErrEmailInUse lo devuelve el repositorio cuando se quiere crear una cuenta con un correo que ya tiene una. El
	// servicio lo convierte en ErrInvalidCredentials (ADR-0026 §4: igual que un inicio de sesión fallido).
	ErrEmailInUse = errors.New("auth: ya hay una cuenta con ese correo")
)

// NewInvitation son los datos de una invitación por guardar. El token NO va aquí: solo su huella.
type NewInvitation struct {
	CompanyID     uuid.UUID
	BranchID      uuid.UUID
	Email         string
	Name          string
	Roles         []string // Claves de identity.Role; httpapi ya revisó que sean válidas y sin repetir.
	CanTakeOrders bool
	TokenHash     string
	InvitedBy     uuid.UUID
	ExpiresAt     time.Time
	Now           time.Time
}

// StoredInvitation es una invitación como está guardada, con lo que ve quien abre el enlace. Usable decide si
// todavía sirve.
type StoredInvitation struct {
	ID              uuid.UUID
	CompanyID       uuid.UUID
	CompanyName     string
	CompanyArchived bool
	BranchID        uuid.UUID
	BranchName      string
	BranchArchived  bool
	Email           string
	Name            string
	Roles           []string
	CanTakeOrders   bool
	InvitedBy       uuid.UUID
	InvitedByName   string
	ExpiresAt       time.Time
	AcceptedAt      *time.Time
	SupersededAt    *time.Time
}

// Usable dice si la invitación todavía se puede aceptar en el instante now: sin aceptar, sin reemplazar, sin vencer y
// con su empresa y su sucursal activas.
func (i StoredInvitation) Usable(now time.Time) bool {
	return i.AcceptedAt == nil && i.SupersededAt == nil && now.Before(i.ExpiresAt) && !i.CompanyArchived && !i.BranchArchived
}

// NewInvitedUser es la cuenta que se crea al aceptar sin tener una: nombre, el correo de la invitación y el hash de
// su contraseña.
type NewInvitedUser struct {
	Name         string
	Email        string
	PasswordHash string
}

// InvitationAcceptance es aceptar una invitación: quién la acepta y, si no tenía cuenta, la que se crea.
type InvitationAcceptance struct {
	Invitation StoredInvitation
	// UserID es la persona que acepta: la de la sesión, o el id nuevo (lo genera Go) de la cuenta que se crea.
	UserID uuid.UUID
	// NewUser es la cuenta por crear; nil si la persona ya tenía una (aceptó con su sesión).
	NewUser *NewInvitedUser
	Now     time.Time
}

// InvitationRepository es lo que las invitaciones necesitan guardar y leer. *store.Store la cumple: encontrar la
// empresa por la huella del token va por auth.invitation_company (migración 00012) y todo lo demás con la empresa
// declarada (InCompany). Sus pruebas corren contra PostgreSQL.
type InvitationRepository interface {
	// CreateInvitation reemplaza las pendientes al mismo correo en la sucursal y guarda la nueva, en una
	// transacción; devuelve su id. Dos a la vez al mismo correo se forman en fila: solo la última queda pendiente.
	CreateInvitation(ctx context.Context, n NewInvitation) (uuid.UUID, error)
	// InvitationByToken busca la invitación por la huella de su token (sirva o no); found es false si no existe.
	InvitationByToken(ctx context.Context, tokenHash string) (inv StoredInvitation, found bool, err error)
	// AcceptInvitation, en una transacción de la empresa de la invitación: crea la cuenta (si NewUser no es nil) con
	// su contraseña, crea o reactiva la asignación con los roles exactos de la invitación y la marca aceptada.
	// Devuelve ErrEmailInUse si la cuenta nueva choca con un correo que ya existe, y ErrInvitationNotFound si la
	// invitación dejó de estar pendiente (otra aceptación ganó). Si falla, no queda nada.
	AcceptInvitation(ctx context.Context, a InvitationAcceptance) error
}

// Invitation es una invitación recién creada: su id, el token (se entrega una sola vez) y hasta cuándo sirve.
type Invitation struct {
	ID        uuid.UUID
	Token     string
	ExpiresAt time.Time
}

// InvitationService son las invitaciones por correo (CU-040, ADR-0026 §4): crearlas, verlas y aceptarlas.
//
// Usa el Service de contraseñas para lo que comparten (emitir sesiones, el hasher, el reloj, la política, la persona de
// una sesión y el registro de accesos) y un InvitationRepository para lo suyo.
type InvitationService struct {
	svc  *Service
	repo InvitationRepository
}

// NewInvitationService crea el servicio de invitaciones sobre el de contraseñas.
func NewInvitationService(svc *Service, repo InvitationRepository) *InvitationService {
	return &InvitationService{svc: svc, repo: repo}
}

// validEmail hace la revisión mínima de un correo (la misma que el CHECK de users.email e invitations.email, más el
// largo del contrato): de 3 a 254 bytes, una sola @ con algo antes y después, sin espacios de ningún tipo ni caracteres
// de control (isSpaceOrControl, en names.go: el CHECK también los rechaza, y ahí ya sería un error 500). Que el correo exista lo
// sabrá la persona cuando reciba el enlace.
func validEmail(email string) bool {
	local, domain, ok := strings.Cut(email, "@") // Cut parte el texto en la primera @ y dice si la había.
	return ok && len(email) <= 254 && local != "" && domain != "" && !strings.Contains(domain, "@") &&
		!strings.ContainsFunc(email, isSpaceOrControl)
}

// Create crea una invitación a la sucursal y devuelve su token, que se entrega una sola vez. Que actor tenga el
// permiso Invite en esa sucursal, y que los roles sean válidos, lo revisa httpapi antes.
//
// La respuesta no depende de si el correo ya tiene cuenta: ni siquiera se busca (ADR-0026 §4). Si había invitaciones
// pendientes al mismo correo en la sucursal, se reemplazan: solo sirve el enlace nuevo.
func (s *InvitationService) Create(ctx context.Context, actor Principal, branchID uuid.UUID, email, name string, roles []string, canTakeOrders bool, req RequestInfo) (Invitation, error) {
	email = strings.TrimSpace(email)
	var fields []FieldError
	if !validEmail(email) {
		fields = append(fields, FieldError{"/email", "VALIDATION_FAILED", "Escribe un correo válido («nombre@dominio.mx»)."})
	}
	name, ok := text.CleanName(name, 120) // Sin espacios en las orillas ni caracteres de control (internal/text).
	if !ok {
		fields = append(fields, FieldError{"/name", "VALIDATION_FAILED", "Escribe el nombre (1 a 120 caracteres)."})
	}
	if len(fields) > 0 {
		return Invitation{}, &ValidationError{Fields: fields}
	}
	now := s.svc.now()
	token, hash := NewToken(PrefixInvitation)
	expires := now.Add(s.svc.policy.InvitationTTL)
	id, err := s.repo.CreateInvitation(ctx, NewInvitation{CompanyID: *actor.CompanyID, BranchID: branchID, Email: email,
		Name: name, Roles: roles, CanTakeOrders: canTakeOrders, TokenHash: hash, InvitedBy: actor.UserID, ExpiresAt: expires, Now: now})
	if err != nil {
		return Invitation{}, err
	}
	s.svc.record(ctx, Event{Kind: EventInvitationCreated, UserID: &actor.UserID, CompanyID: actor.CompanyID, IP: req.IP,
		UserAgent: req.UserAgent, Now: now})
	return Invitation{ID: id, Token: token, ExpiresAt: expires}, nil
}

// Preview devuelve la invitación de ese token si todavía sirve; si no, ErrInvitationNotFound. Revisa el formato del
// token sin tocar la base.
func (s *InvitationService) Preview(ctx context.Context, token string) (StoredInvitation, error) {
	if !WellFormed(PrefixInvitation, token) {
		return StoredInvitation{}, ErrInvitationNotFound
	}
	inv, found, err := s.repo.InvitationByToken(ctx, HashToken(token))
	if err != nil {
		return StoredInvitation{}, err
	}
	if !found || !inv.Usable(s.svc.now()) {
		return StoredInvitation{}, ErrInvitationNotFound
	}
	return inv, nil
}

// AcceptWithSession acepta la invitación con la sesión de la cuenta que ya existe (CU-040, «Ya tengo cuenta»).
//
// Cómo funciona: la sesión tiene que ser con contraseña y de la persona con el correo de la invitación (sin importar
// mayúsculas); si no, ErrInvitationForAnotherAccount. Crea o reactiva la asignación y emite una sesión nueva, ya en la
// empresa que invitó, con la misma caducidad absoluta que la anterior (como al elegir empresa), y cierra la anterior.
//
// Por qué token nuevo: entrar a otra empresa es cambiar de privilegios (ADR-0026 §1).
func (s *InvitationService) AcceptWithSession(ctx context.Context, p Principal, token string, req RequestInfo) (Issued, error) {
	inv, err := s.Preview(ctx, token)
	if err != nil {
		return Issued{}, err
	}
	if p.Kind != KindPassword {
		return Issued{}, ErrInvitationForAnotherAccount // Una sesión de PIN no tiene correo.
	}
	info, found, err := s.svc.repo.UserInfo(ctx, p.UserID)
	if err != nil {
		return Issued{}, err
	}
	if !found {
		return Issued{}, ErrUnauthenticated // La persona se archivó después de entrar: la sesión ya no sirve.
	}
	// EqualFold compara sin importar mayúsculas (también las de otros alfabetos), como users_email_key.
	if info.Email == nil || !strings.EqualFold(*info.Email, inv.Email) {
		return Issued{}, ErrInvitationForAnotherAccount
	}
	now := s.svc.now()
	if err := s.repo.AcceptInvitation(ctx, InvitationAcceptance{Invitation: inv, UserID: p.UserID, Now: now}); err != nil {
		return Issued{}, err
	}
	issued, err := s.svc.issue(ctx, KindPassword, p.UserID, &inv.CompanyID, p.ExpiresAt, req, now)
	if err != nil {
		return Issued{}, err
	}
	if _, err := s.svc.repo.RevokeSession(ctx, p.SessionID, ReasonCompanyChanged, now); err != nil {
		return Issued{}, err
	}
	s.svc.record(ctx, Event{Kind: EventInvitationAccepted, UserID: &p.UserID, CompanyID: &inv.CompanyID, IP: req.IP,
		UserAgent: req.UserAgent, Now: now})
	return issued, nil
}

// AcceptNewAccount acepta la invitación creando la cuenta (CU-040, «Crear mi contraseña»): nombre, el correo de la
// invitación y una contraseña nueva. Emite una sesión con contraseña ya en la empresa que invitó.
//
// Si el correo ya tiene cuenta responde ErrInvalidCredentials, igual que un inicio de sesión fallido: hay que entrar
// con la contraseña de siempre (ADR-0026 §4). El hash se calcula antes de saberlo, así que las dos respuestas tardan
// lo mismo.
func (s *InvitationService) AcceptNewAccount(ctx context.Context, token, name, password string, req RequestInfo) (Issued, error) {
	var fields []FieldError
	name, ok := text.CleanName(name, 120) // Sin espacios en las orillas ni caracteres de control (internal/text).
	if !ok {
		fields = append(fields, FieldError{"/name", "VALIDATION_FAILED", "Escribe tu nombre (1 a 120 caracteres)."})
	}
	if fe := ValidateNewPassword("/password", password); fe != nil {
		fields = append(fields, *fe)
	}
	if len(fields) > 0 {
		return Issued{}, &ValidationError{Fields: fields}
	}
	inv, err := s.Preview(ctx, token)
	if err != nil {
		return Issued{}, err
	}
	hash, err := s.svc.hasher.Hash(ctx, password)
	if err != nil {
		return Issued{}, err
	}
	now := s.svc.now()
	userID := uuid.NewV7() // El id lo genera Go: la fila no se puede leer hasta tener su asignación (1.1.2).
	err = s.repo.AcceptInvitation(ctx, InvitationAcceptance{Invitation: inv, UserID: userID, Now: now,
		NewUser: &NewInvitedUser{Name: name, Email: inv.Email, PasswordHash: hash}})
	if errors.Is(err, ErrEmailInUse) {
		return Issued{}, ErrInvalidCredentials
	}
	if err != nil {
		return Issued{}, err
	}
	issued, err := s.svc.issue(ctx, KindPassword, userID, &inv.CompanyID, now.Add(s.svc.policy.PasswordAbsolute), req, now)
	if err != nil {
		return Issued{}, err
	}
	s.svc.record(ctx, Event{Kind: EventInvitationAccepted, UserID: &userID, CompanyID: &inv.CompanyID, IP: req.IP,
		UserAgent: req.UserAgent, Now: now})
	return issued, nil
}
