// generate.mjs — genera src/schema.d.ts (los tipos de la API) desde contracts/openapi.yaml con openapi-typescript
// (ADR-0024).
//
// Uso:   node scripts/generate.mjs            (pnpm --filter @umami/api-client generate) escribe el archivo
//        node scripts/generate.mjs --check    (dentro de `pnpm lint`) solo compara; sale con 1 si no está al día
//
// Cómo funciona: openapi-typescript lee el contrato y devuelve un árbol de TypeScript; astToString lo convierte en
// texto. Con --check, el texto se compara con el archivo guardado: si alguien cambió el contrato y no regeneró, el CI
// falla (`pnpm turbo run lint` lo corre en el job de TypeScript) en vez de que las apps usen tipos viejos.
//
// Por qué la API y no el comando de openapi-typescript: así el mismo script escribe y comprueba, sin archivos
// temporales.

import { readFileSync, writeFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import openapiTS, { astToString } from 'openapi-typescript';

const contract = new URL('../../../contracts/openapi.yaml', import.meta.url);
const target = fileURLToPath(new URL('../src/schema.d.ts', import.meta.url));

const header = `// ARCHIVO GENERADO por packages/api-client/scripts/generate.mjs desde contracts/openapi.yaml. No se edita a mano:
// cambia el contrato y corre \`pnpm --filter @umami/api-client generate\` (ADR-0024).

`;
const ast = await openapiTS(contract);
const text = header + astToString(ast);

if (process.argv.includes('--check')) {
  let current = '';
  try {
    current = readFileSync(target, 'utf8');
  } catch {
    // Sin archivo: no está al día.
  }
  if (current !== text) {
    console.error(
      'src/schema.d.ts no está al día con contracts/openapi.yaml: corre `pnpm --filter @umami/api-client generate`.',
    );
    process.exit(1);
  }
  console.log('src/schema.d.ts está al día con contracts/openapi.yaml.');
} else {
  writeFileSync(target, text);
  console.log('src/schema.d.ts generado desde contracts/openapi.yaml.');
}
