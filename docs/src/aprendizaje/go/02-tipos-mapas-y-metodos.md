# Tipos propios, mapas y métodos: el paquete `identity`

Este capítulo explica las piezas de Go que aparecen en `backend/internal/identity/` (sesión 1.1.2). Supone el
[capítulo 01](01-pgx-transacciones-context.md).

## Un tipo propio basado en `string`

```go
type Role string

const (
	RoleAdmin   Role = "ADM"
	RoleCashier Role = "CAJ"
	// ...
)
```

`Role` guarda un texto, pero para el compilador **no es** un `string`: una función que pide un `Role` no acepta un
`string` cualquiera sin una conversión escrita a propósito (`Role("CAJ")`). Así es más difícil pasar por error el
nombre de una persona donde iba un rol.

Las constantes con tipo (`RoleAdmin Role = "ADM"`) son los valores conocidos. Go no tiene una lista cerrada de valores
(un «enum») que impida escribir `Role("XYZ")`; por eso existe `ParseRole`, que convierte un texto de afuera (de la base,
de la API) y devuelve un error si no es uno de los seis. La base de datos tiene su propia barrera, el `CHECK` de
`membership_roles.role`, y la prueba `TestRolesMatchDatabaseCheck` vigila que las dos listas sean iguales.

## Un slice que no cambia

```go
var AllRoles = []Role{RoleAdmin, RoleCashier, RoleWaiter, RoleCook, RoleBartender, RoleCourier}
```

Go no tiene slices constantes, así que `AllRoles` es una variable de paquete. Nada impide modificarla; la convención
(y su comentario) dicen que nadie lo hace. Un slice es una vista de una lista con largo variable; `range` la recorre:

```go
for _, r := range AllRoles { // _ descarta el índice; r es cada elemento
	if string(r) == s {
		return r, nil
	}
}
```

## Mapas: encontrar por llave

`Access` guarda las asignaciones activas por sucursal en un **mapa**:

```go
type Access struct {
	byBranch map[uuid.UUID]Membership
}
```

Un `map[K]V` relaciona llaves de tipo `K` con valores de tipo `V` y encuentra una llave sin recorrer todo. Lo
importante:

- **Se crea con `make`** (`make(map[uuid.UUID]Membership, n)`); un mapa sin crear (`nil`) se puede leer, pero escribir
  en él hace `panic`.
- **Leer devuelve dos valores**: el elemento y si la llave existía.

  ```go
  m, ok := a.byBranch[branchID]
  if !ok {
  	return false // esa persona no trabaja en esa sucursal
  }
  ```

  Si la llave no existe, `m` es el «valor cero» de `Membership` (todos sus campos vacíos) y `ok` es `false`. Revisar
  `ok` distingue «no existe» de «existe y está vacío».
- **El orden de recorrido no está definido.** `for k, v := range mapa` da los elementos en un orden que Go cambia a
  propósito entre una vez y otra. Por eso `Branches` dice que su orden no está garantizado, y la prueba ordena las dos
  listas antes de compararlas (`slices.SortFunc(got, uuid.UUID.Compare)`).

`uuid.UUID` sirve como llave porque es comparable (es un arreglo de 16 bytes); los slices, por ejemplo, no pueden ser
llave.

## Métodos con receptor de valor

```go
func (a Access) HasRole(branchID uuid.UUID, role Role) bool
```

`(a Access)` es el **receptor**: `HasRole` es un método de `Access` y se llama como `access.HasRole(...)`. El receptor
es una copia del valor (no un puntero, `*Access`). Aquí basta porque los métodos solo leen. Copiar un `Access` es
barato: dentro solo tiene un mapa, y un mapa se copia como una referencia al mismo contenido, no como una copia de sus
elementos.

## Un campo sin exportar para proteger una regla

`byBranch` empieza con minúscula, así que desde fuera del paquete nadie puede llenarlo a mano. La única forma de armar un
`Access` útil es `NewAccess`, que **descarta las asignaciones archivadas**. Así se cumple la regla de CU-023 «dar de baja
le quita la entrada» sin que cada pantalla tenga que acordarse. Un `Access{}` vacío no permite nada: es la falla cerrada
del mismo modo que RLS en la base.

## Una función como valor: `uuid.UUID.Compare`

```go
slices.SortFunc(got, uuid.UUID.Compare)
```

`uuid.UUID.Compare` es una **expresión de método**: convierte el método `Compare` en una función normal que recibe el
receptor como primer argumento, `func(u, v uuid.UUID) int`, justo lo que pide `slices.SortFunc` para saber el orden.
