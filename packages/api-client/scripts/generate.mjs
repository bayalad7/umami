// generate.mjs — genera los tipos de la API desde los contratos con openapi-typescript (ADR-0024, ADR-0034):
//   - src/schema.ts, desde contracts/openapi.yaml (la API REST);
//   - src/events.ts, desde contracts/asyncapi.yaml (los mensajes del WebSocket).
//
// Uso:   node scripts/generate.mjs            (pnpm --filter @umami/api-client generate) escribe los archivos
//        node scripts/generate.mjs --check    (dentro de `pnpm lint`) solo compara; sale con 1 si no están al día
//
// Cómo funciona: openapi-typescript lee el contrato y devuelve un árbol de TypeScript; astToString lo convierte en
// texto. Con --check, el texto se compara con el archivo guardado: si alguien cambió el contrato y no regeneró, el CI
// falla (`pnpm turbo run lint` lo corre en el job de TypeScript) en vez de que las apps usen tipos viejos.
//
// Los eventos: openapi-typescript no lee AsyncAPI, pero los esquemas de los dos contratos se escriben igual. Aquí se le
// pasan los de asyncapi.yaml como si fueran los de una API sin rutas. Así no hace falta otra herramienta.
//
// Por qué la API y no el comando de openapi-typescript: así el mismo script escribe y comprueba, sin archivos
// temporales.

import { readFileSync, writeFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import openapiTS, { astToString } from 'openapi-typescript';
import ts from 'typescript';
import { parse } from 'yaml';

const contract = (name) => new URL(`../../../contracts/${name}`, import.meta.url);

/** El encabezado de un archivo generado. */
const header = (
  from,
) => `// ARCHIVO GENERADO por packages/api-client/scripts/generate.mjs desde contracts/${from}. No se edita a mano:
// cambia el contrato y corre \`pnpm --filter @umami/api-client generate\` (ADR-0024).

`;

/** src/schema.ts: la API REST. */
async function restTypes() {
  return header('openapi.yaml') + astToString(await openapiTS(contract('openapi.yaml')));
}

const EXTERNAL = 'openapi.yaml#/components/schemas/';

/**
 * Cambia cada referencia a openapi.yaml por una marca con el nombre del esquema. Los demás valores quedan igual. Sin esto,
 * los tipos compartidos (`Uuid`, `OrderStatus`…) saldrían copiados en los dos archivos y serían tipos distintos.
 */
function markExternal(value) {
  if (Array.isArray(value)) return value.map(markExternal);
  if (value === null || typeof value !== 'object') return value;
  // «Uno de openapi.yaml o null» (`oneOf: [$ref, null]`) se marca completo: openapi-typescript no pasa por `transform` lo
  // que va dentro de un `oneOf`.
  if (value.oneOf?.length === 2 && value.oneOf[1].type === 'null') {
    const inner = markExternal(value.oneOf[0]);
    if ('x-rest' in inner) return { ...inner, 'x-null': true, description: value.description };
  }
  if (typeof value.$ref === 'string' && value.$ref.startsWith(EXTERNAL))
    return { 'x-rest': value.$ref.slice(EXTERNAL.length), description: value.description };
  return Object.fromEntries(
    Object.entries(value).map(([key, inner]) => [key, markExternal(inner)]),
  );
}

/** src/events.ts: los mensajes del WebSocket. */
async function eventTypes() {
  const { info, components } = parse(readFileSync(contract('asyncapi.yaml'), 'utf8'));
  const ast = await openapiTS(
    {
      openapi: '3.1.0',
      info,
      paths: {},
      components: { schemas: markExternal(components.schemas) },
    },
    {
      // Un objeto sin campos declarados (`data` del sobre) es «algo que no se sabe», no «un objeto vacío».
      emptyObjectsUnknown: true,
      // Un campo con valor de fábrica (`replayed`) puede no venir.
      defaultNonNullable: false,
      // Las marcas de markExternal se vuelven `Rest['Uuid']`: el tipo que ya está en schema.ts.
      transform: (schema) => {
        if (!('x-rest' in schema)) return undefined; // Lo demás, como siempre.
        const type = ts.factory.createIndexedAccessTypeNode(
          ts.factory.createTypeReferenceNode('Rest'),
          ts.factory.createLiteralTypeNode(ts.factory.createStringLiteral(schema['x-rest'])),
        );
        return schema['x-null']
          ? ts.factory.createUnionTypeNode([
              type,
              ts.factory.createLiteralTypeNode(ts.factory.createNull()),
            ])
          : type;
      },
    },
  );
  return `${header('asyncapi.yaml')}import type { components as rest } from './schema';

type Rest = rest['schemas'];

${astToString(ast)}`;
}

const targets = [
  ['src/schema.ts', 'openapi.yaml', restTypes],
  ['src/events.ts', 'asyncapi.yaml', eventTypes],
];
for (const [file, from, generate] of targets) {
  const target = fileURLToPath(new URL(`../${file}`, import.meta.url));
  const text = await generate();
  if (!process.argv.includes('--check')) {
    writeFileSync(target, text);
    console.log(`${file} generado desde contracts/${from}.`);
    continue;
  }
  let current = '';
  try {
    current = readFileSync(target, 'utf8');
  } catch {
    // Sin archivo: no está al día.
  }
  if (current !== text) {
    console.error(
      `${file} no está al día con contracts/${from}: corre \`pnpm --filter @umami/api-client generate\`.`,
    );
    process.exit(1);
  }
  console.log(`${file} está al día con contracts/${from}.`);
}
