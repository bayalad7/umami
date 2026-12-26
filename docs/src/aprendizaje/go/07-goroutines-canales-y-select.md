# Goroutines, canales y `select`: el tiempo real

La sesión 1.5.1 agregó `backend/internal/realtime`: el servidor que avisa a las pantallas en cuanto algo cambia. Es el primer
código de Umami donde muchas cosas pasan a la vez y tienen que ponerse de acuerdo. Este capítulo explica las piezas de Go que
lo hacen posible. Supone el capítulo 01 (`context`) y el 05 (`sync.Mutex`).

## Una goroutine: una función que corre por su cuenta

`go f()` lanza `f` y sigue de inmediato, sin esperar a que termine:

```go
go hub.Run(ctx) // cmd/api/main.go: escucha los avisos mientras la API atiende peticiones.
```

Una goroutine es barata: empieza con unos pocos kilobytes de memoria y un programa puede tener miles. Por eso cada conexión de
WebSocket puede usar dos, una que lee y otra que escribe.

Lo que hay que saber siempre es **cuándo termina**. Go no detiene una goroutine desde afuera: termina cuando su función
regresa. Una que nunca regresa se queda ocupando memoria hasta que se apague el programa. Antes de escribir `go`, conviene
poder contestar «¿qué la hace terminar?». `hub.Run` termina cuando se cancela su contexto.

## Un canal: pasar algo de una goroutine a otra

Un canal es un tubo con tipo. `ch <- v` manda y `<-ch` recibe:

```go
work: make(chan func()),           // Sin búfer.
wake: make(chan struct{}, 1),      // Con lugar para uno.
out:  make(chan [][]byte, 64),     // Con lugar para 64.
```

- **Sin búfer**, quien manda espera a que alguien reciba, y al revés. Las dos goroutines se encuentran en ese punto.
- **Con búfer**, quien manda solo espera si está lleno, y quien recibe, si está vacío.

`chan struct{}` es un canal que no lleva ningún dato: `struct{}` no ocupa memoria. Se usa cuando lo único que importa es
**que** algo pasó.

## `select`: esperar varias cosas a la vez

Esta es la goroutine que reparte los eventos de una empresa (`feed.run`):

```go
for {
	select {
	case job := <-f.work:
		job()
	case <-f.wake:
		f.pump()
	case <-backup.C:
		f.pump()
	case <-f.ctx.Done():
		return
	}
}
```

`select` se queda esperando hasta que uno de sus casos se pueda hacer, y hace ese. **Si hay varios listos, escoge uno al
azar**: no hay prioridad por estar escrito primero.

Casi todas las goroutines largas de Umami tienen esta forma: un `for`, un `select` y un caso para terminar.

### `default`: intentar sin esperar

Con `default`, `select` no espera: si ningún otro caso está listo, hace ese.

```go
func (f *feed) signal() {
	select {
	case f.wake <- struct{}{}:
	default: // El canal está lleno.
	}
}
```

`wake` tiene lugar para **un** aviso. Si ya hay uno pendiente, otro no agrega nada, porque al atenderlo se leen todos los eventos
que haya. Así mil avisos seguidos se vuelven una o dos lecturas de la base.

`conn.enqueue` usa la misma idea con otro fin: si la fila de una pantalla está llena, en lugar de esperarla cierra su conexión. Una
tablet con mala señal no debe detener los avisos de las demás.

## Confinar: que una sola goroutine toque los datos

Si dos goroutines usan la misma variable a la vez y al menos una la cambia, el programa tiene una **carrera de datos** (*data
race*): el resultado depende de quién llegó primero y puede ser cualquiera. Hay dos formas de evitarla.

**Un candado.** `Hub.mu` protege el mapa de conexiones, como se vio en el capítulo 05. Sirve bien cuando el trabajo es corto: meter
algo en un mapa, sacarlo, recorrerlo.

**Confinar.** El `feed` no tiene candado. Sus conexiones y el último número repartido solo los toca su propia goroutine. Las demás le
mandan **una función** para que ella la ejecute:

```go
func (f *feed) do(job func()) bool {
	done := make(chan struct{})
	select {
	case f.work <- func() { defer close(done); job() }:
		<-done
		return true
	case <-f.ctx.Done():
		return false
	}
}
```

La regla de Go para esto es: *no comuniques compartiendo memoria; comparte memoria comunicando*.

Aquí se escogió por el **orden**. Suscribirse, reenviar lo perdido y repartir lo nuevo son pasos de una sola fila, y nada se
cuela a la mitad. Con un candado habría que recordar no soltarlo entre dos pasos que van juntos.

Tiene una trampa: `do` nunca se llama desde la propia goroutine del `feed`. Esperaría a que ella misma recibiera el
trabajo, y se quedaría así para siempre (un *deadlock*).

## Cerrar un canal: avisarles a todos

Mandar un valor lo recibe **una** goroutine. Cerrar el canal lo notan **todas**: recibir de un canal cerrado no espera, y
devuelve el valor cero. Por eso cerrar sirve para decir «ya terminó»:

- en `do`, `close(done)` avisa que el trabajo se hizo;
- `ctx.Done()` es un canal que se cierra al cancelar el contexto.

Tres reglas:

1. Cerrar dos veces el mismo canal es un `panic`, y mandar a uno cerrado también.
2. Por eso cierra quien manda, no quien recibe, o alguien que garantice que pasa una sola vez.
3. Un canal no necesita cerrarse para que su memoria se libere. Se cierra solo si alguien espera ese aviso.

## `sync.Once`: una sola vez, la pida quien la pida

A una conexión la pueden cerrar varias goroutines casi a la vez: la que lee, porque se fue la app; la que escribe, porque falló; el
`feed`, porque la fila se llenó. `sync.Once` hace que solo cuente la primera:

```go
func (c *conn) close(code websocket.StatusCode, reason string) {
	c.once.Do(func() {
		c.code, c.reason = code, reason
		close(c.closed)
	})
}
```

`code` y `reason` no llevan candado. Go garantiza que lo escrito **antes** de cerrar un canal lo ve quien recibe ese cierre, y
solo se leen después de recibirlo.

## `sync.WaitGroup`: esperar a que todas terminen

Al apagar el servidor hay que despedirse de cada pantalla antes de salir. Un `WaitGroup` cuenta las goroutines vivas:

```go
h.open.Go(f.run) // La lanza y la cuenta; al terminar, la descuenta.
h.open.Add(1)    // Una conexión: h.open.Done() la descuenta.
h.open.Wait()    // Espera a que la cuenta llegue a cero.
```

`Wait` no acepta un límite de tiempo. `Hub.Close` lo resuelve con lo que ya vimos: otra goroutine espera y cierra un canal, y
un `select` escoge entre ese canal y el contexto que vence.

```go
done := make(chan struct{})
go func() { h.open.Wait(); close(done) }()
select {
case <-done:
	return nil
case <-ctx.Done():
	return ctx.Err()
}
```

## `time.Ticker`: hacer algo cada cierto tiempo

`time.NewTicker(25 * time.Second)` trae un canal, `C`, que recibe la hora cada 25 segundos. Por ser un canal, cabe en un `select`
junto a lo demás: así sale el latido. Si la goroutine está ocupada y se le pasan varios, solo encuentra uno: no se acumulan.

`defer beat.Stop()` lo detiene. `Stop` **no** cierra el canal, así que nadie debe quedarse esperando solo en él.

## Contextos que cuelgan de otros

`context.WithCancel(h.ctx)` crea un contexto hijo. Cancelar al padre cancela a sus hijos; cancelar a un hijo no toca al padre:

- cerrar el `Hub` detiene los `feed` de todas las empresas;
- cuando se va la última pantalla de una empresa, `f.stop()` detiene solo el suyo.

Hay un caso al revés. `conn.read` usa `context.Background()` a propósito, porque en `coder/websocket` cancelar el contexto de una
lectura corta la conexión sin despedirse. Para terminar la lectura, se cierra la conexión.

## Cómo se prueba algo así

- **`go test -race`** vigila cada acceso a memoria y avisa si encuentra una carrera. Solo ve las que ocurren en esa corrida, así que
  las pruebas tienen que mover varias goroutines de verdad. `scripts/servicios/probar-go.sh` corre todas así.
- **No se espera con `time.Sleep`** a que algo «ya haya pasado»: en una máquina lenta falla y en una rápida desperdicia tiempo. Las
  pruebas esperan el mensaje que debe llegar, con un límite.
- **Los tiempos son opciones** (`realtime.Options`): las pruebas usan latidos de milisegundos.
- `TestDisconnectedClientRecoversEveryMissedEvent` y `TestTwoHundredClientsOnTwoServersReceiveEverythingInOrder`, en
  `realtime_test.go`, abren conexiones reales contra PostgreSQL: es lo que prueba que nada se pierde ni se desordena.
