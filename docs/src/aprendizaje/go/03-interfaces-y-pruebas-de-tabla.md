# Interfaces y pruebas de tabla: el paquete `catalog`

Este capítulo explica las piezas de Go que aparecen en `backend/internal/catalog/` y en `store/catalog.go` (sesión
1.1.3). Supone los capítulos [01](01-pgx-transacciones-context.md) y [02](02-tipos-mapas-y-metodos.md).

## Interfaces: decir qué se necesita, no quién lo da

```go
type MenuSource interface {
	LoadMenu(ctx context.Context, companyID, branchID uuid.UUID) (Menu, error)
}
```

Una **interfaz** es una lista de métodos. Cualquier tipo que tenga esos métodos la **cumple**, sin escribir en ningún
lado «este tipo implementa MenuSource». `*store.Store` tiene un método `LoadMenu` con esa misma firma, así que es un
`MenuSource`.

Lo importante es **quién define la interfaz**: `catalog`, que es quien la usa. `catalog` no importa `store`; `store` sí
importa `catalog` (para devolver un `catalog.Menu`). Así las reglas de precio no dependen de la base de datos, y quien
necesite un menú puede recibir un `MenuSource`: en producción le pasan el `Store`; en una prueba, cualquier tipo que
devuelva un menú fijo, sin PostgreSQL.

### Revisar en la compilación que un tipo cumple una interfaz

```go
var _ catalog.MenuSource = (*Store)(nil)
```

Esta línea declara una variable que se descarta (`_`) y le asigna un `*Store` nulo **como** `MenuSource`. No hace nada
al correr el programa, pero si algún día cambia la firma de `LoadMenu` y `*Store` deja de cumplir la interfaz, el
compilador falla justo en esta línea, con un mensaje claro.

## Un error propio: cumplir la interfaz `error`

`error` también es una interfaz, de la librería estándar, con un solo método: `Error() string`. `catalog.Error` la cumple:

```go
type Error struct {
	Code     ErrorCode
	GroupID  uuid.UUID
	OptionID uuid.UUID
	RuleIDs  []uuid.UUID
}

func (e *Error) Error() string { … }
```

Así `Quote` puede devolver un `error` normal que, además, trae el código estable (`NOT_OFFERED`) y qué grupo u opción
falló. Quien lo recibe lo recupera con `errors.As`:

```go
var perr *catalog.Error
if errors.As(err, &perr) && perr.Code == catalog.ErrNotOffered {
	// mostrar «esa combinación no se vende»
}
```

`errors.As` busca en la cadena de errores (los que se envolvieron con `%w`) uno del tipo de `perr` y, si lo encuentra,
lo deja ahí. Se le pasa `&perr` (un puntero al puntero) porque tiene que escribir en esa variable. Comparar con
`err.(*catalog.Error)` (conversión de tipo directa) también funciona si el error llega sin envolver, pero falla en
cuanto alguien le agrega contexto con `fmt.Errorf("…: %w", err)`; `errors.As` no.

## Pruebas de tabla que leen archivos JSON

`TestSharedPricingCases` no escribe los casos en Go: los lee de `contracts/examples/pricing/`, los mismos que corre la
calculadora de referencia en JavaScript. Para leer JSON se describe su forma con un struct y **etiquetas**:

```go
type jsonCase struct {
	ID    string `json:"id"`
	Input struct {
		Product  string       `json:"product"`
		Variant  *string      `json:"variant"`  // puntero: nil si la llave no viene
		Quantity *json.Number `json:"quantity"` // el número tal cual, para detectar «1.5»
	} `json:"input"`
	Expected json.RawMessage `json:"expected"` // se lee después, según el tipo de caso
}
```

- La etiqueta `` `json:"product"` `` le dice a `encoding/json` qué llave del JSON va en ese campo.
- Un **puntero** (`*string`) distingue «la llave no viene» (nil) de «viene vacía» (`""`).
- `json.RawMessage` guarda ese pedazo del JSON sin leerlo, para leerlo después con la forma que toque (un precio, una
  lista de opciones ofrecidas o un error).
- `json.Number` guarda un número como texto: así la prueba ve si la cantidad era «1.5» y no un entero.

Cada caso se vuelve una **subprueba** con `t.Run(nombre, func(t *testing.T) { … })`. Si falla uno, el reporte dice cuál
(`TestSharedPricingCases/el-machin/aguachile/mariposa-octopus-alone-not-offered`) y los demás siguen corriendo. Para
correr solo uno: `go test -run 'TestSharedPricingCases/el-machin/aguachile' ./backend/internal/catalog`.

Las pruebas **con nombre** (`TestMixedSeafoodUsesMixtoPrice`) se escriben además de los casos JSON: el nombre dice la
regla de negocio que demuestran, y sirven como documentación de esa regla.

## Recursión con una función anónima

Para recorrer todas las combinaciones de un producto, `walk` se llama a sí misma, un grupo por nivel:

```go
var walk func(i int) (bool, error)
walk = func(i int) (bool, error) {
	if i == len(groups) {
		return precioExacto(selection), nil // llegó al final: una combinación completa
	}
	for _, opcion := range choices[i] {
		selection[groups[i].ID] = opcion
		if ok, err := walk(i + 1); err != nil || ok {
			return ok, err
		}
	}
	return false, nil
}
```

Una función anónima no tiene nombre para llamarse a sí misma, así que primero se **declara** la variable (`var walk
func(...)`) y después se le asigna la función, que ya puede usar `walk` adentro. Al ser un cierre, también usa
`selection` y `choices` de la función de afuera sin pasarlos como argumentos.

Un límite (`MaxCombinations`) evita que un grupo enorme deje al servidor calculando: se cuenta con un puntero (`budget
*int`) para que todas las llamadas descuenten del mismo número, y la generación de combinaciones también se detiene al
llegar al límite.
