package httpapi

import (
	"bytes"    // El cuerpo ya leído, para decodificarlo.
	"errors"   // errors.Is y errors.As.
	"io"       // Leer el cuerpo completo, para su huella.
	"net/http" // Handlers.
	"strconv"  // Índices en los JSON Pointer.
	"time"     // La hora elegida.

	"uuid" // Ids.

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/businessday"
	"github.com/bayalad7/umami/backend/internal/catalog"
	"github.com/bayalad7/umami/backend/internal/idempotency"
	"github.com/bayalad7/umami/backend/internal/money"
	"github.com/bayalad7/umami/backend/internal/ordering"
	"github.com/bayalad7/umami/backend/internal/text"
)

// POST /v1/branches/{branch_id}/orders (contrato 0.11.0, sesiones 1.4.3, 1.4.5 y 1.4.6; CU-001, CU-002, CU-034 y CU-035): el pedido que
// envía el cliente, sin sesión. Aquí se lee y se responde; si se acepta lo decide ordering.Service.

// withOrders devuelve el handler solo si hay servicio de órdenes y MenuStore (de ahí sale la sucursal); si no, nil.
func withOrders(f func(h *handlers) http.HandlerFunc) func(h *handlers) http.HandlerFunc {
	return func(h *handlers) http.HandlerFunc {
		if h.orders == nil || h.menu == nil {
			return nil
		}
		return f(h)
	}
}

// onlineOrderItemInput es un artículo del pedido: el de una cotización (incrustado: sus campos van al mismo nivel) con
// su nota.
type onlineOrderItemInput struct {
	quoteItemRequest
	Notes *string `json:"notes"`
}

type onlineOrderInput struct {
	ServiceMode  ordering.Mode `json:"service_mode"`
	ScheduledFor patchString   `json:"scheduled_for"` // Distingue null («lo antes posible») de no venir.
	Customer     struct {
		Name  string `json:"name"`
		Phone string `json:"phone"`
	} `json:"customer"`
	Delivery *struct {
		Address    string  `json:"address"`
		References *string `json:"references"`
		// Los dos son obligatorios y pueden ser null: sin ubicación en el mapa, o con el envío por confirmar.
		Location    nullable[geoPointInput] `json:"location"`
		ExpectedFee nullable[int64]         `json:"expected_fee_cents"`
	} `json:"delivery"`
	Payment            ordering.Payment `json:"payment"`
	Notes              *string          `json:"notes"`
	ExpectedItemsTotal *int64           `json:"expected_items_total_cents"`
	// TrackingToken es el enlace de seguimiento que generó el celular. Aquí se cambia por su huella y no se guarda.
	TrackingToken string                 `json:"tracking_token"`
	Items         []onlineOrderItemInput `json:"items"`
}

type onlineOrderOptionJSON struct {
	GroupName  string `json:"group_name"`
	OptionName string `json:"option_name"`
	Quantity   int    `json:"quantity"`
}

type onlineOrderItemJSON struct {
	ProductName    string                  `json:"product_name"`
	VariantName    string                  `json:"variant_name"`
	Options        []onlineOrderOptionJSON `json:"options"`
	Quantity       int                     `json:"quantity"`
	UnitPriceCents int64                   `json:"unit_price_cents"`
	LineTotalCents int64                   `json:"line_total_cents"`
	Notes          *string                 `json:"notes"`
}

type onlineOrderJSON struct {
	Folio            string                `json:"folio"`
	Status           ordering.Status       `json:"status"`
	ServiceMode      ordering.Mode         `json:"service_mode"`
	ScheduledFor     *time.Time            `json:"scheduled_for"`
	Payment          ordering.Payment      `json:"payment"`
	Notes            *string               `json:"notes"`
	Currency         string                `json:"currency"`
	ItemsTotalCents  int64                 `json:"items_total_cents"`
	DeliveryFeeCents *int64                `json:"delivery_fee_cents"`
	TotalCents       int64                 `json:"total_cents"`
	CreatedAt        time.Time             `json:"created_at"`
	Items            []onlineOrderItemJSON `json:"items"`
}

// toOnlineOrderJSON convierte la orden a la forma del contrato.
func toOnlineOrderJSON(o ordering.Order) onlineOrderJSON {
	return onlineOrderJSON{Folio: o.Folio, Status: o.Status, ServiceMode: o.Mode, ScheduledFor: o.ScheduledFor, Payment: o.Payment,
		Notes: o.Notes, Currency: o.Currency, ItemsTotalCents: o.ItemsTotalCents, DeliveryFeeCents: o.DeliveryFeeCents,
		TotalCents: o.TotalCents, CreatedAt: o.CreatedAt, Items: toOnlineOrderItemsJSON(o.Items)}
}

// toOnlineOrderItemsJSON convierte los artículos de una orden. La usan la respuesta del cliente y el pedido que ve el personal.
func toOnlineOrderItemsJSON(items []ordering.OrderItem) []onlineOrderItemJSON {
	out := make([]onlineOrderItemJSON, 0, len(items))
	for _, it := range items {
		ij := onlineOrderItemJSON{ProductName: it.ProductName, VariantName: it.VariantName, Quantity: it.Quantity, UnitPriceCents: it.UnitPriceCents,
			LineTotalCents: it.LineTotalCents, Notes: it.Notes, Options: make([]onlineOrderOptionJSON, 0, len(it.Options))}
		for _, opt := range it.Options {
			ij.Options = append(ij.Options, onlineOrderOptionJSON(opt)) // Los dos structs tienen los mismos campos: se convierte directo.
		}
		out = append(out, ij)
	}
	return out
}

// request convierte el cuerpo en un pedido, con los textos limpios, y junta todos los datos inválidos.
func (in onlineOrderInput) request() (ordering.PlaceRequest, []FieldError) {
	var errs []FieldError
	bad := func(pointer, message string) {
		errs = append(errs, FieldError{Pointer: pointer, Code: CodeValidationFailed, Message: message})
	}
	// note limpia un texto opcional: vacío es como no escribirlo.
	note := func(pointer string, s *string, limit int) *string {
		if s == nil {
			return nil
		}
		clean, ok := text.CleanText(*s, limit)
		if !ok {
			bad(pointer, "Escribe hasta "+strconv.Itoa(limit)+" caracteres.")
		}
		return optional(clean)
	}

	req := ordering.PlaceRequest{Mode: in.ServiceMode, Payment: in.Payment, Notes: note("/notes", in.Notes, ordering.MaxNoteChars)}
	if in.ServiceMode != ordering.Pickup && in.ServiceMode != ordering.Delivery {
		bad("/service_mode", "Elige si pasas por tu pedido o te lo llevamos.")
	}
	switch {
	case !in.ScheduledFor.Set:
		bad("/scheduled_for", "Elige una hora, o null para lo antes posible.")
	case in.ScheduledFor.Value != nil:
		at, err := time.Parse(time.RFC3339, *in.ScheduledFor.Value)
		if err != nil {
			bad("/scheduled_for", "La hora tiene que ser una de las que manda el servidor.")
		}
		req.ScheduledFor = &at
	}
	name, ok := text.CleanName(in.Customer.Name, ordering.MaxNameChars)
	if !ok {
		bad("/customer/name", "Escribe tu nombre.")
	}
	req.CustomerName = name
	if req.Phone, ok = ordering.ParsePhone(in.Customer.Phone); !ok {
		bad("/customer/phone", "Escribe tu teléfono a 10 dígitos.")
	}
	switch {
	case in.ServiceMode == ordering.Delivery && in.Delivery == nil:
		bad("/delivery", "Escribe a dónde lo llevamos.")
	case in.ServiceMode == ordering.Pickup && in.Delivery != nil:
		bad("/delivery", "Un pedido para recoger no lleva domicilio.")
	case in.Delivery != nil:
		address, ok := text.CleanText(in.Delivery.Address, ordering.MaxAddressChars)
		if !ok || address == "" {
			bad("/delivery/address", "Escribe tu dirección, hasta "+strconv.Itoa(ordering.MaxAddressChars)+" caracteres.")
		}
		req.Address = &ordering.Address{Text: address, References: note("/delivery/references", in.Delivery.References, ordering.MaxReferencesChars),
			ExpectedFeeCents: in.Delivery.ExpectedFee.Value}
		switch location := in.Delivery.Location; {
		case !location.Set:
			bad("/delivery/location", "Manda la ubicación, o null si no la marcó en el mapa.")
		case location.Value != nil:
			p, invalid := location.Value.point("/delivery/location")
			if invalid != nil {
				errs = append(errs, *invalid)
			}
			req.Address.Location = &p
		}
		switch fee := in.Delivery.ExpectedFee; {
		case !fee.Set || (fee.Value != nil && *fee.Value < 0):
			bad("/delivery/expected_fee_cents", "Manda el envío que vio el cliente en centavos, o null si vio «Por confirmar».")
		case fee.Value != nil && in.Delivery.Location.Set && in.Delivery.Location.Value == nil:
			bad("/delivery/expected_fee_cents", "Sin ubicación el envío queda por confirmar: manda null.")
		}
	}
	if m := in.Payment.Method; m != ordering.Cash && m != ordering.Transfer {
		bad("/payment/method", "Elige cómo vas a pagar.")
	}
	if t := in.Payment.Timing; t != ordering.Prepay && t != ordering.OnReceipt {
		bad("/payment/timing", "Elige cuándo vas a pagar.")
	}
	if in.ExpectedItemsTotal == nil || *in.ExpectedItemsTotal < 0 {
		bad("/expected_items_total_cents", "Manda el total que vio el cliente, en centavos.")
	} else {
		req.ExpectedTotalCents = *in.ExpectedItemsTotal
	}
	if !auth.WellFormed(auth.PrefixTracking, in.TrackingToken) {
		bad("/tracking_token", "Manda el enlace de seguimiento: umr_ y 32 bytes al azar en base64url.")
	}
	req.TrackingHash = auth.HashToken(in.TrackingToken)
	if len(in.Items) == 0 || len(in.Items) > ordering.MaxItems {
		bad("/items", "El pedido lleva de 1 a 100 artículos.")
		return req, errs
	}
	for i, it := range in.Items {
		quote, invalid := it.toQuote(i)
		if invalid != nil {
			errs = append(errs, *invalid)
			continue
		}
		req.Items = append(req.Items, ordering.PlaceItem{Quote: quote, Notes: note("/items/"+strconv.Itoa(i)+"/notes", it.Notes, ordering.MaxNoteChars)})
	}
	return req, errs
}

// createOnlineOrder atiende POST /v1/branches/{branch_id}/orders.
//
// La ruta pide Idempotency-Key, pero no pasa por el middleware idempotent: ese guarda la llave por persona y aquí no
// hay sesión. La llave se guarda en la orden y la revisa ordering.Service (ADR-0030).
func (h *handlers) createOnlineOrder(w http.ResponseWriter, r *http.Request) {
	key, ok := h.idempotencyKey(w, r)
	if !ok {
		return
	}
	// Se lee el cuerpo completo para sacar su huella y después se decodifica de esos mismos bytes.
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, bodyLimit(r)))
	if err != nil {
		h.badRequest(w, r, jsonFieldError(err))
		return
	}
	r.Body = io.NopCloser(bytes.NewReader(body))
	var in onlineOrderInput
	if !h.decodeJSON(w, r, &in) {
		return
	}
	req, errs := in.request()
	if len(errs) > 0 {
		h.badRequest(w, r, errs...)
		return
	}
	branch, clock, ok := h.orderingBranch(w, r)
	if !ok {
		return
	}
	req.Key, req.Hash = key, idempotency.Hash(r.Method, r.URL.Path, body)
	order, repeated, err := h.orders.Place(r.Context(), branch, req, h.now())
	if err != nil {
		h.orderError(w, r, branch, clock, req, err)
		return
	}
	if repeated {
		w.Header().Set("Idempotency-Replayed", "true")
	}
	writeJSON(w, h.logger, http.StatusCreated, toOnlineOrderJSON(order))
}

// orderError responde por qué no se creó la orden, con lo que la pantalla necesita para corregirlo.
func (h *handlers) orderError(w http.ResponseWriter, r *http.Request, branch catalog.Branch, clock ordering.Clock, req ordering.PlaceRequest, err error) {
	var outside *ordering.OutsideHoursError
	var items *ordering.ItemsError
	var price *ordering.PriceChangedError
	var fee *ordering.DeliveryFeeChangedError
	p := Problem{Status: http.StatusUnprocessableEntity}
	switch {
	case errors.Is(err, ordering.ErrKeyReused):
		p.Code, p.Title, p.Detail = CodeIdempotencyKeyReused, "Llave usada con otro pedido", "Esta Idempotency-Key ya se usó con otro pedido: genera una nueva para este."
	case errors.Is(err, ordering.ErrTrackingTaken):
		h.badRequest(w, r, FieldError{Pointer: "/tracking_token", Code: CodeValidationFailed, Message: "Ese enlace de seguimiento ya es de otro pedido: genera uno nuevo."})
		return
	case errors.Is(err, ordering.ErrPaused):
		p.Code, p.Title, p.Detail = CodeOnlineOrdersPaused, "Por ahora no recibimos pedidos", "El restaurante pausó los pedidos en línea. Intenta más tarde."
	case errors.Is(err, ordering.ErrPaymentNotAccepted):
		p.Code, p.Title, p.Detail = CodePaymentNotAccepted, "Esa forma de pago no se acepta", "Elige otra forma de pago."
	case errors.As(err, &outside):
		p.Code, p.Title, p.Detail = CodeOutsideServiceHours, "Esa hora no está disponible", "Ahora no recibimos pedidos para lo antes posible. Elige una hora."
		if req.ScheduledFor != nil {
			p.Detail = "Las " + req.ScheduledFor.In(clock.Location).Format("15:04") + " ya no están disponibles. Elige otra hora."
		}
		slots := toOrderSlotsJSON(branch, outside.Config, outside.Availability)
		p.OrderSlots = &slots
	case errors.As(err, &items):
		for _, problem := range items.Problems {
			p.Errors = append(p.Errors, pricingFieldError(problem.Index, problem.Err))
		}
		p.Code, p.Title, p.Detail = p.Errors[0].Code, "Hay artículos que no se pueden vender así", "Revisa los artículos marcados."
	case errors.As(err, &price):
		p.Status, p.Code, p.Title = http.StatusConflict, CodePriceChanged, "El precio cambió"
		p.Detail = "El total de tu pedido ahora es " + money.Format(price.TotalCents) + ". Revísalo antes de enviarlo."
		quote := quoteJSON{Currency: branch.Currency, BusinessDate: price.DeliveryDate.Format(businessday.Layout), MenuVersion: versionJSON(price.MenuVersion),
			SubtotalCents: price.TotalCents, Items: make([]quotedItemJSON, 0, len(price.Lines))}
		for _, l := range price.Lines {
			quote.Items = append(quote.Items, quotedItemJSON{UnitPriceCents: l.UnitPriceCents, LineTotalCents: l.LineTotalCents, PriceRuleID: l.RuleID})
		}
		p.Quote = &quote
		if price.Delivery != nil {
			p.Detail = "Cambiaron el total de tu pedido y el envío. Revísalos antes de enviarlo."
			p.DeliveryQuote = new(toDeliveryQuoteJSON(branch, price.DeliveryDate, *price.Delivery))
		}
	case errors.As(err, &fee):
		p.Status, p.Code, p.Title = http.StatusConflict, CodeDeliveryFeeChanged, "El envío cambió"
		p.Detail = "El costo del envío ahora queda por confirmar. Revísalo antes de enviar tu pedido."
		if cents := fee.Quote.FeeCents; cents != nil {
			p.Detail = "El envío ahora cuesta " + money.Format(*cents) + ". Revísalo antes de enviar tu pedido."
		}
		p.DeliveryQuote = new(toDeliveryQuoteJSON(branch, fee.DeliveryDate, fee.Quote))
	default:
		h.internalError(w, r, err)
		return
	}
	writeProblem(w, r, h.logger, p)
}

// toQuote convierte el artículo i de un carrito en lo que cotiza catalog. Un id mal escrito es un dato inválido (400).
// Una cantidad que no es un entero de 1 a 999 se vuelve 0, y catalog responde INVALID_QUANTITY en su lugar (422, con los
// demás problemas del carrito).
func (it quoteItemRequest) toQuote(i int) (catalog.QuoteRequest, *FieldError) {
	out := catalog.QuoteRequest{ProductID: it.ProductID, Quantity: 1, Selections: map[uuid.UUID][]uuid.UUID{}}
	if it.VariantID != nil {
		out.VariantID = *it.VariantID
	}
	if it.Quantity != nil {
		out.Quantity, _ = catalog.QuantityFromJSON(*it.Quantity) // Con error da 0: lo dice arriba.
	}
	for groupKey, options := range it.Options {
		pointer := "/items/" + strconv.Itoa(i) + "/options/" + groupKey
		group, err := uuid.Parse(groupKey)
		if err != nil {
			return out, &FieldError{Pointer: pointer, Code: CodeValidationFailed, Message: "No es un id."}
		}
		for j, o := range options {
			option, err := uuid.Parse(o)
			if err != nil {
				return out, &FieldError{Pointer: pointer + "/" + strconv.Itoa(j), Code: CodeValidationFailed, Message: "No es un id."}
			}
			out.Selections[group] = append(out.Selections[group], option)
		}
	}
	return out, nil
}
