// check-routes.mjs — comprueba que TODA operación del contrato declare qué pide (permisos de la sesión 1.2.3).
//
// Uso:   node scripts/check-routes.mjs        (dentro de `pnpm --filter @umami/contracts test`)
// Sale:  0 si todo cuadra; 1 si no.
//
// Cómo funciona:
// 1. Lee `fixtures/routes.json`, la tabla de rutas que exporta la prueba de Go `TestRouteTableIsExported` desde
//    `backend/internal/httpapi/routes.go` (el router registra sus rutas desde esa misma tabla).
// 2. Comprueba que tenga exactamente las operaciones de `openapi.yaml` (ni falta ni sobra ninguna).
// 3. Comprueba que lo que pide cada ruta cuadre con su `security` en el contrato: `security: []` o con `{}` es pública;
//    `deviceCookie`/`deviceHeader` es de dispositivo; las demás piden sesión (con o sin permiso).
// 4. Comprueba que cada permiso esté en la tabla de `docs/src/conceptos/permisos.md` con los mismos roles que en Go, y si lo da
//    «Atender pedidos» (`order_takers`; sesión 1.5.2).
// 5. Comprueba que una ruta pida `Idempotency-Key` en Go (`idempotent`) si y solo si su operación lo declara en el
//    contrato (el parámetro `IdempotencyKey`; sesión 1.3.2).
// 6. Comprueba que lo que es de la empresa (una ruta con permiso sin `{branch_id}`, como `/v1/menu`) pida el permiso en
//    todas las sucursales de la persona (`all_branches`), y que solo esas lo hagan (sesión 1.3.1).
// 7. Comprueba que el validador sí detecta errores (casos inválidos): un validador que deja pasar todo no prueba nada.
//
// Por qué así: la prueba de que «ninguna ruta queda sin permiso declarado» no puede vivir solo en Go (Go no lee el
// contrato YAML sin una dependencia nueva), y tampoco solo aquí (aquí no se ve el router). La tabla exportada es el
// punto donde se encuentran, igual que las respuestas guardadas de `check-responses.mjs`.

import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { parse } from 'yaml';

const root = fileURLToPath(new URL('..', import.meta.url));
const openapi = parse(readFileSync(`${root}openapi.yaml`, 'utf8'));
const routes = JSON.parse(readFileSync(`${root}fixtures/routes.json`, 'utf8'));
const permisos = readFileSync(`${root}../docs/src/conceptos/permisos.md`, 'utf8');

const METHODS = ['get', 'put', 'post', 'delete', 'patch'];
const ROLES = ['ADM', 'CAJ', 'MES', 'COC', 'BAR', 'REP'];

/** Las operaciones del contrato: { "POST /v1/auth/login": operación }. */
function contractOperations(doc) {
  const ops = {};
  for (const [path, item] of Object.entries(doc.paths ?? {})) {
    for (const method of METHODS) {
      if (item[method]) ops[`${method.toUpperCase()} ${path}`] = item[method];
    }
  }
  return ops;
}

/** Qué debe pedir una operación según su `security` en el contrato. */
function expectedAccess(op) {
  const security = op.security ?? openapi.security ?? [];
  if (security.length === 0 || security.some((s) => Object.keys(s).length === 0)) return ['public'];
  if (security.some((s) => 'deviceCookie' in s || 'deviceHeader' in s)) return ['device'];
  return ['session', 'permission'];
}

/** La tabla de permisos de permisos.md: { ManageStaff: { roles: ['ADM'], orderTakers: false }, … }. */
function documentedPermissions(markdown) {
  const table = {};
  for (const line of markdown.split('\n')) {
    // | `ManageStaff` | ✔ | — | — | — | — | — | — | Qué deja hacer |  (la séptima es «Atender pedidos»)
    const m = line.match(/^\| `([A-Za-z]+)` \|((?: [✔—] \|){7})/);
    if (!m) continue;
    const marks = m[2]
      .split('|')
      .map((c) => c.trim())
      .filter(Boolean);
    table[m[1]] = {
      roles: ROLES.filter((_, i) => marks[i] === '✔'),
      orderTakers: marks[ROLES.length] === '✔',
    };
  }
  return table;
}

/** Revisa la tabla de rutas contra el contrato y la documentación; devuelve la lista de problemas. */
function check(routeRows, ops, documented) {
  const problems = [];
  const inRoutes = new Set();
  for (const r of routeRows) {
    const key = `${r.method} ${r.path}`;
    if (inRoutes.has(key)) problems.push(`${key} está dos veces en routes.json`);
    inRoutes.add(key);
    const op = ops[key];
    if (!op) {
      problems.push(`${key} está en routes.json pero no en openapi.yaml`);
      continue;
    }
    const allowed = expectedAccess(op);
    if (!allowed.includes(r.access)) {
      problems.push(
        `${key} pide «${r.access}» pero su security en el contrato dice ${allowed.join(' o ')}`,
      );
    }
    const declaresKey = (op.parameters ?? []).some(
      (p) => p.$ref === '#/components/parameters/IdempotencyKey',
    );
    if (declaresKey !== Boolean(r.idempotent))
      problems.push(
        declaresKey
          ? `${key}: el contrato pide Idempotency-Key y Go no la revisa (falta Idempotent en routeTable)`
          : `${key}: Go pide Idempotency-Key y el contrato no la declara`,
      );
    if (r.all_branches && r.access !== 'permission')
      problems.push(`${key}: all_branches solo tiene sentido en una ruta con permiso`);
    if (r.access === 'permission') {
      const ofBranch = r.path.includes('{branch_id}');
      if (!ofBranch && !r.all_branches)
        problems.push(
          `${key}: no lleva {branch_id}, así que tiene que pedir el permiso en todas las sucursales (all_branches)`,
        );
      if (ofBranch && r.all_branches)
        problems.push(
          `${key}: lleva {branch_id}, así que pide el permiso en esa sucursal, no en todas`,
        );
      const doc = documented[r.permission];
      if (!doc) problems.push(`${key}: el permiso ${r.permission} no está en permisos.md`);
      else if (doc.roles.join() !== (r.roles ?? []).join()) {
        problems.push(
          `${key}: ${r.permission} en Go lo dan ${(r.roles ?? []).join(', ')} y en permisos.md ${doc.roles.join(', ')}`,
        );
      } else if (doc.orderTakers !== Boolean(r.order_takers)) {
        problems.push(
          `${key}: Go y permisos.md no dicen lo mismo de si «Atender pedidos» da ${r.permission}`,
        );
      }
    }
  }
  for (const key of Object.keys(ops)) {
    if (!inRoutes.has(key))
      problems.push(`${key} está en openapi.yaml pero no declara qué pide (falta en routeTable)`);
  }
  return problems;
}

const ops = contractOperations(openapi);
const documented = documentedPermissions(permisos);
const failures = check(routes, ops, documented);
if (Object.keys(documented).length === 0)
  failures.push('No se encontró la tabla de permisos en permisos.md');

// Casos inválidos: el validador tiene que encontrar el problema.
const login = routes.find((r) => r.path === '/v1/auth/login');
const withPermission = routes.find((r) => r.access === 'permission');
const ofCompany = routes.find((r) => r.all_branches);
const withKey = routes.find((r) => r.idempotent);
const forOrderTakers = routes.find((r) => r.order_takers);
const invalid = [
  { name: 'falta una operación', rows: routes.slice(1) },
  {
    name: 'login pidiendo sesión',
    rows: routes.map((r) => (r === login ? { ...r, access: 'session' } : r)),
  },
  {
    name: 'roles distintos a permisos.md',
    rows: routes.map((r) => (r === withPermission ? { ...r, roles: ['CAJ'] } : r)),
  },
  {
    name: 'los pedidos sin «Atender pedidos»',
    rows: routes.map((r) => (r === forOrderTakers ? { ...r, order_takers: undefined } : r)),
  },
  {
    name: 'el menú de la empresa pidiendo el permiso en una sola sucursal',
    rows: routes.map((r) => (r === ofCompany ? { ...r, all_branches: undefined } : r)),
  },
  {
    name: 'una ruta de sucursal pidiendo el permiso en todas',
    rows: routes.map((r) => (r === withPermission ? { ...r, all_branches: true } : r)),
  },
  {
    name: 'una escritura sin Idempotency-Key en Go',
    rows: routes.map((r) => (r === withKey ? { ...r, idempotent: undefined } : r)),
  },
  {
    name: 'una ruta que no existe',
    rows: [...routes, { method: 'DELETE', path: '/v1/todo', access: 'public' }],
  },
];
for (const { name, rows } of invalid) {
  if (check(rows, ops, documented).length === 0)
    failures.push(`el validador dejó pasar un caso inválido: ${name}`);
}

if (failures.length > 0) {
  console.error('Las rutas no cuadran con el contrato o con permisos.md:');
  for (const f of failures) console.error(`  - ${f}`);
  process.exit(1);
}
const implemented = routes.filter((r) => !r.since).length;
console.log(
  `Rutas: las ${routes.length} operaciones de openapi.yaml declaran qué piden (${implemented} implementadas); ` +
    `${Object.keys(documented).length} permisos coinciden con permisos.md; ${invalid.length} casos inválidos se detectan.`,
);
