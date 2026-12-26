package httpapi

import (
	"encoding/json" // Convierte valores de Go a JSON.
	"log/slog"      // Registro estructurado.
	"net/http"      // Códigos y tipos HTTP.
	"strings"       // strings.ToLower y ReplaceAll para armar el «type» del problema.

	"github.com/bayalad7/umami/backend/internal/identity"
)

// ErrorCode es el código estable de un error, el mismo de ErrorCode en contracts/openapi.yaml.
//
// Es un tipo propio basado en string (capítulo 02 de la guía de Go): así una función que pide un
// ErrorCode no acepta por error cualquier texto. Las apps deciden por este código, no por el
// título ni el detalle, que están en español y pueden cambiar.
type ErrorCode string

// Los códigos que usa el backend hoy. Cada uno existe en el contrato (ErrorCode de openapi.yaml);
// contracts/scripts/check-responses.mjs lo vigila leyendo este archivo.
const (
	CodeValidationFailed    ErrorCode = "VALIDATION_FAILED"
	CodeUnauthenticated     ErrorCode = "UNAUTHENTICATED"
	CodeForbidden           ErrorCode = "FORBIDDEN"
	CodeNotFound            ErrorCode = "NOT_FOUND"
	CodeMethodNotAllowed    ErrorCode = "METHOD_NOT_ALLOWED"
	CodeRateLimited         ErrorCode = "RATE_LIMITED"
	CodeInternalError       ErrorCode = "INTERNAL_ERROR"
	CodeServiceUnavailable  ErrorCode = "SERVICE_UNAVAILABLE"
	CodeInvalidCredentials  ErrorCode = "INVALID_CREDENTIALS"
	CodeMultipleCredentials ErrorCode = "MULTIPLE_CREDENTIALS"
	CodeCompanyNotSelected  ErrorCode = "COMPANY_NOT_SELECTED"
	// Desde la 1.2.3 (dispositivos y PIN).
	CodeInvalidPIN             ErrorCode = "INVALID_PIN"
	CodePINLocked              ErrorCode = "PIN_LOCKED"
	CodePINDisabled            ErrorCode = "PIN_DISABLED"
	CodePINChangeRequired      ErrorCode = "PIN_CHANGE_REQUIRED"
	CodeInvalidPairingCode     ErrorCode = "INVALID_PAIRING_CODE"
	CodeInvalidStateTransition ErrorCode = "INVALID_STATE_TRANSITION"
	CodeApprovalInvalid        ErrorCode = "APPROVAL_INVALID"
	// Desde la 1.3.2 (idempotencia, ADR-0013).
	CodeIdempotencyKeyRequired ErrorCode = "IDEMPOTENCY_KEY_REQUIRED"
	CodeIdempotencyKeyReused   ErrorCode = "IDEMPOTENCY_KEY_REUSED"
	CodeIdempotencyInProgress  ErrorCode = "IDEMPOTENCY_IN_PROGRESS"
	// Desde la 1.3.2 (editor del menú, contrato 0.6.0).
	CodeMenuInvalid              ErrorCode = "MENU_INVALID"
	CodeMenuVersionNotRestorable ErrorCode = "MENU_VERSION_NOT_RESTORABLE"
	CodeEditConflict             ErrorCode = "EDIT_CONFLICT"
	CodeIfMatchRequired          ErrorCode = "IF_MATCH_REQUIRED"
	CodeCategoryNotEmpty         ErrorCode = "CATEGORY_NOT_EMPTY"
	CodeNameInUse                ErrorCode = "NAME_IN_USE"
	CodeIDInUse                  ErrorCode = "ID_IN_USE"
	CodeStationInUse             ErrorCode = "STATION_IN_USE"
	// Datos inválidos de la página de pedidos (van en errors de VALIDATION_FAILED; ADR-0029). SLUG_INVALID y
	// SLUG_RESERVED son también los valores de storefront.SlugProblem.
	CodeSlugInvalid  ErrorCode = "SLUG_INVALID"
	CodeSlugReserved ErrorCode = "SLUG_RESERVED"
	CodeSlugInUse    ErrorCode = "SLUG_IN_USE"
	// Desde la 1.4.3 (pedidos en línea): dos rangos del mismo día que se enciman; va en errors de VALIDATION_FAILED.
	CodeHoursOverlap ErrorCode = "HOURS_OVERLAP"
	// Por qué no se crea una orden en línea (1.4.3).
	CodeOnlineOrdersPaused  ErrorCode = "ONLINE_ORDERS_PAUSED"
	CodeOutsideServiceHours ErrorCode = "OUTSIDE_SERVICE_HOURS"
	CodePaymentNotAccepted  ErrorCode = "PAYMENT_NOT_ACCEPTED"
	CodePriceChanged        ErrorCode = "PRICE_CHANGED"
	// Desde la 1.4.5 (el envío a domicilio, ADR-0032). BANDS_NOT_ASCENDING va en errors de VALIDATION_FAILED.
	CodeDeliveryFeeChanged    ErrorCode = "DELIVERY_FEE_CHANGED"
	CodeRainRateNotConfigured ErrorCode = "RAIN_RATE_NOT_CONFIGURED"
	CodeBandsNotAscending     ErrorCode = "BANDS_NOT_ASCENDING"
	// Desde la 1.5.2 (atender los pedidos, ADR-0035).
	CodeAuthorizationRequired ErrorCode = "AUTHORIZATION_REQUIRED"
	CodeOrderHeld             ErrorCode = "ORDER_HELD"
	CodeDeliveryFeePending    ErrorCode = "DELIVERY_FEE_PENDING"
	CodeInvalidCursor         ErrorCode = "INVALID_CURSOR"
)

// FieldError es un dato inválido de la petición (FieldError del contrato).
type FieldError struct {
	// Pointer es la ruta JSON Pointer del campo, por ejemplo "/new_password".
	Pointer string `json:"pointer"`
	// Code es el código del problema de ese campo (PASSWORD_TOO_SHORT…).
	Code ErrorCode `json:"code"`
	// Message dice qué pasó y qué hacer, en español.
	Message string `json:"message"`
}

// Problem es una respuesta de error en formato Problem Details (RFC 9457) con las extensiones de
// Umami (Problem del contrato).
//
// Las etiquetas `json:",omitempty"` hacen que un campo vacío no aparezca en el JSON: un error sin
// detalle no manda "detail": "".
type Problem struct {
	Type      string       `json:"type"`
	Title     string       `json:"title"`
	Status    int          `json:"status"`
	Detail    string       `json:"detail,omitempty"`
	Instance  string       `json:"instance,omitempty"`
	Code      ErrorCode    `json:"code"`
	RequestID string       `json:"request_id,omitempty"`
	Errors    []FieldError `json:"errors,omitempty"`
	// Problems son los problemas del menú de MENU_INVALID (con los ids de lo que hay que corregir).
	Problems []menuProblemJSON `json:"problems,omitempty"`
	// Quote es la cotización nueva de PRICE_CHANGED y OrderSlots, los horarios vigentes de OUTSIDE_SERVICE_HOURS.
	Quote      *quoteJSON      `json:"quote,omitempty"`
	OrderSlots *orderSlotsJSON `json:"order_slots,omitempty"`
	// DeliveryQuote es la cotización nueva del envío: con DELIVERY_FEE_CHANGED, o con PRICE_CHANGED si también cambió.
	DeliveryQuote *deliveryQuoteJSON `json:"delivery_quote,omitempty"`
	// RequiredRole es quién tiene que autorizar, con AUTHORIZATION_REQUIRED: siempre el administrador (CU-024).
	RequiredRole identity.Role `json:"required_role,omitempty"`
}

// problemType arma el «type» del problema a partir del código: INVALID_CREDENTIALS se vuelve
// "/problems/invalid-credentials". Es una referencia relativa y estable, como pide el contrato.
func problemType(code ErrorCode) string {
	return "/problems/" + strings.ReplaceAll(strings.ToLower(string(code)), "_", "-")
}

// writeProblem responde un error en application/problem+json.
//
// Cómo funciona: llena request_id e instance con los datos de la petición (el id lo puso el
// middleware withRequestID en el contexto) y escribe el estado y el cuerpo. title es el resumen
// estable del tipo de error; detail, lo que pasó en esta petición y qué hacer.
//
// Por qué así: toda respuesta de error de la API tiene la misma forma (contracts/README.md), así
// que ningún handler arma su propio JSON de error.
func writeProblem(w http.ResponseWriter, r *http.Request, logger *slog.Logger, p Problem) {
	p.Type = problemType(p.Code)
	p.Instance = r.URL.Path
	p.RequestID = requestIDFrom(r.Context())
	// El Content-Type de los errores es otro que el de las respuestas normales (RFC 9457).
	w.Header().Set("Content-Type", "application/problem+json")
	w.Header().Set("Cache-Control", "no-store")
	// WriteHeader manda el código de estado. Después ya no se pueden cambiar los encabezados.
	w.WriteHeader(p.Status)
	if err := json.NewEncoder(w).Encode(p); err != nil {
		// El cliente ya se fue o la conexión se cortó: no hay a quién responder.
		logger.Warn("no se pudo escribir el error", "error", err, "request_id", p.RequestID)
	}
}

// writeJSON responde un cuerpo JSON con el código indicado.
//
// any es otro nombre de interface{}: el tipo que acepta cualquier valor. Aquí está bien porque
// json.Encoder sabe convertir cualquier struct con etiquetas json.
func writeJSON(w http.ResponseWriter, logger *slog.Logger, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		logger.Warn("no se pudo escribir la respuesta", "error", err)
	}
}
