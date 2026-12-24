package money

import "strconv" // strconv.FormatUint: el número en texto, sin formato de un idioma.

// Los dos caracteres especiales del formato, con su punto de código para que no se confundan al leer el código.
const (
	// nbsp es el espacio que no se parte (U+00A0) entre los grupos de miles: «$1 250.00» no se corta al final de una
	// línea.
	nbsp = "\u00a0"
	// minus es el signo menos tipográfico (U+2212), más legible que el guion en un importe negativo.
	minus = "\u2212"
)

// Format escribe un importe en centavos como lo ve una persona en Umami: «$1 250.00», con un espacio que no se parte
// entre los miles, dos centavos siempre y el signo menos tipográfico si es negativo («−$350.00»).
//
// Cómo funciona: todo con enteros. Los pesos son cents / 100 y los centavos, cents % 100; los pesos se escriben en
// texto y se les pone el separador cada tres cifras contadas desde la derecha.
//
// Por qué así: es la misma regla que formatMoney de @umami/domain (packages/domain/src/money.ts), y las dos se prueban
// con los mismos casos. La API la usa al escribir la página de pedidos en HTML (ADR-0029 §4): lo que escribe Go y lo
// que después pinta React tiene que verse igual.
func Format(cents int64) string {
	negative := cents < 0
	// El valor absoluto en un uint64: -cents no cabe en un int64 cuando cents es el más negativo posible, pero en un
	// uint64 sí. uint64(-(cents+1)) + 1 evita ese desborde (-(x+1) siempre cabe en un int64).
	abs := uint64(cents)
	if negative {
		abs = uint64(-(cents + 1)) + 1
	}
	// FormatUint(n, 10): el número en base 10, sin separadores.
	pesos := strconv.FormatUint(abs/100, 10)
	centavos := abs % 100
	// Agrupar de tres en tres desde la derecha: la primera parte se queda con lo que sobra (1, 2 o 3 cifras).
	first := len(pesos) % 3
	if first == 0 {
		first = 3
	}
	grouped := pesos[:first]
	for i := first; i < len(pesos); i += 3 {
		grouped += nbsp + pesos[i:i+3]
	}
	// Los centavos con dos cifras: 5 se escribe «05».
	text := "$" + grouped + "." + strconv.FormatUint(centavos/10, 10) + strconv.FormatUint(centavos%10, 10)
	if negative {
		return minus + text
	}
	return text
}
