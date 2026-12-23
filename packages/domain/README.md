# @umami/domain

La lógica sin pantalla de Umami: la que comparten la web, el escritorio y la app móvil (ADR-0007, ADR-0009). No habla
con la API ni dibuja nada: recibe datos y responde.

| Archivo | Qué es |
|---|---|
| `src/money.ts` | `formatMoney(cents)` (`$1 250.00`, `ux/sistema-diseno.md`) y `taxBreakdown(total, tasa)` (el desglose de IVA del ADR-0012) |
| `src/pricing.ts` | La vista previa de precio (ADR-0022): `priceItem`, `offeredOptions` y `fromPublicMenu` |
| `src/test/catalog-file.ts` | Solo pruebas: lee los catálogos y los casos de `contracts/examples/pricing/` |

## La vista previa de precio

El precio que vale es el del servidor (`POST …/quotes`); esto es para que la pantalla responda al instante mientras el
cliente arma su platillo. Para que nunca diga otra cosa:

- pasa **los mismos casos** de `contracts/examples/pricing/` que Go (`catalog.TestSharedPricingCases`) y que la
  calculadora de referencia: precio, opciones ofrecidas y desglose de IVA, en todos los negocios de ejemplo. La prueba
  cuenta aparte los casos que hay en la carpeta, para que ninguno se quede sin correr;
- `fromPublicMenu` se prueba con la respuesta real del menú público que guardan las pruebas de Go
  (`contracts/fixtures/responses/get-branch-menu-200.json`), contra la cotización real del mismo carrito.

```ts
import { fromPublicMenu, priceItem, formatMoney } from '@umami/domain';

const menu = fromPublicMenu(publicMenu); // lo que devolvió GET /v1/branches/{branch_id}/menu
const price = priceItem(menu, { productId, branchId: publicMenu.branch_id, selections: { [seafood]: [pescado] }, quantity: 2 });
if (price.ok) formatMoney(price.lineTotalCents);
else price.error.code; // NOT_OFFERED, PRODUCT_UNAVAILABLE…
```

Si cambia una regla de precio, cambia primero en los casos y en la calculadora de referencia, después en Go y aquí
(CLAUDE.md, regla 10).
