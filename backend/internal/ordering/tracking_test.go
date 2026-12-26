package ordering

import (
	"testing" // Pruebas de Go.
	"time"    // Días y horas.

	"github.com/bayalad7/umami/backend/internal/businessday"
)

// testCLABE es una CLABE inventada: el banco 000 no existe, pero su dígito verificador es correcto.
const testCLABE = "000000123456789014"

// TestCLABECheckDigitCatchesEveryWrongDigit comprueba el dígito verificador: cambiar cualquiera de los 18 dígitos por
// cualquier otro la hace inválida. También el largo, y que solo lleve dígitos.
func TestCLABECheckDigitCatchesEveryWrongDigit(t *testing.T) {
	if !ValidCLABE(testCLABE) {
		t.Fatalf("%s tenía que servir", testCLABE)
	}
	for i := range testCLABE {
		for d := byte('0'); d <= '9'; d++ {
			wrong := []byte(testCLABE)
			wrong[i] = d
			if d != testCLABE[i] && ValidCLABE(string(wrong)) {
				t.Errorf("%s pasó con el dígito %d cambiado", wrong, i+1)
			}
		}
	}
	// Una suma que cierra en decena exacta lleva verificador 0.
	if !ValidCLABE("000000000000000000") {
		t.Error("con suma cero, el verificador es 0")
	}
	for _, bad := range []string{"", testCLABE[:17], testCLABE + "0", "00000012345678901A", "0000 0123 4567 8901", "００００００"} {
		if ValidCLABE(bad) {
			t.Errorf("%q no es una CLABE", bad)
		}
	}
}

// TestSettingsRejectBadAccountAndWhatsapp comprueba que la configuración dice qué dato de la cuenta o del WhatsApp está mal.
func TestSettingsRejectBadAccountAndWhatsapp(t *testing.T) {
	clock, err := businessday.NewClock("America/Mexico_City", 5*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	account := func(bank, holder, clabe string) *TransferAccount { return &TransferAccount{bank, holder, clabe} }
	cases := []struct {
		name     string
		account  *TransferAccount
		whatsapp string
		want     []Problem
	}{
		{"todo bien", account("Banco", "Titular", testCLABE), "+523120000000", nil},
		{"sin banco", account("", "Titular", testCLABE), "+523120000000", []Problem{{"/transfer_account/bank_name", BadName}}},
		{"titular con espacios de más", account("Banco", " Titular", testCLABE), "+523120000000", []Problem{{"/transfer_account/holder_name", BadName}}},
		{"clabe corta", account("Banco", "Titular", "123"), "+523120000000", []Problem{{"/transfer_account/clabe", BadCLABE}}},
		{"whatsapp sin código de país", nil, "3120000000", []Problem{{"/whatsapp_phone", BadWhatsapp}}},
		{"whatsapp con espacios", nil, "+52 312 000 0000", []Problem{{"/whatsapp_phone", BadWhatsapp}}},
	}
	for _, tc := range cases {
		s := DefaultSettings()
		s.TransferAccount, s.WhatsappPhone = tc.account, &tc.whatsapp
		got := s.Validate(clock)
		if len(got) != len(tc.want) || (len(got) == 1 && got[0] != tc.want[0]) {
			t.Errorf("%s: %+v, se esperaba %+v", tc.name, got, tc.want)
		}
	}
}

// TestCustomerSeesStatusAndAccountOnlyWhileTheyCanPay recorre lo que ve el cliente en cada estado de la orden y cuándo se
// le enseña la cuenta: nunca a quien paga en efectivo, a quien ya no le toca pagar ni a quien le rechazaron el pedido.
func TestCustomerSeesStatusAndAccountOnlyWhileTheyCanPay(t *testing.T) {
	prepay, onReceipt, cash := Payment{Transfer, Prepay}, Payment{Transfer, OnReceipt}, Payment{Cash, OnReceipt}
	cases := []struct {
		status  Status
		payment Payment
		want    TrackingStatus
		account bool
	}{
		{Received, prepay, TrackReceived, true},
		{Received, onReceipt, TrackReceived, true},
		{Received, cash, TrackReceived, false},
		{Open, prepay, TrackAwaitingTransfer, true},
		{Open, onReceipt, TrackConfirmed, true},
		{Open, cash, TrackConfirmed, false},
		{Closed, prepay, TrackDelivered, false},
		{Closed, onReceipt, TrackDelivered, false},
		{Rejected, prepay, TrackRejected, false},
		{Rejected, onReceipt, TrackRejected, false},
		{Cancelled, prepay, TrackCancelled, false},
	}
	for _, tc := range cases {
		tr := Tracking{Order: Order{Status: tc.status, Payment: tc.payment}, Account: &TransferAccount{CLABE: testCLABE}}
		if got := tr.CustomerStatus(); got != tc.want {
			t.Errorf("%s con %+v = %s, se esperaba %s", tc.status, tc.payment, got, tc.want)
		}
		if got := tr.TransferAccount() != nil; got != tc.account {
			t.Errorf("%s con %+v: enseña la cuenta = %v, se esperaba %v", tc.status, tc.payment, got, tc.account)
		}
		if tr.Account = nil; tr.TransferAccount() != nil {
			t.Errorf("%s: enseñó una cuenta que la sucursal no ha puesto", tc.status)
		}
	}
}

// TestTrackingLinkExpiresSevenDaysAfterDelivery comprueba el borde: el séptimo día sirve completo, hasta que empieza el
// siguiente día de operación (a las 05:00, no a la medianoche).
func TestTrackingLinkExpiresSevenDaysAfterDelivery(t *testing.T) {
	zone, err := time.LoadLocation("America/Mexico_City")
	if err != nil {
		t.Fatal(err)
	}
	tr := Tracking{DeliveryDate: time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC),
		Branch: TrackedBranch{Timezone: "America/Mexico_City", DayStart: 5 * time.Hour}}
	for at, want := range map[time.Time]bool{
		time.Date(2026, 12, 20, 12, 0, 0, 0, zone):   false, // Programado: todavía no llega el día.
		time.Date(2026, 12, 31, 23, 0, 0, 0, zone):   false,
		time.Date(2027, 1, 1, 4, 59, 59, 0, zone):    false, // Todavía es el 31 de operación.
		time.Date(2027, 1, 1, 5, 0, 0, 0, zone):      true,
		time.Date(2027, 6, 1, 12, 0, 0, 0, time.UTC): true,
	} {
		if got, err := tr.Expired(at); err != nil || got != want {
			t.Errorf("a las %s: vencido = %v (%v), se esperaba %v", at, got, err, want)
		}
	}
	tr.Branch.Timezone = "Marte/Olimpo"
	if _, err := tr.Expired(time.Now()); err == nil {
		t.Error("una zona horaria que no existe tenía que ser un error")
	}
}
