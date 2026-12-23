package idempotency

import "testing"

// TestDecideReplaysOnlyTheSameFinishedRequest comprueba la decisión con una tabla: la misma petición terminada se
// repite; la misma en curso es un conflicto; otra petición con la misma llave es un error, esté en curso o terminada.
func TestDecideReplaysOnlyTheSameFinishedRequest(t *testing.T) {
	same := Hash("POST", "/v1/menu/categories", []byte(`{"name":"Ceviches"}`))
	other := Hash("POST", "/v1/menu/categories", []byte(`{"name":"Cocteles"}`))
	cases := []struct {
		name string
		rec  Record
		hash string
		want Outcome
	}{
		{"la misma petición ya terminó", Record{RequestHash: same, Status: Completed}, same, Replay},
		{"la misma petición sigue en curso", Record{RequestHash: same, Status: InProgress}, same, InProgressConflict},
		{"otro cuerpo con una llave terminada", Record{RequestHash: same, Status: Completed}, other, Reused},
		{"otro cuerpo con una llave en curso", Record{RequestHash: same, Status: InProgress}, other, Reused},
	}
	for _, tc := range cases {
		if got := Decide(tc.rec, tc.hash); got != tc.want {
			t.Errorf("%s: Decide = %v, se esperaba %v", tc.name, got, tc.want)
		}
	}
}

// TestHashDependsOnMethodPathAndBody comprueba que la huella cambia con el método, la ruta o el cuerpo, y que es la
// misma para la misma petición (64 caracteres hexadecimales, como pide la columna request_hash).
func TestHashDependsOnMethodPathAndBody(t *testing.T) {
	base := Hash("POST", "/v1/menu/categories", []byte(`{}`))
	if len(base) != 64 || base != Hash("POST", "/v1/menu/categories", []byte(`{}`)) {
		t.Fatalf("huella = %q: tiene que ser estable y de 64 caracteres", base)
	}
	for name, h := range map[string]string{
		"otro método": Hash("PUT", "/v1/menu/categories", []byte(`{}`)),
		"otra ruta":   Hash("POST", "/v1/menu/products", []byte(`{}`)),
		"otro cuerpo": Hash("POST", "/v1/menu/categories", []byte(`{"a":1}`)),
	} {
		if h == base {
			t.Errorf("%s da la misma huella", name)
		}
	}
}
