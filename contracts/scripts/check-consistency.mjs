// check-consistency.mjs — comprueba que los contratos y la documentación dicen lo mismo.
//
// Uso:   node scripts/check-consistency.mjs        (dentro de `pnpm --filter @umami/contracts test`)
// Sale:  0 si todo coincide; 1 si algo no.
//
// Qué comprueba (cada cosa tiene UNA fuente de verdad y el contrato la repite; si divergen, esto falla):
// 1. **Eventos:** cada evento de `docs/src/conceptos/estados.md` (`order.confirmed`, `item.ready`…) está en el
//    `type` de su mensaje de `asyncapi.yaml`, y el contrato no tiene eventos que `estados.md` no tenga.
// 2. **Estados:** las listas de estados de `openapi.yaml` (`OrderStatus`…) son las de la tabla «Estados como columnas»
//    de `docs/src/conceptos/modelo-de-datos.md`; lo mismo para `channel` y `service_mode` de `orders`.
// 3. **Errores:** todo `error.code` de los casos de `examples/pricing/` existe en `ErrorCode` de `openapi.yaml`.
// 4. **Problemas del menú:** `MenuProblemCode` de `openapi.yaml` tiene exactamente los códigos de `catalog.Validate`
//    (`backend/internal/catalog/validate.go`, las constantes `ProblemCode`; sesión 1.3.1). Se leen del código de Go
//    con una expresión regular: no hace falta compilarlo.
// 5. **Canales:** quién puede entrar a cada canal de sucursal (`x-subscribers` de `asyncapi.yaml`) es lo mismo que revisa
//    Go (`fixtures/channels.json`, que guarda una prueba de `internal/realtime`; sesión 1.5.1).
//
// Por qué así: la documentación manda en el diseño y el contrato manda en el código; sin esta prueba, uno se desactualiza
// sin que nadie lo note. No usa el analizador de AsyncAPI: lee los YAML tal cual con la librería `yaml`.

import { readFileSync, readdirSync, statSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { parse } from 'yaml';

// Rutas relativas a este archivo: `contracts/` y la carpeta de documentación del repositorio.
const contracts = fileURLToPath(new URL('..', import.meta.url));
const docs = fileURLToPath(new URL('../../docs/src/conceptos/', import.meta.url));

const read = (path) => readFileSync(path, 'utf8');
const openapi = parse(read(`${contracts}openapi.yaml`));
const asyncapi = parse(read(`${contracts}asyncapi.yaml`));
const estados = read(`${docs}estados.md`);
const modelo = read(`${docs}modelo-de-datos.md`);

const failures = [];
/** Compara dos listas como conjuntos y anota qué falta de cada lado. */
function sameSet(name, expected, actual) {
  const missing = expected.filter((x) => !actual.includes(x));
  const extra = actual.filter((x) => !expected.includes(x));
  if (missing.length) failures.push(`${name}: faltan en el contrato → ${missing.join(', ')}`);
  if (extra.length) failures.push(`${name}: sobran en el contrato → ${extra.join(', ')}`);
}

// ---------- 1. Eventos ----------

const aggregates = ['order', 'item', 'ticket', 'check', 'payment', 'delivery', 'shift', 'approval'];
// Cada evento aparece en estados.md entre comillas invertidas: `order.confirmed`. El `.` y el guion bajo son parte del nombre.
const eventPattern = new RegExp(`\`((?:${aggregates.join('|')})\\.[a-z_]+)\``, 'g');
const documented = [...new Set([...estados.matchAll(eventPattern)].map((m) => m[1]))].sort();

// Los `type` del contrato: cada esquema `OrderEvent`, `ItemEvent`… es `allOf: [sobre, { properties: { type: { enum } } }]`.
const schemas = asyncapi.components.schemas;
const contracted = aggregates.flatMap((a) => {
  const name = `${a[0].toUpperCase()}${a.slice(1)}Event`;
  const types = schemas[name]?.allOf?.[1]?.properties?.type?.enum;
  if (!types) failures.push(`asyncapi.yaml no tiene el esquema ${name} con su enum de eventos`);
  return types ?? [];
});
sameSet('Eventos (estados.md ↔ asyncapi.yaml)', documented, contracted.sort());

// ---------- 5. Quién entra a cada canal ----------

const goChannels = JSON.parse(read(`${contracts}fixtures/channels.json`));
const contractChannels = {};
for (const operation of Object.values(asyncapi.operations)) {
  const name = operation.channel.$ref.split('/').at(-1); // «#/channels/orders» → «orders»
  // Solo los de una sucursal: el de una persona y el de un cliente no dependen de un rol.
  if (operation['x-subscribers'] && asyncapi.channels[name].address.startsWith('branch.')) {
    contractChannels[name] = operation['x-subscribers'].map((who) =>
      who === 'permiso «Atender pedidos»' ? 'can_take_orders' : who,
    );
  }
}
sameSet('Canales (Go ↔ asyncapi.yaml)', Object.keys(goChannels), Object.keys(contractChannels));
for (const [name, who] of Object.entries(goChannels))
  sameSet(`Quién entra al canal ${name} (Go ↔ asyncapi.yaml)`, who, contractChannels[name] ?? []);

// ---------- 2. Estados y catálogos ----------

/** La tabla «Estados como columnas» de modelo-de-datos.md: { «Orden»: ['received', …], … }. */
function statusTable() {
  const rows = {};
  for (const line of modelo.split('\n')) {
    // | Orden | `orders.status` | `received`, `open`, … |
    const m = line.match(/^\| ([^|]+) \| `[a-z_]+\.status` \| (.+) \|$/);
    if (m) rows[m[1].trim()] = [...m[2].matchAll(/`([a-z_]+)`/g)].map((x) => x[1]);
  }
  return rows;
}
const table = statusTable();
const statusMap = {
  Orden: 'OrderStatus',
  Artículo: 'OrderItemStatus',
  Comanda: 'TicketStatus',
  Cuenta: 'CheckStatus',
  Pago: 'PaymentStatus',
  Entrega: 'DeliveryStatus',
  Turno: 'ShiftStatus',
  Autorización: 'ApprovalStatus',
};
for (const [label, schema] of Object.entries(statusMap)) {
  if (!table[label]) {
    failures.push(`modelo-de-datos.md no tiene la fila «${label}» en «Estados como columnas»`);
    continue;
  }
  sameSet(
    `${schema} (modelo-de-datos.md ↔ openapi.yaml)`,
    table[label],
    openapi.components.schemas[schema].enum,
  );
}

/** Los valores de un `CHECK (a|b|c)` de la fila de `orders` cuyo campo es `field`. Las barras van escapadas en la tabla. */
function checkValues(field) {
  const line = modelo.split('\n').find((l) => l.startsWith(`| \`${field}\` |`));
  const check = line?.match(/CHECK \(([^)]+)\)/)?.[1];
  return check ? check.split('\\|') : [];
}
sameSet(
  'Channel (modelo-de-datos.md ↔ openapi.yaml)',
  checkValues('channel'),
  openapi.components.schemas.Channel.enum,
);
sameSet(
  'ServiceMode (modelo-de-datos.md ↔ openapi.yaml)',
  checkValues('service_mode'),
  openapi.components.schemas.ServiceMode.enum,
);

// ---------- 3. Códigos de error de los casos de precio ----------

const errorCodes = openapi.components.schemas.ErrorCode.enum;
const pricingDir = `${contracts}examples/pricing/`;
let usedCodes = 0;
for (const entry of readdirSync(pricingDir)) {
  // Los casos están en la raíz (impuestos) y en una carpeta por negocio.
  const folder = statSync(`${pricingDir}${entry}`).isDirectory() ? `${pricingDir}${entry}/` : null;
  const files = folder
    ? readdirSync(folder).map((f) => `${folder}${f}`)
    : [`${pricingDir}${entry}`];
  for (const file of files.filter((f) => f.endsWith('.json') && !f.endsWith('catalog.json'))) {
    for (const c of JSON.parse(read(file)).cases ?? []) {
      const code = c.expected?.error?.code;
      if (!code) continue;
      usedCodes += 1;
      if (!errorCodes.includes(code))
        failures.push(`${file} · ${c.id}: el código ${code} no está en ErrorCode de openapi.yaml`);
    }
  }
}

// ---------- 4. Códigos de los problemas del menú ----------

const validateGo = read(
  fileURLToPath(new URL('../../backend/internal/catalog/validate.go', import.meta.url)),
);
// Problem… ProblemCode = "AMBIGUOUS_RULES"
const goProblems = [
  ...validateGo.matchAll(/\bProblem[A-Za-z]+\s+ProblemCode\s*=\s*"([A-Z_]+)"/g),
].map((m) => m[1]);
if (goProblems.length === 0)
  failures.push('No se encontraron las constantes ProblemCode en validate.go');
sameSet(
  'MenuProblemCode (catalog/validate.go ↔ openapi.yaml)',
  goProblems.sort(),
  [...openapi.components.schemas.MenuProblemCode.enum].sort(),
);

// ---------- Reporte ----------

if (failures.length > 0) {
  console.error('Los contratos y la documentación no coinciden:');
  for (const f of failures) console.error(`  - ${f}`);
  process.exit(1);
}
console.log(
  `Contratos y documentación coinciden: ${documented.length} eventos, ${Object.keys(statusMap).length} estados, ` +
    `canal y modalidad, ${usedCodes} errores de los casos de precio y ${goProblems.length} problemas del menú.`,
);
