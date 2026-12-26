package ordering

import (
	"context" // Cancelación.
	"errors"  // Errores con nombre.
	"fmt"     // El folio.
	"slices"  // Buscar una forma de pago.
	"strings" // Sacar los dígitos del teléfono.
	"time"    // Instantes y días.
	"unicode" // Reconocer espacios, guiones y marcas invisibles.

	"uuid" // Ids.

	"github.com/bayalad7/umami/backend/internal/businessday"
	"github.com/bayalad7/umami/backend/internal/catalog"
	"github.com/bayalad7/umami/backend/internal/delivery"
)

// Límites de lo que escribe el cliente, los mismos del contrato y de los CHECK de la base.
const (
	MaxItems           = 100
	MaxNoteChars       = 200
	MaxNameChars       = 80
	MaxAddressChars    = 300
	MaxReferencesChars = 200
	phoneKeyDigits     = 10
	maxPhoneChars      = 20
)

// Status es el estado de una orden (conceptos/estados.md §Orden).
type Status string

// Received es la orden recién llegada de la web: espera que alguien la confirme o la rechace (1.5.2).
const Received Status = "received"

// Por qué no se crea una orden. Los que traen datos son tipos con su método Error; quien llama los reconoce con
// errors.As.
var (
	// ErrKeyReused: la llave de idempotencia ya creó otra orden, con otro contenido (IDEMPOTENCY_KEY_REUSED).
	ErrKeyReused = errors.New("ordering: la llave ya se usó con otro pedido")
	// ErrPaused: la sucursal pausó los pedidos en línea (ONLINE_ORDERS_PAUSED).
	ErrPaused = errors.New("ordering: los pedidos en línea están en pausa")
	// ErrPaymentNotAccepted: la sucursal no acepta esa forma de pago en esa modalidad (PAYMENT_NOT_ACCEPTED).
	ErrPaymentNotAccepted = errors.New("ordering: esa forma de pago no se acepta")
	// ErrNoOrder: ninguna orden de la sucursal usó esa llave. Lo devuelve el repositorio.
	ErrNoOrder = errors.New("ordering: no hay una orden con esa llave")
	// ErrKeyTaken: otra petición con la misma llave creó la orden mientras se creaba esta. Lo devuelve el repositorio.
	ErrKeyTaken = errors.New("ordering: otra petición con la misma llave se adelantó")
)

// OutsideHoursError: la hora pedida no está disponible (OUTSIDE_SERVICE_HOURS). Trae lo que sí se puede elegir.
type OutsideHoursError struct {
	Config       Config
	Availability Availability
}

func (e *OutsideHoursError) Error() string { return "ordering: la hora pedida no está disponible" }

// ItemProblem es un artículo que no se puede vender: cuál (desde 0) y por qué.
type ItemProblem struct {
	Index int
	Err   *catalog.Error
}

// ItemsError: uno o más artículos no se pueden vender el día de entrega. Trae todos, no solo el primero.
type ItemsError struct{ Problems []ItemProblem }

func (e *ItemsError) Error() string { return "ordering: hay artículos que no se pueden vender así" }

// PriceChangedError: el total no es el que vio el cliente (PRICE_CHANGED). Trae la cotización nueva.
type PriceChangedError struct {
	DeliveryDate time.Time
	MenuVersion  int
	TotalCents   int64
	Lines        []catalog.Line
	// Delivery es la cotización nueva del envío si también cambió; nil si no. Así el cliente acepta una sola vez.
	Delivery *delivery.Quote
}

func (e *PriceChangedError) Error() string { return "ordering: el total cambió" }

// DeliveryFeeChangedError: el envío no es el que vio el cliente (DELIVERY_FEE_CHANGED). Trae la cotización nueva.
type DeliveryFeeChangedError struct {
	DeliveryDate time.Time
	Quote        delivery.Quote
}

func (e *DeliveryFeeChangedError) Error() string { return "ordering: el envío cambió" }

// Payment es cómo y cuándo paga el cliente.
type Payment struct {
	Method PaymentMethod `json:"method"`
	Timing PaymentTiming `json:"timing"`
}

// Address es a dónde se lleva un pedido a domicilio.
type Address struct {
	Text string
	// References son las señas para encontrarlo; nil si no hay.
	References *string
	// Location es lo que marcó en el mapa; nil si no lo marcó, y entonces el envío queda por confirmar (ADR-0032).
	Location *delivery.Point
	// ExpectedFeeCents es el envío que vio el cliente; nil si vio «Por confirmar».
	ExpectedFeeCents *int64
}

// PlaceItem es un artículo del pedido como lo manda el cliente. Quote.BranchID lo pone el servicio.
type PlaceItem struct {
	Quote catalog.QuoteRequest
	// Notes es la nota para la cocina; nil si no hay (P-098).
	Notes *string
}

// PlaceRequest es un pedido de la web, con sus textos ya limpios y sus campos revisados.
type PlaceRequest struct {
	// Key es la llave de idempotencia y Hash, la huella de la petición: la misma llave con otra huella es un error.
	Key, Hash string
	// TrackingHash es la huella del enlace de seguimiento que generó el celular (ADR-0033). El enlace no llega hasta aquí.
	TrackingHash string
	Mode         Mode
	// ScheduledFor es la hora elegida; nil = lo antes posible.
	ScheduledFor *time.Time
	CustomerName string
	Phone        Phone
	// Address es obligatoria a domicilio y nil para recoger.
	Address *Address
	Payment Payment
	Notes   *string
	// ExpectedTotalCents es el total de los artículos que vio el cliente.
	ExpectedTotalCents int64
	Items              []PlaceItem
}

// Phone es un teléfono: como lo escribió el cliente, ya limpio, y los últimos 10 dígitos, con los que se le reconoce.
type Phone struct{ Text, Key string }

// ParsePhone limpia y revisa un teléfono: al menos 10 dígitos y hasta 20 caracteres, con los signos con que se suele
// escribir. «+52 312 000 0000» y «3120000000» son la misma persona (regla de el-machin, CU-001).
//
// Un número copiado de los contactos o de WhatsApp trae caracteres que no se ven o que solo parecen los normales: espacios
// duros, guiones de otro tipo, marcas de dirección del texto. Rechazarlos sería decirle al cliente que está mal un número
// que ve bien, así que se cambian por los normales o se quitan. Las letras sí se rechazan.
func ParsePhone(s string) (Phone, bool) {
	var clean strings.Builder // Arma un texto por partes sin crear uno nuevo en cada paso.
	digits := make([]byte, 0, len(s))
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
			digits = append(digits, byte(r))
			clean.WriteRune(r)
		case strings.ContainsRune("()+.", r):
			clean.WriteRune(r)
		case unicode.IsSpace(r):
			clean.WriteByte(' ')
		// Concepto: Unicode agrupa los caracteres en categorías. Pd son los guiones y Cf, los de formato, que no se ven.
		case unicode.Is(unicode.Pd, r):
			clean.WriteByte('-')
		case unicode.Is(unicode.Cf, r):
			// No se guarda.
		default:
			return Phone{}, false
		}
	}
	text := strings.TrimSpace(clean.String())
	if len(text) > maxPhoneChars || len(digits) < phoneKeyDigits {
		return Phone{}, false
	}
	return Phone{Text: text, Key: string(digits[len(digits)-phoneKeyDigits:])}, true
}

// Folio arma el folio legible: prefijo de la sucursal, día de operación y número del día con al menos tres cifras.
func Folio(prefix string, day time.Time, n int) string {
	return fmt.Sprintf("%s-%s-%03d", prefix, day.Format("20060102"), n)
}

// NewOrder es una orden revisada y cotizada, lista para guardarse. El folio lo pone el repositorio, que es quien lleva la
// cuenta del día.
type NewOrder struct {
	PlaceRequest
	CompanyID, BranchID uuid.UUID
	Currency            string
	// BusinessDate es el día en que se recibe (y el del folio); DeliveryDate, el día en que se entrega.
	BusinessDate, DeliveryDate time.Time
	MenuVersion                int
	Lines                      []catalog.Line // Uno por cada artículo de Items, en el mismo orden.
	ItemsTotalCents            int64
	// DeliveryFeeCents es el envío: 0 para recoger y nil mientras esté por confirmar.
	DeliveryFeeCents *int64
	// Delivery es de dónde salió el envío: distancia, kilómetros y tarifa. nil para recoger o sin ubicación.
	Delivery  *delivery.Quote
	CreatedAt time.Time
}

// TotalCents es el consumo más el envío, si ya se conoce.
func (o NewOrder) TotalCents() int64 {
	if o.DeliveryFeeCents == nil {
		return o.ItemsTotalCents
	}
	return o.ItemsTotalCents + *o.DeliveryFeeCents
}

// Order es una orden guardada, como la ve quien la envió.
type Order struct {
	Folio            string
	Status           Status
	Mode             Mode
	ScheduledFor     *time.Time
	Payment          Payment
	Notes            *string
	Currency         string
	ItemsTotalCents  int64
	DeliveryFeeCents *int64
	TotalCents       int64
	CreatedAt        time.Time
	Items            []OrderItem
}

// OrderItem es un artículo de una orden guardada.
type OrderItem struct {
	ProductName, VariantName string
	Quantity                 int
	UnitPriceCents           int64
	LineTotalCents           int64
	Notes                    *string
	Options                  []OrderOption
}

// OrderOption es una opción de un artículo guardado.
type OrderOption struct {
	GroupName, OptionName string
	Quantity              int
}

// Repository es lo que el servicio necesita de la base (*store.Store lo cumple).
type Repository interface {
	// OrderByKey busca la orden que creó una llave en la sucursal, con la huella de su petición; ErrNoOrder si ninguna.
	OrderByKey(ctx context.Context, companyID, branchID uuid.UUID, key string) (Order, string, error)
	LoadOnlineOrdering(ctx context.Context, companyID, branchID uuid.UUID, from time.Time) (Config, error)
	LoadMenuOn(ctx context.Context, companyID, branchID uuid.UUID, day time.Time) (catalog.Menu, error)
	LoadDelivery(ctx context.Context, companyID, branchID uuid.UUID) (delivery.Config, error)
	// CreateOnlineOrder guarda la orden completa y le da su folio; ErrKeyTaken si la llave ya se usó y ErrTrackingTaken si
	// el enlace de seguimiento ya es de otra orden.
	CreateOnlineOrder(ctx context.Context, o NewOrder) (Order, error)
}

// Service crea las órdenes en línea.
type Service struct{ repo Repository }

// NewService arma el servicio sobre un repositorio.
func NewService(repo Repository) *Service { return &Service{repo: repo} }

// Place crea la orden de un pedido de la web (O1 de estados.md) o devuelve la que ya había creado la misma llave
// (repeated = true).
//
// Cómo funciona:
//  1. Si la llave ya creó una orden, se devuelve esa: el cliente reintentó porque no le llegó la respuesta (CU-034).
//  2. Si no, se revisa (review) y se guarda. Dos envíos simultáneos pueden pasar los dos la revisión; el índice único de
//     la base deja entrar a uno, y el otro recibe ErrKeyTaken y devuelve la orden del primero.
//  3. Si la revisión lo rechaza, se busca la llave una vez más antes de decir que no: el primer envío pudo terminar
//     mientras tanto, y decirle «ya no hay pulpo» a quien ya tiene su orden sería falso.
//
// Por qué un rechazo no guarda la llave: no creó nada. El cliente corrige su pedido y lo vuelve a mandar.
func (s *Service) Place(ctx context.Context, branch catalog.Branch, req PlaceRequest, now time.Time) (order Order, repeated bool, err error) {
	order, err = s.existing(ctx, branch, req)
	if !errors.Is(err, ErrNoOrder) {
		return order, err == nil, err // La orden de antes, la llave con otro pedido o una falla de la base.
	}
	created, err := s.review(ctx, branch, req, now)
	if err == nil {
		order, err = s.repo.CreateOnlineOrder(ctx, created)
		if err == nil {
			return order, false, nil
		}
	}
	// err es ErrKeyTaken, ErrTrackingTaken, un rechazo o una falla. En todos puede haber ya una orden con esta llave: dos
	// envíos iguales a la vez llevan el mismo enlace, y la base puede rechazar al segundo por cualquiera de los dos.
	if order, again := s.existing(ctx, branch, req); !errors.Is(again, ErrNoOrder) {
		return order, again == nil, again
	}
	return Order{}, false, err
}

// existing devuelve la orden que ya creó la llave; ErrKeyReused si fue con otro contenido y ErrNoOrder si no hay.
func (s *Service) existing(ctx context.Context, branch catalog.Branch, req PlaceRequest) (Order, error) {
	order, hash, err := s.repo.OrderByKey(ctx, branch.CompanyID, branch.ID, req.Key)
	switch {
	case err != nil:
		return Order{}, err
	case hash != req.Hash:
		return Order{}, ErrKeyReused
	}
	return order, nil
}

// review decide si el pedido se puede aceptar ahora y lo cotiza, en este orden: pausa, hora, forma de pago, artículos,
// total y envío. No guarda nada.
func (s *Service) review(ctx context.Context, branch catalog.Branch, req PlaceRequest, now time.Time) (NewOrder, error) {
	clock, err := businessday.NewClock(branch.Timezone, branch.DayStart)
	if err != nil {
		return NewOrder{}, err // La base tiene una zona horaria que Go no conoce (P-069).
	}
	config, err := s.repo.LoadOnlineOrdering(ctx, branch.CompanyID, branch.ID, clock.Date(now))
	if err != nil {
		return NewOrder{}, err
	}
	available := config.Available(clock, now)
	if available.Paused {
		return NewOrder{}, ErrPaused
	}
	day, ok := available.DeliveryDate(req.Mode, req.ScheduledFor)
	if !ok {
		return NewOrder{}, &OutsideHoursError{Config: config, Availability: available}
	}
	if !slices.Contains(config.PaymentOptions, PaymentOption{Mode: req.Mode, Method: req.Payment.Method, Timing: req.Payment.Timing}) {
		return NewOrder{}, ErrPaymentNotAccepted
	}

	// El menú del día de entrega: un programado para mañana puede llevar lo que hoy se acabó (H6 de estados.md).
	menu, err := s.repo.LoadMenuOn(ctx, branch.CompanyID, branch.ID, day)
	if err != nil {
		return NewOrder{}, err
	}
	out := NewOrder{PlaceRequest: req, CompanyID: branch.CompanyID, BranchID: branch.ID, Currency: branch.Currency,
		BusinessDate: available.BusinessDate, DeliveryDate: day, MenuVersion: menu.Version, CreatedAt: now}
	var problems []ItemProblem
	for i, item := range req.Items {
		item.Quote.BranchID = branch.ID // item es una copia: el pedido original no cambia.
		line, err := menu.QuoteLine(item.Quote)
		var perr *catalog.Error
		if errors.As(err, &perr) {
			problems = append(problems, ItemProblem{Index: i, Err: perr})
			continue
		}
		if err != nil {
			return NewOrder{}, err
		}
		out.Lines = append(out.Lines, line)
		out.ItemsTotalCents += line.LineTotalCents
	}
	if len(problems) > 0 {
		return NewOrder{}, &ItemsError{Problems: problems}
	}
	// El envío se calcula antes de comparar totales: si cambiaron los dos, se dicen juntos.
	feeChanged := false
	switch {
	case req.Mode == Pickup:
		out.DeliveryFeeCents = new(int64) // new(int64) es un puntero a un 0: para recoger, el envío es cero y no «por confirmar».
	case req.Address.Location != nil:
		config, err := s.repo.LoadDelivery(ctx, branch.CompanyID, branch.ID)
		if err != nil {
			return NewOrder{}, err
		}
		quote := config.QuoteTo(clock, now, day, *req.Address.Location)
		out.Delivery, out.DeliveryFeeCents = &quote, quote.FeeCents
		feeChanged = !sameCents(quote.FeeCents, req.Address.ExpectedFeeCents)
	}
	if out.ItemsTotalCents != req.ExpectedTotalCents {
		changed := &PriceChangedError{DeliveryDate: day, MenuVersion: menu.Version, TotalCents: out.ItemsTotalCents, Lines: out.Lines}
		if feeChanged {
			changed.Delivery = out.Delivery
		}
		return NewOrder{}, changed
	}
	if feeChanged {
		return NewOrder{}, &DeliveryFeeChangedError{DeliveryDate: day, Quote: *out.Delivery}
	}
	return out, nil
}

// sameCents dice si dos importes que pueden faltar son el mismo. Con == se compararían los punteros, es decir, si los dos
// viven en el mismo lugar de la memoria, y no los centavos.
func sameCents(a, b *int64) bool {
	if a == nil || b == nil {
		return a == b // Iguales solo si faltan los dos.
	}
	return *a == *b
}
