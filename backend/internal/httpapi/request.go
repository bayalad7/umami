package httpapi

import (
	"encoding/json" // Leer el cuerpo JSON.
	"errors"        // errors.As para reconocer el tipo de error de JSON.
	"io"            // io.EOF: cuerpo vacío.
	"mime"          // Leer el Content-Type sin sus parámetros (charset).
	"net/http"      // La petición.
	"net/netip"     // La IP del cliente.
	"strings"       // Sacar el nombre de un campo desconocido.

	"github.com/bayalad7/umami/backend/internal/auth"
)

// maxBodyBytes es el tamaño máximo de un cuerpo JSON. Las peticiones de la API son pequeñas; uno enorme solo
// haría trabajar al servidor.
const maxBodyBytes = 64 << 10 // 64 KiB: «<<» corre los bits; 64 << 10 es 64 × 1024.

// maxDocumentBytes es el máximo de las rutas que reciben un documento grande (routeSpec.LargeBody): un producto
// completo puede llevar hasta 500 reglas con sus condiciones (ProductInput del contrato), unos cientos de KiB.
const maxDocumentBytes = 1 << 20 // 1 MiB.

// bodyLimitKey es la llave del contexto para el máximo del cuerpo de una ruta (lo pone wrap).
type bodyLimitKey struct{}

// bodyLimit es el máximo del cuerpo de la petición: el de su ruta, o maxBodyBytes.
func bodyLimit(r *http.Request) int64 {
	if n, ok := r.Context().Value(bodyLimitKey{}).(int64); ok {
		return n
	}
	return maxBodyBytes
}

// decodeJSON lee el cuerpo de la petición en dst y, si algo falla, responde 400 VALIDATION_FAILED y devuelve
// false (quien llama solo hace return).
//
// Cómo funciona: exige Content-Type: application/json (ADR-0026 §8: un formulario de otro sitio no puede mandar
// ese tipo sin una consulta CORS previa); limita el tamaño con MaxBytesReader; y rechaza campos que el contrato no
// declara (DisallowUnknownFields), igual que additionalProperties: false en openapi.yaml.
//
// dst es any porque recibe un puntero a cualquier struct de petición (&loginRequest{}…).
func (h *handlers) decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" {
		h.badRequest(w, r, FieldError{Pointer: "Content-Type", Code: CodeValidationFailed,
			Message: "El cuerpo tiene que ser JSON (Content-Type: application/json)."})
		return false
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, bodyLimit(r)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		h.badRequest(w, r, jsonFieldError(err))
		return false
	}
	return true
}

// jsonFieldError traduce un error de encoding/json a un dato inválido en español, con el campo si se sabe.
func jsonFieldError(err error) FieldError {
	var typeErr *json.UnmarshalTypeError // Un valor del tipo equivocado: "email": 5.
	var maxErr *http.MaxBytesError       // El cuerpo pasó del máximo.
	switch {
	case errors.Is(err, io.EOF):
		return FieldError{Pointer: "", Code: CodeValidationFailed, Message: "Falta el cuerpo de la petición."}
	case errors.As(err, &typeErr):
		return FieldError{Pointer: "/" + strings.ReplaceAll(typeErr.Field, ".", "/"), Code: CodeValidationFailed,
			Message: "El valor no es del tipo esperado."}
	case errors.As(err, &maxErr):
		return FieldError{Pointer: "", Code: CodeValidationFailed, Message: "El cuerpo es demasiado grande."}
	case strings.HasPrefix(err.Error(), "json: unknown field "):
		// encoding/json no tiene un tipo para este error; el texto es estable: json: unknown field "x".
		field := strings.Trim(strings.TrimPrefix(err.Error(), "json: unknown field "), `"`)
		return FieldError{Pointer: "/" + field, Code: CodeValidationFailed, Message: "Este campo no existe."}
	default:
		return FieldError{Pointer: "", Code: CodeValidationFailed, Message: "El cuerpo no es JSON válido."}
	}
}

// badRequest responde 400 VALIDATION_FAILED con los datos inválidos.
func (h *handlers) badRequest(w http.ResponseWriter, r *http.Request, fields ...FieldError) {
	writeProblem(w, r, h.logger, Problem{
		Status: http.StatusBadRequest,
		Code:   CodeValidationFailed,
		Title:  "Datos inválidos",
		Detail: "Revisa los datos marcados.",
		Errors: fields,
	})
}

// clientIP es la IP de quien hace la petición, de r.RemoteAddr («ip:puerto»). Detrás de Caddy será la del proxy:
// leer X-Forwarded-For solo de un proxy de confianza queda para la 1.6.1 (P-067).
func clientIP(r *http.Request) netip.Addr {
	ap, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil {
		return netip.Addr{} // Inválida: se guarda como nula y el limitador la cuenta junto con las demás inválidas.
	}
	return ap.Addr().Unmap()
}

// requestInfo junta lo que se guarda de la petición con la sesión y en el registro de accesos.
func requestInfo(r *http.Request) auth.RequestInfo {
	ua := r.UserAgent()
	if len(ua) > 512 { // El mismo máximo que el CHECK de la base.
		ua = ua[:512]
	}
	return auth.RequestInfo{IP: clientIP(r), UserAgent: ua}
}
