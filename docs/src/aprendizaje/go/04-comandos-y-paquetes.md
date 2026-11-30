# Comandos, argumentos y ciclos de importación: la semilla

Este capítulo explica las piezas de Go que aparecen en `backend/cmd/seed` y en `internal/catalog/catalogfile` (sesión
1.1.4). Supone los capítulos anteriores.

## Un comando con argumentos: `flag`

`go run ./backend/cmd/seed --catalog ruta --company "Mariscos El Machín"` lee sus argumentos con el paquete `flag`:

```go
fs := flag.NewFlagSet("seed", flag.ContinueOnError)
fs.StringVar(&o.catalog, "catalog", "", "ruta del catalog.json a cargar (obligatorio)")
fs.StringVar(&o.branch, "branch", "Matriz", "nombre de la sucursal…")
if err := fs.Parse(args); err != nil {
	return o, err
}
```

- `StringVar(&variable, "nombre", omisión, ayuda)`: el argumento `--nombre valor` se guarda en `variable`; si no
  viene, queda el valor por omisión. `--help` imprime la ayuda de cada uno.
- `flag.NewFlagSet` crea un lector propio. El paquete también tiene uno global (`flag.String`, `flag.Parse`), pero ese
  no se puede usar dos veces en una prueba; con uno propio, `run(args, …)` se prueba con cualquier lista de argumentos.
- `flag.ContinueOnError` hace que un argumento mal escrito devuelva un error en lugar de terminar el programa.

Como en `cmd/migrate`, `main` solo llama a `run` y decide cómo salir; `run` recibe los argumentos, la función que lee
variables de entorno y un `io.Writer` donde escribe el reporte. En las pruebas se le pasa `io.Discard`, que tira lo que
recibe.

## Leer una hora: `time.Parse` con una fecha de ejemplo

```go
start, err := time.Parse("15:04", "05:00")
```

En Go el formato de una fecha **no** se escribe con letras (`HH:mm`), sino con una fecha de ejemplo fija: **el 2 de
enero de 2006 a las 15:04:05** (Mon Jan 2 15:04:05 MST 2006). «15» quiere decir «la hora en formato de 24 horas» y «04»,
«los minutos». Para leer una fecha completa sería `"2006-01-02"`.

## Paquetes dentro de paquetes

`internal/catalog/catalogfile` es un paquete aparte, aunque viva dentro de la carpeta de `catalog`. Para Go, cada carpeta
es un paquete distinto; que estén anidadas solo ordena el código. `catalogfile` importa `catalog` como cualquier otro.

## Ciclos de importación y pruebas externas

Go no permite ciclos: si `catalogfile` importa `catalog`, `catalog` no puede importar `catalogfile`. Eso incluye las
**pruebas internas** de `catalog` (los archivos `_test.go` con `package catalog`), que se compilan como parte del
paquete.

La salida son las **pruebas externas**: un archivo `_test.go` con `package catalog_test` (con `_test`) es un paquete
aparte que solo ve lo exportado de `catalog`, igual que cualquier otro paquete, y sí puede importar `catalogfile`. Por
eso, desde la 1.1.4, `examples_test.go`, `rules_test.go` y `validate_test.go` son externas (y escriben `catalog.Quote`,
`catalog.ErrNotOffered`…), mientras `tax_test.go` sigue interna porque usa `formatMicros`, que no está exportada.
