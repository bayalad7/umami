# ADR-0013: UUIDv7 e idempotencia en toda escritura

- **Estado:** Aceptado — sesión 0.1.1
- **Fecha:** 2026-11-27

## Contexto

Las tablets pierden señal; un mesero toca «Enviar a cocina» dos veces; un webhook de Rappi llega repetido; en el
futuro la caja operará sin conexión y sincronizará después. Con ids autoincrementales asignados por el servidor, un
reintento crea duplicados y el cliente no puede crear nada sin servidor. el-machin ya resolvía parte con una cola
en `localStorage`.

## Decisión

- Llaves primarias **UUIDv7** (ordenadas por tiempo, buenas para índices). El cliente puede generarlas.
  En Go con el paquete `uuid` de la librería estándar (`uuid.NewV7()`, nuevo en Go 1.27: sin dependencia); en
  PostgreSQL con `uuidv7()` (desde la 18) como valor por omisión; en TypeScript se elige la librería en la sesión 1.3.3.
- Toda petición que escribe acepta el encabezado `Idempotency-Key`; repetirla devuelve la misma respuesta.
- Folios legibles para personas (`MACH-20261127-003`, número de mesa, número de comanda) son **aparte** del id,
  únicos por sucursal y día.
- Webhooks externos se guardan con su id de origen y se procesan una sola vez.

## Alternativas consideradas

| Opción | A favor | En contra |
|---|---|---|
| **UUIDv7 + idempotencia (elegida)** | Reintentos seguros; base para sin conexión | Ids largos (se muestran folios) |
| Autoincremental (anterior) | Corto | Duplicados en reintentos; imposible crear sin servidor |
| ULID | Parecido a UUIDv7 | No es tipo nativo de PostgreSQL |

## Consecuencias

- **Positivas:** el sistema tolera redes malas desde el día uno.
- **Negativas:** guardar llaves de idempotencia (tabla con caducidad).
- **Revertir:** no aplica; es base del diseño.

## Cómo quedó en la sesión 1.3.2

- **Tabla `idempotency_keys`** (migración `00011`, RLS por empresa): la llave es de una **persona** en una empresa
  (`PK (company_id, user_id, key)`) y guarda la huella SHA-256 del método, la ruta y el cuerpo, y la respuesta final
  (código, `Content-Type`, `ETag` y cuerpo). Caduca a las 24 horas.
- **Middleware `idempotent`** en `httpapi`, solo en las rutas marcadas `Idempotent` en `routeTable` (las escrituras que
  declaran `Idempotency-Key` en el contrato; `check-routes.mjs` comprueba que coincidan). Va dentro de la sesión, la
  empresa y el permiso. Las reglas (repetir, en curso, otra petición) viven en el paquete `internal/idempotency`.
- **La API nunca borra llaves:** una respuesta 5xx deja la llave `failed` y el reintento la vuelve a tomar
  (`INSERT … ON CONFLICT DO UPDATE`), igual que una caducada o una abandonada. Borrar las viejas queda para el trabajo
  diario de River (P-068).
- **Un `403` tampoco gasta la llave** (desde la 1.5.2, [ADR-0035 §5](0035-estados-del-pedido-pagos-y-bitacora.md)): la petición no hizo nada, y se
  repite igual, con la misma llave, cuando ya trae la autorización del administrador.
- **Limitación aceptada (decisión de Benjamín):** la llave se guarda en una transacción aparte de la acción. Si el
  servidor se cae entre las dos, la llave queda «en curso»: durante 60 segundos el reintento recibe `409` con
  `Retry-After`, y después la acción vuelve a correr. Meterla en la transacción de cada acción complicaría todos los
  handlers.
- **El alta de personal con PIN sigue sin llave** (cierra P-046): su cuerpo lleva un PIN de 4 a 6 dígitos y la huella
  de un cuerpo así se adivina probando todos los PIN. La pantalla desactiva el botón mientras espera.

## Cómo quedó en la sesión 1.3.3 (TypeScript)

- **UUIDv7 en TypeScript con `uuid` 14.0.3 (P-011):** los navegadores solo traen `crypto.randomUUID()`, que da la
  versión 4 (al azar, sin orden); `uuid` no tiene dependencias y su `v7()` empieza con la hora, como los ids del
  servidor. Se usa en `@umami/api-client` (`newId()`). La alternativa era escribirlo a mano con
  `crypto.getRandomValues`: se descartó por ser código de seguridad que ya está probado afuera.
- **La llave de idempotencia va explícita en cada escritura** (`withIdempotencyKey(key)`): el contrato la declara
  obligatoria y los tipos generados la exigen. La pantalla guarda la llave mientras la acción no termina y la vuelve a
  mandar si reintenta; una llave nueva escondida en el cliente haría que el reintento repitiera la acción.
