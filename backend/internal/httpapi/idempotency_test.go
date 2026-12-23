package httpapi

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync" // Mutex: la prueba de «en curso» corre dos peticiones a la vez.
	"testing"
	"time"

	"uuid"

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/idempotency"
)

// memIdempotency es un idempotency.Store en memoria, con las mismas reglas que la consulta de PostgreSQL (una llave
// fallida se vuelve a tomar). La caducidad y el abandono se prueban contra la base (store.TestIdempotencyKeyLifecycle).
type memIdempotency struct {
	mu   sync.Mutex
	keys map[idempotency.Key]idempotency.Record
}

func (m *memIdempotency) ClaimIdempotencyKey(_ context.Context, c idempotency.Claim) (bool, idempotency.Record, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if rec, ok := m.keys[c.Key]; ok && rec.Status != idempotency.Failed {
		return false, rec, nil
	}
	m.keys[c.Key] = idempotency.Record{Method: c.Method, Path: c.Path, RequestHash: c.RequestHash, Status: idempotency.InProgress, CreatedAt: c.Now}
	return true, idempotency.Record{}, nil
}

func (m *memIdempotency) CompleteIdempotencyKey(_ context.Context, k idempotency.Key, r idempotency.Response, _ time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec := m.keys[k]
	rec.Status, rec.Response = idempotency.Completed, r
	m.keys[k] = rec
	return nil
}

func (m *memIdempotency) FailIdempotencyKey(_ context.Context, k idempotency.Key) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec := m.keys[k]
	rec.Status = idempotency.Failed
	m.keys[k] = rec
	return nil
}

// TestIdempotentRepeatsTheFirstResponse recorre el middleware de idempotencia: sin llave o con una mal formada, 400; la
// primera petición corre y su respuesta se guarda; repetirla devuelve lo mismo con Idempotency-Replayed sin volver a
// correr la acción; otra petición con la misma llave, 422; una respuesta 5xx deja la llave libre y el reintento vuelve
// a correr; y mientras la primera sigue en curso, 409 con Retry-After.
func TestIdempotentRepeatsTheFirstResponse(t *testing.T) {
	company := uuid.NewV7()
	store := &memIdempotency{keys: map[idempotency.Key]idempotency.Record{}}
	h := &handlers{logger: discardLogger(), idem: store, now: time.Now}

	runs := 0
	failNext := false
	release := make(chan struct{}) // Para dejar una petición «en curso» a propósito.
	var holding bool
	route := h.idempotent(func(w http.ResponseWriter, r *http.Request) {
		runs++
		body, _ := io.ReadAll(r.Body) // El handler ve el cuerpo completo aunque el middleware ya lo leyó.
		if holding {
			<-release
		}
		if failNext {
			failNext = false
			h.internalError(w, r, io.ErrUnexpectedEOF)
			return
		}
		w.Header().Set("ETag", `"v1"`)
		writeJSON(w, h.logger, http.StatusCreated, map[string]string{"echo": string(body)})
	})
	// Todas las llamadas son de la misma persona: el principal se arma con un usuario fijo.
	user := uuid.NewV7()
	call := func(key, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/v1/menu/categories", strings.NewReader(body))
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		req = req.WithContext(contextWithPrincipal(req, auth.Principal{UserID: user, CompanyID: &company}))
		rec := httptest.NewRecorder()
		route(rec, req)
		return rec
	}

	if rec := call("", `{}`); rec.Code != http.StatusBadRequest || problemOf(t, rec).Code != CodeIdempotencyKeyRequired {
		t.Fatalf("sin llave: %d %s", rec.Code, rec.Body)
	}
	if rec := call("corta", `{}`); rec.Code != http.StatusBadRequest || problemOf(t, rec).Code != CodeValidationFailed {
		t.Fatalf("llave mal formada: %d %s", rec.Code, rec.Body)
	}

	const key = "0193a1b2-c3d4-7e5f-a6b7-c8d9e0f1a2b3"
	first := call(key, `{"name":"Ceviches"}`)
	if first.Code != http.StatusCreated || runs != 1 {
		t.Fatalf("primera: %d, corrió %d veces", first.Code, runs)
	}
	again := call(key, `{"name":"Ceviches"}`)
	if again.Code != http.StatusCreated || runs != 1 || again.Body.String() != first.Body.String() ||
		again.Header().Get("Idempotency-Replayed") != "true" || again.Header().Get("ETag") != `"v1"` ||
		again.Header().Get("Content-Type") != first.Header().Get("Content-Type") {
		t.Fatalf("repetida: %d, corrió %d veces, encabezados %v, cuerpo %s", again.Code, runs, again.Header(), again.Body)
	}
	if rec := call(key, `{"name":"Cocteles"}`); rec.Code != http.StatusUnprocessableEntity || problemOf(t, rec).Code != CodeIdempotencyKeyReused || runs != 1 {
		t.Fatalf("otro cuerpo con la misma llave: %d %s, corrió %d veces", rec.Code, rec.Body, runs)
	}

	// Un 5xx deja la llave libre: el reintento corre otra vez y ahora sí se guarda.
	const key2 = "0193a1b2-c3d4-7e5f-a6b7-ffffffffffff"
	failNext = true
	if rec := call(key2, `{}`); rec.Code != http.StatusInternalServerError || runs != 2 {
		t.Fatalf("5xx: %d, corrió %d veces", rec.Code, runs)
	}
	if rec := call(key2, `{}`); rec.Code != http.StatusCreated || runs != 3 {
		t.Fatalf("reintento después de 5xx: %d, corrió %d veces", rec.Code, runs)
	}

	// En curso: la primera petición se queda esperando; la segunda con la misma llave recibe 409.
	const key3 = "0193a1b2-c3d4-7e5f-a6b7-eeeeeeeeeeee"
	holding = true
	done := make(chan *httptest.ResponseRecorder)
	go func() { done <- call(key3, `{}`) }() // go corre la función en otra goroutine (a la vez).
	for {
		store.mu.Lock()
		_, started := store.keys[idempotency.Key{CompanyID: company, UserID: user, Value: key3}]
		store.mu.Unlock()
		if started {
			break
		}
		time.Sleep(time.Millisecond)
	}
	busy := call(key3, `{}`)
	close(release)
	if rec := <-done; rec.Code != http.StatusCreated {
		t.Errorf("la primera, al terminar: %d", rec.Code)
	}
	if busy.Code != http.StatusConflict || problemOf(t, busy).Code != CodeIdempotencyInProgress || busy.Header().Get("Retry-After") != "1" {
		t.Errorf("en curso: %d %s, Retry-After %q", busy.Code, busy.Body, busy.Header().Get("Retry-After"))
	}
}
