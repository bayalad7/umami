// check-responses.mjs — comprueba que las respuestas REALES del backend cumplen contracts/openapi.yaml.
//
// Uso:   node scripts/check-responses.mjs        (dentro de `pnpm --filter @umami/contracts test`)
// Sale:  0 si todas cumplen; 1 si no.
//
// Cómo funciona (decisión de P-046, ADR-0024):
// 1. Las pruebas de Go (`backend/internal/httpapi`) guardan cada respuesta que prueban en `fixtures/responses/*.json`:
//    método, ruta del contrato, código, Content-Type y cuerpo. Go vigila que el archivo no cambie sin querer; si cambia
//    a propósito se regenera con `go test ./internal/httpapi -update`.
// 2. Este script busca en `openapi.yaml` la operación (ruta y método), la respuesta de ese código y el esquema de ese
//    Content-Type, y valida el cuerpo con Ajv (JSON Schema 2020-12, el de OpenAPI 3.1).
// 3. Además revisa que cada `ErrorCode` que declara Go (`backend/internal/httpapi/problem.go`) exista en el contrato.
// 4. Comprueba que el validador SÍ rechaza un cuerpo mal formado: un validador que deja pasar todo también «pasaría».
//
// Por qué así: es la prueba de que el servidor dice lo mismo que el contrato, sin agregar una dependencia a Go
// (kin-openapi u oapi-codegen, con soporte parcial de OpenAPI 3.1). Ajv ya se usa en `check-examples.mjs`.

import { readFileSync, readdirSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { parse } from 'yaml';
import Ajv2020 from 'ajv/dist/2020.js';
import addFormats from 'ajv-formats';

const root = fileURLToPath(new URL('..', import.meta.url));
const openapi = parse(readFileSync(`${root}openapi.yaml`, 'utf8'));
const responsesDir = `${root}fixtures/responses/`;

// El contrato completo se registra como un esquema con id `openapi.json`: así los `$ref: '#/components/...'` de adentro
// se resuelven solos. `strict: false` porque las llaves propias de OpenAPI (`paths`, `info`, `discriminator`…) no son de
// JSON Schema y el modo estricto las rechazaría.
const ajv = new Ajv2020({ strict: false, allErrors: true });
addFormats(ajv);
ajv.addSchema({ ...openapi, $id: 'openapi.json' });

/** Sigue un `$ref` local (`#/components/responses/X`) dentro del contrato. */
function deref(node) {
  if (!node?.$ref) return node;
  return node.$ref
    .replace(/^#\//, '')
    .split('/')
    .reduce((acc, key) => acc[key.replaceAll('~1', '/').replaceAll('~0', '~')], openapi);
}

/** Escapa una llave para un JSON Pointer (RFC 6901): `/` → `~1` y `~` → `~0`. */
const pointerKey = (key) => key.replaceAll('~', '~0').replaceAll('/', '~1');

const failures = [];

/** Valida una respuesta guardada contra el contrato y devuelve la lista de problemas (vacía si cumple). */
function check(fixture) {
  const problems = [];
  let method = fixture.method.toLowerCase();
  let operation = openapi.paths?.[fixture.path]?.[method];
  // Un 405 es justo la respuesta a un método que NO existe en esa ruta: el contrato lo documenta en las operaciones
  // que sí existen (`GET /health` declara su `405`). Se valida contra la primera que lo declare.
  if (!operation && fixture.status === 405) {
    const methods = Object.keys(openapi.paths?.[fixture.path] ?? {});
    method = methods.find((m) => openapi.paths[fixture.path][m]?.responses?.['405']) ?? method;
    operation = openapi.paths?.[fixture.path]?.[method];
  }
  if (!operation) return [`${fixture.method} ${fixture.path} no existe en openapi.yaml`];

  const status = String(fixture.status);
  const response = deref(operation.responses?.[status] ?? operation.responses?.default);
  if (!response) return [`${fixture.method} ${fixture.path} no declara la respuesta ${status}`];

  // El Content-Type real puede traer `; charset=utf-8`; el contrato declara solo el tipo.
  const media = (fixture.content_type ?? '').split(';')[0].trim();
  if (!response.content) {
    if (fixture.body !== null)
      problems.push(
        `la respuesta ${status} no tiene cuerpo en el contrato y el servidor mandó uno`,
      );
    return problems;
  }
  if (!response.content[media]) {
    return [
      `la respuesta ${status} no declara el tipo ${media || '(vacío)'}; declara ${Object.keys(response.content).join(', ')}`,
    ];
  }

  // El esquema se pide por su ubicación dentro del contrato (un JSON Pointer), así sus `$ref` resuelven bien aunque la
  // respuesta venga de `components/responses`.
  const where = operation.responses?.[status]?.$ref
    ? `${operation.responses[status].$ref.slice(1)}/content/${pointerKey(media)}/schema`
    : `/paths/${pointerKey(fixture.path)}/${method}/responses/${status}/content/${pointerKey(media)}/schema`;
  const validate = ajv.getSchema(`openapi.json#${where}`);
  if (!validate) return [`no se encontró el esquema en ${where}`];
  if (!validate(fixture.body)) problems.push(ajv.errorsText(validate.errors));
  return problems;
}

// ---------- 1. Respuestas guardadas ----------

const files = readdirSync(responsesDir).filter((f) => f.endsWith('.json'));
for (const file of files) {
  const fixture = JSON.parse(readFileSync(`${responsesDir}${file}`, 'utf8'));
  for (const problem of check(fixture)) failures.push(`${file}: ${problem}`);
}
if (files.length === 0)
  failures.push(
    'No hay respuestas guardadas en fixtures/responses (corre las pruebas de Go con -update)',
  );

// ---------- 2. Los ErrorCode de Go existen en el contrato ----------

const goProblem = readFileSync(`${root}../backend/internal/httpapi/problem.go`, 'utf8');
const goCodes = [...goProblem.matchAll(/ErrorCode = "([A-Z_]+)"/g)].map((m) => m[1]);
const contractCodes = openapi.components.schemas.ErrorCode.enum;
for (const code of goCodes) {
  if (!contractCodes.includes(code))
    failures.push(`problem.go declara ${code}, que no está en ErrorCode de openapi.yaml`);
}
if (goCodes.length === 0)
  failures.push('No se encontraron ErrorCode en problem.go: ¿cambió la forma de declararlos?');

// ---------- 3. El validador sí rechaza respuestas malas ----------

const invalid = [
  {
    name: '/health sin version',
    fixture: {
      method: 'GET',
      path: '/health',
      status: 200,
      content_type: 'application/json',
      body: { status: 'ok' },
    },
  },
  {
    name: 'error con un código que no existe',
    fixture: {
      method: 'GET',
      path: '/ready',
      status: 503,
      content_type: 'application/problem+json',
      body: { type: '/x', title: 'x', status: 503, code: 'NO_EXISTE' },
    },
  },
  {
    name: 'tipo de contenido equivocado',
    fixture: {
      method: 'GET',
      path: '/ready',
      status: 503,
      content_type: 'application/json',
      body: {},
    },
  },
];
for (const { name, fixture } of invalid) {
  if (check(fixture).length === 0)
    failures.push(`el validador dejó pasar un caso inválido: ${name}`);
}

// ---------- Reporte ----------

if (failures.length > 0) {
  console.error('Las respuestas del backend no cumplen el contrato:');
  for (const f of failures) console.error(`  - ${f}`);
  process.exit(1);
}
console.log(
  `Respuestas del backend: ${files.length} cumplen openapi.yaml; ${goCodes.length} códigos de error de Go están en el ` +
    `contrato; ${invalid.length} inválidas se rechazan.`,
);
