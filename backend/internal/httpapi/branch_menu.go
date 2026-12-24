package httpapi

import (
	"context"  // Firma de BranchMenuStore.
	"net/http" // Handlers.
	"strconv"  // Índices en los JSON Pointer.
	"time"     // El día de entrega.

	"uuid" // Ids.

	"github.com/bayalad7/umami/backend/internal/catalog"
	"github.com/bayalad7/umami/backend/internal/text" // Limpiar y revisar el nombre de la estación (P-083).
)

// Rutas del menú de una sucursal (contrato 0.6.0, sesión 1.3.2): sus ajustes y estaciones (ManageMenu en la sucursal)
// y lo agotado (MarkUnavailable, CU-011). Todas llevan {branch_id}: requirePermission ya revisó que la persona trabaje
// ahí con el permiso.

// BranchMenuStore es lo que estas rutas necesitan del store (*store.Store la cumple).
type BranchMenuStore interface {
	LoadBranchSettings(ctx context.Context, companyID, branchID uuid.UUID) (catalog.BranchSettings, int, error)
	SetBranchProduct(ctx context.Context, companyID, actor, branchID uuid.UUID, d catalog.BranchProductDoc) (int, error)
	SetBranchPriceOverride(ctx context.Context, companyID, actor, branchID, ruleID uuid.UUID, cents int64) (int, error)
	RemoveBranchPriceOverride(ctx context.Context, companyID, actor, branchID, ruleID uuid.UUID) (int, error)
	ListStations(ctx context.Context, companyID, branchID uuid.UUID, includeArchived bool) ([]catalog.Station, error)
	CreateStation(ctx context.Context, companyID, actor, branchID uuid.UUID, c catalog.StationChange) (catalog.Station, error)
	UpdateStation(ctx context.Context, companyID, branchID, stationID uuid.UUID, c catalog.StationChange) (catalog.Station, error)
	ArchiveStation(ctx context.Context, companyID, branchID, stationID uuid.UUID) (catalog.Station, error)
	ListAvailabilityBlocks(ctx context.Context, companyID, branchID uuid.UUID, day time.Time) ([]catalog.AvailabilityBlock, error)
	CreateAvailabilityBlocks(ctx context.Context, r catalog.BlockRequest) ([]catalog.AvailabilityBlock, error)
	ReleaseAvailabilityBlock(ctx context.Context, companyID, branchID, blockID uuid.UUID) (catalog.AvailabilityBlock, error)
}

// withBranchMenu devuelve el handler solo si hay BranchMenuStore y MenuStore (lo agotado necesita el reloj de la
// sucursal, que da FindOpenBranch); si no, nil.
func withBranchMenu(f func(h *handlers) http.HandlerFunc) func(h *handlers) http.HandlerFunc {
	return func(h *handlers) http.HandlerFunc {
		if h.branchMenu == nil || h.menu == nil {
			return nil
		}
		return f(h)
	}
}

// ---------------------------------------------------------------------------------------------------------------
// Cuerpos
// ---------------------------------------------------------------------------------------------------------------

type branchMenuSettingsJSON struct {
	BranchID       uuid.UUID                  `json:"branch_id"`
	MenuVersion    *int                       `json:"menu_version"`
	Products       []catalog.BranchProductDoc `json:"products"`
	PriceOverrides []catalog.PriceOverrideDoc `json:"price_overrides"`
}

// branchProductInput: los tres campos son obligatorios en el contrato; los punteros permiten saber si llegaron.
type branchProductInput struct {
	Enabled   *bool      `json:"enabled"`
	StationID *uuid.UUID `json:"station_id"`
	Sort      *int       `json:"sort"`
}

type branchProductSavedJSON struct {
	MenuVersion int                      `json:"menu_version"`
	Product     catalog.BranchProductDoc `json:"product"`
}

type priceOverrideInput struct {
	PriceCents int64 `json:"price_cents"`
}

type priceOverrideSavedJSON struct {
	MenuVersion   int                      `json:"menu_version"`
	PriceOverride catalog.PriceOverrideDoc `json:"price_override"`
}

type menuChangeJSON struct {
	MenuVersion int `json:"menu_version"`
}

type stationInput struct {
	Name             *string `json:"name"`
	Kind             string  `json:"kind"`
	LateEnabled      *bool   `json:"late_enabled"`
	LateAfterMinutes *int    `json:"late_after_minutes"`
	Sort             *int    `json:"sort"`
}

// stationUpdateInput no tiene kind: con DisallowUnknownFields, mandarlo es un campo que no existe (el tipo no cambia).
type stationUpdateInput struct {
	Name             *string `json:"name"`
	LateEnabled      *bool   `json:"late_enabled"`
	LateAfterMinutes *int    `json:"late_after_minutes"`
	Sort             *int    `json:"sort"`
}

type blockInput struct {
	Date       *string     `json:"date"`
	Until      string      `json:"until"`
	ProductIDs []uuid.UUID `json:"product_ids"`
	OptionIDs  []uuid.UUID `json:"option_ids"`
	Reason     *string     `json:"reason"`
}

// ---------------------------------------------------------------------------------------------------------------
// Ajustes
// ---------------------------------------------------------------------------------------------------------------

// branchOf es la sucursal de la ruta (requirePermission ya revisó que es un id válido de una sucursal de la persona).
func branchOf(r *http.Request) uuid.UUID {
	id, _ := uuid.Parse(r.PathValue("branch_id")) // El error ya lo revisó requirePermission.
	return id
}

// getBranchMenuSettings atiende GET /v1/branches/{branch_id}/menu/settings.
func (h *handlers) getBranchMenuSettings(w http.ResponseWriter, r *http.Request) {
	company, _ := companyAndActor(r)
	s, version, err := h.branchMenu.LoadBranchSettings(r.Context(), company, branchOf(r))
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	writeJSON(w, h.logger, http.StatusOK, branchMenuSettingsJSON{BranchID: s.BranchID, MenuVersion: versionJSON(version),
		Products: s.Products, PriceOverrides: s.PriceOverrides})
}

// setBranchProduct atiende PUT /v1/branches/{branch_id}/menu/products/{product_id}.
func (h *handlers) setBranchProduct(w http.ResponseWriter, r *http.Request) {
	productID, ok := h.pathID(w, r, "product_id")
	if !ok {
		return
	}
	var in branchProductInput
	if !h.decodeJSON(w, r, &in) {
		return
	}
	if in.Enabled == nil {
		h.badRequest(w, r, FieldError{Pointer: "/enabled", Code: CodeValidationFailed, Message: "Falta decir si la sucursal lo vende."})
		return
	}
	if in.Sort != nil && *in.Sort < 0 {
		h.badRequest(w, r, FieldError{Pointer: "/sort", Code: CodeValidationFailed, Message: "La posición no puede ser negativa."})
		return
	}
	company, actor := companyAndActor(r)
	d := catalog.BranchProductDoc{ProductID: productID, Enabled: *in.Enabled, StationID: in.StationID, Sort: in.Sort}
	version, err := h.branchMenu.SetBranchProduct(r.Context(), company, actor, branchOf(r), d)
	if err != nil {
		h.menuError(w, r, err)
		return
	}
	writeJSON(w, h.logger, http.StatusOK, branchProductSavedJSON{MenuVersion: version, Product: d})
}

// setBranchPriceOverride atiende PUT /v1/branches/{branch_id}/menu/price-overrides/{rule_id}.
func (h *handlers) setBranchPriceOverride(w http.ResponseWriter, r *http.Request) {
	ruleID, ok := h.pathID(w, r, "rule_id")
	if !ok {
		return
	}
	var in priceOverrideInput
	if !h.decodeJSON(w, r, &in) {
		return
	}
	if in.PriceCents < 1 {
		h.badRequest(w, r, FieldError{Pointer: "/price_cents", Code: CodeValidationFailed, Message: "El precio tiene que ser mayor que cero."})
		return
	}
	company, actor := companyAndActor(r)
	version, err := h.branchMenu.SetBranchPriceOverride(r.Context(), company, actor, branchOf(r), ruleID, in.PriceCents)
	if err != nil {
		h.menuError(w, r, err)
		return
	}
	writeJSON(w, h.logger, http.StatusOK, priceOverrideSavedJSON{MenuVersion: version,
		PriceOverride: catalog.PriceOverrideDoc{RuleID: ruleID, PriceCents: in.PriceCents}})
}

// removeBranchPriceOverride atiende DELETE /v1/branches/{branch_id}/menu/price-overrides/{rule_id}.
func (h *handlers) removeBranchPriceOverride(w http.ResponseWriter, r *http.Request) {
	ruleID, ok := h.pathID(w, r, "rule_id")
	if !ok {
		return
	}
	company, actor := companyAndActor(r)
	version, err := h.branchMenu.RemoveBranchPriceOverride(r.Context(), company, actor, branchOf(r), ruleID)
	if err != nil {
		h.menuError(w, r, err)
		return
	}
	writeJSON(w, h.logger, http.StatusOK, menuChangeJSON{MenuVersion: version})
}

// ---------------------------------------------------------------------------------------------------------------
// Estaciones
// ---------------------------------------------------------------------------------------------------------------

// checkStation revisa los campos de una estación que vienen y deja el nombre limpio; devuelve los datos inválidos.
func checkStation(name *string, late *int, sort *int) []FieldError {
	var errs []FieldError
	if name != nil {
		cleaned, ok := text.CleanName(*name, 80)
		if !ok {
			errs = append(errs, FieldError{Pointer: "/name", Code: CodeValidationFailed, Message: nameMessage80})
		}
		*name = cleaned // Se guarda sin espacios en las orillas: quien llama pasó la dirección del nombre que va a guardar.
	}
	if late != nil && (*late < 1 || *late > 240) {
		errs = append(errs, FieldError{Pointer: "/late_after_minutes", Code: CodeValidationFailed, Message: "Van de 1 a 240 minutos."})
	}
	if sort != nil && *sort < 0 {
		errs = append(errs, FieldError{Pointer: "/sort", Code: CodeValidationFailed, Message: "La posición no puede ser negativa."})
	}
	return errs
}

// listStations atiende GET /v1/branches/{branch_id}/stations.
func (h *handlers) listStations(w http.ResponseWriter, r *http.Request) {
	include := r.URL.Query().Get("include_archived")
	if include != "" && include != "true" && include != "false" {
		h.badRequest(w, r, FieldError{Pointer: "include_archived", Code: CodeValidationFailed, Message: "Es true o false."})
		return
	}
	company, _ := companyAndActor(r)
	stations, err := h.branchMenu.ListStations(r.Context(), company, branchOf(r), include == "true")
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	out, ok := paginate(h, w, r, stations)
	if !ok {
		return
	}
	writeJSON(w, h.logger, http.StatusOK, out)
}

// createStation atiende POST /v1/branches/{branch_id}/stations.
func (h *handlers) createStation(w http.ResponseWriter, r *http.Request) {
	var in stationInput
	if !h.decodeJSON(w, r, &in) {
		return
	}
	errs := checkStation(in.Name, in.LateAfterMinutes, in.Sort)
	if in.Name == nil {
		errs = append(errs, FieldError{Pointer: "/name", Code: CodeValidationFailed, Message: "Falta el nombre."})
	}
	if !stationKinds[in.Kind] {
		errs = append(errs, FieldError{Pointer: "/kind", Code: CodeValidationFailed, Message: "El tipo es cold, hot o bar."})
	}
	if len(errs) > 0 {
		h.badRequest(w, r, errs...)
		return
	}
	company, actor := companyAndActor(r)
	st, err := h.branchMenu.CreateStation(r.Context(), company, actor, branchOf(r), catalog.StationChange{Name: in.Name, Kind: in.Kind,
		LateEnabled: in.LateEnabled, LateAfterMinutes: in.LateAfterMinutes, Sort: in.Sort})
	if err != nil {
		h.menuError(w, r, err)
		return
	}
	writeJSON(w, h.logger, http.StatusCreated, st)
}

// updateStation atiende PATCH /v1/branches/{branch_id}/stations/{station_id}.
func (h *handlers) updateStation(w http.ResponseWriter, r *http.Request) {
	stationID, ok := h.pathID(w, r, "station_id")
	if !ok {
		return
	}
	var in stationUpdateInput
	if !h.decodeJSON(w, r, &in) {
		return
	}
	errs := checkStation(in.Name, in.LateAfterMinutes, in.Sort)
	if in.Name == nil && in.LateEnabled == nil && in.LateAfterMinutes == nil && in.Sort == nil {
		errs = append(errs, FieldError{Pointer: "", Code: CodeValidationFailed, Message: "Manda al menos un campo que cambie."})
	}
	if len(errs) > 0 {
		h.badRequest(w, r, errs...)
		return
	}
	company, _ := companyAndActor(r)
	st, err := h.branchMenu.UpdateStation(r.Context(), company, branchOf(r), stationID, catalog.StationChange{Name: in.Name,
		LateEnabled: in.LateEnabled, LateAfterMinutes: in.LateAfterMinutes, Sort: in.Sort})
	if err != nil {
		h.menuError(w, r, err)
		return
	}
	writeJSON(w, h.logger, http.StatusOK, st)
}

// archiveStation atiende POST /v1/branches/{branch_id}/stations/{station_id}/archive.
func (h *handlers) archiveStation(w http.ResponseWriter, r *http.Request) {
	stationID, ok := h.pathID(w, r, "station_id")
	if !ok {
		return
	}
	company, _ := companyAndActor(r)
	st, err := h.branchMenu.ArchiveStation(r.Context(), company, branchOf(r), stationID)
	if err != nil {
		h.menuError(w, r, err)
		return
	}
	writeJSON(w, h.logger, http.StatusOK, st)
}

// ---------------------------------------------------------------------------------------------------------------
// Agotados
// ---------------------------------------------------------------------------------------------------------------

// listAvailabilityBlocks atiende GET /v1/branches/{branch_id}/availability-blocks?date=.
func (h *handlers) listAvailabilityBlocks(w http.ResponseWriter, r *http.Request) {
	branch, day, ok := h.openBranchDay(w, r, r.URL.Query().Get("date"), "date")
	if !ok {
		return
	}
	blocks, err := h.branchMenu.ListAvailabilityBlocks(r.Context(), branch.CompanyID, branch.ID, day)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	out, ok := paginate(h, w, r, blocks)
	if !ok {
		return
	}
	writeJSON(w, h.logger, http.StatusOK, out)
}

// createAvailabilityBlocks atiende POST /v1/branches/{branch_id}/availability-blocks: agota de un solo toque.
func (h *handlers) createAvailabilityBlocks(w http.ResponseWriter, r *http.Request) {
	var in blockInput
	if !h.decodeJSON(w, r, &in) {
		return
	}
	var errs []FieldError
	if in.Until != "end_of_day" && in.Until != "until_reactivated" {
		errs = append(errs, FieldError{Pointer: "/until", Code: CodeValidationFailed, Message: "Es end_of_day o until_reactivated."})
	}
	if len(in.ProductIDs)+len(in.OptionIDs) == 0 {
		errs = append(errs, FieldError{Pointer: "", Code: CodeValidationFailed, Message: "Di qué se agotó: al menos un producto o una opción."})
	}
	if len(in.ProductIDs) > 100 || len(in.OptionIDs) > 100 {
		errs = append(errs, FieldError{Pointer: "", Code: CodeValidationFailed, Message: "Hasta 100 productos y 100 opciones a la vez."})
	}
	for name, ids := range map[string][]uuid.UUID{"/product_ids": in.ProductIDs, "/option_ids": in.OptionIDs} {
		seen := map[uuid.UUID]bool{}
		for i, id := range ids {
			if seen[id] {
				errs = append(errs, FieldError{Pointer: name + "/" + strconv.Itoa(i), Code: CodeValidationFailed, Message: "Está repetido."})
			}
			seen[id] = true
		}
	}
	reason := ""
	if in.Reason != nil {
		reason = *in.Reason
		if len([]rune(reason)) > 200 {
			errs = append(errs, FieldError{Pointer: "/reason", Code: CodeValidationFailed, Message: "El motivo lleva hasta 200 caracteres."})
		}
	}
	if len(errs) > 0 {
		h.badRequest(w, r, errs...)
		return
	}
	date := ""
	if in.Date != nil {
		date = *in.Date
	}
	branch, day, ok := h.openBranchDay(w, r, date, "/date")
	if !ok {
		return
	}
	_, actor := companyAndActor(r)
	blocks, err := h.branchMenu.CreateAvailabilityBlocks(r.Context(), catalog.BlockRequest{CompanyID: branch.CompanyID, BranchID: branch.ID,
		ActorID: actor, From: day, UntilReactivated: in.Until == "until_reactivated", ProductIDs: in.ProductIDs,
		OptionIDs: in.OptionIDs, Reason: reason})
	if err != nil {
		h.menuError(w, r, err)
		return
	}
	writeJSON(w, h.logger, http.StatusCreated, listOnlyJSON[catalog.AvailabilityBlock]{Data: blocks})
}

// releaseAvailabilityBlock atiende POST /v1/branches/{branch_id}/availability-blocks/{block_id}/release.
func (h *handlers) releaseAvailabilityBlock(w http.ResponseWriter, r *http.Request) {
	blockID, ok := h.pathID(w, r, "block_id")
	if !ok {
		return
	}
	company, _ := companyAndActor(r)
	b, err := h.branchMenu.ReleaseAvailabilityBlock(r.Context(), company, branchOf(r), blockID)
	if err != nil {
		h.menuError(w, r, err)
		return
	}
	writeJSON(w, h.logger, http.StatusOK, b)
}
