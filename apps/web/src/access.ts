/**
 * Quién entra a dónde en apps/web: las áreas de cada rol y las guardas que deciden si una sesión puede abrir una
 * pantalla. Son funciones puras (sin React, sin red): reciben la sesión y responden; así se prueban con una tabla.
 *
 * Cómo funciona: la sesión (`GET /v1/auth/session`) trae las sucursales donde la persona trabaja y sus roles en cada
 * una. `canEnter` revisa, en orden, lo mismo que revisa la API (conceptos/permisos.md): que haya sesión, que no tenga
 * que cambiar su PIN, que haya elegido empresa, que trabaje en esa sucursal y que alguno de sus roles abra el área.
 *
 * Por qué así: la API es la que protege los datos (cada ruta pide su permiso); estas guardas solo evitan mostrar una
 * pantalla que no le sirve a la persona y que ni siquiera se descargue el código de un área que no es suya. Si un día
 * difieren, manda la API: la pantalla recibiría un `403` y lo mostraría.
 *
 * @packageDocumentation
 */

import type { Schemas } from '@umami/api-client';
import type { AppIconName } from '@umami/ui';

/** La sesión tal como la responde la API. */
export type Session = Schemas['Session'];

/** Una sucursal de la sesión, con los roles de la persona ahí. */
export type SessionBranch = Schemas['SessionBranch'];

/** Un rol de sucursal: `ADM`, `CAJ`, `MES`, `COC`, `BAR` o `REP`. */
export type BranchRole = Schemas['BranchRole'];

/**
 * Las áreas del personal: cada una es una parte de la app con sus pantallas, que se carga bajo demanda.
 *
 * Concepto — `as const`: TypeScript toma los textos exactos (`'admin'`, `'caja'`…) en lugar de `string`, y con
 * `(typeof areaIds)[number]` se vuelven la unión `'admin' | 'caja' | …`.
 */
export const areaIds = ['admin', 'caja', 'mesas', 'cocina', 'reparto'] as const;

/** Un área: `'admin' | 'caja' | 'mesas' | 'cocina' | 'reparto'`. También es su tramo en la dirección (`/s/…/caja`). */
export type AreaId = (typeof areaIds)[number];

/** Lo que se sabe de cada área: cómo se llama, su ícono, quién entra y cuándo llegan sus pantallas. */
export interface Area {
  /** El nombre en la navegación. */
  readonly label: string;
  /** Una línea que dice para qué sirve. */
  readonly description: string;
  /** Su ícono del vocabulario de @umami/ui. */
  readonly icon: AppIconName;
  /** Los roles que la abren (basta con uno). */
  readonly roles: readonly BranchRole[];
  /** La sesión en que llegan sus pantallas de verdad (hasta entonces muestra un aviso). */
  readonly arrives: string;
}

/**
 * Las áreas y quién entra a cada una.
 *
 * El administrador (`ADM`) entra a todas: supervisa la operación y cubre a quien falte. Lo que puede **hacer** dentro
 * de cada una lo sigue decidiendo la API con sus permisos. Cocina y barra comparten área: la pantalla filtra por
 * estación (las estaciones de la sucursal).
 *
 * Concepto — `Record<AreaId, Area>`: un objeto con exactamente una entrada por área; si se agrega un área a `areaIds`
 * y no aquí, TypeScript marca el error.
 */
export const areas: Readonly<Record<AreaId, Area>> = {
  admin: {
    label: 'Administración',
    description: 'Menú, personal, dispositivos y ajustes de la sucursal',
    icon: 'settings',
    roles: ['ADM'],
    arrives: '1.3.5',
  },
  caja: {
    label: 'Caja',
    description: 'Turnos, cobros, mostrador y cortes',
    icon: 'cash',
    roles: ['CAJ', 'ADM'],
    arrives: '2.3',
  },
  mesas: {
    label: 'Mesas',
    description: 'Órdenes de la sala y entregas',
    icon: 'dineIn',
    roles: ['MES', 'ADM'],
    arrives: '2.1',
  },
  cocina: {
    label: 'Cocina y barra',
    description: 'Comandas por estación',
    icon: 'kitchen',
    roles: ['COC', 'BAR', 'ADM'],
    arrives: '2.2',
  },
  reparto: {
    label: 'Reparto',
    description: 'Entregas a domicilio',
    icon: 'delivery',
    roles: ['REP', 'ADM'],
    arrives: '3.5',
  },
};

/**
 * Por qué no se puede entrar. Cada motivo lleva a un lugar distinto:
 * - `no-session`: a la pantalla de entrada;
 * - `pin-change`: a cambiar el PIN temporal (tablet, CU-023);
 * - `no-company`: a elegir empresa;
 * - `no-branch`: «no encontramos esa sucursal» (la misma respuesta si no existe o si no trabaja ahí, como la API);
 * - `no-role`: «no tienes acceso a esta área».
 */
export type DenyReason = 'no-session' | 'pin-change' | 'no-company' | 'no-branch' | 'no-role';

/**
 * Lo que responde {@link canEnter}: o se puede entrar (y trae la sesión y su sucursal), o no y por qué.
 *
 * Concepto — unión discriminada: los dos casos comparten el campo `ok`; al revisar `if (result.ok)`, TypeScript sabe
 * cuál de los dos es y deja leer `branch` solo donde existe.
 */
export type EnterResult =
  | { readonly ok: true; readonly session: Session; readonly branch: SessionBranch }
  | { readonly ok: false; readonly reason: DenyReason };

/** Los roles de la persona que abren un área. */
export function rolesFor(area: AreaId): readonly BranchRole[] {
  return areas[area].roles;
}

/** Si alguno de los roles de la persona en esa sucursal abre el área. */
export function opensArea(branch: SessionBranch, area: AreaId): boolean {
  return branch.roles.some((role) => rolesFor(area).includes(role));
}

/** Las áreas que la persona puede abrir en una sucursal, en el orden de {@link areaIds}. */
export function areasOf(branch: SessionBranch): AreaId[] {
  return areaIds.filter((area) => opensArea(branch, area));
}

/**
 * Decide si una sesión puede entrar a una sucursal y, si se pide, a un área de ella.
 *
 * @param session La sesión actual, o `null` si no hay.
 * @param branchId La sucursal de la dirección (`/s/<branchId>/…`).
 * @param area El área, o nada para la portada de la sucursal (basta con trabajar ahí).
 *
 * @example
 * const result = canEnter(session, branchId, 'caja');
 * if (!result.ok && result.reason === 'no-role') { … }
 */
export function canEnter(session: Session | null, branchId: string, area?: AreaId): EnterResult {
  if (session === null) {
    return { ok: false, reason: 'no-session' };
  }
  // Una sesión con PIN temporal solo puede cambiarlo (la API responde 403 PIN_CHANGE_REQUIRED a todo lo demás).
  if (session.must_change_pin) {
    return { ok: false, reason: 'pin-change' };
  }
  if (session.company === null) {
    return { ok: false, reason: 'no-company' };
  }
  // `find` devuelve la primera que cumple, o `undefined` si ninguna.
  const branch = session.branches.find((candidate) => candidate.id === branchId);
  if (branch === undefined) {
    return { ok: false, reason: 'no-branch' };
  }
  if (area !== undefined && !opensArea(branch, area)) {
    return { ok: false, reason: 'no-role' };
  }
  return { ok: true, session, branch };
}

/**
 * A dónde lleva la raíz (`/`) según la sesión: la entrada, «¿Quién eres?» en una tablet, cambiar el PIN temporal, elegir
 * empresa, elegir sucursal o la única sucursal.
 *
 * Concepto — tipo de retorno como unión de objetos: cada caso dice a qué ruta ir y, si la ruta lleva la sucursal,
 * cuál; el router lo convierte en una redirección.
 */
export type Landing =
  | { readonly to: '/entrar' }
  | { readonly to: '/tablet' }
  | { readonly to: '/tablet/cambiar-pin' }
  | { readonly to: '/empresa' }
  | { readonly to: '/sucursal' }
  | { readonly to: '/s/$branchId'; readonly branchId: string };

/**
 * Calcula {@link Landing}.
 *
 * @param session La sesión, o `null` si no hay.
 * @param paired Si este navegador es un dispositivo emparejado de la sucursal (`GET /v1/device`): sin sesión, una
 *   tablet va a elegir a la persona y a su PIN; cualquier otro equipo, a la entrada con correo.
 *
 * Con una sola sucursal va directo a ella; con varias (o ninguna), a elegir.
 */
export function landing(session: Session | null, paired = false): Landing {
  if (session === null) {
    return paired ? { to: '/tablet' } : { to: '/entrar' };
  }
  if (session.must_change_pin) {
    return { to: '/tablet/cambiar-pin' };
  }
  if (session.company === null) {
    return { to: '/empresa' };
  }
  const [only, ...others] = session.branches;
  if (only !== undefined && others.length === 0) {
    return { to: '/s/$branchId', branchId: only.id };
  }
  return { to: '/sucursal' };
}

/**
 * Si una dirección de regreso (`?redirect=…` de la entrada) es de esta misma app. Evita que un enlace armado por otro
 * mande a la persona, ya con sesión, a un sitio ajeno («redirección abierta»).
 *
 * Cómo funciona: se resuelve como lo haría el navegador (`new URL`) sobre un dominio inventado y se revisa que siga en
 * él. Así también caen `//otro.sitio`, `/\otro.sitio` y las rutas con tabuladores o saltos de línea, que el navegador
 * quita antes de leerlas (`/<tab>/otro.sitio` es `//otro.sitio`), sin tener que adivinar cada truco.
 */
export function isSafeRedirect(path: string | undefined): path is string {
  const here = 'https://umami.invalid';
  return (
    path?.startsWith('/') === true &&
    URL.canParse(path, here) &&
    new URL(path, here).origin === here
  );
}

/**
 * Si la persona puede editar el menú de la empresa, y si no, en qué sucursales le falta: el menú es uno para todas
 * las sucursales, así que la API lo deja cambiar solo a quien es administrador (`ADM`, permiso `ManageMenu`) en
 * **todas** las sucursales donde trabaja (`CanEverywhere` en Go, conceptos/permisos.md). El administrador de una sola
 * sucursal sí cambia lo de la suya: sus precios propios, agotados y estaciones (tramo C de la 1.3.5).
 *
 * Concepto — unión discriminada otra vez: con `ok: false` viene la lista de sucursales donde no es administrador, para
 * que la pantalla explique por qué no puede, con nombres.
 */
export type MenuEditAccess =
  { readonly ok: true } | { readonly ok: false; readonly missingIn: readonly SessionBranch[] };

/** Calcula {@link MenuEditAccess} con la sesión (sin sucursales, no puede: no hay dónde aplicar el menú). */
export function menuEditAccess(session: Session): MenuEditAccess {
  const missingIn = session.branches.filter((b) => !b.roles.includes('ADM'));
  return session.branches.length > 0 && missingIn.length === 0
    ? { ok: true }
    : { ok: false, missingIn };
}
