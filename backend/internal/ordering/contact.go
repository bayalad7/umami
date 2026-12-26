package ordering

import (
	"regexp" // La forma de un número de WhatsApp.

	"github.com/bayalad7/umami/backend/internal/text"
)

// Lo que la sucursal le da a sus clientes para pagar y escribirle (CU-025, ADR-0033, sesión 1.4.6): la cuenta para
// transferir y su WhatsApp.

// Límites de la cuenta, los mismos del contrato y de los CHECK de la base.
const (
	MaxBankNameChars   = 60
	MaxHolderNameChars = 120
	clabeDigits        = 18
)

// TransferAccount es la cuenta que ve quien paga por transferencia (TransferAccount del contrato).
type TransferAccount struct {
	BankName   string `json:"bank_name"`
	HolderName string `json:"holder_name"`
	CLABE      string `json:"clabe"`
}

// whatsappPattern es un número con código de país, sin espacios (E.164): de 10 a 15 dígitos después del «+».
var whatsappPattern = regexp.MustCompile(`^\+[1-9][0-9]{9,14}$`)

// validate revisa la cuenta y agrega sus problemas con add.
func (a TransferAccount) validate(add func(kind ProblemKind, format string, args ...any)) {
	// CleanName dice si el texto sirve y lo devuelve sin espacios en las orillas; si no quedó igual, faltaba limpiarlo.
	if clean, ok := text.CleanName(a.BankName, MaxBankNameChars); !ok || clean != a.BankName {
		add(BadName, "/transfer_account/bank_name")
	}
	if clean, ok := text.CleanName(a.HolderName, MaxHolderNameChars); !ok || clean != a.HolderName {
		add(BadName, "/transfer_account/holder_name")
	}
	if !ValidCLABE(a.CLABE) {
		add(BadCLABE, "/transfer_account/clabe")
	}
}

// ValidCLABE dice si una CLABE está bien escrita: 18 dígitos y el último es el que corresponde a los otros 17.
//
// Concepto — dígito verificador: el último dígito se calcula con los demás. Cada uno de los primeros 17 se multiplica por
// 3, 7 y 1 (y otra vez 3, 7, 1…), de cada producto se toma la última cifra, y se suman. El verificador es lo que le falta a
// esa suma para llegar a la siguiente decena. Así, equivocarse en un dígito siempre da otro verificador, porque 3, 7 y 1
// no repiten la última cifra de sus productos.
//
// Por qué se revisa: un dígito mal capturado mandaría el dinero de los clientes a otra cuenta. No garantiza que la cuenta
// exista ni de quién es; eso solo lo dice el banco.
func ValidCLABE(clabe string) bool {
	if len(clabe) != clabeDigits {
		return false
	}
	weights := [3]int{3, 7, 1}
	sum := 0
	for i := range clabeDigits {
		c := clabe[i] // Un byte: los dígitos ocupan uno solo, y cualquier otra letra se rechaza abajo.
		if c < '0' || c > '9' {
			return false
		}
		digit := int(c - '0') // «7» menos «0» es 7: los dígitos van seguidos en la tabla de caracteres.
		if i == clabeDigits-1 {
			return digit == (10-sum%10)%10 // El segundo %10 es para una suma exacta: 10 se vuelve 0.
		}
		sum += digit * weights[i%3] % 10 // Go hace * y % de izquierda a derecha: (digit × peso) % 10.
	}
	return false // No se llega: el último dígito ya respondió. El compilador pide un return al final.
}
