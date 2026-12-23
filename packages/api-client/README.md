# @umami/api-client

El cliente de la API de Umami y los tipos del contrato (ADR-0005, ADR-0024). Las apps solo hablan con la API por aquí:
nada de `fetch` suelto (CLAUDE.md).

| Archivo | Qué es |
|---|---|
| `src/schema.d.ts` | Los tipos de la API (`paths`, `components`, `operations`), **generados** desde `contracts/openapi.yaml` con `openapi-typescript`. No se edita a mano |
| `src/client.ts` | `createUmamiClient` (sobre `openapi-fetch`), `withIdempotencyKey`, `newId` (UUIDv7) e `isProblem` |
| `scripts/generate.mjs` | Genera `schema.d.ts` (o, con `--check`, comprueba que esté al día) |

## Uso

```ts
import { createUmamiClient, isProblem, withIdempotencyKey } from '@umami/api-client';

const api = createUmamiClient({ baseUrl: '' }); // Web: mismo origen, la sesión va en la cookie.
const { data, error } = await api.GET('/v1/branches/{branch_id}/menu', { params: { path: { branch_id } } });

// Una escritura lleva su Idempotency-Key: la misma para reintentar, una nueva para otra acción.
const key = newId();
const res = await api.POST('/v1/menu/categories', { params: { header: withIdempotencyKey(key) }, body: { name: 'Postres' } });
if (isProblem(res.error) && res.error.code === 'NAME_IN_USE') { /* … */ }
```

TypeScript revisa la ruta, sus parámetros, el cuerpo, los encabezados obligatorios y la respuesta contra el contrato: si
cambia la API, el compilador avisa en cada app.

## Cuando cambia el contrato

```bash
pnpm --filter @umami/api-client generate   # regenera src/schema.d.ts
```

`pnpm lint` (y el CI) falla si `schema.d.ts` no está al día con `contracts/openapi.yaml`. Turbo vuelve a correr la
revisión cuando cambia el contrato (`turbo.json` de este paquete lo declara como entrada).

`openapi-typescript` declara `typescript ^5.x` y Umami usa 6.0.3: se acepta en `pnpm-workspace.yaml`
(`peerDependencyRules`, ADR-0024) y se revisa al pasar a TypeScript 7 (P-027).
