package httpapi

import (
	"context"  // Firma de DeliveryStore.
	"errors"   // errors.Is.
	"fmt"      // Punteros a un dato de una lista.
	"net/http" // Handlers.
	"time"     // El instante y el día de la entrega.

	"uuid" // Ids.

	"github.com/bayalad7/umami/backend/internal/businessday"
	"github.com/bayalad7/umami/backend/internal/catalog"
	"github.com/bayalad7/umami/backend/internal/delivery"
)

// Rutas del envío a domicilio (contrato 0.10.0, sesión 1.4.5, ADR-0032): la cotización que ve el cliente (pública), el
// tarifario que edita el administrador (ManageDelivery) y la tarifa de lluvia que enciende quien atiende (SetRainRate,
// CU-017). Las cuentas son de internal/delivery; leer y guardar, del store.

// DeliveryStore es lo que estas rutas necesitan del store (*store.Store la cumple).
type DeliveryStore interface {
	// LoadDelivery lee cómo cobra el envío la sucursal; con los valores de fábrica si nunca se configuró.
	LoadDelivery(ctx context.Context, companyID, branchID uuid.UUID) (delivery.Config, error)
	// SaveDelivery reemplaza el tarifario; delivery.ErrEditConflict si ya no está en readVersion.
	SaveDelivery(ctx context.Context, companyID, actor, branchID uuid.UUID, readVersion int, origin delivery.Point, s delivery.Settings) error
	// StartRain enciende la lluvia desde now; delivery.ErrNoRainTable si la sucursal no tiene tabla de lluvia.
	StartRain(ctx context.Context, companyID, actor, branchID uuid.UUID, now time.Time) error
	// StopRain apaga la lluvia; apagar lo apagado no cambia nada.
	StopRain(ctx context.Context, companyID, actor, branchID uuid.UUID) error
}

// withDelivery devuelve el handler solo si hay DeliveryStore y MenuStore (de ahí sale la sucursal); si no, nil.
func withDelivery(f func(h *handlers) http.HandlerFunc) func(h *handlers) http.HandlerFunc {
	return func(h *handlers) http.HandlerFunc {
		if h.delivery == nil || h.menu == nil {
			return nil
		}
		return f(h)
	}
}

// ---------------------------------------------------------------------------------------------------------------
// Cuerpos (los del contrato)
// ---------------------------------------------------------------------------------------------------------------

// geoPointInput es un punto como llega. Los punteros permiten distinguir una coordenada 0 de una que no vino.
type geoPointInput struct {
	Lat *float64 `json:"lat"`
	Lng *float64 `json:"lng"`
}

// point revisa el punto; pointer es dónde está en el cuerpo. El error dice qué falta o que no existe en el globo.
func (in geoPointInput) point(pointer string) (delivery.Point, *FieldError) {
	if in.Lat == nil || in.Lng == nil {
		return delivery.Point{}, &FieldError{Pointer: pointer, Code: CodeValidationFailed, Message: "Manda la latitud y la longitud."}
	}
	p, ok := delivery.NewPoint(*in.Lat, *in.Lng)
	if !ok {
		return delivery.Point{}, &FieldError{Pointer: pointer, Code: CodeValidationFailed, Message: "Ese punto no existe en el mapa."}
	}
	return p, nil
}

type deliveryQuoteRequest struct {
	Location *geoPointInput `json:"location"`
	Date     *string        `json:"date"`
}

type deliveryQuoteJSON struct {
	Currency      string                  `json:"currency"`
	BusinessDate  string                  `json:"business_date"`
	DistanceM     *int                    `json:"distance_m"`
	ChargedKm     *int                    `json:"charged_km"`
	Rate          *delivery.RateKind      `json:"rate"`
	FeeCents      *int64                  `json:"fee_cents"`
	PendingReason *delivery.PendingReason `json:"pending_reason"`
}

// toDeliveryQuoteJSON convierte una cotización del envío a la forma del contrato. Sin tarifario no hubo cálculo: la
// distancia, los kilómetros y la tarifa van en null y no en cero.
func toDeliveryQuoteJSON(branch catalog.Branch, day time.Time, q delivery.Quote) deliveryQuoteJSON {
	out := deliveryQuoteJSON{Currency: branch.Currency, BusinessDate: day.Format(businessday.Layout), FeeCents: q.FeeCents}
	if q.Pending != "" {
		out.PendingReason = &q.Pending
	}
	if q.Pending != delivery.NotConfigured {
		out.DistanceM, out.ChargedKm, out.Rate = &q.DistanceM, &q.ChargedKm, &q.Rate
	}
	return out
}

// deliverySettingsJSON «incrusta» delivery.Settings: sus campos salen al mismo nivel que origin.
type deliverySettingsJSON struct {
	Origin *delivery.Point `json:"origin"`
	delivery.Settings
}

type rateBandInput struct {
	UpToKm     *int   `json:"up_to_km"`
	PriceCents *int64 `json:"price_cents"`
}

type rateTableInput struct {
	Bands        *[]rateBandInput `json:"bands"`
	ExtraKmCents *int64           `json:"extra_km_cents"`
}

type deliverySettingsInput struct {
	Origin       *geoPointInput           `json:"origin"`
	StreetFactor *int                     `json:"street_factor_permille"`
	MaxKm        nullable[int]            `json:"max_km"` // Distingue null (sin distancia máxima) de no venir.
	RainMinutes  *int                     `json:"rain_minutes"`
	Normal       *rateTableInput          `json:"normal"`
	Rain         nullable[rateTableInput] `json:"rain"`
}

// settings convierte el cuerpo en el punto de partida y el tarifario, y junta los datos que faltan.
func (in deliverySettingsInput) settings() (delivery.Point, delivery.Settings, []FieldError) {
	var errs []FieldError
	missing := func(pointer string) {
		errs = append(errs, FieldError{Pointer: pointer, Code: CodeValidationFailed, Message: "Falta este dato."})
	}
	// number lee un entero obligatorio. table hace lo mismo con una tabla y cada uno de sus renglones.
	number := func(pointer string, n *int) int {
		if n == nil {
			missing(pointer)
			return 0
		}
		return *n
	}
	cents := func(pointer string, n *int64) int64 {
		if n == nil {
			missing(pointer)
			return 0
		}
		return *n
	}
	table := func(pointer string, t rateTableInput) delivery.RateTable {
		out := delivery.RateTable{ExtraKmCents: cents(pointer+"/extra_km_cents", t.ExtraKmCents)}
		if t.Bands == nil {
			missing(pointer + "/bands")
			return out
		}
		for i, b := range *t.Bands {
			at := fmt.Sprintf("%s/bands/%d", pointer, i)
			out.Bands = append(out.Bands, delivery.Band{UpToKm: number(at+"/up_to_km", b.UpToKm), PriceCents: cents(at+"/price_cents", b.PriceCents)})
		}
		return out
	}

	var origin delivery.Point
	if in.Origin == nil {
		missing("/origin")
	} else if p, invalid := in.Origin.point("/origin"); invalid != nil {
		errs = append(errs, *invalid)
	} else {
		origin = p
	}
	s := delivery.Settings{StreetFactorPermille: number("/street_factor_permille", in.StreetFactor), MaxKm: in.MaxKm.Value,
		RainMinutes: number("/rain_minutes", in.RainMinutes)}
	if !in.MaxKm.Set {
		missing("/max_km")
	}
	if in.Normal == nil {
		missing("/normal")
	} else {
		s.Normal = table("/normal", *in.Normal)
	}
	switch {
	case !in.Rain.Set:
		missing("/rain")
	case in.Rain.Value != nil:
		s.Rain = new(table("/rain", *in.Rain.Value))
	}
	return origin, s, errs
}

type rainRateJSON struct {
	Available   bool       `json:"available"`
	Active      bool       `json:"active"`
	RainUntil   *time.Time `json:"rain_until"`
	RainMinutes int        `json:"rain_minutes"`
}

// deliveryETagPrefix distingue este ETag de los demás de la API: "delivery-3".
const deliveryETagPrefix = "delivery-"

// deliveryMessages son los mensajes en español de cada problema del tarifario (guía de voz).
var deliveryMessages = map[delivery.ProblemKind]string{
	delivery.OutOfRange:   "Está fuera del rango permitido.",
	delivery.NoBands:      "Agrega al menos un renglón; sin él no se puede cobrar el envío.",
	delivery.NotAscending: "Cada renglón tiene que llegar más lejos que el anterior.",
}

// ---------------------------------------------------------------------------------------------------------------
// Handlers
// ---------------------------------------------------------------------------------------------------------------

// createDeliveryQuote atiende POST /v1/branches/{branch_id}/delivery-quotes (pública): cuánto cuesta llevar un pedido a un
// punto. No guarda nada, y tampoco escribe el punto en el registro: es un dato personal.
func (h *handlers) createDeliveryQuote(w http.ResponseWriter, r *http.Request) {
	var in deliveryQuoteRequest
	if !h.decodeJSON(w, r, &in) {
		return
	}
	if in.Location == nil {
		h.badRequest(w, r, FieldError{Pointer: "/location", Code: CodeValidationFailed, Message: "Marca en el mapa a dónde lo llevamos."})
		return
	}
	to, invalid := in.Location.point("/location")
	if invalid != nil {
		h.badRequest(w, r, *invalid)
		return
	}
	branch, clock, ok := h.orderingBranch(w, r)
	if !ok {
		return
	}
	date := ""
	if in.Date != nil {
		date = *in.Date
	}
	day, ok := h.deliveryDay(w, r, branch, date, "/date")
	if !ok {
		return
	}
	config, err := h.delivery.LoadDelivery(r.Context(), branch.CompanyID, branch.ID)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	writeJSON(w, h.logger, http.StatusOK, toDeliveryQuoteJSON(branch, day, config.QuoteTo(clock, h.now(), day, to)))
}

// writeDeliverySettings lee el tarifario como quedó y lo responde con su ETag.
func (h *handlers) writeDeliverySettings(w http.ResponseWriter, r *http.Request, branch catalog.Branch) {
	config, err := h.delivery.LoadDelivery(r.Context(), branch.CompanyID, branch.ID)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	w.Header().Set("ETag", versionETag(deliveryETagPrefix, config.Version))
	writeJSON(w, h.logger, http.StatusOK, deliverySettingsJSON{Origin: config.Origin, Settings: config.Settings})
}

// getDeliverySettings atiende GET /v1/branches/{branch_id}/delivery-settings.
func (h *handlers) getDeliverySettings(w http.ResponseWriter, r *http.Request) {
	if branch, _, ok := h.orderingBranch(w, r); ok {
		h.writeDeliverySettings(w, r, branch)
	}
}

// saveDeliverySettings atiende PUT /v1/branches/{branch_id}/delivery-settings: guarda el tarifario completo si nadie lo
// guardó después de que la pantalla lo leyó (If-Match).
func (h *handlers) saveDeliverySettings(w http.ResponseWriter, r *http.Request) {
	match := r.Header.Get("If-Match")
	if match == "" {
		writeProblem(w, r, h.logger, Problem{Status: http.StatusPreconditionRequired, Code: CodeIfMatchRequired, Title: "Falta If-Match",
			Detail: "Manda en If-Match el ETag del tarifario como lo leíste, para no pisar los cambios de otra persona."})
		return
	}
	var in deliverySettingsInput
	if !h.decodeJSON(w, r, &in) {
		return
	}
	origin, settings, errs := in.settings()
	if len(errs) == 0 { // Con datos que faltan, revisar lo demás solo repetiría los mismos campos.
		for _, p := range settings.Validate() {
			code := CodeValidationFailed
			if p.Kind == delivery.NotAscending {
				code = CodeBandsNotAscending
			}
			errs = append(errs, FieldError{Pointer: p.Pointer, Code: code, Message: deliveryMessages[p.Kind]})
		}
	}
	if len(errs) > 0 {
		h.badRequest(w, r, errs...)
		return
	}
	branch, _, ok := h.orderingBranch(w, r)
	if !ok {
		return
	}
	version, valid := parseVersionETag(deliveryETagPrefix, match)
	err := delivery.ErrEditConflict // Un ETag que no es nuestro nunca coincide.
	if valid {
		_, actor := companyAndActor(r)
		err = h.delivery.SaveDelivery(r.Context(), branch.CompanyID, actor, branch.ID, version, origin, settings)
	}
	switch {
	case errors.Is(err, delivery.ErrEditConflict):
		writeProblem(w, r, h.logger, Problem{Status: http.StatusPreconditionFailed, Code: CodeEditConflict, Title: "Alguien guardó antes que tú",
			Detail: "Otra persona cambió el tarifario después de que lo abriste. Vuelve a abrirlo y haz tu cambio otra vez."})
	case errors.Is(err, delivery.ErrBranchNotFound):
		h.notFound(w, r) // Se archivó entre las dos consultas.
	case err != nil:
		h.internalError(w, r, err)
	default:
		h.writeDeliverySettings(w, r, branch)
	}
}

// writeRainRate responde si la lluvia está encendida ahora. Lo responden las tres rutas de la lluvia.
func (h *handlers) writeRainRate(w http.ResponseWriter, r *http.Request, branch catalog.Branch) {
	config, err := h.delivery.LoadDelivery(r.Context(), branch.CompanyID, branch.ID)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	until := config.RainActive(h.now())
	writeJSON(w, h.logger, http.StatusOK, rainRateJSON{Available: config.Rain != nil, Active: until != nil, RainUntil: until, RainMinutes: config.RainMinutes})
}

// getRainRate atiende GET /v1/branches/{branch_id}/rain-rate.
func (h *handlers) getRainRate(w http.ResponseWriter, r *http.Request) {
	if branch, _, ok := h.orderingBranch(w, r); ok {
		h.writeRainRate(w, r, branch)
	}
}

// activateRainRate atiende POST …/rain-rate/activate: enciende la lluvia por los minutos de la sucursal.
func (h *handlers) activateRainRate(w http.ResponseWriter, r *http.Request) {
	branch, _, ok := h.orderingBranch(w, r)
	if !ok {
		return
	}
	_, actor := companyAndActor(r)
	err := h.delivery.StartRain(r.Context(), branch.CompanyID, actor, branch.ID, h.now())
	switch {
	case errors.Is(err, delivery.ErrNoRainTable):
		writeProblem(w, r, h.logger, Problem{Status: http.StatusUnprocessableEntity, Code: CodeRainRateNotConfigured, Title: "No hay tarifa de lluvia",
			Detail: "Esta sucursal no tiene tarifa de lluvia. El administrador la agrega en el tarifario."})
	case err != nil:
		h.internalError(w, r, err)
	default:
		h.writeRainRate(w, r, branch)
	}
}

// deactivateRainRate atiende POST …/rain-rate/deactivate. Apagar lo apagado responde lo mismo.
func (h *handlers) deactivateRainRate(w http.ResponseWriter, r *http.Request) {
	branch, _, ok := h.orderingBranch(w, r)
	if !ok {
		return
	}
	_, actor := companyAndActor(r)
	if err := h.delivery.StopRain(r.Context(), branch.CompanyID, actor, branch.ID); err != nil {
		h.internalError(w, r, err)
		return
	}
	h.writeRainRate(w, r, branch)
}
