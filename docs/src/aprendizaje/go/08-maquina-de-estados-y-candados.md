# Una máquina de estados como datos, y el candado de una fila

La sesión 1.5.2 hizo que un pedido avance: confirmarlo, prepararlo, entregarlo, cobrarlo o cancelarlo. Son 17 acciones, cada una con sus
reglas. Este capítulo explica cómo se escribieron (`backend/internal/ordering/transitions.go`) y cómo se guardan sin que dos personas se
pisen (`backend/internal/store/order_progress.go`). Supone el capítulo 01 (transacciones) y el 06 (structs con campos función).

## Reglas como datos

En lugar de un `if` en cada acción, las reglas son una lista:

```go
var transitions = []transition{
	{action: ActionConfirm, order: Received, when: feePending, refuse: ErrDeliveryFeePending},
	{action: ActionConfirm, order: Received, do: (*Change).confirm},
	{action: ActionMarkReady, order: Open, kitchen: []KitchenStatus{KitchenPreparing}, do: (*Change).markReady},
	// …
}
```

Se lee de arriba abajo y **vale el primer renglón que coincide**: confirmar un pedido sin costo de envío se rechaza; con costo, se hace. Lo que
no aparece no se permite.

La ventaja es que **una lista se puede recorrer**. Con la misma se responden tres preguntas:

| Pregunta | Quién la hace |
|---|---|
| ¿Se puede hacer esto ahora? | `Progress.Apply`, al recibir la acción |
| ¿Qué botones le tocan a esta persona? | `Progress.Available`, para el panel |
| ¿Hay algún estado con una acción de más o de menos? | `TestEveryStateAllowsExactlyItsActions` |

### El campo que falta vale su cero

Un campo que no se escribe toma el valor cero de su tipo: `nil` para un slice o una función. Aquí se le da un significado: `kitchen: nil` es
«cualquier estado de cocina» y `when: nil`, «sin condición». Por eso `matches` pregunta antes de usarlos:

```go
(t.when == nil || t.when(p))
```

`||` se detiene en cuanto sabe la respuesta: si `t.when` es `nil`, ya no la llama. Llamar a una función `nil` detiene el programa con un
`panic`.

### `(*Change).confirm`: un método guardado como función

`do` es de tipo `func(*Change)`. `(*Change).confirm` es el método `confirm` visto como una función normal, que recibe el `*Change` como primer
argumento. No lo llama: lo guarda. Se llama después, con `t.do(&ch)`.

## Copiar un struct no copia todo

`Apply` no cambia el pedido que recibe: trabaja en una copia, porque la bitácora necesita el antes y el después. Asignar un struct copia sus
campos, pero **si un campo es un slice o un puntero, la copia apunta a lo mismo**:

```go
ch := Change{Command: c, Before: p, After: p}
ch.After.Payments = slices.Clone(p.Payments) // Otro arreglo.
if p.Delivery != nil {
	ch.After.Delivery = new(*p.Delivery) // Otra entrega, con los mismos valores.
}
```

Sin esas líneas, cambiar `After.Payments[0]` cambiaría también `Before.Payments[0]`, y la bitácora diría que no pasó nada. Un `string`, un
número o una hora no tienen ese problema: se copian completos.

`new(valor)` (Go 1.26) crea un puntero a una copia de ese valor.

### `append` también puede compartir

```go
delivery: append(slices.Clone(notOut), DeliveryDelivered)
```

`append` escribe en el mismo arreglo si le queda lugar. Dos `append` sobre el mismo slice pueden escribir en el mismo sitio, y el segundo
borra lo del primero. Con `slices.Clone` cada quien tiene el suyo.

## Cambiar un elemento: por su posición

```go
for _, pay := range payments { pay.Status = PaymentCancelled } // No cambia nada: `pay` es una copia.
payments[i].Status = PaymentCancelled                         // Cambia el del slice.
```

Por eso `pendingTransfer` devuelve la **posición** del pago y no el pago, y `transitionFor` devuelve `&transitions[i]`.

## Comparar dos `any`

La bitácora guarda solo lo que cambió, y para saberlo compara valores de cualquier tipo:

```go
if before[key] == after[key] {
```

Dos `any` son iguales si guardan **el mismo tipo y el mismo valor**: `int64(1)` y `int(1)` no lo son. Y si guardan algo que no se puede comparar,
como un slice, el programa se detiene. Por eso en ese mapa solo hay textos, números y verdadero o falso, y las horas van como texto.

## El candado de una fila: `FOR UPDATE`

Mario y Lupe tocan «Confirmar» al mismo tiempo. Si los dos leen «recibido» y después los dos guardan, el pedido se confirma dos veces. Leer
dentro de una transacción no basta: en PostgreSQL, con el nivel de fábrica (*read committed*), una lectura normal no espera a nadie.

```sql
SELECT id FROM orders WHERE company_id = $1 AND branch_id = $2 AND id = $3 FOR UPDATE;
```

`FOR UPDATE` lee la fila **y la aparta** hasta que la transacción termina. Quien pide el mismo candado espera ahí:

```mermaid
sequenceDiagram
    participant M as Mario
    participant P as PostgreSQL
    participant L as Lupe
    M->>P: SELECT … FOR UPDATE
    P-->>M: el candado es suyo
    L->>P: SELECT … FOR UPDATE
    Note over L,P: Lupe espera
    M->>P: lee «recibido», guarda «abierta», COMMIT
    P-->>L: el candado es suyo
    L->>P: lee el pedido
    P-->>L: «abierta»
    Note over L: ErrInvalidTransition: «ya lo atendió otra persona»
```

Tres cuidados:

- **Primero el candado y después leer.** Al revés, se decidiría con datos viejos. Por eso `ApplyToOrder` empieza con `LockOrder`.
- **Todos lo piden.** El candado solo detiene a quien también lo pide o a quien escribe esa fila; una lectura normal pasa.
- **Poco tiempo.** Mientras dura, los demás esperan: dentro no se llama a ningún servicio de fuera.

`TestOnlyOneOfManyPeopleConfirms` lanza 12 goroutines contra el mismo pedido y comprueba que una lo logra y que queda un solo renglón en la
bitácora.

## Probar todos los estados, no algunos

`walk` empieza en un pedido recién llegado, prueba las 17 acciones, y con cada estado nuevo que aparece hace lo mismo hasta que ya no sale
ninguno. En cada uno compara lo que permite la tabla con **otra lista escrita a mano**:

```go
"open ready out": "change_promised_time deliver fail_delivery",
```

La lista es aparte a propósito. Si la prueba leyera `transitions`, cualquier error de la tabla también estaría en lo que se espera.

## Para practicar

1. En `transitions`, cambia de lugar los dos primeros renglones y corre `go test ./backend/internal/ordering`. ¿Qué prueba falla y por qué?
2. Quita `slices.Clone` de `Apply` y vuelve a correrlas. Regresa los dos cambios al terminar.
3. ¿Qué renglón habría que agregar para permitir «regresar a pendiente» desde «en preparación»? ¿Qué más tendría que cambiar?
