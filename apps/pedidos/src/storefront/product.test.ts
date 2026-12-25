// Las reglas sin pantalla de la hoja del platillo: qué dice cada pregunta y qué falta (CU-042).

import { describe, expect, it } from 'vitest';

import { groupRule, selectionsFor, whatIsMissing, type PublicGroup } from './product';

describe('groupRule', () => {
  // Prueba de tabla: cada fila es un mínimo, un máximo, si deja repetir y lo que se dice junto al nombre.
  it.each([
    { min: 1, max: 1, repeats: false, says: 'Elige 1' },
    { min: 3, max: 3, repeats: false, says: 'Elige 3' },
    { min: 1, max: 4, repeats: false, says: 'Obligatorio · hasta 4' },
    { min: 2, max: 4, repeats: false, says: 'Elige de 2 a 4' },
    { min: 0, max: 1, repeats: false, says: 'Opcional' },
    { min: 0, max: 2, repeats: false, says: 'Opcional · hasta 2' },
    { min: 3, max: 3, repeats: true, says: 'Elige 3 · puedes repetir' },
  ])(
    'mínimo $min y máximo $max (repetir: $repeats) dice «$says»',
    ({ min, max, repeats, says }) => {
      expect(groupRule({ min, max, allow_repeats: repeats })).toBe(says);
    },
  );
});

describe('whatIsMissing', () => {
  const picor = { id: 'picor', name: 'Picor' } as PublicGroup;

  it('con precio no falta nada', () => {
    expect(
      whatIsMissing({ ok: true, unitPriceCents: 100, lineTotalCents: 100, ruleId: 'r' }, [picor]),
    ).toBeNull();
  });

  it('una pregunta obligatoria sin respuesta dice cuál y en qué grupo está', () => {
    expect(
      whatIsMissing({ ok: false, error: { code: 'MISSING_REQUIRED_OPTION', groupId: 'picor' } }, [
        picor,
      ]),
    ).toEqual({ message: 'Falta elegir Picor.', groupId: 'picor' });
  });

  it('agotado mientras se armaba: no apunta a ninguna pregunta', () => {
    expect(whatIsMissing({ ok: false, error: { code: 'PRODUCT_UNAVAILABLE' } }, [picor])).toEqual({
      message: 'Se agotó por hoy: ya no se puede pedir.',
    });
  });
});

describe('selectionsFor', () => {
  // El marisco del ceviche: pescado, camarón y pulpo; el picor con «Sin picante» por omisión.
  const option = (id: string, soldOut = false) => ({
    id,
    name: id,
    price_delta_cents: 0,
    sold_out: soldOut,
  });
  const marisco = {
    id: 'marisco',
    options: [option('pescado'), option('camaron'), option('pulpo', true)],
    default_option_id: null,
  } as unknown as PublicGroup;
  const picor = {
    id: 'picor',
    options: [option('sin-picante', true), option('nivel-1')],
    default_option_id: 'sin-picante',
  } as unknown as PublicGroup;

  it('lo que tocó el cliente o, si no tocó la pregunta, su respuesta por omisión', () => {
    const live = { ...picor, options: [option('sin-picante'), option('nivel-1')] };
    expect(selectionsFor([marisco, live], { marisco: ['pescado'] })).toEqual({
      marisco: ['pescado'],
      picor: ['sin-picante'],
    });
  });

  it('una respuesta que se agotó con la hoja abierta, o una por omisión agotada, deja de contar', () => {
    expect(selectionsFor([marisco, picor], { marisco: ['pescado', 'pulpo'] })).toEqual({
      marisco: ['pescado'],
      picor: [],
    });
  });
});
