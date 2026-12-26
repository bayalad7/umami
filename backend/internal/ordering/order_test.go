package ordering

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"uuid"

	"github.com/bayalad7/umami/backend/internal/catalog"
	"github.com/bayalad7/umami/backend/internal/delivery"
)

// raceRepo es un repositorio en memoria en el que otro envío con la misma llave termina justo después de la primera
// búsqueda: es lo que ve un reintento que llega mientras el primero todavía se guarda.
type raceRepo struct {
	config   Config
	searches int
	saved    Order
	hash     string
	failWith error
}

func (r *raceRepo) OrderByKey(context.Context, uuid.UUID, uuid.UUID, string) (Order, string, error) {
	r.searches++
	if r.failWith != nil {
		return Order{}, "", r.failWith
	}
	if r.searches == 1 || r.saved.Folio == "" {
		return Order{}, "", ErrNoOrder
	}
	return r.saved, r.hash, nil
}

func (r *raceRepo) LoadOnlineOrdering(context.Context, uuid.UUID, uuid.UUID, time.Time) (Config, error) {
	return r.config, nil
}

func (r *raceRepo) LoadMenuOn(context.Context, uuid.UUID, uuid.UUID, time.Time) (catalog.Menu, error) {
	return catalog.Menu{}, nil
}

func (r *raceRepo) LoadDelivery(context.Context, uuid.UUID, uuid.UUID) (delivery.Config, error) {
	return delivery.Config{}, nil
}

func (r *raceRepo) CreateOnlineOrder(context.Context, NewOrder) (Order, error) {
	return Order{}, ErrKeyTaken
}

// TestRetryThatArrivesDuringTheFirstSendGetsItsOrder comprueba la regla 3 de Place: si el reintento se rechaza (aquí, el
// restaurante pausó) pero el primer envío ya terminó, recibe su orden y no el rechazo; si la orden de esa llave es de
// otro pedido, el error es ese; si no hay orden, se queda el rechazo; y una falla de la base no se esconde.
func TestRetryThatArrivesDuringTheFirstSendGetsItsOrder(t *testing.T) {
	branch := catalog.Branch{ID: uuid.NewV7(), CompanyID: uuid.NewV7(), Timezone: "America/Mexico_City", DayStart: 5 * time.Hour}
	req := PlaceRequest{Key: "llave", Hash: "huella", Mode: Pickup}
	paused := Config{Settings: DefaultSettings(), Paused: true}
	broken := errors.New("sin conexión")
	cases := []struct {
		name     string
		repo     raceRepo
		repeated bool
		want     error
	}{
		{"el primer envío terminó", raceRepo{config: paused, saved: Order{Folio: "MACH-20261224-001"}, hash: "huella"}, true, nil},
		{"la llave es de otro pedido", raceRepo{config: paused, saved: Order{Folio: "MACH-20261224-001"}, hash: "otra"}, false, ErrKeyReused},
		{"no hay otra orden", raceRepo{config: paused}, false, ErrPaused},
		{"la base falla", raceRepo{config: paused, failWith: broken}, false, broken},
	}
	for _, tc := range cases {
		order, repeated, err := NewService(&tc.repo).Place(t.Context(), branch, req, time.Date(2026, 12, 24, 20, 0, 0, 0, time.UTC))
		if !errors.Is(err, tc.want) || repeated != tc.repeated || (tc.repeated && order.Folio != "MACH-20261224-001") {
			t.Errorf("%s: orden %+v, repetida %v, err %v", tc.name, order, repeated, err)
		}
	}
}

// TestParsePhoneKeepsTheLastTenDigits comprueba que el mismo teléfono escrito de varias formas da los mismos 10 dígitos,
// y que se rechaza lo que no es un teléfono.
func TestParsePhoneKeepsTheLastTenDigits(t *testing.T) {
	for _, s := range []string{"3120000000", " 312 000 0000 ", "+52 (312) 000-0000", "52.312.000.0000",
		// Copiados de los contactos: espacio duro, marcas de dirección y guion que no se parte. Los \u son esos caracteres.
		"312\u00a0000\u00a00000", "\u202a+52 312 000 0000\u202c", "312\u2011000\u20110000"} {
		if p, ok := ParsePhone(s); !ok || p.Key != "3120000000" {
			t.Errorf("%q = %+v, %v", s, p, ok)
		}
		// Lo que se guarda solo lleva caracteres normales: strings.Trim quita los permitidos y no debe sobrar ninguno.
		if p, _ := ParsePhone(s); strings.Trim(p.Text, "0123456789 -()+.") != "" {
			t.Errorf("%q se guardaría como %q", s, p.Text)
		}
	}
	for _, s := range []string{"", "312000000", "312 000 0000 ext 5", "٣١٢٠٠٠٠٠٠٠", "+52 (312) 000 - 0000 000"} {
		if p, ok := ParsePhone(s); ok {
			t.Errorf("%q se aceptó como %+v", s, p)
		}
	}
}

// TestFolioIsReadable comprueba el folio: tres cifras como mínimo, y más si el día pasa de 999 órdenes.
func TestFolioIsReadable(t *testing.T) {
	day := time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)
	if a, b := Folio("MACH", day, 7), Folio("MACH", day, 1234); a != "MACH-20261224-007" || b != "MACH-20261224-1234" {
		t.Errorf("folios = %s y %s", a, b)
	}
}
