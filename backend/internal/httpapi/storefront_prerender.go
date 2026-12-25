package httpapi

import (
	"bytes"         // El HTML de la primera vista.
	_ "embed"       // //go:embed: la plantilla dentro del binario.
	"html/template" // Plantillas que escapan solas según dónde va cada valor (texto, atributo, URL, CSS).
	"regexp"        // Quitar los espacios entre etiquetas de la plantilla.
	"strings"       // El salto de línea del final de la plantilla.

	"github.com/bayalad7/umami/backend/internal/money"
	"github.com/bayalad7/umami/backend/internal/storefront"
)

// storefrontPageSource es la plantilla de la primera vista (storefront_page.tmpl).
//
// Concepto — //go:embed: el compilador mete el archivo dentro del binario y lo deja en esta variable. La imagen de
// producción no necesita llevar la plantilla aparte; el import «_ "embed"» (con _ porque no se usa un nombre del
// paquete) es lo que habilita la directiva.
//
//go:embed storefront_page.tmpl
var storefrontPageSource string

// betweenTags son los espacios entre una etiqueta o una acción de plantilla y la siguiente: «>␤··<», «}}␤··<»,
// «>␤··{{» y «}}␤··{{». Se quitan al leer la plantilla para escribirla con sangría sin que esos espacios lleguen al
// HTML (React no pone espacios entre etiquetas). Un espacio junto a un texto («Desde <span») no se toca.
var betweenTags = regexp.MustCompile(`(>|}})\s+(<|{{)`)

// storefrontPageTemplate es la plantilla ya leída. template.Must detiene el programa si la plantilla tiene un error:
// es un error del programa (está dentro del binario), no de una petición, y así se nota al arrancar y en las pruebas.
var storefrontPageTemplate = template.Must(template.New("storefront_page").Parse(betweenTags.ReplaceAllString(strings.TrimSpace(storefrontPageSource), "$1$2")))

// Las clases que en React vienen de @umami/ui (focus.ts) y de StorefrontPage.tsx. La prueba de apps/pedidos compara
// el HTML completo, así que si alguna cambia de un lado, se nota.
const (
	// focusRingNative es FOCUS_RING_NATIVE de @umami/ui: el anillo de foco de Umami en elementos nativos.
	focusRingNative = "outline-none focus-visible:outline-3 focus-visible:outline-offset-2 focus-visible:outline-solid focus-visible:outline-border-focus"
	// focusOnBrand es FOCUS_ON_BRAND de StorefrontPage.tsx: el anillo con el color del texto, sobre el color del
	// restaurante.
	focusOnBrand = "outline-none focus-visible:outline-3 focus-visible:outline-offset-2 focus-visible:outline-solid focus-visible:outline-current"
)

// Los íconos de Lucide tal como los pinta Icon de @umami/ui (phone y warning, 16 px). template.HTML le dice a la
// plantilla que este texto ya es HTML seguro: es nuestro, no viene de nadie.
const (
	phoneIcon   template.HTML = `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="lucide lucide-phone" focusable="false" aria-hidden="true"><path d="M13.832 16.568a1 1 0 0 0 1.213-.303l.355-.465A2 2 0 0 1 17 15h3a2 2 0 0 1 2 2v3a2 2 0 0 1-2 2A18 18 0 0 1 2 4a2 2 0 0 1 2-2h3a2 2 0 0 1 2 2v3a2 2 0 0 1-.8 1.6l-.468.351a1 1 0 0 0-.292 1.233 14 14 0 0 0 6.392 6.384"></path></svg>`
	warningIcon template.HTML = `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="lucide lucide-triangle-exclamation-point lucide-alert-triangle lucide-triangle-alert" focusable="false" aria-hidden="true"><path d="m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3"></path><path d="M12 9v4"></path><path d="M12 17h.01"></path></svg>`
)

// prerenderPage es lo que necesita la plantilla: los datos de la página ya decididos (el modo del color, las clases,
// el precio de cada tarjeta), para que la plantilla solo los escriba.
type prerenderPage struct {
	Style         template.CSS // Las variables del color del restaurante (vacío sin color).
	Decorative    bool         // El color va solo de adorno: la franja arriba del encabezado.
	HeaderClass   string       // Lleno con el color o sobre la superficie de Umami.
	FocusClass    string       // El anillo de foco dentro del encabezado.
	FocusRing     string       // El anillo de foco de Umami (la barra de secciones).
	Restaurant    storefrontRestaurantJSON
	Branch        storefrontBranchJSON
	Phone         template.URL // «tel:…» para marcar; vacío sin teléfono.
	OtherBranches []storefrontLinkJSON
	Categories    []prerenderCategory // Solo las que tienen productos.
	PhoneIcon     template.HTML
	WarningIcon   template.HTML
}

// prerenderCategory es una sección del menú en la plantilla.
type prerenderCategory struct {
	Anchor   string // seccion-<id>, como sectionAnchor de StorefrontPage.tsx.
	Name     string
	Products []prerenderProduct
}

// prerenderProduct es la tarjeta de un producto en la plantilla.
type prerenderProduct struct {
	TitleID     string // El id del título, que nombra la tarjeta (aria-labelledby).
	Href        string // «/<dirección>?producto=<id>»: abre la hoja del platillo (1.4.2). No se usa si está agotado.
	Name        string
	Description string  // Vacía si no tiene (React tampoco la pinta vacía).
	ImageURL    *string // nil si no tiene foto.
	Price       prerenderPrice
}

// prerenderPrice es el precio de la tarjeta, con la misma regla que priceLabel de apps/pedidos (src/storefront/price.ts).
type prerenderPrice struct {
	Kind string // sold-out, exact, from o unknown.
	Text string // El importe escrito («$1 250.00»), si Kind es exact o from.
}

// priceLabel decide qué dice el precio de una tarjeta: «Agotado por hoy», el precio exacto (una presentación y sin
// grupos de opciones), «Desde $X» o «El precio depende de lo que elijas» (sin precio desde: demasiadas combinaciones).
func priceLabel(p publicProductJSON) prerenderPrice {
	switch {
	case p.SoldOut:
		return prerenderPrice{Kind: "sold-out"}
	case p.FromPrice == nil:
		return prerenderPrice{Kind: "unknown"}
	case len(p.Variants) == 1 && len(p.OptionGroups) == 0:
		return prerenderPrice{Kind: "exact", Text: money.Format(*p.FromPrice)}
	default:
		return prerenderPrice{Kind: "from", Text: money.Format(*p.FromPrice)}
	}
}

// renderStorefrontPage escribe la primera vista de la página de una sucursal: el encabezado con la marca, la barra de
// secciones y cada producto con su precio, en el mismo HTML que pinta StorefrontPage. Va dentro de <div id="root">;
// React la reemplaza al cargar (no la «hidrata»: la vuelve a pintar igual).
func renderStorefrontPage(p storefrontJSON) ([]byte, error) {
	theme := storefront.ThemeFor(p.Restaurant.BrandColor)
	page := prerenderPage{
		Decorative:  theme.Mode == storefront.BrandDecorative,
		HeaderClass: "border-b border-border-subtle bg-surface-raised text-ink",
		FocusClass:  focusRingNative,
		FocusRing:   focusRingNative,
		Restaurant:  p.Restaurant, Branch: p.Branch, OtherBranches: p.OtherBranches,
		PhoneIcon: phoneIcon, WarningIcon: warningIcon,
	}
	// El color ya pasó por ThemeFor (#rrggbb en minúsculas) y el texto encima es una constante: se pueden marcar como
	// CSS seguro. El orden y la forma son los que escribe React con su `style`.
	switch theme.Mode {
	case storefront.BrandSolid:
		page.Style = template.CSS("--color-brand:" + theme.Color + ";--color-on-brand:" + theme.OnBrand + ";--color-brand-stripe:" + theme.Color)
		page.HeaderClass = "bg-brand text-on-brand"
		page.FocusClass = focusOnBrand
	case storefront.BrandDecorative:
		page.Style = template.CSS("--color-brand-stripe:" + theme.Color)
	}
	if p.Branch.Phone != nil {
		// template.URL: la plantilla deja pasar «tel:», que no está entre los esquemas que acepta sola (http, https y
		// mailto). Aun así escapa lo que no puede ir en una dirección (los espacios van como %20).
		page.Phone = template.URL("tel:" + *p.Branch.Phone)
	}
	for _, c := range p.Menu.Categories {
		if len(c.Products) == 0 {
			continue // Las secciones vacías no se muestran, como en StorefrontPage.
		}
		category := prerenderCategory{Anchor: "seccion-" + c.ID.String(), Name: c.Name}
		for _, product := range c.Products {
			// El enlace es el mismo que escribe el Link de ProductCard. La dirección (solo minúsculas, números y guiones)
			// y el id (un UUID) no llevan nada que escapar; aun así, html/template revisa el href al escribirlo.
			card := prerenderProduct{TitleID: "producto-" + product.ID.String() + "-titulo", Name: product.Name,
				Href:     "/" + p.Slug + "?producto=" + product.ID.String(),
				ImageURL: product.ImageURL, Price: priceLabel(product)}
			if product.Description != nil {
				card.Description = *product.Description
			}
			category.Products = append(category.Products, card)
		}
		page.Categories = append(page.Categories, category)
	}
	var b bytes.Buffer
	if err := storefrontPageTemplate.Execute(&b, page); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}
