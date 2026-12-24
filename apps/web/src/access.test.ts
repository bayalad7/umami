// Pruebas de las guardas de apps/web (access.ts): quién entra a cada área y por qué no entra.

import { describe, expect, it } from 'vitest';

import {
  areaIds,
  areasOf,
  canEnter,
  isSafeRedirect,
  landing,
  menuEditAccess,
  type AreaId,
  type BranchRole,
} from './access';
import { ids, sessionWith } from './test/fake-api';

describe('canEnter', () => {
  // La tabla completa rol × área: cada rol abre solo sus áreas, y el administrador todas. Si alguien cambia `areas` en
  // access.ts, esta tabla dice qué cambió.
  const expected: Record<BranchRole, readonly AreaId[]> = {
    ADM: ['admin', 'caja', 'mesas', 'cocina', 'reparto'],
    CAJ: ['caja'],
    MES: ['mesas'],
    COC: ['cocina'],
    BAR: ['cocina'],
    REP: ['reparto'],
  };

  // `it.each` corre la misma prueba con cada fila: `$role` en el nombre la identifica en el reporte.
  it.each(Object.entries(expected).map(([role, open]) => ({ role: role as BranchRole, open })))(
    'el rol $role abre exactamente sus áreas',
    ({ role, open }) => {
      const session = sessionWith([role]);
      for (const area of areaIds) {
        const result = canEnter(session, ids.centro, area);
        expect({ area, ok: result.ok }).toEqual({ area, ok: open.includes(area) });
        if (!result.ok) {
          expect(result.reason).toBe('no-role');
        }
      }
    },
  );

  it('con dos roles abre las áreas de los dos', () => {
    const [branch] = sessionWith(['CAJ', 'MES']).branches;
    // `branches[0]` puede ser `undefined` para TypeScript (noUncheckedIndexedAccess): se revisa antes de usarla.
    if (branch === undefined) throw new Error('la sesión de ejemplo trae una sucursal');
    expect(areasOf(branch)).toEqual(['caja', 'mesas']);
  });

  it('sin sesión manda a la entrada', () => {
    expect(canEnter(null, ids.centro, 'caja')).toEqual({ ok: false, reason: 'no-session' });
  });

  it('con PIN temporal solo deja cambiar el PIN, aunque tenga el rol', () => {
    const session = sessionWith(['ADM'], { kind: 'pin', must_change_pin: true });
    expect(canEnter(session, ids.centro, 'admin')).toEqual({ ok: false, reason: 'pin-change' });
  });

  it('sin empresa elegida manda a elegirla', () => {
    const session = sessionWith([], { company: null, branches: [] });
    expect(canEnter(session, ids.centro)).toEqual({ ok: false, reason: 'no-company' });
  });

  it('una sucursal donde no trabaja es «no encontrada», igual que una que no existe', () => {
    expect(canEnter(sessionWith(['ADM']), ids.playa)).toEqual({ ok: false, reason: 'no-branch' });
    expect(canEnter(sessionWith(['ADM']), 'no-es-un-id')).toEqual({
      ok: false,
      reason: 'no-branch',
    });
  });

  it('un rol en una sucursal no abre el área en otra', () => {
    // Ana es administradora en Centro y solo mesera en Playa.
    const session = sessionWith(['ADM'], {
      branches: [
        { id: ids.centro, name: 'Centro', roles: ['ADM'], can_take_orders: true },
        { id: ids.playa, name: 'Playa', roles: ['MES'], can_take_orders: true },
      ],
    });
    expect(canEnter(session, ids.centro, 'admin').ok).toBe(true);
    expect(canEnter(session, ids.playa, 'admin')).toEqual({ ok: false, reason: 'no-role' });
    expect(canEnter(session, ids.playa, 'mesas').ok).toBe(true);
  });

  it('la portada de la sucursal solo pide trabajar ahí, con cualquier rol', () => {
    const result = canEnter(sessionWith(['REP']), ids.centro);
    expect(result.ok && result.branch.name).toBe('Centro');
  });
});

describe('landing', () => {
  it.each([
    { name: 'sin sesión, a la entrada', session: null, to: '/entrar' },
    {
      name: 'sin empresa, a elegirla',
      session: sessionWith([], { company: null, branches: [] }),
      to: '/empresa',
    },
    {
      name: 'con varias sucursales, a elegir',
      session: sessionWith(['ADM'], {
        branches: [
          { id: ids.centro, name: 'Centro', roles: ['ADM'], can_take_orders: true },
          { id: ids.playa, name: 'Playa', roles: ['ADM'], can_take_orders: true },
        ],
      }),
      to: '/sucursal',
    },
    {
      name: 'con empresa pero sin sucursales, a elegir (ahí se explica)',
      session: sessionWith([], { branches: [] }),
      to: '/sucursal',
    },
  ])('$name', ({ session, to }) => {
    expect(landing(session).to).toBe(to);
  });

  it('sin sesión, una tablet emparejada va a «¿Quién eres?»', () => {
    expect(landing(null, true).to).toBe('/tablet');
  });

  it('con PIN temporal, a cambiarlo antes que nada', () => {
    expect(landing(sessionWith(['MES'], { kind: 'pin', must_change_pin: true }), true).to).toBe(
      '/tablet/cambiar-pin',
    );
  });

  it('con una sola sucursal, directo a ella', () => {
    expect(landing(sessionWith(['CAJ']))).toEqual({ to: '/s/$branchId', branchId: ids.centro });
  });
});

describe('isSafeRedirect', () => {
  it.each([
    { path: '/s/123/caja?x=1', safe: true },
    { path: '/', safe: true },
    { path: undefined, safe: false },
    { path: 'https://otro.example/robar', safe: false },
    { path: '//otro.example/robar', safe: false },
    { path: '/\\otro.example', safe: false },
    // El navegador quita tabuladores y saltos de línea: estas dos son «//otro.example» para él.
    { path: '/\t/otro.example', safe: false },
    { path: '/\n/otro.example', safe: false },
    { path: 'javascript:alert(1)', safe: false },
  ])('$path → $safe', ({ path, safe }) => {
    expect(isSafeRedirect(path)).toBe(safe);
  });
});

describe('menuEditAccess', () => {
  const playa = { id: ids.playa, name: 'Playa', can_take_orders: false };
  it.each([
    ['administrador en su única sucursal', [{ ...playa, roles: ['ADM' as const] }], true, []],
    [
      'administrador en las dos',
      [
        { ...playa, roles: ['ADM' as const] },
        { ...playa, id: ids.centro, name: 'Centro', roles: ['ADM' as const, 'CAJ' as const] },
      ],
      true,
      [],
    ],
    [
      'administrador en una y cajero en otra',
      [
        { ...playa, roles: ['ADM' as const] },
        { ...playa, id: ids.centro, name: 'Centro', roles: ['CAJ' as const] },
      ],
      false,
      ['Centro'],
    ],
    ['sin sucursales', [], false, []],
  ])('%s', (_, branches, ok, missing) => {
    const access = menuEditAccess(sessionWith([], { branches }));
    expect(access.ok).toBe(ok);
    expect(access.ok ? [] : access.missingIn.map((b) => b.name)).toEqual(missing);
  });
});
