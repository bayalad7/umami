// Pruebas de la vista previa del cliente con una pregunta que deja repetir una opción (P-088, sesión 1.4.2): el combo
// taquero se arma con contadores, no con casillas, y el precio sale con los recargos de cada taco.

import type { EditorProduct } from '@umami/domain';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';

import { CustomerPreview } from './CustomerPreview';

/** Ids fijos del combo de esta prueba (cualquier texto distinto sirve: la vista previa no habla con la API). */
const combo = {
  variant: 'variante-combo',
  tacos: 'grupo-tacos',
  pastor: 'opcion-pastor',
  bistec: 'opcion-bistec',
  rule: 'regla-combo',
};

/**
 * El combo taquero de la taquería de ejemplo, como lo ve el editor: 3 tacos de pastor o bistec (+$10.00 cada uno),
 * repetibles, y un solo precio de $120.00.
 */
const doc: EditorProduct = {
  category_id: 'categoria-combos',
  name: 'Combo taquero',
  description: null,
  station_kind: 'hot',
  tax_profile_id: 'perfil-iva',
  image_url: null,
  active: true,
  sort: 0,
  variants: [{ id: combo.variant, name: 'Combo', unit: 'unit' }],
  option_groups: [
    {
      id: combo.tacos,
      name: 'Tacos (3)',
      min: 3,
      max: 3,
      default_option_id: null,
      allow_repeats: true,
      variant_ids: null,
      options: [
        { id: combo.pastor, name: 'Pastor', price_delta_cents: 0 },
        { id: combo.bistec, name: 'Bistec', price_delta_cents: 1000 },
      ],
    },
  ],
  price_rules: [{ id: combo.rule, variant_id: null, price_cents: 12000, conditions: [] }],
};

const add = (option: string) => screen.getByRole('button', { name: `Agregar uno ${option}` });
const remove = (option: string) => screen.getByRole('button', { name: `Quitar uno ${option}` });

describe('CustomerPreview con opciones repetibles', () => {
  it('el combo se arma con contadores: 3 de pastor cuestan $120.00 y uno de bistec suma $10.00', async () => {
    render(<CustomerPreview doc={doc} />);
    // Un contador por opción, dentro de un grupo con nombre; ya no hay casillas.
    expect(screen.getByRole('group', { name: 'Tacos (3)' })).toBeInTheDocument();
    expect(screen.queryByRole('checkbox')).not.toBeInTheDocument();
    expect(screen.getByText('Falta elegir en «Tacos (3)».')).toBeInTheDocument();

    for (let i = 0; i < 3; i++) await userEvent.click(add('Pastor'));
    const total = () => screen.getByText('Precio para el cliente').parentElement;
    expect(total()).toHaveTextContent('$120.00');
    // Con 3 ya no se puede agregar otro taco.
    expect(add('Pastor')).toBeDisabled();
    expect(add('Bistec')).toBeDisabled();

    await userEvent.click(remove('Pastor'));
    await userEvent.click(add('Bistec'));
    expect(screen.getByRole('textbox', { name: 'Pastor' })).toHaveValue('2');
    expect(total()).toHaveTextContent('$130.00');
  });
});
