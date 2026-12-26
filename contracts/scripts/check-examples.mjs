// check-examples.mjs — comprueba que los ejemplos de asyncapi.yaml cumplen su propio esquema.
//
// Uso:   node scripts/check-examples.mjs        (dentro de `pnpm --filter @umami/contracts test`)
// Sale:  0 si todos los ejemplos válidos pasan y todos los inválidos son rechazados; 1 si no.
//
// Cómo funciona:
// 1. El analizador oficial de AsyncAPI resuelve el contrato (incluidas las referencias a openapi.yaml) y da el esquema
//    JSON de cada mensaje, con el `allOf` del sobre y el `type`/`data` de cada entidad ya unidos.
// 2. Ajv (el validador de JSON Schema) comprueba cada ejemplo del contrato contra el esquema de su mensaje.
// 3. Después comprueba que el validador SÍ rechaza eventos mal formados (casos inválidos de abajo): un validador que
//    deja pasar todo también «pasaría» los ejemplos, así que esto prueba que la prueba sirve.
//
// Por qué así: un ejemplo que no cumple su esquema es documentación falsa, y Go y TypeScript van a copiar estos eventos
// en sus pruebas (sesión 1.5). Los ejemplos del contrato REST ya los valida Redocly en `pnpm lint`.

import { readFileSync } from 'node:fs';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { Parser } from '@asyncapi/parser';
import Ajv2020 from 'ajv/dist/2020.js'; // JSON Schema 2020-12, el que usan OpenAPI 3.1 y AsyncAPI 3.1
import addFormats from 'ajv-formats'; // `uuid`, `date-time`, `uri-reference`…

const file = fileURLToPath(new URL('../asyncapi.yaml', import.meta.url));
const { document } = await new Parser().parse(readFileSync(file, 'utf8'), {
  source: pathToFileURL(file).href,
});
if (!document) {
  console.error('asyncapi.yaml no se pudo analizar: corre `pnpm --filter @umami/contracts lint`.');
  process.exit(1);
}

// `strict: false`: el analizador agrega marcas propias (`x-parser-schema-id`) a los esquemas y el modo estricto de Ajv
// las rechazaría por desconocidas.
const ajv = new Ajv2020({ strict: false, allErrors: true });
addFormats(ajv);

const messages = document.allMessages().all();
/** El esquema JSON (ya resuelto) del mensaje con ese nombre (`order_event`…). */
const schemaOf = (name) => {
  const message = messages.find((m) => m.name() === name);
  if (!message) throw new Error(`No hay un mensaje llamado ${name} en asyncapi.yaml`);
  return message.payload().json();
};

const failures = [];
let valid = 0;
for (const message of messages) {
  const validate = ajv.compile(message.payload().json());
  for (const example of message.examples()) {
    valid += 1;
    if (!validate(example.payload())) {
      failures.push(`${message.name()} · ${example.name()}: ${ajv.errorsText(validate.errors)}`);
    }
  }
}
if (valid === 0) failures.push('No hay ejemplos en los mensajes de asyncapi.yaml');

// ---------- Mensajes reales: los que mandó el servidor en las pruebas de Go ----------

// realtime-messages.json trae un mensaje de cada tipo de conexión (sesión 1.5.1) y order-events.json, un evento de cada tipo que ya
// se escribe, de recorrer todas las acciones de un pedido (1.5.2).
let realCount = 0;
for (const file of ['realtime-messages.json', 'order-events.json']) {
  const real = JSON.parse(readFileSync(new URL(`../fixtures/${file}`, import.meta.url), 'utf8'));
  for (const { message, payload } of real) {
    realCount += 1;
    const validate = ajv.compile(schemaOf(message));
    if (!validate(payload))
      failures.push(`${file}, ${payload.type ?? message}: ${ajv.errorsText(validate.errors)}`);
  }
  if (real.length === 0) failures.push(`No hay mensajes reales en fixtures/${file}`);
}

// ---------- Casos inválidos: el validador tiene que rechazarlos ----------

const id = '019350a4-8f00-7c11-a2b3-5d6e7f809a1b';
const order = '019350a4-9000-7000-8000-000000000001';
const base = {
  id,
  seq: 42,
  branch_id: '019350a4-6c1e-7b3a-9d2f-4e8a1c5b7f60',
  occurred_at: '2026-11-28T19:40:00Z',
  actor_id: null,
  version: 1,
};
const invalid = [
  [
    'order_event',
    'estado que no existe',
    {
      ...base,
      type: 'order.confirmed',
      aggregate_type: 'order',
      aggregate_id: order,
      data: { order_id: order, status: 'confirmed' },
    },
  ],
  [
    'order_event',
    'evento de otra entidad',
    {
      ...base,
      type: 'item.ready',
      aggregate_type: 'order',
      aggregate_id: order,
      data: { order_id: order, status: 'open' },
    },
  ],
  [
    'order_event',
    'entidad que no corresponde al tipo',
    {
      ...base,
      type: 'order.confirmed',
      aggregate_type: 'item',
      aggregate_id: order,
      data: { order_id: order, status: 'open' },
    },
  ],
  [
    'order_event',
    'falta la secuencia',
    {
      ...base,
      seq: undefined,
      type: 'order.confirmed',
      aggregate_type: 'order',
      aggregate_id: order,
      data: { order_id: order, status: 'open' },
    },
  ],
  [
    'order_event',
    'id que no es UUIDv7',
    {
      ...base,
      id: '550e8400-e29b-41d4-a716-446655440000',
      type: 'order.confirmed',
      aggregate_type: 'order',
      aggregate_id: order,
      data: { order_id: order, status: 'open' },
    },
  ],
  [
    'payment_event',
    'importe con decimales',
    {
      ...base,
      type: 'payment.confirmed',
      aggregate_type: 'payment',
      aggregate_id: order,
      data: {
        payment_id: order,
        check_id: order,
        order_id: order,
        status: 'confirmed',
        kind: 'sale',
        amount_cents: 415.5,
      },
    },
  ],
  [
    'payment_event',
    'campo que no existe',
    {
      ...base,
      type: 'payment.confirmed',
      aggregate_type: 'payment',
      aggregate_id: order,
      data: {
        payment_id: order,
        check_id: order,
        order_id: order,
        status: 'confirmed',
        kind: 'sale',
        amount: 415,
      },
    },
  ],
  [
    'order_event',
    'campo desconocido en el sobre (error de ortografía)',
    {
      ...base,
      ocurred_at: base.occurred_at,
      type: 'order.confirmed',
      aggregate_type: 'order',
      aggregate_id: order,
      data: { order_id: order, status: 'open' },
    },
  ],
  [
    'tracking_event',
    'el seguimiento no expone ids internos',
    {
      id,
      type: 'tracking.updated',
      version: 1,
      occurred_at: base.occurred_at,
      data: { status: 'on_the_way', revision: 5, order_id: order },
    },
  ],
  [
    'tracking_event',
    'el cliente no ve la secuencia de la empresa (ADR-0034)',
    {
      id,
      type: 'tracking.updated',
      seq: 1840,
      version: 1,
      occurred_at: base.occurred_at,
      data: { status: 'on_the_way', revision: 5 },
    },
  ],
  ['subscribe', 'no hay a dónde suscribirse', { type: 'subscribe', channels: [], since_seq: 5 }],
  [
    'heartbeat',
    'el latido siempre dice hasta dónde va, aunque sea null',
    { type: 'heartbeat', server_time: base.occurred_at },
  ],
];
for (const [name, why, event] of invalid) {
  if (ajv.compile(schemaOf(name))(event))
    failures.push(`${name}: el validador dejó pasar un evento inválido (${why})`);
}

if (failures.length > 0) {
  console.error('Los ejemplos de asyncapi.yaml fallan:');
  for (const f of failures) console.error(`  - ${f}`);
  process.exit(1);
}
console.log(
  `Ejemplos de asyncapi.yaml: ${valid} válidos pasan y ${invalid.length} inválidos se rechazan; ${realCount} mensajes reales del servidor cumplen.`,
);
