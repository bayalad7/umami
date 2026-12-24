package httpapi

import (
	"context"       // Firma de MenuStore.
	"crypto/sha256" // La huella del menú para el ETag.
	"encoding/hex"  // El ETag en hexadecimal.
	"encoding/json" // El cuerpo de la respuesta y la cantidad tal como llega.
	"errors"        // errors.Is y errors.As.
	"net/http"      // Handlers.
	"strconv"       // Índices en los JSON Pointer.
	"time"          // El día de entrega.

	"uuid" // Ids.

	"github.com/bayalad7/umami/backend/internal/businessday"
	"github.com/bayalad7/umami/backend/internal/catalog"
)

// Rutas del menú (contrato 0.6.0, sesión 1.3.2; CU-001, CU-002, CU-011, CU-022). Traducen: qué se vende, a qué precio
// y qué está agotado lo decide catalog; leer y guardar, el store.

// MenuStore es lo que las rutas del menú necesitan del store (*store.Store la cumple). Es una interfaz para que httpapi
// no dependa del store y las pruebas puedan usar una base de verdad o una falsa.
type MenuStore interface {
	// FindOpenBranch busca una sucursal abierta sin saber su empresa (rutas públicas); catalog.ErrBranchNotFound si no.
	FindOpenBranch(ctx context.Context, branchID uuid.UUID) (catalog.Branch, error)
	// LoadMenuOn carga el menú de la empresa con los ajustes de la sucursal y lo agotado el día de entrega day.
	LoadMenuOn(ctx context.Context, companyID, branchID uuid.UUID, day time.Time) (catalog.Menu, error)
	// ListTaxProfiles devuelve los perfiles de impuestos vigentes de la empresa.
	ListTaxProfiles(ctx context.Context, companyID uuid.UUID) ([]catalog.TaxProfile, error)
}

// withMenu devuelve el handler solo si hay MenuStore; si no, nil (la ruta no se registra).
func withMenu(f func(h *handlers) http.HandlerFunc) func(h *handlers) http.HandlerFunc {
	return func(h *handlers) http.HandlerFunc {
		if h.menu == nil {
			return nil
		}
		return f(h)
	}
}

// ---------------------------------------------------------------------------------------------------------------
// Cuerpos (los del contrato)
// ---------------------------------------------------------------------------------------------------------------

type menuVariantJSON struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Unit string    `json:"unit"`
}

// priceConditionJSON es una condición de regla. OptionID y N son punteros con omitempty: cada tipo de condición lleva
// solo lo suyo (el contrato tiene additionalProperties: false en cada forma).
type priceConditionJSON struct {
	GroupID  uuid.UUID  `json:"group_id"`
	Kind     string     `json:"kind"`
	OptionID *uuid.UUID `json:"option_id,omitempty"`
	N        *int       `json:"n,omitempty"`
}

type priceRuleJSON struct {
	ID         uuid.UUID            `json:"id"`
	VariantID  *uuid.UUID           `json:"variant_id"`
	PriceCents int64                `json:"price_cents"`
	Conditions []priceConditionJSON `json:"conditions"`
}

type publicOptionJSON struct {
	ID              uuid.UUID `json:"id"`
	Name            string    `json:"name"`
	PriceDeltaCents int64     `json:"price_delta_cents"`
	SoldOut         bool      `json:"sold_out"`
}

type publicOptionGroupJSON struct {
	ID              uuid.UUID          `json:"id"`
	Name            string             `json:"name"`
	Min             int                `json:"min"`
	Max             int                `json:"max"`
	DefaultOptionID *uuid.UUID         `json:"default_option_id"`
	AllowRepeats    bool               `json:"allow_repeats"`
	VariantIDs      []uuid.UUID        `json:"variant_ids"` // nil se vuelve null: «a todas».
	Options         []publicOptionJSON `json:"options"`
}

type publicProductJSON struct {
	ID           uuid.UUID               `json:"id"`
	Name         string                  `json:"name"`
	Description  *string                 `json:"description"`
	ImageURL     *string                 `json:"image_url"`
	SoldOut      bool                    `json:"sold_out"`
	FromPrice    *int64                  `json:"from_price_cents"` // nil se manda como null (ADR-0029).
	Variants     []menuVariantJSON       `json:"variants"`
	OptionGroups []publicOptionGroupJSON `json:"option_groups"`
	PriceRules   []priceRuleJSON         `json:"price_rules"`
}

type publicCategoryJSON struct {
	ID       uuid.UUID           `json:"id"`
	Name     string              `json:"name"`
	Products []publicProductJSON `json:"products"`
}

type publicMenuJSON struct {
	BranchID     uuid.UUID            `json:"branch_id"`
	Currency     string               `json:"currency"`
	BusinessDate string               `json:"business_date"`
	MenuVersion  *int                 `json:"menu_version"`
	Categories   []publicCategoryJSON `json:"categories"`
}

// quoteItemRequest es un artículo del carrito. Quantity es un json.Number para distinguir «1.5» (INVALID_QUANTITY) de
// un 1; las llaves de Options llegan como texto y se convierten a ids.
type quoteItemRequest struct {
	ProductID uuid.UUID           `json:"product_id"`
	VariantID *uuid.UUID          `json:"variant_id"`
	Options   map[string][]string `json:"options"`
	Quantity  *json.Number        `json:"quantity"`
}

type quoteRequest struct {
	Date  *string            `json:"date"`
	Items []quoteItemRequest `json:"items"`
}

type quotedItemJSON struct {
	UnitPriceCents int64     `json:"unit_price_cents"`
	LineTotalCents int64     `json:"line_total_cents"`
	PriceRuleID    uuid.UUID `json:"price_rule_id"`
}

type quoteJSON struct {
	Currency      string           `json:"currency"`
	BusinessDate  string           `json:"business_date"`
	MenuVersion   *int             `json:"menu_version"`
	SubtotalCents int64            `json:"subtotal_cents"`
	Items         []quotedItemJSON `json:"items"`
}

type taxProfileLineJSON struct {
	TaxCode    string `json:"tax_code"`
	FactorType string `json:"factor_type"`
	RateMicros *int64 `json:"rate_micros"`
}

type taxProfileJSON struct {
	ID              uuid.UUID            `json:"id"`
	Name            string               `json:"name"`
	TaxObjectCode   string               `json:"tax_object_code"`
	IncludedInPrice bool                 `json:"included_in_price"`
	Lines           []taxProfileLineJSON `json:"lines"`
}

// optional devuelve nil para un texto vacío (el contrato manda null) o un puntero a una copia.
func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// optionalID devuelve nil para uuid.Nil() o un puntero a una copia.
func optionalID(id uuid.UUID) *uuid.UUID {
	if id == uuid.Nil() {
		return nil
	}
	return &id
}

// versionJSON: 0 (la empresa no guarda ninguna versión) se manda como null.
func versionJSON(v int) *int {
	if v == 0 {
		return nil
	}
	return &v
}

// toRulesJSON convierte las reglas de un producto (con el precio que ya traigan).
func toRulesJSON(rules []catalog.PriceRule) []priceRuleJSON {
	out := make([]priceRuleJSON, 0, len(rules))
	for _, r := range rules {
		conds := make([]priceConditionJSON, 0, len(r.Conditions))
		for _, c := range r.Conditions {
			cj := priceConditionJSON{GroupID: c.GroupID, Kind: string(c.Kind)}
			if c.Kind == catalog.Includes {
				cj.OptionID = optionalID(c.OptionID)
			} else {
				n := c.N
				cj.N = &n
			}
			conds = append(conds, cj)
		}
		out = append(out, priceRuleJSON{ID: r.ID, VariantID: optionalID(r.VariantID), PriceCents: r.PriceCents, Conditions: conds})
	}
	return out
}

// toPublicMenuJSON convierte el menú de una sucursal a la forma del contrato: lo que vende ese día (ForBranch) y el
// «precio desde» de cada producto (FromPrice, ADR-0029).
func toPublicMenuJSON(b catalog.Branch, date string, menu catalog.Menu) (publicMenuJSON, error) {
	view := menu.ForBranch(b.ID)
	out := publicMenuJSON{BranchID: b.ID, Currency: b.Currency, BusinessDate: date, MenuVersion: versionJSON(menu.Version),
		Categories: make([]publicCategoryJSON, 0, len(view))}
	for _, c := range view {
		cj := publicCategoryJSON{ID: c.ID, Name: c.Name, Products: make([]publicProductJSON, 0, len(c.Products))}
		for _, p := range c.Products {
			from, ok, err := menu.FromPrice(b.ID, p.ID)
			if err != nil {
				// ForBranch solo trae lo que la sucursal vende: un error aquí es un menú inconsistente.
				return publicMenuJSON{}, err
			}
			var fromPrice *int64
			if ok && !p.SoldOut {
				fromPrice = &from
			}
			pj := publicProductJSON{ID: p.ID, Name: p.Name, Description: optional(p.Description), ImageURL: optional(p.ImageURL),
				SoldOut: p.SoldOut, FromPrice: fromPrice, Variants: make([]menuVariantJSON, 0, len(p.Variants)),
				OptionGroups: make([]publicOptionGroupJSON, 0, len(p.Groups)), PriceRules: toRulesJSON(p.Rules)}
			for _, v := range p.Variants {
				pj.Variants = append(pj.Variants, menuVariantJSON{ID: v.ID, Name: v.Name, Unit: v.Unit})
			}
			for _, g := range p.Groups {
				gj := publicOptionGroupJSON{ID: g.ID, Name: g.Name, Min: g.Min, Max: g.Max, DefaultOptionID: optionalID(g.DefaultOptionID),
					AllowRepeats: g.AllowRepeats, Options: make([]publicOptionJSON, 0, len(g.Options))}
				if len(g.AppliesTo) > 0 {
					gj.VariantIDs = g.AppliesTo
				}
				for _, o := range g.Options {
					gj.Options = append(gj.Options, publicOptionJSON{ID: o.ID, Name: o.Name, PriceDeltaCents: o.PriceDeltaCents,
						SoldOut: p.SoldOutOptions[o.ID]})
				}
				pj.OptionGroups = append(pj.OptionGroups, gj)
			}
			cj.Products = append(cj.Products, pj)
		}
		out.Categories = append(out.Categories, cj)
	}
	return out, nil
}

// ---------------------------------------------------------------------------------------------------------------
// La sucursal y el día de las rutas públicas
// ---------------------------------------------------------------------------------------------------------------

// openBranchDay busca la sucursal abierta de la ruta y el día de entrega pedido (date: "" = hoy). Responde y devuelve
// ok = false si la sucursal no existe (404) o la fecha no sirve (400: mal escrita o anterior al día de hoy).
func (h *handlers) openBranchDay(w http.ResponseWriter, r *http.Request, date, pointer string) (catalog.Branch, time.Time, bool) {
	branchID, err := uuid.Parse(r.PathValue("branch_id"))
	if err != nil {
		h.notFound(w, r)
		return catalog.Branch{}, time.Time{}, false
	}
	branch, err := h.menu.FindOpenBranch(r.Context(), branchID)
	if errors.Is(err, catalog.ErrBranchNotFound) {
		h.notFound(w, r)
		return catalog.Branch{}, time.Time{}, false
	}
	if err != nil {
		h.internalError(w, r, err)
		return catalog.Branch{}, time.Time{}, false
	}
	day, ok := h.deliveryDay(w, r, branch, date, pointer)
	return branch, day, ok
}

// deliveryDay es el día de entrega pedido (date: "" = hoy) en el día de operación de la sucursal. Responde y devuelve
// ok = false si la fecha no sirve (400: mal escrita o anterior al día de hoy).
func (h *handlers) deliveryDay(w http.ResponseWriter, r *http.Request, branch catalog.Branch, date, pointer string) (time.Time, bool) {
	clock, err := businessday.NewClock(branch.Timezone, branch.DayStart)
	if err != nil {
		h.internalError(w, r, err) // La base tiene una zona horaria que Go no conoce: es un dato roto (P-069).
		return time.Time{}, false
	}
	today := clock.Date(h.now())
	if date == "" {
		return today, true
	}
	day, err := businessday.Parse(date)
	switch {
	case err != nil:
		h.badRequest(w, r, FieldError{Pointer: pointer, Code: CodeValidationFailed, Message: "La fecha tiene que ser AAAA-MM-DD."})
		return time.Time{}, false
	case day.Before(today):
		h.badRequest(w, r, FieldError{Pointer: pointer, Code: CodeValidationFailed,
			Message: "La fecha de entrega no puede ser anterior a hoy (" + today.Format(businessday.Layout) + ")."})
		return time.Time{}, false
	}
	return day, true
}

// ---------------------------------------------------------------------------------------------------------------
// Handlers
// ---------------------------------------------------------------------------------------------------------------

// getPublicMenu atiende GET /v1/branches/{branch_id}/menu: el menú de la sucursal el día de entrega, como lo ve el
// cliente. Responde con ETag (la huella del cuerpo) y 304 si el cliente ya tiene ese mismo menú (If-None-Match).
func (h *handlers) getPublicMenu(w http.ResponseWriter, r *http.Request) {
	branch, day, ok := h.openBranchDay(w, r, r.URL.Query().Get("date"), "date")
	if !ok {
		return
	}
	menu, err := h.menu.LoadMenuOn(r.Context(), branch.CompanyID, branch.ID, day)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	out, err := toPublicMenuJSON(branch, day.Format(businessday.Layout), menu)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	h.writeCacheable(w, r, out)
}

// writeCacheable responde 200 con el cuerpo en JSON y su ETag (la huella del cuerpo), o 304 sin cuerpo si el cliente
// ya lo tiene (If-None-Match igual). Lo usan el menú público y la página de pedidos.
func (h *handlers) writeCacheable(w http.ResponseWriter, r *http.Request, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	// El ETag es la huella del cuerpo: cambia si cambia cualquier cosa que el cliente vería (versión, agotados, día).
	sum := sha256.Sum256(body)
	etag := `"` + hex.EncodeToString(sum[:16]) + `"`
	w.Header().Set("ETag", etag)
	// no-cache: el navegador puede guardarlo, pero tiene que preguntar antes de usarlo (con If-None-Match).
	w.Header().Set("Cache-Control", "no-cache")
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(append(body, '\n')); err != nil {
		h.logger.Warn("no se pudo escribir la respuesta", "error", err, "route", r.Pattern)
	}
}

// pricingMessages son los mensajes en español de cada problema de precio, para el cliente (guía de voz).
var pricingMessages = map[catalog.ErrorCode]string{
	catalog.ErrUnknownProduct:        "Ese producto no está en el menú.",
	catalog.ErrUnknownBranch:         "Esa sucursal no está en el menú.",
	catalog.ErrInvalidQuantity:       "La cantidad tiene que ser un número entero de 1 a 999.",
	catalog.ErrMissingVariant:        "Elige una presentación.",
	catalog.ErrUnknownVariant:        "Esa presentación no es de este producto.",
	catalog.ErrUnknownGroup:          "Esa pregunta no es de este producto.",
	catalog.ErrOptionNotApplicable:   "Esa pregunta no aplica a esta presentación.",
	catalog.ErrUnknownOption:         "Esa opción no es de esta pregunta.",
	catalog.ErrDuplicateOption:       "Aquí no se puede repetir la misma opción.",
	catalog.ErrMissingRequiredOption: "Falta elegir una opción.",
	catalog.ErrTooManyOptions:        "Elegiste más opciones de las que se permiten.",
	catalog.ErrProductUnavailable:    "Se acabó por hoy.",
	catalog.ErrNotOffered:            "Esa combinación no se vende.",
	catalog.ErrAmbiguousRules:        "El menú tiene dos precios para esto; avisa al restaurante.",
}

// pricingFieldError convierte un problema de precio del artículo i en un dato inválido con su JSON Pointer: el grupo
// u opción si se sabe, el producto si no existe o está agotado, y el artículo completo si es la combinación la que no
// tiene precio (NOT_OFFERED, AMBIGUOUS_RULES) o la sucursal no lo vende.
func pricingFieldError(i int, perr *catalog.Error) FieldError {
	item := "/items/" + strconv.Itoa(i)
	pointer := item
	switch {
	case perr.GroupID != uuid.Nil():
		pointer = item + "/options/" + perr.GroupID.String()
	case perr.Code == catalog.ErrUnknownProduct || perr.Code == catalog.ErrProductUnavailable:
		pointer = item + "/product_id"
	case perr.Code == catalog.ErrMissingVariant || perr.Code == catalog.ErrUnknownVariant:
		pointer = item + "/variant_id"
	case perr.Code == catalog.ErrInvalidQuantity:
		pointer = item + "/quantity"
	}
	return FieldError{Pointer: pointer, Code: ErrorCode(perr.Code), Message: pricingMessages[perr.Code]}
}

// createQuote atiende POST /v1/branches/{branch_id}/quotes: el precio de cada artículo del carrito con las reglas del
// servidor, sin guardar nada. Si algún artículo no se puede vender, 422 con todos los problemas del carrito.
func (h *handlers) createQuote(w http.ResponseWriter, r *http.Request) {
	var req quoteRequest
	if !h.decodeJSON(w, r, &req) {
		return
	}
	if len(req.Items) == 0 || len(req.Items) > 100 {
		h.badRequest(w, r, FieldError{Pointer: "/items", Code: CodeValidationFailed, Message: "El carrito lleva de 1 a 100 artículos."})
		return
	}
	date := ""
	if req.Date != nil {
		date = *req.Date
	}
	branch, day, ok := h.openBranchDay(w, r, date, "/date")
	if !ok {
		return
	}
	menu, err := h.menu.LoadMenuOn(r.Context(), branch.CompanyID, branch.ID, day)
	if err != nil {
		h.internalError(w, r, err)
		return
	}

	out := quoteJSON{Currency: branch.Currency, BusinessDate: day.Format(businessday.Layout), MenuVersion: versionJSON(menu.Version),
		Items: make([]quotedItemJSON, 0, len(req.Items))}
	var problems []FieldError
	for i, it := range req.Items {
		qr := catalog.QuoteRequest{ProductID: it.ProductID, BranchID: branch.ID, Quantity: 1, Selections: map[uuid.UUID][]uuid.UUID{}}
		if it.VariantID != nil {
			qr.VariantID = *it.VariantID
		}
		// Las llaves y los valores de options son ids: uno mal escrito es un dato inválido (400), no un problema de precio.
		for gk, opts := range it.Options {
			gid, err := uuid.Parse(gk)
			if err != nil {
				h.badRequest(w, r, FieldError{Pointer: "/items/" + strconv.Itoa(i) + "/options/" + gk, Code: CodeValidationFailed, Message: "No es un id."})
				return
			}
			for j, ok := range opts {
				oid, err := uuid.Parse(ok)
				if err != nil {
					h.badRequest(w, r, FieldError{Pointer: "/items/" + strconv.Itoa(i) + "/options/" + gk + "/" + strconv.Itoa(j), Code: CodeValidationFailed, Message: "No es un id."})
					return
				}
				qr.Selections[gid] = append(qr.Selections[gid], oid)
			}
		}
		// Cada artículo con su propio error (itemErr): uno que falla no debe arrastrar su error al siguiente.
		var quote catalog.Quote
		var itemErr error
		if it.Quantity != nil {
			qr.Quantity, itemErr = catalog.QuantityFromJSON(*it.Quantity)
		}
		if itemErr == nil {
			quote, itemErr = menu.Quote(qr)
		}
		var perr *catalog.Error
		switch {
		case errors.As(itemErr, &perr):
			problems = append(problems, pricingFieldError(i, perr))
			continue
		case itemErr != nil:
			h.internalError(w, r, itemErr)
			return
		}
		out.Items = append(out.Items, quotedItemJSON{UnitPriceCents: quote.UnitPriceCents, LineTotalCents: quote.LineTotalCents, PriceRuleID: quote.RuleID})
		out.SubtotalCents += quote.LineTotalCents
	}
	if len(problems) > 0 {
		writeProblem(w, r, h.logger, Problem{Status: http.StatusUnprocessableEntity, Code: problems[0].Code,
			Title: "Hay artículos que no se pueden vender así", Detail: "Revisa los artículos marcados.", Errors: problems})
		return
	}
	writeJSON(w, h.logger, http.StatusOK, out)
}

// listTaxProfiles atiende GET /v1/menu/tax-profiles: los perfiles de impuestos de la empresa, para el editor.
func (h *handlers) listTaxProfiles(w http.ResponseWriter, r *http.Request) {
	principal, _ := principalFrom(r.Context())
	profiles, err := h.menu.ListTaxProfiles(r.Context(), *principal.CompanyID)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	out := listOnlyJSON[taxProfileJSON]{Data: make([]taxProfileJSON, 0, len(profiles))}
	for _, p := range profiles {
		pj := taxProfileJSON{ID: p.ID, Name: p.Name, TaxObjectCode: p.ObjectCode, IncludedInPrice: p.IncludedInPrice,
			Lines: make([]taxProfileLineJSON, 0, len(p.Lines))}
		for _, l := range p.Lines {
			lj := taxProfileLineJSON{TaxCode: l.TaxCode, FactorType: string(l.FactorType)}
			if l.FactorType != catalog.FactorExempt {
				micros := l.RateMicros
				lj.RateMicros = &micros
			}
			pj.Lines = append(pj.Lines, lj)
		}
		out.Data = append(out.Data, pj)
	}
	writeJSON(w, h.logger, http.StatusOK, out)
}

// listOnlyJSON es una lista sin paginar ({ "data": [...] }), para lo que siempre es corto (los perfiles de impuestos).
type listOnlyJSON[T any] struct {
	Data []T `json:"data"`
}
