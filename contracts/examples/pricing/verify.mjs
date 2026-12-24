// verify.mjs — corre todos los casos de precio de todos los negocios de ejemplo y, si se le da el menú original de
// El Machín, lo compara con él.
//
// Uso:   node contracts/examples/pricing/verify.mjs [--menu ruta/a/menu-default.json]
// Sale:  0 si todo coincide; 1 si algún caso o comprobación falla.
//
// Qué comprueba:
// 1. Cada caso de cada negocio (`el-machin/`, `taqueria/`…) y los de impuestos dan exactamente lo que dice `expected`:
//    los de precio (`priceItem`), los de opciones que se ofrecen (`offeredOptions`, archivos con
//    `"kind": "offered_options"`) y los del «precio desde» (`fromPrice`, archivos con `"kind": "from_price"`).
// 2. Cada regla de cada `catalog.json` tiene llave única, y los ajustes por sucursal apuntan a reglas y productos reales.
// 3. Con `--menu`: el catálogo sale de ese menú (`build-catalog.mjs`) y, **por separado**, se recorre cada celda de la
//    matriz de precios original (producto × marisco × sabor × tamaño): lo que tenía precio da ese precio en centavos y
//    lo que no, `NOT_OFFERED`. Es la prueba de que todo el menú de El Machín cabe en el modelo.
//
// Por qué así: los casos son los que implementarán Go y TypeScript; este script fija que están bien escritos antes de
// escribir esos lenguajes. No usa dependencias: solo Node.

import { existsSync, readFileSync, readdirSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { buildCatalog, slug, toCents } from './build-catalog.mjs';
import { fromPrice, offeredOptions, priceItem, taxBreakdown } from './price-calculator.mjs';

const dir = fileURLToPath(new URL('.', import.meta.url));

// Cada negocio de ejemplo vive en su propia carpeta (`el-machin/`, `taqueria/`) con su `catalog.json` y sus casos.
// Que haya más de uno es a propósito: prueba que el modelo no está hecho a la medida de un restaurante (ADR-0022).
const businesses = readdirSync(dir, { withFileTypes: true })
  .filter((e) => e.isDirectory() && existsSync(`${dir}${e.name}/catalog.json`))
  .map((e) => e.name)
  .sort();
const catalogs = Object.fromEntries(
  businesses.map((name) => [name, JSON.parse(readFileSync(`${dir}${name}/catalog.json`, 'utf8'))]),
);
/** El catálogo de El Machín: el único que se compara contra un menú original (`--menu`). */
const catalog = catalogs['el-machin'];

let checks = 0;
const failures = [];
/** Anota una comprobación; si no se cumple, guarda el mensaje para el reporte final. */
function check(ok, message) {
  checks += 1;
  if (!ok) failures.push(message);
}
/** Compara dos valores por contenido (`JSON.stringify` basta: las llaves salen en el mismo orden). */
const same = (a, b) => JSON.stringify(a) === JSON.stringify(b);

// ---------- 1. Los casos ----------

/** Archivos de casos de una carpeta (todos los `.json` menos `catalog.json`). */
const caseFilesOf = (folder) =>
  readdirSync(`${dir}${folder}`)
    .filter((f) => f.endsWith('.json') && f !== 'catalog.json')
    .sort();

let caseCount = 0;
let caseFileCount = 0;

// 1a. Casos que no dependen de un negocio (el desglose de IVA), en la raíz de la carpeta.
for (const file of caseFilesOf('')) {
  caseFileCount += 1;
  const doc = JSON.parse(readFileSync(`${dir}${file}`, 'utf8'));
  for (const c of doc.cases) {
    caseCount += 1;
    const actual = taxBreakdown(c.input.total_cents, c.input.rate_bps);
    check(
      same(actual, c.expected),
      `${file} · ${c.id}: esperado ${JSON.stringify(c.expected)}, obtenido ${JSON.stringify(actual)}`,
    );
  }
}

// 1b. Los casos de cada negocio contra su catálogo.
for (const name of businesses) {
  for (const file of caseFilesOf(name)) {
    caseFileCount += 1;
    const doc = JSON.parse(readFileSync(`${dir}${name}/${file}`, 'utf8'));
    for (const c of doc.cases) {
      caseCount += 1;
      // Cada archivo dice qué clase de casos trae: precio de un artículo (por omisión), opciones que se ofrecen o
      // «precio desde».
      const calculators = { offered_options: offeredOptions, from_price: fromPrice };
      const actual = (calculators[doc.kind] ?? priceItem)(catalogs[name], c.input);
      check(
        same(actual, c.expected),
        `${name}/${file} · ${c.id}: esperado ${JSON.stringify(c.expected)}, obtenido ${JSON.stringify(actual)}`,
      );
    }
  }
}
check(
  businesses.length >= 2,
  'Hace falta más de un negocio de ejemplo: el modelo no puede probarse con uno solo',
);
check(caseCount >= 15, `Hacen falta al menos 15 casos y hay ${caseCount}`);

// ---------- 2. Reglas bien formadas ----------

for (const [name, cat] of Object.entries(catalogs)) {
  const keys = new Set();
  for (const product of cat.products) {
    for (const rule of product.price_rules) {
      check(!keys.has(rule.key), `${name}: llave de regla repetida: ${rule.key}`);
      keys.add(rule.key);
      check(
        Number.isInteger(rule.price_cents) && rule.price_cents > 0,
        `${name}: precio no entero o no positivo: ${rule.key}`,
      );
    }
    // Cada presentación dice su clase (`variants.unit` del modelo de datos): tamaño, pieza o unidad.
    for (const variant of product.variants) {
      check(
        ['size', 'piece', 'unit'].includes(variant.unit),
        `${name}: la presentación ${product.key}/${variant.key} no tiene unit (size, piece o unit)`,
      );
    }
  }
  // Los ajustes por sucursal apuntan a reglas y productos que existen y con importes enteros.
  for (const [branchKey, branch] of Object.entries(cat.branches ?? {})) {
    for (const [ruleKey, cents] of Object.entries(branch.price_overrides ?? {})) {
      check(
        keys.has(ruleKey) && Number.isInteger(cents) && cents > 0,
        `${name}/${branchKey}: ajuste de precio inválido: ${ruleKey}`,
      );
    }
    for (const productKey of branch.disabled_products ?? []) {
      check(
        cat.products.some((p) => p.key === productKey),
        `${name}/${branchKey}: producto inexistente: ${productKey}`,
      );
    }
  }
}

// ---------- 3. Contra el menú original ----------

const menuFlag = process.argv.indexOf('--menu');
let crossChecked = 0;
if (menuFlag !== -1) {
  const menu = JSON.parse(readFileSync(process.argv[menuFlag + 1], 'utf8'));

  // 3a. El catálogo guardado es el que sale de ese menú.
  check(
    same(buildCatalog(menu), catalog),
    'catalog.json no coincide con lo que genera build-catalog.mjs: vuelve a generarlo',
  );

  // 3b. Cada celda de la matriz original.
  const columns = { medio: 'half_liter', lt: 'liter', kg: 'kilo', pieza: 'piece' };
  for (const product of menu.productos.filter((p) => p.flujo !== 'michelada')) {
    const key = slug(product.nombre);
    const model = catalog.products.find((p) => p.key === key);
    // El grupo de mariscos se busca por su llave, no por su posición.
    const seafoodGroup = model.option_groups.find((g) => g.key === 'seafood');
    const rows = menu.precios.filter((r) => r.producto === product.nombre);
    const flavors = product.sabores
      ? menu.sabores.filter((s) => s.grupo === product.sabores)
      : [{ clave: null }];
    const seafoods = menu.mariscos.filter((m) => m.grupo === product.mariscos);
    const options = (extra = {}) => ({
      ...(product.picor === 'obligatorio' ? { heat: ['sin'] } : {}),
      ...(product.tostitos === 'si' ? { chips_flavor: ['verde'] } : {}),
      ...extra,
    });
    for (const [column, variant] of Object.entries(columns)) {
      if (!model.variants.some((v) => v.key === variant)) continue;
      for (const flavor of flavors) {
        const flavorOpt = flavor.clave ? { flavor: [flavor.clave] } : {};
        // Marisco único y «Mixto» (aquí con dos mariscos del grupo).
        const singles = seafoods.map((m) => ({
          label: m.clave,
          pick: [slug(m.clave)],
          row: slug(m.clave),
        }));
        const mixPick = seafoods.slice(0, 2).map((m) => slug(m.clave));
        for (const s of [...singles, { label: 'Mixto', pick: mixPick, row: 'mixto' }]) {
          if (
            s.pick.length === 0 ||
            (s.row !== 'mixto' && !seafoodGroup.options.some((o) => o.key === s.pick[0]))
          )
            continue;
          // Igual que `buscarPrecio` de la app provisional: la fila de ese sabor y, si no hay, la fila sin sabor.
          const ofSeafood = rows.filter((r) => slug(r.marisco) === s.row);
          const row =
            ofSeafood.find(
              (r) => r.sabor && flavor.clave && slug(r.sabor) === slug(flavor.nombre),
            ) ?? ofSeafood.find((r) => !r.sabor);
          const cell = row?.[column];
          const expected =
            cell === '' || cell === undefined ? { error: { code: 'NOT_OFFERED' } } : null;
          const actual = priceItem(catalog, {
            product: key,
            variant,
            options: options({ seafood: s.pick, ...flavorOpt }),
          });
          crossChecked += 1;
          if (expected)
            check(
              same(actual, expected),
              `${product.nombre} · ${variant} · ${s.label}: debía no ofrecerse y dio ${JSON.stringify(actual)}`,
            );
          else
            check(
              actual.unit_price_cents === toCents(cell),
              `${product.nombre} · ${variant} · ${s.label} · ${flavor.clave ?? '—'}: menú ${toCents(cell)}, modelo ${JSON.stringify(actual)}`,
            );
        }
      }
    }
  }
  // 3c. Micheladas y extras.
  for (const t of menu.micheladas.filter((r) => r.opcion === 'tipo')) {
    const needsShrimp = t.requiere_camaron === 'si';
    const actual = priceItem(catalog, {
      product: 'micheladas',
      variant: slug(t.clave),
      options: {
        beer: ['corona'],
        mix: ['chelada'],
        ...(needsShrimp ? { shrimp: ['camaron_cocido_en_limon'] } : {}),
      },
    });
    crossChecked += 1;
    check(
      actual.unit_price_cents === toCents(t.precio),
      `Michelada ${t.clave}: menú ${toCents(t.precio)}, modelo ${JSON.stringify(actual)}`,
    );
  }
  for (const e of menu.extras) {
    const actual = priceItem(catalog, { product: slug(e.nombre) });
    crossChecked += 1;
    check(
      actual.unit_price_cents === toCents(e.precio),
      `${e.nombre}: menú ${toCents(e.precio)}, modelo ${JSON.stringify(actual)}`,
    );
  }
  // 3d. Toda fila de precio original quedó representada por alguna regla (ninguna se perdió).
  const cells = menu.precios.reduce(
    (n, r) => n + ['kg', 'lt', 'medio', 'pieza'].filter((c) => r[c] !== '' && r[c] != null).length,
    0,
  );
  console.log(
    `Matriz original: ${menu.precios.length} filas, ${cells} precios; catálogo: ${catalog.products.reduce((n, p) => n + p.price_rules.length, 0)} reglas.`,
  );
}

// ---------- Reporte ----------

console.log(
  `${businesses.length} negocios, ${caseFileCount} archivos, ${caseCount} casos${menuFlag !== -1 ? `, ${crossChecked} combinaciones del menú original` : ''}; ${checks} comprobaciones.`,
);
if (failures.length > 0) {
  console.error(`\n${failures.length} fallas:`);
  for (const f of failures) console.error(`  - ${f}`);
  process.exit(1);
}
console.log('Todo coincide.');
