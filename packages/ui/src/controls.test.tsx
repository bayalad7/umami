// Pruebas de los controles y las piezas de pantalla de @umami/ui (sesión 1.3.4, P-028).
//
// Igual que en components.test.tsx, todo se busca como lo haría una persona: por su papel («campo de texto»,
// «opción», «botón») y por su nombre accesible. Si la prueba no encuentra el campo por su etiqueta, un lector de
// pantalla tampoco.

import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';

import { BottomBar } from './BottomBar';
import { Card, SectionTitle } from './Card';
import { Choice, ChoiceGroup } from './Choice';
import { DishTile } from './DishTile';
import { Stepper } from './Stepper';
import { SumRow } from './SumRow';
import { TextField } from './TextField';

describe('TextField', () => {
  it('la etiqueta nombra al campo y lo que se escribe llega a onChange', async () => {
    const onChange = vi.fn();
    render(<TextField label="Nombre para llamar" onChange={onChange} />);
    const input = screen.getByRole('textbox', { name: 'Nombre para llamar' });
    await userEvent.type(input, 'Ana');
    expect(onChange).toHaveBeenLastCalledWith('Ana');
  });

  it('la ayuda describe al campo mientras no hay error', () => {
    render(<TextField label="Teléfono" description="10 dígitos" />);
    const input = screen.getByRole('textbox', { name: 'Teléfono' });
    expect(input).toHaveAccessibleDescription('10 dígitos');
    expect(input).not.toHaveAttribute('aria-invalid');
  });

  it('con errorMessage el campo es inválido, el error lo describe y la ayuda se oculta', () => {
    render(
      <TextField label="Teléfono" description="10 dígitos" errorMessage="Escribe los 10 dígitos" />,
    );
    const input = screen.getByRole('textbox', { name: 'Teléfono' });
    expect(input).toHaveAttribute('aria-invalid', 'true');
    expect(input).toHaveAccessibleDescription('Escribe los 10 dígitos');
    expect(screen.queryByText('10 dígitos')).not.toBeInTheDocument();
  });

  it('el marcador de ejemplo no sustituye a la etiqueta', () => {
    render(<TextField label="Nota para la cocina" placeholder="Por ejemplo: sin cebolla" />);
    expect(screen.getByRole('textbox', { name: 'Nota para la cocina' })).toHaveAttribute(
      'placeholder',
      'Por ejemplo: sin cebolla',
    );
  });

  it('para el personal mide al menos 48 px; para el cliente, 44 px', () => {
    const { container, rerender } = render(<TextField label="Buscar" />);
    expect(container.querySelector('.min-h-touch-staff')).not.toBeNull();
    rerender(<TextField label="Buscar" size="customer" />);
    expect(container.querySelector('.min-h-touch-customer')).not.toBeNull();
  });
});

describe('ChoiceGroup de una opción', () => {
  it('es un grupo con nombre, elige una sola opción y avisa con una lista', async () => {
    const onChange = vi.fn();
    render(
      <ChoiceGroup label="Tamaño" description="Obligatorio · elige 1" onChange={onChange}>
        <Choice value="half" label="Medio kilo" />
        <Choice value="kilo" label="Kilo" extraCents={25000} />
      </ChoiceGroup>,
    );
    expect(screen.getByRole('radiogroup', { name: 'Tamaño' })).toBeInTheDocument();
    // El precio extra es parte del nombre de la opción: el lector lo lee junto con ella.
    const kilo = screen.getByRole('radio', { name: /Kilo.*\$250\.00/ });
    await userEvent.click(kilo);
    expect(kilo).toBeChecked();
    expect(onChange).toHaveBeenLastCalledWith(['kilo']);
    await userEvent.click(screen.getByRole('radio', { name: 'Medio kilo' }));
    expect(kilo).not.toBeChecked();
    expect(onChange).toHaveBeenLastCalledWith(['half']);
  });

  it('la elección inicial llega como lista, igual que en el modo de varias', () => {
    render(
      <ChoiceGroup label="Picor" defaultValue={['n2']}>
        <Choice value="n1" label="Nivel 1" />
        <Choice value="n2" label="Nivel 2" />
      </ChoiceGroup>,
    );
    expect(screen.getByRole('radio', { name: 'Nivel 2' })).toBeChecked();
    expect(screen.getByRole('radio', { name: 'Nivel 1' })).not.toBeChecked();
  });

  it('con hideLabel el nombre no se ve, pero el grupo lo conserva para el lector de pantalla', () => {
    const { container } = render(
      <ChoiceGroup label="Para dónde" hideLabel>
        <Choice value="here" label="Para comer aquí" />
        <Choice value="togo" label="Para llevar" />
      </ChoiceGroup>,
    );
    expect(screen.getByRole('radiogroup', { name: 'Para dónde' })).toBeInTheDocument();
    expect(container.querySelector('.sr-only')).toHaveTextContent('Para dónde');
  });
});

describe('ChoiceGroup de varias opciones', () => {
  it('son casillas: se eligen varias y una deshabilitada no responde', async () => {
    const onChange = vi.fn();
    render(
      <ChoiceGroup label="Formas de pago" selectionMode="multiple" onChange={onChange}>
        <Choice value="cash" label="Efectivo" />
        <Choice value="card" label="Tarjeta" />
        <Choice value="transfer" label="Transferencia" isDisabled />
      </ChoiceGroup>,
    );
    await userEvent.click(screen.getByRole('checkbox', { name: 'Efectivo' }));
    await userEvent.click(screen.getByRole('checkbox', { name: 'Tarjeta' }));
    expect(onChange).toHaveBeenLastCalledWith(['cash', 'card']);
    const transfer = screen.getByRole('checkbox', { name: 'Transferencia' });
    expect(transfer).toBeDisabled();
    await userEvent.click(transfer);
    expect(transfer).not.toBeChecked();
  });

  it('elegida se ve con palomita, no solo con color', () => {
    const { container } = render(
      <ChoiceGroup label="Extras" selectionMode="multiple" defaultValue={['ag']}>
        <Choice value="ag" label="Aguacate" />
        <Choice value="qs" label="Queso" />
      </ChoiceGroup>,
    );
    // Una sola palomita (un <svg>): la de la opción elegida.
    expect(container.querySelectorAll('svg')).toHaveLength(1);
    expect(screen.getByRole('checkbox', { name: 'Aguacate' })).toBeChecked();
  });
});

describe('Choice agotada o sin recargo', () => {
  it('agotada dice «Agotado», no se puede elegir y no es transparente', () => {
    render(
      <ChoiceGroup label="Marisco" size="customer">
        <Choice value="pescado" label="Pescado" />
        <Choice value="pulpo" label="Pulpo" soldOut />
      </ChoiceGroup>,
    );
    const pulpo = screen.getByRole('radio', { name: 'Pulpo Agotado' });
    expect(pulpo).toBeDisabled();
    // El estilo va en la etiqueta que envuelve al control: fondo hundido, nunca una opacidad.
    expect(pulpo.closest('label')?.className).not.toMatch(/opacity/);
  });

  it('un recargo de $0.00 no se escribe: «+ $0.00» no dice nada', () => {
    render(
      <ChoiceGroup label="Tortilla">
        <Choice value="maiz" label="Maíz" extraCents={0} />
        <Choice value="harina" label="Harina" extraCents={500} />
      </ChoiceGroup>,
    );
    expect(screen.getByRole('radio', { name: 'Maíz' })).toBeInTheDocument();
    expect(screen.getByRole('radio', { name: /^Harina \+/ })).toBeInTheDocument();
  });
});

describe('ChoiceGroup de una que se puede quitar (isClearable)', () => {
  it('elegir otra reemplaza a la anterior y tocar la elegida la quita', async () => {
    const onChange = vi.fn();
    render(
      <ChoiceGroup label="Queso" description="Opcional" isClearable onChange={onChange}>
        <Choice value="oaxaca" label="Oaxaca" extraCents={1000} />
        <Choice value="manchego" label="Manchego" extraCents={1200} />
      </ChoiceGroup>,
    );
    const oaxaca = screen.getByRole('checkbox', { name: /^Oaxaca/ });
    const manchego = screen.getByRole('checkbox', { name: /^Manchego/ });
    await userEvent.click(oaxaca);
    expect(onChange).toHaveBeenLastCalledWith(['oaxaca']);
    // Otra opción: nunca quedan dos elegidas.
    await userEvent.click(manchego);
    expect(onChange).toHaveBeenLastCalledWith(['manchego']);
    expect(oaxaca).not.toBeChecked();
    expect(manchego).toBeChecked();
    // La misma otra vez: queda sin elegir.
    await userEvent.click(manchego);
    expect(onChange).toHaveBeenLastCalledWith([]);
    expect(manchego).not.toBeChecked();
  });
});

describe('Stepper', () => {
  it('suma y resta de uno en uno y avisa la cantidad nueva', async () => {
    const onChange = vi.fn();
    render(<Stepper label="Cantidad" defaultValue={1} onChange={onChange} />);
    // React Aria suma la etiqueta del campo al nombre de cada botón: el lector dice qué cantidad cambia.
    await userEvent.click(screen.getByRole('button', { name: 'Agregar uno Cantidad' }));
    expect(onChange).toHaveBeenLastCalledWith(2);
    expect(screen.getByRole('textbox', { name: 'Cantidad' })).toHaveValue('2');
    await userEvent.click(screen.getByRole('button', { name: /^Quitar uno/ }));
    expect(onChange).toHaveBeenLastCalledWith(1);
  });

  it('en 1 no deja quitar más: borrar el platillo es otra acción', () => {
    render(<Stepper label="Cantidad" defaultValue={1} />);
    expect(screen.getByRole('button', { name: /^Quitar uno/ })).toBeDisabled();
    expect(screen.getByRole('button', { name: /^Agregar uno/ })).toBeEnabled();
  });

  it('en el máximo no deja agregar más', () => {
    render(<Stepper label="Cantidad" defaultValue={3} maxValue={3} />);
    expect(screen.getByRole('button', { name: /^Agregar uno/ })).toBeDisabled();
  });

  it('con hideLabel la etiqueta no se ve, pero sigue nombrando al campo', () => {
    render(<Stepper label="Cantidad de Ceviche de pescado" hideLabel defaultValue={2} />);
    expect(
      screen.getByRole('textbox', { name: 'Cantidad de Ceviche de pescado' }),
    ).toBeInTheDocument();
    expect(screen.getByText('Cantidad de Ceviche de pescado')).toHaveClass('sr-only');
  });
});

describe('DishTile', () => {
  it('es un botón con el nombre y el precio del platillo', async () => {
    const onPress = vi.fn();
    render(<DishTile name="Aguachile verde" cents={30000} onPress={onPress} />);
    const tile = screen.getByRole('button', { name: /Aguachile verde.*\$300\.00/ });
    await userEvent.click(tile);
    expect(onPress).toHaveBeenCalledTimes(1);
  });

  it('agotado dice «Agotado», no responde y no usa transparencia (contraste de 4.5:1 o más)', async () => {
    const onPress = vi.fn();
    render(<DishTile name="Tostada de pulpo" cents={9500} soldOut onPress={onPress} />);
    const tile = screen.getByRole('button', { name: /Tostada de pulpo.*Agotado/ });
    expect(tile).toBeDisabled();
    expect(tile.className).not.toMatch(/opacity/);
    await userEvent.click(tile);
    expect(onPress).not.toHaveBeenCalled();
  });
});

describe('Card, SectionTitle, SumRow y BottomBar', () => {
  // Prueba de tabla: el título es un encabezado del nivel que se pide (por omisión, 2).
  it.each<[2 | 3 | undefined, number]>([
    [undefined, 2],
    [2, 2],
    [3, 3],
  ])('SectionTitle con level=%s es un encabezado de nivel %i', (level, expected) => {
    render(
      <Card>
        <SectionTitle level={level} aside="Turno 42">
          Orden de mostrador
        </SectionTitle>
      </Card>,
    );
    expect(
      screen.getByRole('heading', { name: 'Orden de mostrador', level: expected }),
    ).toBeVisible();
    expect(screen.getByText('Turno 42')).toBeInTheDocument();
  });

  it('SumRow muestra el importe con el formato de Umami; el total va en negritas', () => {
    const { container } = render(<SumRow label="Total" cents={35000} strong />);
    expect(container.textContent).toBe('Total$350.00');
    expect(container.firstElementChild).toHaveClass('font-bold');
  });

  it('BottomBar queda pegada abajo con la acción adentro', () => {
    const { container } = render(
      <BottomBar>
        <button type="button">Continuar</button>
      </BottomBar>,
    );
    expect(container.firstElementChild).toHaveClass('sticky', 'bottom-0');
    expect(screen.getByRole('button', { name: 'Continuar' })).toBeInTheDocument();
  });
});
