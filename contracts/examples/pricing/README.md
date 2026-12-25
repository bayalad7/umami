# Casos de precio

Los casos que **todo cálculo de precio de Umami tiene que pasar**: el de Go (servidor, `backend/internal/catalog`, sesión 1.1.3) y el de TypeScript
(vista previa en `packages/domain`, sesión 1.3.3). Son el contrato de precios (ADR-0005, ADR-0012, ADR-0022). Salen del
menú real de El Machín (`menu-default.json` del repositorio público `bayalad7/el-machin`).

## Qué hay aquí

Hay **más de un negocio de ejemplo a propósito**: un modelo probado con un solo menú termina siendo ese menú
(ADR-0022). `verify.mjs` exige al menos dos.

| Carpeta o archivo      | Qué es                                                                                                                                                                                                                                                                                                      |
| ---------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `el-machin/`           | El menú **real** de Mariscos El Machín: `catalog.json` (16 productos, 77 reglas; semilla de la sesión 1.1.4) y los casos `ceviche`, `aguachile`, `by-piece`, `michelada`, `extras`, `errors`, `offered` y `from-price`                                                                                                    |
| `taqueria/`            | Una taquería **ficticia** de dos sucursales, escrita a mano: recargos por extras, un combo con tacos repetidos, aguas por tamaño, una torta de milanesa que solo se vende grande y, en la sucursal norte, otro precio, un producto que no se vende y lo agotado del día. Casos `taco`, `torta`, `combo`, `branches`, `offered`, `sold-out`, `sold-out-offered` y `from-price` |
| `tax-breakdown.json`   | Desglose de IVA de un importe con IVA incluido (regla del ADR-0022; se confirma en la sesión 3.1). No depende de un negocio                                                                                                                                                                                 |
| `build-catalog.mjs`    | Convierte `menu-default.json` de El Machín a `el-machin/catalog.json`                                                                                                                                                                                                                                       |
| `price-calculator.mjs` | Calculadora **de referencia** (no es producción): fija las reglas con código. `priceItem` (precio) y `offeredOptions` (qué opciones se ofrecen con una selección a medias)                                                                                                                                  |
| `verify.mjs`           | Corre todos los casos de todos los negocios y, con el menú original de El Machín, recorre cada combinación                                                                                                                                                                                                  |

Para agregar un negocio de ejemplo: una carpeta con su `catalog.json` y sus casos.

## Formato de un caso de precio

```json
{
  "id": "liter-mixed-two",
  "description": "Mixto: con 2 mariscos se cobra la fila «Mixto».",
  "input": {
    "product": "ceviche",
    "variant": "liter",
    "options": { "seafood": ["pescado", "pulpo"] },
    "quantity": 1
  },
  "expected": {
    "unit_price_cents": 32000,
    "line_total_cents": 32000,
    "matched_rule": "ceviche/liter/seafood>=2"
  }
}
```

- Cada presentación de `catalog.json` trae `unit`: `size` (un tamaño), `piece` (una pieza) o `unit` (se vende de uno
  en uno, como un extra o una michelada). Es la columna `variants.unit` del modelo de datos; la semilla la necesita.
- `input.product`, `variant` y las llaves de `options` son las llaves de `catalog.json`. `variant` se puede omitir si el
  producto tiene una sola; `options` y `quantity` (1 por omisión) también. `branch` (opcional) elige una sucursal del
  catálogo (`branches` en `catalog.json`): puede cambiar el precio de una regla (`price_overrides`) o quitar un producto
  (`disabled_products`, `NOT_OFFERED`).
- Lo **agotado del día** en una sucursal (P-058, sesión 1.3.2) va en `sold_out_products` (productos) y
  `sold_out_options` (`{ <producto>: { <grupo>: [opciones] } }`). Un producto agotado o una opción agotada que se pide
  es `PRODUCT_UNAVAILABLE` (con `group` y `option` si es una opción); una opción agotada que no se pide desaparece de su
  grupo: no se ofrece y, si era la opción por omisión, no se pone sola. Se revisa después de `disabled_products`. En la
  API, lo agotado sale de los bloqueos del día de entrega (`availability_blocks`); la importación de un catálogo no lo
  guarda.
- `quantity` es un entero de 1 a 999 (`MAX_QUANTITY`); fuera de eso, `INVALID_QUANTITY`.
- `expected` es el precio **en centavos enteros** (ADR-0012) y la regla que se aplicó, o un error:
  `{ "error": { "code": "NOT_OFFERED" } }`.
- Los códigos de error son estables y los repite el contrato de la API (0.3.4): `UNKNOWN_PRODUCT`, `INVALID_QUANTITY`,
  `UNKNOWN_BRANCH`, `MISSING_VARIANT`, `UNKNOWN_VARIANT`, `UNKNOWN_GROUP`, `UNKNOWN_OPTION`, `DUPLICATE_OPTION`, `OPTION_NOT_APPLICABLE`,
  `MISSING_REQUIRED_OPTION`, `TOO_MANY_OPTIONS`, `NOT_OFFERED`, `PRODUCT_UNAVAILABLE` y `AMBIGUOUS_RULES` (el catálogo está mal; no se puede
  guardar). El orden en que se revisan está en `price-calculator.mjs`.
- Un archivo con `"kind": "offered_options"` trae casos de **qué opciones se ofrecen** con una selección a medias
  (`input` igual que el de precio, sin cantidad): `expected` es `{ "offered": { "<grupo>": ["<opción>", …] }, "complete":
true|false }` o un error con los mismos códigos. Una opción se ofrece si, al elegirla, todavía hay al menos una forma de
  completar el pedido que tenga precio; en un grupo de una sola opción, elegir otra reemplaza a la elegida. `complete`
  dice si lo elegido hasta ahora ya tiene precio. La regla completa está en `offeredOptions`.
- Un archivo con `"kind": "from_price"` trae casos del **«precio desde»** de un producto (ADR-0029, sesión 1.4.1):
  `input` es `{ product, branch? }` y `expected` es `{ "from_price_cents": <centavos> | null, "sold_out": true|false }`
  o un error (`UNKNOWN_PRODUCT`, `UNKNOWN_BRANCH` o `NOT_OFFERED`). Es el precio de uno más bajo entre las combinaciones
  que se pueden pedir, con el precio de la sucursal, los recargos y sin lo agotado. `sold_out` dice si hoy no se puede
  pedir: el producto está agotado o lo agotado no deja ninguna combinación con precio (se acabaron todas las respuestas
  de una pregunta obligatoria); entonces el precio es nulo. Es lo mismo que el menú público manda en `sold_out` y
  `from_price_cents`. Lo pasan la calculadora de referencia (`fromPrice`) y Go (`catalog.FromPrice` y
  `catalog.Menu.SoldOut`); `packages/domain` no lo calcula, porque la pantalla solo lo muestra.
- Un archivo con `"kind": "tax_breakdown"` trae casos `{ input: { total_cents, rate_bps }, expected: { base_cents,
tax_cents } }`.

## Cómo se usa

```bash
# Corre los casos (no necesita nada más que Node):
node contracts/examples/pricing/verify.mjs

# Además compara contra el menú original, combinación por combinación:
node contracts/examples/pricing/verify.mjs --menu /ruta/a/menu-default.json

# Regenera catalog.json si cambia el menú o el convertidor:
node contracts/examples/pricing/build-catalog.mjs /ruta/a/menu-default.json
npx prettier --write contracts/examples/pricing/el-machin/catalog.json   # el generador no da el formato final
```

`menu-default.json` **no se copia al repositorio** (trae nombres y un teléfono del personal): se lee desde donde esté
(`gh api repos/bayalad7/el-machin/contents/menu-default.json --jq .content | base64 -d`).

## Reglas para agregar un caso

1. El precio esperado sale **del menú original**, no de correr el código: si lo copias de la salida de la calculadora,
   el caso no prueba nada.
2. Un caso por comportamiento, con un `id` en inglés y una `description` en español que diga qué demuestra.
3. Después de agregarlo, corre `verify.mjs` con `--menu` y `pnpm format:check`.
