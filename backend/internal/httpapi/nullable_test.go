package httpapi

import (
	"encoding/json"     // Leer la respuesta.
	"net/http/httptest" // Una petición sin servidor.
	"strings"           // El cuerpo.
	"testing"
)

// TestNullableFieldsReportTheirFullPath comprueba que un valor del tipo equivocado dentro de un campo que acepta null dice en
// qué parte del cuerpo está, igual que en uno que no lo acepta: con «/lat» a secas, una pantalla no sabría qué marcar.
func TestNullableFieldsReportTheirFullPath(t *testing.T) {
	h := &handlers{}
	cases := []struct {
		name, body, pointer string
		into                any
	}{
		{"un número", `{"max_km":"ocho"}`, "/max_km", new(deliverySettingsInput)},
		{"un renglón de una tabla que acepta null", `{"rain":{"bands":[{"up_to_km":3},{"up_to_km":"x"}]}}`, "/rain/bands/1/up_to_km", new(deliverySettingsInput)},
		{"un renglón de una tabla que no lo acepta", `{"normal":{"bands":[{"up_to_km":3},{"up_to_km":"x"}]}}`, "/normal/bands/1/up_to_km", new(deliverySettingsInput)},
		{"un punto dentro de otro objeto", `{"delivery":{"location":{"lat":"x","lng":1}}}`, "/delivery/location/lat", new(onlineOrderInput)},
		{"un texto", `{"slug":5}`, "/slug", new(branchStorefrontInput)},
		{"un campo que no existe", `{"delivery":{"location":{"alt":1}}}`, "/alt", new(onlineOrderInput)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := httptest.NewRequest("POST", "/", strings.NewReader(c.body))
			r.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			if h.decodeJSON(w, r, c.into) {
				t.Fatal("lo aceptó")
			}
			var p Problem
			if err := json.Unmarshal(w.Body.Bytes(), &p); err != nil {
				t.Fatal(err)
			}
			if len(p.Errors) != 1 || p.Errors[0].Pointer != c.pointer {
				t.Errorf("errors = %+v; se esperaba %s", p.Errors, c.pointer)
			}
		})
	}
}

// TestNullableTellsNullFromMissing comprueba las tres formas de un campo: no vino, vino null y trae un valor.
func TestNullableTellsNullFromMissing(t *testing.T) {
	type body struct {
		A, B, C nullable[int]
	}
	var in body
	if err := json.Unmarshal([]byte(`{"B":null,"C":0}`), &in); err != nil {
		t.Fatal(err)
	}
	if in.A.Set || !in.B.Set || in.B.Value != nil || !in.C.Set || in.C.Value == nil || *in.C.Value != 0 {
		t.Errorf("A = %+v, B = %+v, C = %+v", in.A, in.B, in.C)
	}
}
