// Package storefront tiene las reglas de la página de pedidos de una sucursal (ADR-0029): la dirección pública (slug),
// la marca del restaurante (logo y color) y los tipos que comparten el store y httpapi.
//
// Cómo funciona: las funciones de este paquete solo revisan y normalizan lo que escribe una persona (pasar a
// minúsculas, rechazar palabras reservadas). Guardar es del store y responder, de httpapi.
//
// Por qué un paquete aparte: la página de pedidos no es el menú (catalog) ni la identidad (identity). Tiene sus propias
// reglas, que usarán la API, la pantalla del administrador (P-091) y la página servida por Go (tramo C de la 1.4.1).
package storefront

import (
	"errors"  // Los errores que el store devuelve y httpapi traduce.
	"net/url" // Revisar la dirección del logo.
	"regexp"  // La forma de una dirección pública.
	"strings" // Minúsculas, prefijos y espacios.
	"unicode" // unicode.IsSpace y unicode.IsControl: qué caracteres no caben en una dirección.

	"uuid" // Ids.

	"github.com/bayalad7/umami/backend/internal/delivery" // La ubicación de la sucursal.
)

// Los límites de una dirección pública. Son los mismos del CHECK de branches.slug (migración 00013) y del contrato
// (StorefrontSlugValue).
const (
	MinSlugLength = 3
	MaxSlugLength = 40
	// MaxLogoURLLength es el largo máximo de la dirección del logo, como el de las fotos de los productos.
	MaxLogoURLLength = 2048
)

// ErrNotFound: ninguna sucursal abierta tiene esa dirección pública.
var ErrNotFound = errors.New("storefront: no hay página con esa dirección")

// ErrBranchNotFound: la sucursal no existe, es de otra empresa o está archivada.
var ErrBranchNotFound = errors.New("storefront: la sucursal no existe")

// ErrSlugInUse: otra sucursal no archivada (de cualquier empresa) ya usa esa dirección.
var ErrSlugInUse = errors.New("storefront: la dirección ya la usa otra sucursal")

// SlugProblem dice por qué una dirección no sirve. Los valores son los códigos del contrato (ErrorCode).
type SlugProblem string

const (
	// SlugOK: la dirección sirve.
	SlugOK SlugProblem = ""
	// SlugInvalid: no tiene la forma correcta (largo, letras, guiones).
	SlugInvalid SlugProblem = "SLUG_INVALID"
	// SlugReserved: es una palabra reservada.
	SlugReserved SlugProblem = "SLUG_RESERVED"
)

// slugPattern es la forma de una dirección: letras minúsculas sin acentos y números, con guiones sueltos entre ellos
// (ni al principio, ni al final, ni dos seguidos). Es la misma expresión del CHECK de la base.
//
// Concepto de Go — regexp.MustCompile: compila la expresión una sola vez, al cargar el paquete. «Must» significa que
// si la expresión estuviera mal escrita el programa se detendría al arrancar, no en medio de una petición; como la
// expresión es fija y la prueban las pruebas, eso no pasa en producción.
var slugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// reservedSlugs son las direcciones que ninguna sucursal puede tomar: rutas del servidor que sirve la página (la API,
// los archivos de la app) y palabras que se prestan a confusión o a hacerse pasar por Umami. Las de menos de 3 letras
// («v1», «sw») ya las rechaza el largo.
//
// Por qué un mapa: buscar una llave en un mapa es directo, sin recorrer la lista.
var reservedSlugs = map[string]bool{
	"api": true, "app": true, "apps": true, "admin": true, "assets": true, "icons": true, "static": true,
	"health": true, "ready": true, "login": true, "logout": true, "manifest": true, "favicon": true,
	"robots": true, "sitemap": true, "umami": true, "pedidos": true, "www": true, "web": true, "mail": true,
	"ayuda": true, "help": true, "soporte": true, "support": true, "seguimiento": true, "tracking": true,
	"personal": true, "staff": true, "cuenta": true, "account": true, "pagar": true, "checkout": true,
}

// NormalizeSlug pasa a minúsculas la dirección que escribió el administrador y dice si sirve. No quita espacios ni
// cambia acentos: «El Machín» no es una dirección y es mejor decirlo que inventar otra («el-machin») sin avisar.
func NormalizeSlug(s string) (string, SlugProblem) {
	s = strings.ToLower(s)
	if len(s) < MinSlugLength || len(s) > MaxSlugLength || !slugPattern.MatchString(s) {
		// len cuenta bytes; aquí basta, porque una dirección válida solo tiene letras ASCII (un byte cada una).
		return s, SlugInvalid
	}
	if reservedSlugs[s] {
		return s, SlugReserved
	}
	return s, SlugOK
}

// LookupSlug prepara la dirección que llega en una ruta pública para buscarla: en minúsculas y solo si podría ser una
// dirección válida (ok = false si no, y entonces la respuesta es 404 sin preguntarle a la base).
func LookupSlug(s string) (string, bool) {
	s, problem := NormalizeSlug(s)
	return s, problem == SlugOK
}

// colorPattern es un color #rrggbb, con mayúsculas o minúsculas.
var colorPattern = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

// NormalizeColor deja un color #RRGGBB en minúsculas, como lo guarda la base, y dice si sirve.
func NormalizeColor(s string) (string, bool) {
	return strings.ToLower(s), colorPattern.MatchString(s)
}

// ValidLogoURL dice si la dirección del logo sirve: empieza con «https://» (en minúsculas), tiene servidor, no tiene
// espacios y mide hasta MaxLogoURLLength caracteres.
//
// Por qué se revisa el texto y no solo lo que entiende url.Parse: url.Parse pasa el esquema a minúsculas, así que
// «HTTPS://x.example/logo.png» saldría con Scheme "https" y pasaría, pero el CHECK de companies.logo_url
// (`^https://[^\s]+$`, migración 00013) distingue mayúsculas y la rechazaría: el administrador vería un error 500 en
// lugar de un 400. Con las dos revisiones, lo que acepta Go es justo lo que acepta la base.
func ValidLogoURL(s string) bool {
	if len(s) > MaxLogoURLLength || !strings.HasPrefix(s, "https://") || strings.ContainsFunc(s, isSpaceOrControl) {
		return false
	}
	u, err := url.Parse(s)
	return err == nil && u.Host != ""
}

// isSpaceOrControl dice si un carácter no cabe en una dirección: un espacio (también los de Unicode, como el espacio
// ideográfico U+3000, que el `\s` de PostgreSQL también rechaza) o uno de control.
func isSpaceOrControl(r rune) bool {
	return unicode.IsSpace(r) || unicode.IsControl(r)
}

// Brand es la marca del restaurante (de la empresa), como se ve en la página.
type Brand struct {
	// Name es el nombre del restaurante (companies.name).
	Name string
	// LogoURL es la dirección https del logo; nil si no tiene.
	LogoURL *string
	// BrandColor es el color #rrggbb en minúsculas; nil si no tiene.
	BrandColor *string
}

// BranchSlug es una sucursal no archivada y su dirección pública (nil si no tiene página).
type BranchSlug struct {
	BranchID uuid.UUID
	Name     string
	Slug     *string
}

// Settings es la marca de la empresa y la dirección de cada una de sus sucursales no archivadas, por nombre.
type Settings struct {
	Brand    Brand
	Branches []BranchSlug
}

// BrandUpdate es un cambio de la marca: solo cambia lo que trae Set en true. Con Set en true y el valor nil, se quita.
type BrandUpdate struct {
	SetLogoURL    bool
	LogoURL       *string
	SetBrandColor bool
	BrandColor    *string
}

// Page es lo que la página pública necesita de la base además del menú: la empresa y la sucursal de la dirección, la
// marca, los datos de la sucursal y las otras sucursales del restaurante con página.
type Page struct {
	Slug      string
	CompanyID uuid.UUID
	BranchID  uuid.UUID
	Brand     Brand
	// BranchName, Address y Phone son de la sucursal; Address y Phone son "" si no los tiene.
	BranchName, Address, Phone string
	// Location es dónde está la sucursal, para abrir ahí el mapa del envío (ADR-0032); nil si no se ha capturado.
	Location *delivery.Point
	// Others son las otras sucursales del restaurante con página (Slug nunca nil), por nombre.
	Others []BranchSlug
}
