package httpapi

import (
	"encoding/json"     // Leer las respuestas.
	"net/http"          // Métodos, códigos y cookies.
	"net/http/httptest" // Peticiones y respuestas falsas.
	"strings"           // Cuerpos de petición.
	"testing"
	"time"

	"uuid"

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/auth/authtest"
)

// Ids fijos: las respuestas guardadas para el contrato no deben cambiar entre corridas.
var (
	companyA = auth.CompanyRef{ID: uuid.MustParse("019350a4-6000-7000-8000-000000000010"), Name: "Mariscos de ejemplo"}
	companyB = auth.CompanyRef{ID: uuid.MustParse("019350a4-6000-7000-8000-000000000020"), Name: "Tacos de ejemplo"}
	branchA  = auth.SessionBranch{ID: uuid.MustParse("019350a4-6c1e-7b3a-9d2f-4e8a1c5b7f60"), Name: "Matriz",
		Roles: []string{"ADM"}, CanTakeOrders: true}
)

// testPassword es la contraseña de las personas de prueba.
const testPassword = "mariscos de la costa 2026"

// authEnv es un router con autenticación sobre un repositorio en memoria y un reloj fijo.
type authEnv struct {
	router http.Handler
	repo   *authtest.Memory
	clock  *authtest.Clock
}

// newAuthEnv arma el entorno: Ana (admin, una empresa) y Beto (dos empresas), con límite por IP de `limit`.
func newAuthEnv(t *testing.T, limit int) *authEnv {
	t.Helper()
	env := &authEnv{repo: authtest.NewMemory(), clock: authtest.NewClock(time.Date(2026, 12, 2, 19, 40, 0, 0, time.UTC))}
	hasher := auth.NewHasher(authtest.CheapParams, 4)
	hash, err := hasher.Hash(t.Context(), testPassword)
	if err != nil {
		t.Fatal(err)
	}
	env.repo.AddPerson(&authtest.Person{ID: uuid.MustParse("019350a4-7a00-7000-8000-0000000000a1"), Name: "Administrador de ejemplo",
		Email: "admin@ejemplo.mx", PasswordHash: hash, Companies: []auth.CompanyRef{companyA},
		Branches: map[uuid.UUID][]auth.SessionBranch{companyA.ID: {branchA}}})
	env.repo.AddPerson(&authtest.Person{ID: uuid.MustParse("019350a4-7a00-7000-8000-0000000000b2"), Name: "Gerente de ejemplo",
		Email: "gerente@ejemplo.mx", PasswordHash: hash, Companies: []auth.CompanyRef{companyA, companyB}})
	svc, err := auth.NewService(t.Context(), env.repo, env.repo, hasher, auth.DefaultPolicy, env.clock.Now, nil)
	if err != nil {
		t.Fatal(err)
	}
	env.router = NewRouter(Deps{
		Version: "test", Logger: discardLogger(), DB: fakePinger{},
		Auth: svc, Limiter: auth.NewIPLimiter(limit, time.Minute, env.clock.Now), Now: env.clock.Now,
	})
	return env
}

// call manda una petición JSON al router. headers son pares nombre, valor.
func (env *authEnv) call(method, path, body string, headers ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("X-Request-Id", fixedRequestID)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	rec := httptest.NewRecorder()
	env.router.ServeHTTP(rec, req)
	return rec
}

// login inicia sesión con cookie y devuelve la cookie de sesión.
func (env *authEnv) login(t *testing.T, email string) *http.Cookie {
	t.Helper()
	rec := env.call(http.MethodPost, "/v1/auth/login", `{"email":"`+email+`","password":"`+testPassword+`"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("login de %s: %d %s", email, rec.Code, rec.Body)
	}
	return sessionCookieOf(t, rec)
}

// sessionCookieOf busca la cookie de sesión en la respuesta.
func sessionCookieOf(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, c := range rec.Result().Cookies() {
		if c.Name == sessionCookie {
			return c
		}
	}
	t.Fatal("la respuesta no trae la cookie de sesión")
	return nil
}

// withCookie es el encabezado Cookie para mandar una cookie.
func withCookie(c *http.Cookie) []string { return []string{"Cookie", c.Name + "=" + c.Value} }

// problemOf lee el problema de una respuesta de error.
func problemOf(t *testing.T, rec *httptest.ResponseRecorder) Problem {
	t.Helper()
	var p Problem
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatalf("la respuesta no es un problema: %v (%s)", err, rec.Body)
	}
	return p
}

// TestLoginSetsSecureCookieAndOmitsTokenFromBody comprueba el inicio de sesión de web: 200 con la sesión, la
// cookie con los atributos exactos de ADR-0026 §7 y el token fuera del cuerpo (JavaScript no debe verlo).
func TestLoginSetsSecureCookieAndOmitsTokenFromBody(t *testing.T) {
	env := newAuthEnv(t, 100)
	rec := env.call(http.MethodPost, "/v1/auth/login", `{"email":"admin@ejemplo.mx","password":"`+testPassword+`"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("código = %d (%s)", rec.Code, rec.Body)
	}
	c := sessionCookieOf(t, rec)
	if !c.Secure || !c.HttpOnly || c.SameSite != http.SameSiteStrictMode || c.Path != "/" || c.Domain != "" ||
		c.MaxAge != int((12*time.Hour).Seconds()) || !strings.HasPrefix(c.Value, "ums_") {
		t.Errorf("cookie = %+v", c)
	}
	if strings.Contains(rec.Body.String(), c.Value) || strings.Contains(rec.Body.String(), `"token"`) {
		t.Error("el token aparece en el cuerpo de una entrega por cookie")
	}
	checkContract(t, "post-auth-login-200", http.MethodPost, "/v1/auth/login", rec)
}

// TestLoginWithBearerReturnsTokenAndNoCookie comprueba la entrega para Expo: token en el cuerpo, sin cookie, y
// ese token sirve en Authorization: Bearer.
func TestLoginWithBearerReturnsTokenAndNoCookie(t *testing.T) {
	env := newAuthEnv(t, 100)
	rec := env.call(http.MethodPost, "/v1/auth/login", `{"email":"admin@ejemplo.mx","password":"`+testPassword+`","delivery":"bearer"}`)
	var body sessionJSON
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body.Token == "" {
		t.Fatalf("cuerpo = %s", rec.Body)
	}
	if len(rec.Result().Cookies()) != 0 {
		t.Error("una entrega bearer no debe poner cookies")
	}
	if got := env.call(http.MethodGet, "/v1/auth/session", "", "Authorization", "Bearer "+body.Token); got.Code != http.StatusOK {
		t.Errorf("GET /v1/auth/session con Bearer = %d", got.Code)
	}
}

// TestLoginErrorsDoNotRevealWhetherTheEmailExists comprueba ADR-0026 §3: un correo desconocido y una contraseña
// mala dan exactamente la misma respuesta (código, título y detalle).
func TestLoginErrorsDoNotRevealWhetherTheEmailExists(t *testing.T) {
	env := newAuthEnv(t, 100)
	unknown := env.call(http.MethodPost, "/v1/auth/login", `{"email":"nadie@ejemplo.mx","password":"`+testPassword+`"}`)
	wrong := env.call(http.MethodPost, "/v1/auth/login", `{"email":"admin@ejemplo.mx","password":"otra frase cualquiera"}`)
	if unknown.Code != http.StatusUnauthorized || unknown.Body.String() != wrong.Body.String() {
		t.Errorf("desconocido: %d %s\ncontraseña mala: %d %s", unknown.Code, unknown.Body, wrong.Code, wrong.Body)
	}
	if p := problemOf(t, wrong); p.Code != CodeInvalidCredentials {
		t.Errorf("código = %s", p.Code)
	}
	checkContract(t, "post-auth-login-401", http.MethodPost, "/v1/auth/login", wrong)
}

// TestLoginLockedAnswers429WithRetryAfter comprueba el bloqueo por correo en HTTP: al sexto intento, 429
// RATE_LIMITED con Retry-After de 60 segundos.
func TestLoginLockedAnswers429WithRetryAfter(t *testing.T) {
	env := newAuthEnv(t, 100)
	for i := 0; i < 5; i++ {
		env.call(http.MethodPost, "/v1/auth/login", `{"email":"admin@ejemplo.mx","password":"otra frase cualquiera"}`)
	}
	rec := env.call(http.MethodPost, "/v1/auth/login", `{"email":"admin@ejemplo.mx","password":"`+testPassword+`"}`)
	if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") != "60" || problemOf(t, rec).Code != CodeRateLimited {
		t.Errorf("código = %d, Retry-After = %q, cuerpo = %s", rec.Code, rec.Header().Get("Retry-After"), rec.Body)
	}
	checkContract(t, "post-auth-login-429", http.MethodPost, "/v1/auth/login", rec)
}

// TestIPLimitStopsBurstsAcrossAccounts comprueba el límite por IP: pasado el límite, cualquier ruta de /v1/auth
// responde 429 aunque cada intento sea con otro correo.
func TestIPLimitStopsBurstsAcrossAccounts(t *testing.T) {
	env := newAuthEnv(t, 3)
	for i, email := range []string{"a@ejemplo.mx", "b@ejemplo.mx", "c@ejemplo.mx"} {
		if rec := env.call(http.MethodPost, "/v1/auth/login", `{"email":"`+email+`","password":"x"}`); rec.Code != http.StatusUnauthorized {
			t.Fatalf("intento %d: %d", i+1, rec.Code)
		}
	}
	rec := env.call(http.MethodPost, "/v1/auth/login", `{"email":"d@ejemplo.mx","password":"x"}`)
	if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") == "" {
		t.Errorf("cuarto intento: %d, Retry-After %q", rec.Code, rec.Header().Get("Retry-After"))
	}
}

// TestLoginRejectsBadBodies comprueba la validación del cuerpo: JSON roto, campos que el contrato no tiene, tipo
// de contenido equivocado, campos vacíos y delivery inválido dan 400 VALIDATION_FAILED con el campo.
func TestLoginRejectsBadBodies(t *testing.T) {
	cases := []struct {
		name, body, ctype, pointer string
	}{
		{"JSON roto", `{"email":`, "application/json", ""},
		{"campo que no existe", `{"email":"a@b.mx","password":"x","remember":true}`, "application/json", "/remember"},
		{"formulario en vez de JSON", `email=a@b.mx`, "application/x-www-form-urlencoded", "Content-Type"},
		{"sin correo", `{"password":"x"}`, "application/json", "/email"},
		{"delivery inválido", `{"email":"a@b.mx","password":"x","delivery":"sms"}`, "application/json", "/delivery"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := newAuthEnv(t, 100)
			rec := env.call(http.MethodPost, "/v1/auth/login", tc.body, "Content-Type", tc.ctype)
			p := problemOf(t, rec)
			if rec.Code != http.StatusBadRequest || p.Code != CodeValidationFailed || len(p.Errors) == 0 || p.Errors[0].Pointer != tc.pointer {
				t.Errorf("código = %d, problema = %+v", rec.Code, p)
			}
		})
	}
}

// TestCrossSiteWritesAreRejectedEvenWithoutCookie comprueba ADR-0026 §8: un POST desde otro sitio se rechaza con
// 403 aunque no lleve cookie (login CSRF); desde el mismo origen o sin encabezados de navegador (app nativa), pasa.
func TestCrossSiteWritesAreRejectedEvenWithoutCookie(t *testing.T) {
	body := `{"email":"admin@ejemplo.mx","password":"` + testPassword + `"}`
	cases := []struct {
		name    string
		headers []string
		want    int
	}{
		{"desde otro sitio", []string{"Sec-Fetch-Site", "cross-site"}, http.StatusForbidden},
		{"desde un subdominio hermano", []string{"Sec-Fetch-Site", "same-site"}, http.StatusForbidden},
		{"navegador viejo con Origin ajeno", []string{"Origin", "https://otro.example"}, http.StatusForbidden},
		{"desde Umami", []string{"Sec-Fetch-Site", "same-origin"}, http.StatusOK},
		{"app nativa sin encabezados", nil, http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := newAuthEnv(t, 100)
			rec := env.call(http.MethodPost, "/v1/auth/login", body, tc.headers...)
			if rec.Code != tc.want {
				t.Errorf("código = %d, se esperaba %d (%s)", rec.Code, tc.want, rec.Body)
			}
			if tc.want == http.StatusForbidden && problemOf(t, rec).Code != CodeForbidden {
				t.Errorf("problema = %s", rec.Body)
			}
		})
	}
}

// TestSessionRequiresExactlyOneCredential comprueba las credenciales de una ruta con sesión: sin ninguna, 401;
// con cookie y Bearer juntas, 400 MULTIPLE_CREDENTIALS; un Authorization que no es Bearer, 401; y una cookie que ya
// no sirve se vence en la respuesta.
func TestSessionRequiresExactlyOneCredential(t *testing.T) {
	env := newAuthEnv(t, 100)
	cookie := env.login(t, "admin@ejemplo.mx")

	none := env.call(http.MethodGet, "/v1/auth/session", "")
	if none.Code != http.StatusUnauthorized || problemOf(t, none).Code != CodeUnauthenticated {
		t.Errorf("sin credencial: %d %s", none.Code, none.Body)
	}
	checkContract(t, "get-auth-session-401", http.MethodGet, "/v1/auth/session", none)

	both := env.call(http.MethodGet, "/v1/auth/session", "", "Cookie", cookie.Name+"="+cookie.Value, "Authorization", "Bearer "+cookie.Value)
	if both.Code != http.StatusBadRequest || problemOf(t, both).Code != CodeMultipleCredentials {
		t.Errorf("dos credenciales: %d %s", both.Code, both.Body)
	}
	checkContract(t, "get-auth-session-400", http.MethodGet, "/v1/auth/session", both)

	basic := env.call(http.MethodGet, "/v1/auth/session", "", "Authorization", "Basic YTpi")
	if basic.Code != http.StatusUnauthorized {
		t.Errorf("Authorization Basic: %d", basic.Code)
	}

	invented, _ := auth.NewToken(auth.PrefixSession)
	stale := env.call(http.MethodGet, "/v1/auth/session", "", "Cookie", sessionCookie+"="+invented)
	if stale.Code != http.StatusUnauthorized || sessionCookieOf(t, stale).MaxAge >= 0 {
		t.Errorf("cookie inválida: %d; se esperaba 401 y la cookie vencida", stale.Code)
	}
}

// TestGetSessionShowsCompanyBranchesAndRoles comprueba GET /v1/auth/session: la persona, su empresa, la lista de
// empresas, sus sucursales con roles y las caducidades.
func TestGetSessionShowsCompanyBranchesAndRoles(t *testing.T) {
	env := newAuthEnv(t, 100)
	cookie := env.login(t, "admin@ejemplo.mx")
	env.clock.Advance(2 * time.Minute) // El uso recorre la inactividad.
	rec := env.call(http.MethodGet, "/v1/auth/session", "", withCookie(cookie)...)
	if rec.Code != http.StatusOK {
		t.Fatalf("código = %d (%s)", rec.Code, rec.Body)
	}
	var body sessionJSON
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Company == nil || body.Company.ID != companyA.ID || len(body.Companies) != 1 || len(body.Branches) != 1 ||
		body.Branches[0].Roles[0] != "ADM" || !body.IdleExpiresAt.Equal(env.clock.Now().Add(time.Hour)) {
		t.Errorf("sesión = %+v", body)
	}
	checkContract(t, "get-auth-session-200", http.MethodGet, "/v1/auth/session", rec)
}

// TestChoosingCompanyReplacesTheCookie comprueba PUT /v1/auth/session/company para quien trabaja en dos empresas:
// sale sin empresa; al elegir, nueva cookie y la anterior ya no sirve; una empresa ajena es 404.
func TestChoosingCompanyReplacesTheCookie(t *testing.T) {
	env := newAuthEnv(t, 100)
	first := env.login(t, "gerente@ejemplo.mx")

	var before sessionJSON
	_ = json.Unmarshal(env.call(http.MethodGet, "/v1/auth/session", "", withCookie(first)...).Body.Bytes(), &before)
	if before.Company != nil || len(before.Companies) != 2 {
		t.Fatalf("antes de elegir: %+v", before)
	}

	foreign := env.call(http.MethodPut, "/v1/auth/session/company", `{"company_id":"019350a4-6000-7000-8000-000000000099"}`, withCookie(first)...)
	if foreign.Code != http.StatusNotFound {
		t.Errorf("empresa ajena: %d", foreign.Code)
	}
	checkContract(t, "put-auth-session-company-404", http.MethodPut, "/v1/auth/session/company", foreign)

	rec := env.call(http.MethodPut, "/v1/auth/session/company", `{"company_id":"`+companyB.ID.String()+`"}`, withCookie(first)...)
	if rec.Code != http.StatusOK {
		t.Fatalf("elegir B: %d %s", rec.Code, rec.Body)
	}
	second := sessionCookieOf(t, rec)
	if second.Value == first.Value {
		t.Error("elegir empresa no emitió un token nuevo")
	}
	if old := env.call(http.MethodGet, "/v1/auth/session", "", withCookie(first)...); old.Code != http.StatusUnauthorized {
		t.Errorf("la cookie anterior sigue sirviendo: %d", old.Code)
	}
	checkContract(t, "put-auth-session-company-200", http.MethodPut, "/v1/auth/session/company", rec)
}

// TestLogoutClearsCookieAndSiteData comprueba POST /v1/auth/logout: 204, cookie vencida, Clear-Site-Data en una
// sesión con contraseña, y la sesión ya no sirve.
func TestLogoutClearsCookieAndSiteData(t *testing.T) {
	env := newAuthEnv(t, 100)
	cookie := env.login(t, "admin@ejemplo.mx")
	rec := env.call(http.MethodPost, "/v1/auth/logout", "", withCookie(cookie)...)
	if rec.Code != http.StatusNoContent || rec.Header().Get("Clear-Site-Data") != `"cookies"` || sessionCookieOf(t, rec).MaxAge >= 0 {
		t.Errorf("logout: %d, Clear-Site-Data %q", rec.Code, rec.Header().Get("Clear-Site-Data"))
	}
	if again := env.call(http.MethodGet, "/v1/auth/session", "", withCookie(cookie)...); again.Code != http.StatusUnauthorized {
		t.Errorf("después de cerrar sesión: %d", again.Code)
	}
	checkContract(t, "post-auth-logout-204", http.MethodPost, "/v1/auth/logout", rec)
}

// TestLogoutAllEndsEverySession comprueba POST /v1/auth/logout-all: cierra la sesión de la petición y las demás.
func TestLogoutAllEndsEverySession(t *testing.T) {
	env := newAuthEnv(t, 100)
	one, two := env.login(t, "admin@ejemplo.mx"), env.login(t, "admin@ejemplo.mx")
	if rec := env.call(http.MethodPost, "/v1/auth/logout-all", "", withCookie(one)...); rec.Code != http.StatusNoContent {
		t.Fatalf("logout-all: %d", rec.Code)
	}
	for _, c := range []*http.Cookie{one, two} {
		if rec := env.call(http.MethodGet, "/v1/auth/session", "", withCookie(c)...); rec.Code != http.StatusUnauthorized {
			t.Errorf("una sesión sobrevivió: %d", rec.Code)
		}
	}
}

// TestChangePasswordReturnsNewSession comprueba PUT /v1/auth/password: una nueva inválida da 400 con el campo; la
// buena responde 200 con la sesión y cookie nuevas, y la anterior deja de servir. Con delivery = bearer el token
// nuevo viene en el cuerpo (corrección de la revisión de la 1.2.1).
func TestChangePasswordReturnsNewSession(t *testing.T) {
	env := newAuthEnv(t, 100)
	cookie := env.login(t, "admin@ejemplo.mx")

	weak := env.call(http.MethodPut, "/v1/auth/password",
		`{"current_password":"`+testPassword+`","new_password":"corta"}`, withCookie(cookie)...)
	if p := problemOf(t, weak); weak.Code != http.StatusBadRequest || p.Errors[0].Code != "PASSWORD_TOO_SHORT" || p.Errors[0].Pointer != "/new_password" {
		t.Errorf("nueva muy corta: %d %s", weak.Code, weak.Body)
	}
	checkContract(t, "put-auth-password-400", http.MethodPut, "/v1/auth/password", weak)

	rec := env.call(http.MethodPut, "/v1/auth/password",
		`{"current_password":"`+testPassword+`","new_password":"camarones al mojo de ajo 2026","delivery":"bearer"}`, withCookie(cookie)...)
	var body sessionJSON
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &body) != nil || !strings.HasPrefix(body.Token, "ums_") {
		t.Fatalf("cambio: %d %s", rec.Code, rec.Body)
	}
	if old := env.call(http.MethodGet, "/v1/auth/session", "", withCookie(cookie)...); old.Code != http.StatusUnauthorized {
		t.Errorf("la sesión anterior sigue sirviendo: %d", old.Code)
	}
	if fresh := env.call(http.MethodGet, "/v1/auth/session", "", "Authorization", "Bearer "+body.Token); fresh.Code != http.StatusOK {
		t.Errorf("el token nuevo no sirve: %d", fresh.Code)
	}
}

// TestRequireCompanyAnswersCompanyNotSelected comprueba el middleware de las rutas de negocio (desde la 1.2.3): sin
// empresa elegida responde 403 COMPANY_NOT_SELECTED; con empresa, deja pasar.
func TestRequireCompanyAnswersCompanyNotSelected(t *testing.T) {
	h := &handlers{logger: discardLogger()}
	reached := false
	route := h.requireCompany(func(http.ResponseWriter, *http.Request) { reached = true })

	cases := []struct {
		name    string
		company *uuid.UUID
		want    int
	}{
		{"sin empresa", nil, http.StatusForbidden},
		{"con empresa", &companyA.ID, http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reached = false
			req := httptest.NewRequest(http.MethodGet, "/v1/lo-que-sea", nil)
			req = req.WithContext(contextWithPrincipal(req, auth.Principal{CompanyID: tc.company}))
			rec := httptest.NewRecorder()
			route(rec, req)
			if tc.want == http.StatusForbidden && (rec.Code != http.StatusForbidden || problemOf(t, rec).Code != CodeCompanyNotSelected || reached) {
				t.Errorf("sin empresa: %d %s", rec.Code, rec.Body)
			}
			if tc.want == http.StatusOK && !reached {
				t.Error("con empresa no llegó a la ruta")
			}
		})
	}
}

// TestReadingTheSessionDoesNotSpendTheLoginQuota comprueba la corrección de la revisión de seguridad de la 1.2.2: el
// límite por IP solo cuenta las rutas que comprueban una contraseña. Muchas lecturas de la sesión (varias tablets
// detrás de la misma IP abriendo pantallas) no dejan sin entrar a nadie.
func TestReadingTheSessionDoesNotSpendTheLoginQuota(t *testing.T) {
	env := newAuthEnv(t, 2)
	cookie := env.login(t, "admin@ejemplo.mx") // 1 de 2.
	for i := 0; i < 10; i++ {
		if rec := env.call(http.MethodGet, "/v1/auth/session", "", withCookie(cookie)...); rec.Code != http.StatusOK {
			t.Fatalf("lectura %d de la sesión: %d", i+1, rec.Code)
		}
	}
	env.login(t, "gerente@ejemplo.mx") // 2 de 2: sigue habiendo cuota.
}

// TestLoginClosesThePreviousSessionOfTheBrowser comprueba la corrección de la revisión de seguridad: volver a
// iniciar sesión desde un navegador que ya traía una sesión válida la cierra, en vez de dejarla abierta sin uso.
func TestLoginClosesThePreviousSessionOfTheBrowser(t *testing.T) {
	env := newAuthEnv(t, 100)
	first := env.login(t, "admin@ejemplo.mx")
	rec := env.call(http.MethodPost, "/v1/auth/login", `{"email":"admin@ejemplo.mx","password":"`+testPassword+`"}`, withCookie(first)...)
	if rec.Code != http.StatusOK {
		t.Fatalf("segundo inicio de sesión: %d", rec.Code)
	}
	if old := env.call(http.MethodGet, "/v1/auth/session", "", withCookie(first)...); old.Code != http.StatusUnauthorized {
		t.Errorf("la sesión anterior sigue abierta: %d", old.Code)
	}
	if n := env.repo.SessionCount(uuid.MustParse("019350a4-7a00-7000-8000-0000000000a1")); n != 1 {
		t.Errorf("sesiones abiertas = %d; se esperaba 1", n)
	}
}
