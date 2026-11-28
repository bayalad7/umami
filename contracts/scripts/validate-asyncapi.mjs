// validate-asyncapi.mjs — valida contracts/asyncapi.yaml con el analizador oficial de AsyncAPI (ADR-0024).
//
// Uso:   node scripts/validate-asyncapi.mjs        (dentro de `pnpm --filter @umami/contracts lint`)
// Sale:  0 si el documento es válido y no tiene advertencias; 1 si no.
//
// Cómo funciona: `Parser.parse` lee el YAML, lo valida contra el esquema de AsyncAPI 3 y resuelve las referencias
// (`$ref`), incluidas las que apuntan a `openapi.yaml` (los tipos que comparten los dos contratos). Devuelve el
// documento y una lista de diagnósticos con su gravedad: 0 error, 1 advertencia, 2 información, 3 pista.
//
// Por qué así: las advertencias también rompen. Un contrato con advertencias que nadie lee se pudre; si una advertencia
// no aplica, se corrige el contrato o se justifica aquí, no se ignora en silencio.

import { readFileSync } from 'node:fs';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { Parser } from '@asyncapi/parser';

// La ruta del contrato, relativa a este script (así corre igual desde cualquier carpeta).
const file = fileURLToPath(new URL('../asyncapi.yaml', import.meta.url));

// `source` le dice al analizador dónde vive el archivo, para resolver `openapi.yaml#/...` respecto a él.
const { document, diagnostics } = await new Parser().parse(readFileSync(file, 'utf8'), {
  source: pathToFileURL(file).href,
});

// Concepto — `?? []`: si `diagnostics` fuera `undefined`, se usa una lista vacía.
const problems = (diagnostics ?? []).filter((d) => d.severity <= 1);
for (const d of problems) {
  const where = d.path?.length ? ` (${d.path.join('.')})` : '';
  console.error(`${d.severity === 0 ? 'ERROR' : 'ADVERTENCIA'} ${d.code}: ${d.message}${where}`);
}

if (!document || problems.length > 0) {
  console.error('asyncapi.yaml no es válido.');
  process.exit(1);
}

const channels = document.channels().all().length;
const operations = document.operations().all().length;
const messages = document.allMessages().all().length;
console.log(
  `asyncapi.yaml válido: ${channels} canales, ${operations} operaciones, ${messages} mensajes.`,
);
