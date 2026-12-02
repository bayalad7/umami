package auth_test

import (
	"bytes"     // Búfer para leer lo que registra el logger.
	"context"   // Firma de PasswordHasher.
	"errors"    // errors.Is y errors.As.
	"log/slog"  // Un logger que escribe en un búfer.
	"net/netip" // La IP de las peticiones.
	"slices"    // slices.Equal.
	"sync"      // Candado del contador.
	"testing"
	"time"

	"uuid"

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/auth/authtest"
)

// password es la contraseña de las personas de prueba.
const password = "mariscos de la costa 2026"

// countingHasher envuelve un Hasher y cuenta cuántas veces se verifica: así se comprueba que un correo
// desconocido también paga el hash de relleno (mismo tiempo de respuesta, ADR-0026 §3) sin medir tiempos.
//
// *auth.Hasher va «incrustado» (sin nombre de campo): countingHasher tiene todos sus métodos, y aquí solo se
// reemplaza Verify.
type countingHasher struct {
	*auth.Hasher
	mu       sync.Mutex
	verifies int
}

// Verify cuenta y llama al Verify del Hasher incrustado.
func (c *countingHasher) Verify(ctx context.Context, pw, encoded string) (bool, bool, error) {
	c.mu.Lock()
	c.verifies++
	c.mu.Unlock()
	return c.Hasher.Verify(ctx, pw, encoded)
}

// fixture son las piezas de una prueba del servicio.
type fixture struct {
	svc    *auth.Service
	repo   *authtest.Memory
	clock  *authtest.Clock
	hasher *countingHasher
	req    auth.RequestInfo
	// Empresas y personas de prueba.
	a, b               auth.CompanyRef
	ana, beto, sinEmpr *authtest.Person
}

// newFixture arma un servicio con un repositorio en memoria:
//   - Ana, administradora en la empresa A (una sola empresa);
//   - Beto, que trabaja en A y en B;
//   - una persona con contraseña pero sin ninguna asignación activa.
func newFixture(t *testing.T) *fixture {
	t.Helper()
	ctx := t.Context()
	f := &fixture{
		repo:   authtest.NewMemory(),
		clock:  authtest.NewClock(time.Date(2026, 12, 2, 19, 40, 0, 0, time.UTC)),
		hasher: &countingHasher{Hasher: auth.NewHasher(authtest.CheapParams, 4)},
		req:    auth.RequestInfo{IP: netip.MustParseAddr("192.0.2.10"), UserAgent: "prueba"},
		a:      auth.CompanyRef{ID: uuid.NewV7(), Name: "Mariscos A"},
		b:      auth.CompanyRef{ID: uuid.NewV7(), Name: "Tacos B"},
	}
	hash, err := f.hasher.Hash(ctx, password)
	if err != nil {
		t.Fatal(err)
	}
	branchA := auth.SessionBranch{ID: uuid.NewV7(), Name: "Matriz", Roles: []string{"ADM"}, CanTakeOrders: true}
	f.ana = &authtest.Person{ID: uuid.NewV7(), Name: "Ana", Email: "ana@ejemplo.mx", PasswordHash: hash,
		Companies: []auth.CompanyRef{f.a}, Branches: map[uuid.UUID][]auth.SessionBranch{f.a.ID: {branchA}}}
	f.beto = &authtest.Person{ID: uuid.NewV7(), Name: "Beto", Email: "beto@ejemplo.mx", PasswordHash: hash,
		Companies: []auth.CompanyRef{f.a, f.b}}
	f.sinEmpr = &authtest.Person{ID: uuid.NewV7(), Name: "Carla", Email: "carla@ejemplo.mx", PasswordHash: hash}
	for _, p := range []*authtest.Person{f.ana, f.beto, f.sinEmpr} {
		f.repo.AddPerson(p)
	}
	f.svc, err = auth.NewService(ctx, f.repo, f.repo, f.hasher, auth.DefaultPolicy, f.clock.Now, nil)
	if err != nil {
		t.Fatal(err)
	}
	f.hasher.verifies = 0 // NewService calcula el hash de relleno; se empieza a contar desde aquí.
	return f
}

// login inicia sesión y falla la prueba si hay error.
func (f *fixture) login(t *testing.T, email string) auth.Issued {
	t.Helper()
	issued, err := f.svc.Login(t.Context(), email, password, f.req)
	if err != nil {
		t.Fatalf("Login(%s): %v", email, err)
	}
	return issued
}

// TestLoginWithOneCompanyIssuesAWorkingSession comprueba el inicio de sesión correcto: la empresa se elige sola,
// el token sirve, caduca a las 12 h con 1 h de inactividad, y queda en el registro.
func TestLoginWithOneCompanyIssuesAWorkingSession(t *testing.T) {
	f := newFixture(t)
	issued := f.login(t, "ANA@ejemplo.mx") // Mayúsculas: el correo no las distingue.

	p := issued.Principal
	if p.UserID != f.ana.ID || p.Kind != auth.KindPassword || p.CompanyID == nil || *p.CompanyID != f.a.ID {
		t.Fatalf("principal = %+v", p)
	}
	now := f.clock.Now()
	if !p.ExpiresAt.Equal(now.Add(12*time.Hour)) || p.IdleExpiresAt == nil || !p.IdleExpiresAt.Equal(now.Add(time.Hour)) {
		t.Errorf("caducidades: absoluta %v, inactividad %v", p.ExpiresAt, p.IdleExpiresAt)
	}
	got, err := f.svc.Authenticate(t.Context(), issued.Token)
	if err != nil || got.SessionID != p.SessionID {
		t.Errorf("Authenticate = %+v, %v", got, err)
	}
	if !slices.Equal(f.repo.EventKinds(), []auth.EventKind{auth.EventLoginSucceeded}) {
		t.Errorf("eventos = %v", f.repo.EventKinds())
	}
}

// TestUnknownEmailAndWrongPasswordLookTheSame comprueba ADR-0026 §3: un correo desconocido y una contraseña mala
// dan el mismo error, y en los dos se calcula argon2id (el desconocido contra el hash de relleno).
func TestUnknownEmailAndWrongPasswordLookTheSame(t *testing.T) {
	cases := []struct {
		name, email, password string
	}{
		{"correo desconocido", "nadie@ejemplo.mx", password},
		{"contraseña mala", "ana@ejemplo.mx", "otra frase cualquiera"},
		{"sin contraseña (solo PIN)", "beto-pin@ejemplo.mx", password},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			f.repo.AddPerson(&authtest.Person{ID: uuid.NewV7(), Name: "Beto PIN", Email: "beto-pin@ejemplo.mx"})
			_, err := f.svc.Login(t.Context(), tc.email, tc.password, f.req)
			if !errors.Is(err, auth.ErrInvalidCredentials) {
				t.Fatalf("error = %v, se esperaba ErrInvalidCredentials", err)
			}
			if f.hasher.verifies != 1 {
				t.Errorf("se calcularon %d hashes; se esperaba 1 en todos los casos", f.hasher.verifies)
			}
			if !slices.Equal(f.repo.EventKinds(), []auth.EventKind{auth.EventLoginFailed}) {
				t.Errorf("eventos = %v", f.repo.EventKinds())
			}
		})
	}
}

// TestPersonWithoutMembershipGetsSessionWithoutCompany comprueba a quien tiene contraseña pero ninguna asignación
// activa: entra, pero sin empresa ni empresas que elegir, así que las rutas de negocio le responderán
// COMPANY_NOT_SELECTED (el superadministrador de la fase 4 entra así).
func TestPersonWithoutMembershipGetsSessionWithoutCompany(t *testing.T) {
	f := newFixture(t)
	issued := f.login(t, "carla@ejemplo.mx")
	if issued.Principal.CompanyID != nil {
		t.Errorf("empresa = %v, se esperaba nil", issued.Principal.CompanyID)
	}
	view, err := f.svc.Session(t.Context(), issued.Principal)
	if err != nil || view.Company != nil || len(view.Companies) != 0 || len(view.Branches) != 0 {
		t.Errorf("vista = %+v, %v", view, err)
	}
}

// TestSeveralCompaniesRequireChoosingAndChoosingIssuesNewToken comprueba a quien trabaja en dos empresas: sale sin
// empresa; elegir una emite un token nuevo y el anterior deja de servir; una empresa ajena no se puede elegir.
func TestSeveralCompaniesRequireChoosingAndChoosingIssuesNewToken(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	first := f.login(t, "beto@ejemplo.mx")
	if first.Principal.CompanyID != nil {
		t.Fatalf("con dos empresas, la sesión salió con empresa %v", first.Principal.CompanyID)
	}
	view, _ := f.svc.Session(ctx, first.Principal)
	if !slices.Equal(view.Companies, []auth.CompanyRef{f.a, f.b}) {
		t.Errorf("empresas para elegir = %+v", view.Companies)
	}

	if _, err := f.svc.SelectCompany(ctx, first.Principal, uuid.NewV7(), f.req); !errors.Is(err, auth.ErrCompanyNotFound) {
		t.Errorf("elegir una empresa ajena: %v, se esperaba ErrCompanyNotFound", err)
	}
	second, err := f.svc.SelectCompany(ctx, first.Principal, f.b.ID, f.req)
	if err != nil {
		t.Fatal(err)
	}
	if second.Token == first.Token || *second.Principal.CompanyID != f.b.ID || !second.Principal.ExpiresAt.Equal(first.Principal.ExpiresAt) {
		t.Errorf("sesión nueva = %+v", second.Principal)
	}
	if _, err := f.svc.Authenticate(ctx, first.Token); !errors.Is(err, auth.ErrUnauthenticated) {
		t.Errorf("el token anterior sigue sirviendo: %v", err)
	}
	if _, err := f.svc.Authenticate(ctx, second.Token); err != nil {
		t.Errorf("el token nuevo no sirve: %v", err)
	}
}

// TestSessionExpiresByIdleAndAbsoluteTime comprueba las caducidades de ADR-0026 §1: una hora sin uso la vence; el
// uso la recorre (registrado como mucho cada minuto); y a las 12 horas vence aunque se use.
func TestSessionExpiresByIdleAndAbsoluteTime(t *testing.T) {
	t.Run("una hora sin uso", func(t *testing.T) {
		f := newFixture(t)
		issued := f.login(t, "ana@ejemplo.mx")
		f.clock.Advance(59 * time.Minute)
		if _, err := f.svc.Authenticate(t.Context(), issued.Token); err != nil {
			t.Fatalf("a los 59 min debía servir: %v", err)
		}
		f.clock.Advance(time.Hour) // Una hora desde el último uso (el de los 59 min).
		if _, err := f.svc.Authenticate(t.Context(), issued.Token); !errors.Is(err, auth.ErrUnauthenticated) {
			t.Errorf("una hora sin uso: %v, se esperaba ErrUnauthenticated", err)
		}
	})
	t.Run("uso dentro del mismo minuto no se registra", func(t *testing.T) {
		f := newFixture(t)
		issued := f.login(t, "ana@ejemplo.mx")
		f.clock.Advance(30 * time.Second)
		p, _ := f.svc.Authenticate(t.Context(), issued.Token)
		// Medio minuto después del inicio, el último uso registrado sigue siendo el del inicio.
		if !p.IdleExpiresAt.Equal(issued.Principal.IdleExpiresAt.Add(0)) {
			t.Errorf("inactividad = %v, se esperaba la del inicio %v", p.IdleExpiresAt, issued.Principal.IdleExpiresAt)
		}
	})
	t.Run("12 horas aunque se use", func(t *testing.T) {
		f := newFixture(t)
		issued := f.login(t, "ana@ejemplo.mx")
		for elapsed := time.Duration(0); elapsed < 12*time.Hour-30*time.Minute; elapsed += 30 * time.Minute {
			f.clock.Advance(30 * time.Minute)
			if _, err := f.svc.Authenticate(t.Context(), issued.Token); err != nil {
				t.Fatalf("a las %v debía servir: %v", elapsed+30*time.Minute, err)
			}
		}
		f.clock.Advance(30 * time.Minute) // Exactamente 12 horas.
		if _, err := f.svc.Authenticate(t.Context(), issued.Token); !errors.Is(err, auth.ErrUnauthenticated) {
			t.Errorf("a las 12 h: %v, se esperaba ErrUnauthenticated", err)
		}
	})
}

// TestBadTokensAreRejected comprueba que un token mal formado, uno inventado y el de una persona archivada no
// sirven.
func TestBadTokensAreRejected(t *testing.T) {
	f := newFixture(t)
	issued := f.login(t, "ana@ejemplo.mx")
	invented, _ := auth.NewToken(auth.PrefixSession)
	for _, token := range []string{"", "basura", invented} {
		if _, err := f.svc.Authenticate(t.Context(), token); !errors.Is(err, auth.ErrUnauthenticated) {
			t.Errorf("Authenticate(%q) = %v", token, err)
		}
	}
	f.ana.Archived = true
	if _, err := f.svc.Authenticate(t.Context(), issued.Token); !errors.Is(err, auth.ErrUnauthenticated) {
		t.Errorf("persona archivada: %v, se esperaba ErrUnauthenticated", err)
	}
	if _, err := f.svc.Login(t.Context(), "ana@ejemplo.mx", password, f.req); !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Errorf("una persona archivada pudo entrar: %v", err)
	}
}

// TestLogoutAndLogoutEverywhere comprueba que cerrar sesión cierra solo esa, y cerrar en todos lados, todas.
func TestLogoutAndLogoutEverywhere(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	one, two, three := f.login(t, "ana@ejemplo.mx"), f.login(t, "ana@ejemplo.mx"), f.login(t, "ana@ejemplo.mx")

	if err := f.svc.Logout(ctx, one.Principal, f.req); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Authenticate(ctx, one.Token); !errors.Is(err, auth.ErrUnauthenticated) {
		t.Errorf("la sesión cerrada sigue sirviendo: %v", err)
	}
	if _, err := f.svc.Authenticate(ctx, two.Token); err != nil {
		t.Errorf("cerrar una cerró otra: %v", err)
	}
	if err := f.svc.LogoutAll(ctx, two.Principal, f.req); err != nil {
		t.Fatal(err)
	}
	if n := f.repo.SessionCount(f.ana.ID); n != 0 {
		t.Errorf("quedaron %d sesiones abiertas después de cerrar en todos lados", n)
	}
	if _, err := f.svc.Authenticate(ctx, three.Token); !errors.Is(err, auth.ErrUnauthenticated) {
		t.Errorf("otra sesión sobrevivió a «cerrar en todos lados»: %v", err)
	}
}

// TestRepeatedFailuresLockTheEmailProgressively comprueba ADR-0026 §9: al quinto fallido el correo se bloquea 1
// minuto (también para la contraseña buena, sin revisarla); al pasar, otro fallido bloquea 2; y un acierto pone
// todo en cero. Un correo que no existe se bloquea igual: el bloqueo no revela si está registrado.
func TestRepeatedFailuresLockTheEmailProgressively(t *testing.T) {
	for _, email := range []string{"ana@ejemplo.mx", "nadie@ejemplo.mx"} {
		t.Run(email, func(t *testing.T) {
			f := newFixture(t)
			ctx := t.Context()
			for i := 0; i < 5; i++ {
				if _, err := f.svc.Login(ctx, email, "frase equivocada", f.req); !errors.Is(err, auth.ErrInvalidCredentials) {
					t.Fatalf("fallido %d: %v", i+1, err)
				}
			}
			verifies := f.hasher.verifies
			_, err := f.svc.Login(ctx, email, password, f.req)
			var locked *auth.LockedError
			// errors.As busca en la cadena de errores uno del tipo *auth.LockedError y lo deja en locked.
			if !errors.As(err, &locked) || locked.RetryAfter != time.Minute {
				t.Fatalf("sexto intento: %v, se esperaba LockedError de 1 min", err)
			}
			if f.hasher.verifies != verifies {
				t.Error("bloqueado, igual se revisó la contraseña")
			}
			f.clock.Advance(time.Minute)
			_, _ = f.svc.Login(ctx, email, "frase equivocada", f.req) // Sexto fallido: bloquea 2 min.
			_, err = f.svc.Login(ctx, email, password, f.req)
			if !errors.As(err, &locked) || locked.RetryAfter != 2*time.Minute {
				t.Fatalf("después del sexto fallido: %v, se esperaba 2 min", err)
			}
			if email != "ana@ejemplo.mx" {
				return
			}
			f.clock.Advance(2 * time.Minute)
			f.login(t, email) // Acierta: el contador vuelve a cero.
			if _, err := f.svc.Login(ctx, email, "frase equivocada", f.req); !errors.Is(err, auth.ErrInvalidCredentials) {
				t.Errorf("después de acertar, un fallido debía ser solo InvalidCredentials: %v", err)
			}
		})
	}
}

// TestChangePasswordKeepsOnlyTheNewSession comprueba ADR-0026 §1 y §2: pide la actual; una nueva inválida da
// errores por campo; al cambiarla cierra todas las demás sesiones (incluida la de la petición) y emite una nueva;
// la contraseña vieja ya no sirve; y no se puede desde una sesión de PIN.
func TestChangePasswordKeepsOnlyTheNewSession(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	current, other := f.login(t, "ana@ejemplo.mx"), f.login(t, "ana@ejemplo.mx")
	const next = "camarones al mojo de ajo 2026"

	if _, err := f.svc.ChangePassword(ctx, current.Principal, "frase equivocada", next, f.req); !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Errorf("contraseña actual mala: %v", err)
	}
	var verr *auth.ValidationError
	if _, err := f.svc.ChangePassword(ctx, current.Principal, password, "corta", f.req); !errors.As(err, &verr) ||
		verr.Fields[0].Code != "PASSWORD_TOO_SHORT" || verr.Fields[0].Field != "/new_password" {
		t.Errorf("nueva muy corta: %v", err)
	}
	pin := current.Principal
	pin.Kind = auth.KindPIN
	if _, err := f.svc.ChangePassword(ctx, pin, password, next, f.req); !errors.Is(err, auth.ErrWrongSessionKind) {
		t.Errorf("desde una sesión de PIN: %v", err)
	}

	issued, err := f.svc.ChangePassword(ctx, current.Principal, password, next, f.req)
	if err != nil {
		t.Fatal(err)
	}
	for name, token := range map[string]string{"la de la petición": current.Token, "otra": other.Token} {
		if _, err := f.svc.Authenticate(ctx, token); !errors.Is(err, auth.ErrUnauthenticated) {
			t.Errorf("%s sigue abierta: %v", name, err)
		}
	}
	if _, err := f.svc.Authenticate(ctx, issued.Token); err != nil {
		t.Errorf("la sesión nueva no sirve: %v", err)
	}
	if _, err := f.svc.Login(ctx, "ana@ejemplo.mx", password, f.req); !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Errorf("la contraseña vieja todavía sirve: %v", err)
	}
	if _, err := f.svc.Login(ctx, "ana@ejemplo.mx", next, f.req); err != nil {
		t.Errorf("la contraseña nueva no sirve: %v", err)
	}
}

// TestLoginRehashesOldParameters comprueba que, al entrar con un hash hecho con otros parámetros, se guarda uno
// nuevo con los de hoy (ADR-0026 §2: el formato PHC permite subirlos sin pedir a nadie que cambie su contraseña).
func TestLoginRehashesOldParameters(t *testing.T) {
	f := newFixture(t)
	oldParams := authtest.CheapParams
	oldParams.Time = 3
	oldHash, _ := auth.NewHasher(oldParams, 1).Hash(t.Context(), password)
	f.ana.PasswordHash = oldHash
	f.login(t, "ana@ejemplo.mx")
	if f.ana.PasswordHash == oldHash {
		t.Error("el hash viejo no se recalculó")
	}
	f.login(t, "ana@ejemplo.mx") // Y la contraseña sigue sirviendo con el hash nuevo.
}

// TestSessionViewDropsCompanyWhenMembershipIsGone comprueba que si a la persona le quitan la asignación de la
// empresa de su sesión, la sesión ya no trae esa empresa ni sus sucursales (los permisos se leen frescos).
func TestSessionViewDropsCompanyWhenMembershipIsGone(t *testing.T) {
	f := newFixture(t)
	issued := f.login(t, "ana@ejemplo.mx")
	view, _ := f.svc.Session(t.Context(), issued.Principal)
	if view.Company == nil || len(view.Branches) != 1 {
		t.Fatalf("vista inicial = %+v", view)
	}
	f.ana.Companies = nil // Se le dio de baja en A.
	view, err := f.svc.Session(t.Context(), issued.Principal)
	if err != nil || view.Company != nil || view.Principal.CompanyID != nil || len(view.Branches) != 0 {
		t.Errorf("sin asignación, vista = %+v, %v", view, err)
	}
}

// TestResetPasswordByAdminClosesSessions comprueba lo que usa cmd/admin: valida la nueva, la pone, cierra todas las
// sesiones y lo registra.
func TestResetPasswordByAdminClosesSessions(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	issued := f.login(t, "ana@ejemplo.mx")
	if err := f.svc.ResetPassword(ctx, "ana@ejemplo.mx", "corta"); err == nil {
		t.Error("aceptó una contraseña corta")
	}
	if err := f.svc.ResetPassword(ctx, "nadie@ejemplo.mx", "camarones al mojo de ajo 2026"); err == nil {
		t.Error("aceptó un correo que no existe")
	}
	if err := f.svc.ResetPassword(ctx, "ana@ejemplo.mx", "camarones al mojo de ajo 2026"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Authenticate(ctx, issued.Token); !errors.Is(err, auth.ErrUnauthenticated) {
		t.Errorf("la sesión sobrevivió al restablecimiento: %v", err)
	}
	if _, err := f.svc.Login(ctx, "ana@ejemplo.mx", "camarones al mojo de ajo 2026", f.req); err != nil {
		t.Errorf("la contraseña restablecida no sirve: %v", err)
	}
	if kinds := f.repo.EventKinds(); !slices.Contains(kinds, auth.EventPasswordResetByAdmin) {
		t.Errorf("eventos = %v", kinds)
	}
}

// TestParallelAttemptsCheckAtMostFivePasswords comprueba la corrección de la revisión de seguridad de la 1.2.2: 20
// intentos simultáneos con el mismo correo revisan como mucho 5 contraseñas; los demás se bloquean sin calcular
// argon2id (antes, todos pasaban la revisión del bloqueo antes de que se escribiera).
func TestParallelAttemptsCheckAtMostFivePasswords(t *testing.T) {
	f := newFixture(t)
	var wg sync.WaitGroup // WaitGroup espera a que terminen todas las goroutines.
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = f.svc.Login(t.Context(), "ana@ejemplo.mx", "frase equivocada", f.req) // Solo importa cuántas se revisan.
		}()
	}
	wg.Wait()
	if f.hasher.verifies > 5 {
		t.Errorf("se revisaron %d contraseñas; como mucho 5", f.hasher.verifies)
	}
	var locked *auth.LockedError
	if _, err := f.svc.Login(t.Context(), "ana@ejemplo.mx", password, f.req); !errors.As(err, &locked) {
		t.Errorf("después de la ráfaga el correo debía estar bloqueado: %v", err)
	}
}

// failingEvents es un repositorio en memoria cuyo registro de accesos siempre falla.
type failingEvents struct{ *authtest.Memory }

// RecordEvent falla siempre.
func (failingEvents) RecordEvent(context.Context, auth.Event) error { return errors.New("disco lleno") }

// TestEventLogFailureIsReportedButDoesNotBlockLogin comprueba la corrección de la revisión de seguridad: si falla
// guardar el registro de accesos, la persona igual entra, pero queda un error en el registro del servidor con el
// tipo de evento (y sin su correo).
func TestEventLogFailureIsReportedButDoesNotBlockLogin(t *testing.T) {
	f := newFixture(t)
	var logs bytes.Buffer
	repo := failingEvents{f.repo}
	svc, err := auth.NewService(t.Context(), repo, repo, f.hasher, auth.DefaultPolicy, f.clock.Now, slog.New(slog.NewTextHandler(&logs, nil)))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Login(t.Context(), "ana@ejemplo.mx", password, f.req); err != nil {
		t.Fatalf("la falla del registro impidió entrar: %v", err)
	}
	if out := logs.String(); !bytes.Contains(logs.Bytes(), []byte("login_succeeded")) || bytes.Contains(logs.Bytes(), []byte("ana@ejemplo.mx")) {
		t.Errorf("registro del servidor = %q; se esperaba el tipo de evento y nada del correo", out)
	}
}
