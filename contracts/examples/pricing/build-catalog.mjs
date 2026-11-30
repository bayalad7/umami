// build-catalog.mjs — convierte el menú de El Machín (menu-default.json) al modelo de catálogo de Umami.
//
// Uso:   node contracts/examples/pricing/build-catalog.mjs <ruta/a/menu-default.json> [salida.json]
//        (si no se da salida, escribe contracts/examples/pricing/el-machin/catalog.json)
//
// Cómo funciona:
// 1. Lee el menú de la app provisional: productos, matriz de precios (producto × marisco × sabor × tamaño),
//    mariscos, sabores, niveles de picor, micheladas y extras.
// 2. Lo expresa con los conceptos genéricos de `conceptos/modelo-de-datos.md`: variantes (tamaño o pieza), grupos de
//    opciones (con mínimo y máximo), opciones y **reglas de precio** con condiciones. No hay campos de «marisco»:
//    «marisco» es solo un grupo de opciones y «Mixto» es la regla «se eligieron 2 o más opciones de ese grupo».
// 3. Si el precio no cambia con el sabor (como en los aguachiles), junta las filas en una sola regla sin condición de
//    sabor; si cambiara, deja una regla por sabor.
//
// Por qué así: el catálogo que sale es la semilla de la sesión 1.1.4 y el que usan los casos de precio. El menú
// original NO se copia al repositorio (trae nombres y teléfonos del personal): este script lo lee desde donde esté.
//
// Concepto de JavaScript — módulo ES (`.mjs`): `import` trae lo de otro archivo; `export` expone lo propio. Todo el
// archivo corre en modo estricto y con `await` disponible al nivel superior.

import { readFileSync, writeFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

/** La carpeta de este script, para escribir `el-machin/catalog.json` por omisión. */
const here = fileURLToPath(new URL('.', import.meta.url));

// ---------- Utilidades ----------

/** «Camarón cocido en limón» → `camaron_cocido_en_limon` (sin acentos ni símbolos; sirve de llave estable). */
export function slug(text) {
  return String(text)
    .normalize('NFD') // separa cada letra de su acento: «ó» → «o» + «´»
    .replace(/[̀-ͯ]/g, '') // quita los acentos sueltos
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '_')
    .replace(/^_+|_+$/g, '');
}

/** Los menús de la app provisional usan «si» / «no» (o vacío = sí) para «activo». */
const isActive = (row) => row.activo === undefined || row.activo === '' || /^si$/i.test(row.activo);

/** ¿La celda del menú dice «sí»? */
const isYes = (value) => /^si$/i.test(String(value ?? '').trim());

/**
 * Pesos (como vienen en el JSON, por ejemplo 2.5) → centavos enteros.
 *
 * Por qué se comprueba: ADR-0012 prohíbe el punto flotante para dinero. Aquí solo se convierte una vez, al importar,
 * y se exige que el valor tenga a lo más dos decimales; si no, el script falla en vez de redondear en silencio.
 */
export function toCents(pesos) {
  const cents = Math.round(Number(pesos) * 100);
  if (!Number.isInteger(cents) || Math.abs(Number(pesos) * 100 - cents) > 1e-6) {
    throw new Error(`Importe con más de dos decimales: ${pesos}`);
  }
  return cents;
}

/** Ordena filas por su campo `orden` si lo tienen (si no, conserva el orden del archivo). */
const byOrder = (a, b) => (a.orden ?? 0) - (b.orden ?? 0);

// ---------- Tamaños y estaciones ----------

/**
 * Los tamaños del menú (columna de la matriz de precios) como variantes con llave neutral. Cada variante lleva su
 * `unit` (la clase de presentación del modelo de datos): un tamaño es `size`, una pieza `piece` y lo que se vende de uno
 * en uno (un extra, una michelada) `unit`.
 */
const SIZE_VARIANTS = [
  { column: 'medio', key: 'half_liter', name: '½ litro' },
  { column: 'lt', key: 'liter', name: 'Litro' },
  { column: 'kg', key: 'kilo', name: 'Kilo' },
];

/**
 * Estación de cocina de cada producto (CU-009): frío, caliente o barra. No viene en el menú de la app provisional, así
 * que es un DATO DEL PILOTO escrito a mano (no se adivina por el nombre: un «Jarritos» nuevo no debe caer en la fría).
 * Un producto que no esté aquí hace fallar el script, para que alguien decida su estación.
 */
const STATION_BY_PRODUCT = {
  ceviche: 'cold',
  aguachile_mariposa: 'cold',
  aguachile_botana: 'cold',
  tahitiana: 'cold',
  tostiaguachile: 'cold',
  tacos_empanizados: 'hot',
  micheladas: 'bar',
  paquete_de_tostadas: 'cold',
  tostitos: 'cold',
  salsa_picosa: 'cold',
  vaso_con_hielo: 'bar',
  plato_desechable: 'cold',
  coca_cola: 'bar',
  fanta: 'bar',
  sprite: 'bar',
  sidral_aga: 'bar',
};

/** La estación de un producto por su llave; falla si no está en la tabla de arriba. */
function stationOf(productKey) {
  const station = STATION_BY_PRODUCT[productKey];
  if (!station) throw new Error(`Falta la estación de «${productKey}» en STATION_BY_PRODUCT`);
  return station;
}

// ---------- Condiciones de las reglas de precio ----------

/** Condición «eligió esta opción del grupo». */
const includes = (group, option) => ({ group, includes: option });
/** Condición «eligió exactamente N opciones del grupo». */
const countIs = (group, n) => ({ group, count: n });
/** Condición «eligió N o más opciones del grupo» (así se expresa «Mixto»). */
const countAtLeast = (group, n) => ({ group, count_at_least: n });

/** Llave legible de una regla: `ceviche/liter/marisco=pescado`. */
function ruleKey(product, variant, when) {
  const parts = when.map((c) =>
    c.includes
      ? `${c.group}=${c.includes}`
      : c.count_at_least
        ? `${c.group}>=${c.count_at_least}`
        : `${c.group}#${c.count}`,
  );
  return [product, variant, ...parts].join('/');
}

// ---------- Productos de la matriz (ceviches, aguachiles, tacos…) ----------

function buildMatrixProduct(menu, product) {
  const key = slug(product.nombre);
  const rows = menu.precios.filter((r) => r.producto === product.nombre);
  const byPiece = product.cobro === 'pieza';
  const variants = byPiece
    ? [{ key: 'piece', name: 'Pieza', unit: 'piece' }]
    : SIZE_VARIANTS.filter((v) => rows.some((r) => r[v.column] !== '' && r[v.column] != null)).map(
        ({ key: k, name }) => ({ key: k, name, unit: 'size' }),
      );
  const columnOf = (variantKey) =>
    byPiece ? 'pieza' : SIZE_VARIANTS.find((v) => v.key === variantKey).column;

  // --- Grupos de opciones ---
  const groups = [];

  // Mariscos de este producto: los que tienen fila de precio, más los «solo combinado» (pulpo) si hay precio Mixto.
  const hasMixto = rows.some((r) => slug(r.marisco) === 'mixto');
  const seafood = menu.mariscos
    .filter((m) => isActive(m) && m.grupo === product.mariscos)
    .filter(
      (m) =>
        rows.some((r) => slug(r.marisco) === slug(m.clave)) ||
        (isYes(m.solo_combinado) && hasMixto),
    );
  groups.push({
    key: 'seafood',
    name: 'Marisco',
    min: 1,
    max: seafood.length,
    default: null,
    applies_to_variants: null,
    allow_repeats: false,
    options: seafood.map((m) => ({ key: slug(m.clave), name: m.clave, price_delta_cents: 0 })),
  });

  // Sabor (aguachiles y tostiaguachile): un grupo de exactamente una opción.
  const flavors = product.sabores ? menu.sabores.filter((s) => s.grupo === product.sabores) : [];
  if (flavors.length > 0) {
    groups.push({
      key: 'flavor',
      name: 'Sabor',
      min: 1,
      max: 1,
      default: null,
      applies_to_variants: null,
      allow_repeats: false,
      options: flavors.map((s) => ({ key: s.clave, name: s.nombre, price_delta_cents: 0 })),
    });
  }

  // Sabor de tostitos (solo tostiaguachile).
  if (isYes(product.tostitos)) {
    groups.push({
      key: 'chips_flavor',
      name: 'Sabor de tostitos',
      min: 1,
      max: 1,
      default: null,
      applies_to_variants: null,
      allow_repeats: false,
      options: menu.sabores
        .filter((s) => s.grupo === 'tostitos')
        .map((s) => ({ key: s.clave, name: s.nombre, price_delta_cents: 0 })),
    });
  }

  // Picor: «opcional» = ya viene elegido «sin picante»; «obligatorio» = hay que elegir. «no» = sin grupo.
  if (product.picor === 'opcional' || product.picor === 'obligatorio') {
    groups.push({
      key: 'heat',
      name: 'Picor',
      min: 1,
      max: 1,
      default: product.picor === 'opcional' ? 'sin' : null,
      applies_to_variants: null,
      allow_repeats: false,
      options: menu.niveles.map((n) => ({
        key: slug(n.clave),
        name: n.etiqueta,
        price_delta_cents: 0,
      })),
    });
  }

  // --- Reglas de precio ---
  const priceRules = [];
  for (const variant of variants) {
    const column = columnOf(variant.key);
    // Agrupa las filas por marisco; dentro de cada marisco ve si el sabor cambia el precio.
    const seafoodKeys = [...new Set(rows.map((r) => slug(r.marisco)))];
    for (const seaKey of seafoodKeys) {
      const group = rows.filter(
        (r) => slug(r.marisco) === seaKey && r[column] !== '' && r[column] != null,
      );
      if (group.length === 0) continue; // sin precio en este tamaño: la combinación no se ofrece
      const seaWhen =
        seaKey === 'mixto'
          ? [countAtLeast('seafood', 2)]
          : [includes('seafood', seaKey), countIs('seafood', 1)];
      const prices = new Set(group.map((r) => toCents(r[column])));
      const flavorKeys = new Set(group.map((r) => (r.sabor ? slug(r.sabor) : '')));
      const allFlavorsPresent =
        flavors.length === 0 ? true : flavors.every((f) => flavorKeys.has(slug(f.nombre)));
      if (prices.size === 1 && allFlavorsPresent) {
        const when = seaWhen;
        priceRules.push({
          key: ruleKey(key, variant.key, when),
          variant: variant.key,
          when,
          price_cents: [...prices][0],
        });
      } else {
        // El sabor cambia el precio (o faltan sabores): una regla por sabor con precio.
        for (const row of group) {
          const flavorKey = row.sabor ? slug(row.sabor) : null;
          const when = flavorKey ? [...seaWhen, includes('flavor', flavorKey)] : seaWhen;
          priceRules.push({
            key: ruleKey(key, variant.key, when),
            variant: variant.key,
            when,
            price_cents: toCents(row[column]),
          });
        }
      }
    }
  }

  return {
    key,
    name: product.nombre,
    category: product.titulo,
    station: stationOf(key),
    variants,
    option_groups: groups,
    price_rules: priceRules,
  };
}

// ---------- Micheladas ----------

function buildMichelada(menu, product) {
  const rows = menu.micheladas.filter(isActive);
  const types = rows.filter((r) => r.opcion === 'tipo');
  // `unit` es la clase de presentación que exige el modelo (`variants.unit`: size, piece o unit). Cada tipo de michelada
  // es una bebida que se vende de una en una, así que es `unit`, no un tamaño.
  const variants = types.map((t) => ({ key: slug(t.clave), name: t.clave, unit: 'unit' }));
  const needShrimp = types.filter((t) => isYes(t.requiere_camaron)).map((t) => slug(t.clave));
  const optionsOf = (kind) =>
    rows
      .filter((r) => r.opcion === kind)
      .map((r) => ({ key: slug(r.clave), name: r.clave, price_delta_cents: 0 }));
  return {
    key: slug(product.nombre),
    name: product.nombre,
    category: product.titulo,
    station: stationOf(slug(product.nombre)),
    variants,
    option_groups: [
      {
        key: 'beer',
        name: 'Cerveza',
        min: 1,
        max: 1,
        default: null,
        applies_to_variants: null,
        allow_repeats: false,
        options: optionsOf('cerveza'),
      },
      {
        key: 'mix',
        name: 'Preparado',
        min: 1,
        max: 1,
        default: null,
        applies_to_variants: null,
        allow_repeats: false,
        options: optionsOf('preparado'),
      },
      {
        key: 'shrimp',
        name: 'Camarón',
        min: 1,
        max: 1,
        default: null,
        applies_to_variants: needShrimp,
        allow_repeats: false,
        options: optionsOf('camaron'),
      },
    ],
    price_rules: types.map((t) => ({
      key: ruleKey(slug(product.nombre), slug(t.clave), []),
      variant: slug(t.clave),
      when: [],
      price_cents: toCents(t.precio),
    })),
  };
}

// ---------- Extras (complementos y refrescos): un producto simple cada uno ----------

function buildExtra(extra) {
  const key = slug(extra.nombre);
  return {
    key,
    name: extra.nombre,
    category: extra.seccion,
    station: stationOf(key),
    variants: [{ key: 'unit', name: 'Unidad', unit: 'unit' }],
    option_groups: [],
    price_rules: [
      {
        key: ruleKey(key, 'unit', []),
        variant: 'unit',
        when: [],
        price_cents: toCents(extra.precio),
      },
    ],
  };
}

// ---------- Todo el catálogo ----------

export function buildCatalog(menu) {
  const products = [];
  for (const product of menu.productos.filter(isActive).sort(byOrder)) {
    products.push(
      product.flujo === 'michelada'
        ? buildMichelada(menu, product)
        : buildMatrixProduct(menu, product),
    );
  }
  for (const extra of menu.extras.filter(isActive)) products.push(buildExtra(extra));
  return {
    catalog: 'menu-el-machin',
    description:
      'Menú de Mariscos El Machín en el modelo de catálogo de Umami. Lo genera build-catalog.mjs a partir de ' +
      'menu-default.json del repositorio público bayalad7/el-machin. Importes en centavos de MXN con IVA incluido.',
    currency: 'MXN',
    prices_include_tax: true,
    tax_rate_bps: 1600,
    products,
  };
}

// ---------- Línea de comandos ----------

// `import.meta.url` contra `process.argv[1]`: solo corre lo de abajo cuando se ejecuta este archivo directamente
// (y no cuando otro script lo importa, como hace verify.mjs).
if (process.argv[1] && fileURLToPath(import.meta.url) === process.argv[1]) {
  const [menuPath, outPath = `${here}el-machin/catalog.json`] = process.argv.slice(2);
  if (!menuPath) {
    console.error('Uso: node build-catalog.mjs <ruta/a/menu-default.json> [salida.json]');
    process.exit(2);
  }
  const catalog = buildCatalog(JSON.parse(readFileSync(menuPath, 'utf8')));
  writeFileSync(outPath, `${JSON.stringify(catalog, null, 2)}\n`);
  const rules = catalog.products.reduce((n, p) => n + p.price_rules.length, 0);
  console.log(`${outPath}: ${catalog.products.length} productos, ${rules} reglas de precio.`);
}
