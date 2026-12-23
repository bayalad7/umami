package catalog

import (
	"fmt"  // fmt.Sprintf para armar el mensaje del error.
	"uuid" // Ids del grupo, la opción o las reglas involucradas.
)

// ErrorCode es el código estable de un error de precio. Son los mismos de ErrorCode en contracts/openapi.yaml y de
// los casos de contracts/examples/pricing/: la API los devuelve tal cual y las apps los reconocen.
type ErrorCode string

// Los códigos de error de precio, en el orden en que se revisan (ver Quote).
const (
	ErrUnknownProduct        ErrorCode = "UNKNOWN_PRODUCT"         // El producto no está en el menú.
	ErrUnknownBranch         ErrorCode = "UNKNOWN_BRANCH"          // La sucursal no está en el menú.
	ErrInvalidQuantity       ErrorCode = "INVALID_QUANTITY"        // La cantidad no es un entero mayor que cero.
	ErrMissingVariant        ErrorCode = "MISSING_VARIANT"         // El producto tiene varias presentaciones y no se eligió.
	ErrUnknownVariant        ErrorCode = "UNKNOWN_VARIANT"         // La presentación no es de ese producto.
	ErrUnknownGroup          ErrorCode = "UNKNOWN_GROUP"           // Se respondió una pregunta que el producto no hace.
	ErrOptionNotApplicable   ErrorCode = "OPTION_NOT_APPLICABLE"   // El grupo no aplica a esa presentación.
	ErrUnknownOption         ErrorCode = "UNKNOWN_OPTION"          // La opción no es de ese grupo.
	ErrDuplicateOption       ErrorCode = "DUPLICATE_OPTION"        // Se repitió una opción en un grupo que no lo permite.
	ErrMissingRequiredOption ErrorCode = "MISSING_REQUIRED_OPTION" // Faltan respuestas (menos que el mínimo).
	ErrTooManyOptions        ErrorCode = "TOO_MANY_OPTIONS"        // Sobran respuestas (más que el máximo).
	ErrProductUnavailable    ErrorCode = "PRODUCT_UNAVAILABLE"     // El producto o la opción está agotado ese día (P-058).
	ErrNotOffered            ErrorCode = "NOT_OFFERED"             // Esa combinación no tiene precio, o no se vende ahí.
	ErrAmbiguousRules        ErrorCode = "AMBIGUOUS_RULES"         // Dos reglas coinciden: el menú está mal armado.
)

// Error es un error de negocio del cálculo de precio: un código estable y, si ayuda, qué grupo, opción o reglas
// están involucrados.
//
// Cumple la interfaz error de Go: cualquier tipo con un método Error() string es un error. Quien llama lo reconoce
// con errors.As:
//
//	var perr *catalog.Error
//	if errors.As(err, &perr) && perr.Code == catalog.ErrNotOffered { … }
type Error struct {
	Code ErrorCode
	// GroupID es el grupo involucrado (MISSING_REQUIRED_OPTION, UNKNOWN_OPTION…); uuid.Nil() si no aplica.
	GroupID uuid.UUID
	// OptionID es la opción involucrada (UNKNOWN_OPTION); uuid.Nil() si no aplica.
	OptionID uuid.UUID
	// RuleIDs son las reglas que coinciden a la vez (AMBIGUOUS_RULES).
	RuleIDs []uuid.UUID
}

// Error devuelve el código y, si los hay, el grupo y la opción. El receptor es un puntero (*Error) porque así se
// devuelve siempre (&Error{…}): errors.As busca justo ese tipo.
func (e *Error) Error() string {
	msg := "catalog: " + string(e.Code)
	if e.GroupID != uuid.Nil() {
		msg += fmt.Sprintf(" (grupo %s", e.GroupID)
		if e.OptionID != uuid.Nil() {
			msg += fmt.Sprintf(", opción %s", e.OptionID)
		}
		msg += ")"
	}
	return msg
}

// fail arma un *Error con el código y, opcionalmente, el grupo y la opción.
func fail(code ErrorCode, group, option uuid.UUID) *Error {
	return &Error{Code: code, GroupID: group, OptionID: option}
}
