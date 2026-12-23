package catalog

import (
	"time" // Fechas de los documentos.
	"uuid" // Ids.
)

// FormatMenuV1 es el formato de una versión del menú que se puede restaurar (menu_snapshots.format, P-059).
const FormatMenuV1 = "umami.menu/1"

// FormatSeed es el formato de la versión que guarda la semilla (el catalog.json tal cual): no se restaura.
const FormatSeed = "seed"

// Los documentos de este archivo son el formato «umami.menu/1»: cómo se guarda una versión del menú
// (menu_snapshots.data) y cómo lo ve el editor. Tienen las etiquetas JSON del contrato (MenuVersionData, MenuProduct,
// MenuCategory y BranchMenuSnapshot de contracts/openapi.yaml): una versión guardada es justo lo que devuelve la API, y
// restaurarla es leerla de vuelta.
//
// Por qué aquí y no en httpapi: es un formato de datos del dominio que se guarda en la base (como el catalog.json de la
// semilla). Si httpapi tuviera los suyos, una versión guardada hoy podría no leerse mañana.

// MenuDocument es una versión completa del menú: las secciones y productos no archivados (con sus reglas activas) y
// los ajustes de cada sucursal.
type MenuDocument struct {
	Format     string           `json:"format"`
	Categories []CategoryDoc    `json:"categories"`
	Products   []ProductDoc     `json:"products"`
	Branches   []BranchSettings `json:"branches"`
}

// CategoryDoc es una sección del menú (MenuCategory).
type CategoryDoc struct {
	ID         uuid.UUID  `json:"id"`
	Name       string     `json:"name"`
	Sort       int        `json:"sort"`
	ArchivedAt *time.Time `json:"archived_at"`
}

// ProductDoc es un producto completo (MenuProduct).
type ProductDoc struct {
	ID           uuid.UUID    `json:"id"`
	CategoryID   uuid.UUID    `json:"category_id"`
	Name         string       `json:"name"`
	Description  *string      `json:"description"`
	StationKind  string       `json:"station_kind"`
	TaxProfileID uuid.UUID    `json:"tax_profile_id"`
	ImageURL     *string      `json:"image_url"`
	Active       bool         `json:"active"`
	Sort         int          `json:"sort"`
	ArchivedAt   *time.Time   `json:"archived_at"`
	UpdatedAt    time.Time    `json:"updated_at"`
	Variants     []VariantDoc `json:"variants"`
	OptionGroups []GroupDoc   `json:"option_groups"`
	PriceRules   []RuleDoc    `json:"price_rules"`
}

// VariantDoc es una presentación (MenuVariant).
type VariantDoc struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Unit string    `json:"unit"`
}

// GroupDoc es un grupo de opciones (MenuOptionGroup). VariantIDs nulo = aplica a todas las presentaciones.
type GroupDoc struct {
	ID              uuid.UUID   `json:"id"`
	Name            string      `json:"name"`
	Min             int         `json:"min"`
	Max             int         `json:"max"`
	DefaultOptionID *uuid.UUID  `json:"default_option_id"`
	AllowRepeats    bool        `json:"allow_repeats"`
	VariantIDs      []uuid.UUID `json:"variant_ids"`
	Options         []OptionDoc `json:"options"`
}

// OptionDoc es una opción (MenuOption).
type OptionDoc struct {
	ID              uuid.UUID `json:"id"`
	Name            string    `json:"name"`
	PriceDeltaCents int64     `json:"price_delta_cents"`
}

// RuleDoc es una regla de precio (PriceRule).
type RuleDoc struct {
	ID         uuid.UUID      `json:"id"`
	VariantID  *uuid.UUID     `json:"variant_id"`
	PriceCents int64          `json:"price_cents"`
	Conditions []ConditionDoc `json:"conditions"`
}

// ConditionDoc es una condición de regla (PriceCondition): includes lleva option_id; count y count_at_least, n.
type ConditionDoc struct {
	GroupID  uuid.UUID  `json:"group_id"`
	Kind     string     `json:"kind"`
	OptionID *uuid.UUID `json:"option_id,omitempty"`
	N        *int       `json:"n,omitempty"`
}

// BranchSettings son los ajustes del menú de una sucursal (BranchMenuSnapshot).
type BranchSettings struct {
	BranchID       uuid.UUID          `json:"branch_id"`
	Products       []BranchProductDoc `json:"products"`
	PriceOverrides []PriceOverrideDoc `json:"price_overrides"`
}

// BranchProductDoc es el ajuste de un producto en una sucursal (BranchProduct).
type BranchProductDoc struct {
	ProductID uuid.UUID  `json:"product_id"`
	Enabled   bool       `json:"enabled"`
	StationID *uuid.UUID `json:"station_id"`
	Sort      *int       `json:"sort"`
}

// PriceOverrideDoc es el precio propio de una regla en una sucursal (PriceOverride).
type PriceOverrideDoc struct {
	RuleID     uuid.UUID `json:"rule_id"`
	PriceCents int64     `json:"price_cents"`
}

// ptrString devuelve nil para "" (el contrato manda null) o un puntero a una copia.
func ptrString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// ptrID devuelve nil para uuid.Nil() o un puntero a una copia.
func ptrID(id uuid.UUID) *uuid.UUID {
	if id == uuid.Nil() {
		return nil
	}
	return &id
}

// utc pasa una fecha que puede ser nula a UTC (el contrato pide «Z»).
func utc(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	u := t.UTC()
	return &u
}

// DocOfCategory convierte una sección a su documento.
func DocOfCategory(c Category) CategoryDoc {
	return CategoryDoc{ID: c.ID, Name: c.Name, Sort: c.Sort, ArchivedAt: utc(c.ArchivedAt)}
}

// DocOfProduct convierte un producto a su documento (MenuProduct).
func DocOfProduct(p Product) ProductDoc {
	d := ProductDoc{ID: p.ID, CategoryID: p.CategoryID, Name: p.Name, Description: ptrString(p.Description),
		StationKind: p.StationKind, TaxProfileID: p.TaxProfileID, ImageURL: ptrString(p.ImageURL), Active: p.Active,
		Sort: p.Sort, ArchivedAt: utc(p.ArchivedAt), UpdatedAt: p.UpdatedAt.UTC(),
		Variants: make([]VariantDoc, 0, len(p.Variants)), OptionGroups: make([]GroupDoc, 0, len(p.Groups)),
		PriceRules: make([]RuleDoc, 0, len(p.Rules))}
	for _, v := range p.Variants {
		d.Variants = append(d.Variants, VariantDoc{ID: v.ID, Name: v.Name, Unit: v.Unit})
	}
	for _, g := range p.Groups {
		gd := GroupDoc{ID: g.ID, Name: g.Name, Min: g.Min, Max: g.Max, DefaultOptionID: ptrID(g.DefaultOptionID),
			AllowRepeats: g.AllowRepeats, Options: make([]OptionDoc, 0, len(g.Options))}
		if len(g.AppliesTo) > 0 {
			gd.VariantIDs = g.AppliesTo
		}
		for _, o := range g.Options {
			gd.Options = append(gd.Options, OptionDoc{ID: o.ID, Name: o.Name, PriceDeltaCents: o.PriceDeltaCents})
		}
		d.OptionGroups = append(d.OptionGroups, gd)
	}
	for _, r := range p.Rules {
		d.PriceRules = append(d.PriceRules, DocOfRule(r))
	}
	return d
}

// DocOfRule convierte una regla a su documento.
func DocOfRule(r PriceRule) RuleDoc {
	rd := RuleDoc{ID: r.ID, VariantID: ptrID(r.VariantID), PriceCents: r.PriceCents, Conditions: make([]ConditionDoc, 0, len(r.Conditions))}
	for _, c := range r.Conditions {
		cd := ConditionDoc{GroupID: c.GroupID, Kind: string(c.Kind)}
		if c.Kind == Includes {
			cd.OptionID = ptrID(c.OptionID)
		} else {
			n := c.N
			cd.N = &n
		}
		rd.Conditions = append(rd.Conditions, cd)
	}
	return rd
}

// Product convierte el documento de vuelta a un producto (para restaurar una versión o guardar lo que manda el
// editor). Lo que el documento no tiene (UpdatedAt de una pieza…) queda en cero.
func (d ProductDoc) Product() Product {
	p := Product{ID: d.ID, CategoryID: d.CategoryID, Name: d.Name, StationKind: d.StationKind, TaxProfileID: d.TaxProfileID,
		Active: d.Active, Sort: d.Sort}
	if d.Description != nil {
		p.Description = *d.Description
	}
	if d.ImageURL != nil {
		p.ImageURL = *d.ImageURL
	}
	for _, v := range d.Variants {
		p.Variants = append(p.Variants, Variant{ID: v.ID, Name: v.Name, Unit: v.Unit})
	}
	for _, gd := range d.OptionGroups {
		g := OptionGroup{ID: gd.ID, Name: gd.Name, Min: gd.Min, Max: gd.Max, AllowRepeats: gd.AllowRepeats, AppliesTo: gd.VariantIDs}
		if gd.DefaultOptionID != nil {
			g.DefaultOptionID = *gd.DefaultOptionID
		}
		for _, o := range gd.Options {
			g.Options = append(g.Options, Option{ID: o.ID, Name: o.Name, PriceDeltaCents: o.PriceDeltaCents})
		}
		p.Groups = append(p.Groups, g)
	}
	for _, rd := range d.PriceRules {
		r := PriceRule{ID: rd.ID, PriceCents: rd.PriceCents}
		if rd.VariantID != nil {
			r.VariantID = *rd.VariantID
		}
		for _, cd := range rd.Conditions {
			c := Condition{Kind: ConditionKind(cd.Kind), GroupID: cd.GroupID}
			if cd.OptionID != nil {
				c.OptionID = *cd.OptionID
			}
			if cd.N != nil {
				c.N = *cd.N
			}
			r.Conditions = append(r.Conditions, c)
		}
		p.Rules = append(p.Rules, r)
	}
	return p
}

// PersonRef es una persona con lo mínimo para mostrarla (quién guardó una versión).
type PersonRef struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

// VersionSummary es una versión del historial del menú, sin su contenido (MenuVersionSummary).
type VersionSummary struct {
	Version int     `json:"version"`
	Label   *string `json:"label"`
	Format  string  `json:"format"`
	// Restorable: si se puede restaurar (formato umami.menu/1 y no es la versión actual).
	Restorable  bool       `json:"restorable"`
	PublishedBy *PersonRef `json:"published_by"`
	CreatedAt   time.Time  `json:"created_at"`
}
