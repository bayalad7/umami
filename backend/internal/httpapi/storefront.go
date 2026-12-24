package httpapi

import (
	"context"       // Firma de StorefrontStore.
	"encoding/json" // Leer un campo de un PATCH que puede venir, no venir o venir en null.
	"errors"        // errors.Is.
	"net/http"      // Handlers.

	"uuid" // Ids.

	"github.com/bayalad7/umami/backend/internal/businessday"
	"github.com/bayalad7/umami/backend/internal/catalog"
	"github.com/bayalad7/umami/backend/internal/storefront"
)

// Rutas de la página de pedidos (contrato 0.7.0, sesión 1.4.1, ADR-0029): la página pública de una sucursal por su
// dirección, la marca del restaurante y la dirección de cada sucursal. Las reglas (qué dirección sirve, qué color) son
// de internal/storefront; leer y guardar, del store.

// StorefrontStore es lo que las rutas de la página de pedidos necesitan del store (*store.Store la cumple).
type StorefrontStore interface {
	// FindStorefront busca la página de una dirección pública ya en minúsculas; storefront.ErrNotFound si no hay.
	FindStorefront(ctx context.Context, slug string) (storefront.Page, error)
	// StorefrontSettings devuelve la marca de la empresa y la dirección de cada sucursal.
	StorefrontSettings(ctx context.Context, companyID uuid.UUID) (storefront.Settings, error)
	// UpdateBrand cambia el logo, el color o los dos, y devuelve cómo quedó todo.
	UpdateBrand(ctx context.Context, companyID uuid.UUID, u storefront.BrandUpdate) (storefront.Settings, error)
	// SetBranchSlug pone, cambia o quita la dirección de una sucursal; storefront.ErrBranchNotFound o ErrSlugInUse.
	SetBranchSlug(ctx context.Context, companyID, branchID uuid.UUID, slug *string) error
}

// withStorefront devuelve el handler solo si hay StorefrontStore; si no, nil (la ruta no se registra).
func withStorefront(f func(h *handlers) http.HandlerFunc) func(h *handlers) http.HandlerFunc {
	return func(h *handlers) http.HandlerFunc {
		if h.storefront == nil {
			return nil
		}
		return f(h)
	}
}

// withPublicStorefront es como withStorefront, pero la página pública también necesita el menú (MenuStore).
func withPublicStorefront(f func(h *handlers) http.HandlerFunc) func(h *handlers) http.HandlerFunc {
	return func(h *handlers) http.HandlerFunc {
		if h.storefront == nil || h.menu == nil {
			return nil
		}
		return f(h)
	}
}

// ---------------------------------------------------------------------------------------------------------------
// Cuerpos (los del contrato)
// ---------------------------------------------------------------------------------------------------------------

type storefrontRestaurantJSON struct {
	Name       string  `json:"name"`
	LogoURL    *string `json:"logo_url"`
	BrandColor *string `json:"brand_color"`
}

type storefrontBranchJSON struct {
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	Address *string   `json:"address"`
	Phone   *string   `json:"phone"`
}

type storefrontLinkJSON struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

type storefrontJSON struct {
	Slug          string                   `json:"slug"`
	Restaurant    storefrontRestaurantJSON `json:"restaurant"`
	Branch        storefrontBranchJSON     `json:"branch"`
	OtherBranches []storefrontLinkJSON     `json:"other_branches"`
	Menu          publicMenuJSON           `json:"menu"`
}

type storefrontBranchSettingJSON struct {
	BranchID uuid.UUID `json:"branch_id"`
	Name     string    `json:"name"`
	Slug     *string   `json:"slug"`
}

type storefrontSettingsJSON struct {
	Restaurant storefrontRestaurantJSON      `json:"restaurant"`
	Branches   []storefrontBranchSettingJSON `json:"branches"`
}

type branchStorefrontJSON struct {
	BranchID uuid.UUID `json:"branch_id"`
	Slug     *string   `json:"slug"`
}

// patchString es un campo de texto de un PATCH, que puede no venir (no cambia), venir en null (se quita) o traer un
// texto (se cambia). Un *string solo no alcanza: «no vino» y «vino null» quedarían iguales, en nil.
//
// Cómo funciona: encoding/json llama a UnmarshalJSON solo con los campos que vienen en el cuerpo, también cuando
// vienen en null; si el campo no viene, Set se queda en false (el valor cero).
type patchString struct {
	// Set dice si el campo vino en el cuerpo.
	Set bool
	// Value es el texto; nil si vino null.
	Value *string
}

// UnmarshalJSON cumple json.Unmarshaler: marca el campo como presente y lee null o un texto.
func (p *patchString) UnmarshalJSON(b []byte) error {
	p.Set = true
	if string(b) == "null" {
		p.Value = nil
		return nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	p.Value = &s
	return nil
}

type storefrontBrandInput struct {
	LogoURL    patchString `json:"logo_url"`
	BrandColor patchString `json:"brand_color"`
}

// branchStorefrontInput lleva Slug como patchString para distinguir «null» (quitar la página) de un cuerpo sin slug,
// que el contrato no acepta (required).
type branchStorefrontInput struct {
	Slug patchString `json:"slug"`
}

// toRestaurantJSON convierte la marca a la forma del contrato.
func toRestaurantJSON(b storefront.Brand) storefrontRestaurantJSON {
	return storefrontRestaurantJSON{Name: b.Name, LogoURL: b.LogoURL, BrandColor: b.BrandColor}
}

// toSettingsJSON convierte la marca y las direcciones a la forma del contrato.
func toSettingsJSON(s storefront.Settings) storefrontSettingsJSON {
	out := storefrontSettingsJSON{Restaurant: toRestaurantJSON(s.Brand), Branches: make([]storefrontBranchSettingJSON, 0, len(s.Branches))}
	for _, b := range s.Branches {
		out.Branches = append(out.Branches, storefrontBranchSettingJSON{BranchID: b.BranchID, Name: b.Name, Slug: b.Slug})
	}
	return out
}

// ---------------------------------------------------------------------------------------------------------------
// Handlers
// ---------------------------------------------------------------------------------------------------------------

// getStorefront atiende GET /v1/storefronts/{slug}: la página de una sucursal por su dirección pública, con el menú del
// día de entrega. Una dirección que no puede existir responde 404 sin preguntarle a la base.
func (h *handlers) getStorefront(w http.ResponseWriter, r *http.Request) {
	slug, ok := storefront.LookupSlug(r.PathValue("slug"))
	if !ok {
		h.notFound(w, r)
		return
	}
	page, err := h.storefront.FindStorefront(r.Context(), slug)
	if errors.Is(err, storefront.ErrNotFound) {
		h.notFound(w, r)
		return
	}
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	branch, err := h.menu.FindOpenBranch(r.Context(), page.BranchID)
	if errors.Is(err, catalog.ErrBranchNotFound) {
		h.notFound(w, r) // Se archivó entre las dos consultas.
		return
	}
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	day, ok := h.deliveryDay(w, r, branch, r.URL.Query().Get("date"), "date")
	if !ok {
		return
	}
	menu, err := h.menu.LoadMenuOn(r.Context(), branch.CompanyID, branch.ID, day)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	menuJSON, err := toPublicMenuJSON(branch, day.Format(businessday.Layout), menu)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	out := storefrontJSON{Slug: page.Slug, Restaurant: toRestaurantJSON(page.Brand),
		Branch:        storefrontBranchJSON{ID: page.BranchID, Name: page.BranchName, Address: optional(page.Address), Phone: optional(page.Phone)},
		OtherBranches: make([]storefrontLinkJSON, 0, len(page.Others)), Menu: menuJSON}
	for _, o := range page.Others {
		out.OtherBranches = append(out.OtherBranches, storefrontLinkJSON{Slug: *o.Slug, Name: o.Name})
	}
	h.writeCacheable(w, r, out)
}

// getStorefrontSettings atiende GET /v1/storefront: la marca de la empresa y la dirección de cada sucursal.
func (h *handlers) getStorefrontSettings(w http.ResponseWriter, r *http.Request) {
	company, _ := companyAndActor(r)
	settings, err := h.storefront.StorefrontSettings(r.Context(), company)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	writeJSON(w, h.logger, http.StatusOK, toSettingsJSON(settings))
}

// updateStorefrontBrand atiende PATCH /v1/storefront: cambia el logo, el color o los dos. Solo cambia lo que viene;
// null lo quita.
func (h *handlers) updateStorefrontBrand(w http.ResponseWriter, r *http.Request) {
	var in storefrontBrandInput
	if !h.decodeJSON(w, r, &in) {
		return
	}
	u := storefront.BrandUpdate{SetLogoURL: in.LogoURL.Set, LogoURL: in.LogoURL.Value,
		SetBrandColor: in.BrandColor.Set, BrandColor: in.BrandColor.Value}
	var errs []FieldError
	if !u.SetLogoURL && !u.SetBrandColor {
		errs = append(errs, FieldError{Pointer: "", Code: CodeValidationFailed, Message: "Manda el logo, el color o los dos."})
	}
	if u.LogoURL != nil && !storefront.ValidLogoURL(*u.LogoURL) {
		errs = append(errs, FieldError{Pointer: "/logo_url", Code: CodeValidationFailed, Message: "El logo tiene que ser una dirección https."})
	}
	if u.BrandColor != nil {
		color, ok := storefront.NormalizeColor(*u.BrandColor)
		if !ok {
			errs = append(errs, FieldError{Pointer: "/brand_color", Code: CodeValidationFailed, Message: "El color se escribe como #0e7490."})
		}
		u.BrandColor = &color
	}
	if len(errs) > 0 {
		h.badRequest(w, r, errs...)
		return
	}
	company, _ := companyAndActor(r)
	settings, err := h.storefront.UpdateBrand(r.Context(), company, u)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	writeJSON(w, h.logger, http.StatusOK, toSettingsJSON(settings))
}

// slugMessages son los mensajes en español de cada problema de una dirección, para el administrador (guía de voz).
var slugMessages = map[storefront.SlugProblem]string{
	storefront.SlugInvalid:  "Usa de 3 a 40 letras sin acentos, números y guiones, como el-machin.",
	storefront.SlugReserved: "Esa dirección está reservada; elige otra.",
}

// setBranchStorefront atiende PUT /v1/branches/{branch_id}/storefront: pone, cambia o quita (null) la dirección
// pública de la sucursal.
func (h *handlers) setBranchStorefront(w http.ResponseWriter, r *http.Request) {
	var in branchStorefrontInput
	if !h.decodeJSON(w, r, &in) {
		return
	}
	if !in.Slug.Set {
		h.badRequest(w, r, FieldError{Pointer: "/slug", Code: CodeValidationFailed, Message: "Manda la dirección, o null para quitar la página."})
		return
	}
	slug := in.Slug.Value
	if slug != nil {
		normalized, problem := storefront.NormalizeSlug(*slug)
		if problem != storefront.SlugOK {
			h.badRequest(w, r, FieldError{Pointer: "/slug", Code: ErrorCode(problem), Message: slugMessages[problem]})
			return
		}
		slug = &normalized
	}
	company, _ := companyAndActor(r)
	err := h.storefront.SetBranchSlug(r.Context(), company, branchOf(r), slug)
	switch {
	case errors.Is(err, storefront.ErrBranchNotFound):
		h.notFound(w, r)
	case errors.Is(err, storefront.ErrSlugInUse):
		h.badRequest(w, r, FieldError{Pointer: "/slug", Code: CodeSlugInUse, Message: "Otra sucursal ya usa esa dirección; elige otra."})
	case err != nil:
		h.internalError(w, r, err)
	default:
		writeJSON(w, h.logger, http.StatusOK, branchStorefrontJSON{BranchID: branchOf(r), Slug: slug})
	}
}
