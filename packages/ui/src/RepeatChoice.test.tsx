// Pruebas de RepeatChoiceGroup: el selector con contador de las preguntas que permiten repetir una opción (1.4.2, P-088).

import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it } from 'vitest';

import { RepeatChoice, RepeatChoiceGroup } from './RepeatChoice';
import { Stepper } from './Stepper';

/**
 * El combo taquero de la taquería de ejemplo: 3 tacos, de pastor, bistec (+$10.00) o suadero, repetibles. Guarda lo
 * elegido en su propio estado (como lo haría una pantalla) y lo muestra en `data-testid="elegido"` para revisarlo.
 */
function Combo({
  initial = [],
  soldOut = [],
  notOffered = [],
}: {
  initial?: string[];
  soldOut?: string[];
  notOffered?: string[];
}) {
  const [tacos, setTacos] = useState<string[]>(initial);
  const option = (value: string, label: string, extraCents?: number) => (
    <RepeatChoice
      value={value}
      label={label}
      extraCents={extraCents}
      soldOut={soldOut.includes(value)}
      canAdd={!notOffered.includes(value)}
    />
  );
  return (
    <>
      <RepeatChoiceGroup
        label="Tacos (3)"
        description="Elige 3 · puedes repetir"
        max={3}
        value={tacos}
        onChange={setTacos}
      >
        {option('pastor', 'Pastor')}
        {option('bistec', 'Bistec', 1000)}
        {option('suadero', 'Suadero')}
      </RepeatChoiceGroup>
      <output data-testid="elegido">{tacos.join(',')}</output>
    </>
  );
}

/** El botón «Agregar uno» de una opción: React Aria le suma el nombre de la opción («Agregar uno Pastor»). */
const add = (option: string) => screen.getByRole('button', { name: `Agregar uno ${option}` });
const remove = (option: string) => screen.getByRole('button', { name: `Quitar uno ${option}` });

describe('RepeatChoiceGroup', () => {
  it('se puede repetir una opción: 2 de pastor y 1 de suadero', async () => {
    render(<Combo />);
    await userEvent.click(add('Pastor'));
    await userEvent.click(add('Pastor'));
    await userEvent.click(add('Suadero'));
    expect(screen.getByTestId('elegido')).toHaveTextContent('pastor,pastor,suadero');
    expect(screen.getByRole('textbox', { name: 'Pastor' })).toHaveValue('2');
  });

  it('al llegar al máximo se apagan todos los «Agregar uno» y los «Quitar uno» siguen', async () => {
    render(<Combo initial={['pastor', 'pastor']} />);
    await userEvent.click(add('Bistec'));
    for (const option of ['Pastor', 'Bistec', 'Suadero']) expect(add(option)).toBeDisabled();
    await userEvent.click(remove('Pastor'));
    expect(screen.getByTestId('elegido')).toHaveTextContent('pastor,bistec');
    expect(add('Suadero')).toBeEnabled();
  });

  it('el grupo tiene nombre y regla, y dice cuántas lleva', async () => {
    render(<Combo initial={['pastor']} />);
    const group = screen.getByRole('group', { name: 'Tacos (3)' });
    expect(group).toHaveAccessibleDescription('Elige 3 · puedes repetir');
    expect(screen.getByText('Llevas 1 de 3')).toHaveAttribute('aria-live', 'polite');
    await userEvent.click(add('Suadero'));
    expect(screen.getByText('Llevas 2 de 3')).toBeInTheDocument();
  });

  it('el recargo describe al contador de su opción', () => {
    render(<Combo />);
    // El espacio entre «$» y el número viene de formatMoney; se compara sin fijarse en cuál espacio es.
    expect(screen.getByRole('textbox', { name: 'Bistec' })).toHaveAccessibleDescription(
      /\+ \$\s?10\.00/,
    );
  });

  it('agotada: lo dice con texto, no deja agregar y sí deja quitar lo que ya llevaba', async () => {
    render(<Combo initial={['suadero']} soldOut={['suadero']} />);
    expect(screen.getByRole('textbox', { name: 'Suadero' })).toHaveAccessibleDescription(
      'Agotado por hoy',
    );
    expect(add('Suadero')).toBeDisabled();
    await userEvent.click(remove('Suadero'));
    expect(screen.getByTestId('elegido')).toHaveTextContent('');
  });

  it('una opción que no se ofrece con lo elegido no deja agregar', () => {
    render(<Combo notOffered={['bistec']} />);
    expect(add('Bistec')).toBeDisabled();
    expect(add('Pastor')).toBeEnabled();
  });

  it('una RepeatChoice fuera de su grupo avisa con un error claro', () => {
    // React escribe el error en la consola además de lanzarlo; aquí solo importa que se lance.
    expect(() => render(<RepeatChoice value="pastor" label="Pastor" />)).toThrow(
      'RepeatChoice va dentro de un RepeatChoiceGroup',
    );
  });
});

describe('Stepper con descripción', () => {
  it('la descripción se ve bajo la etiqueta y describe al campo', () => {
    render(<Stepper label="Bistec" description="+ $10.00" defaultValue={0} minValue={0} />);
    expect(screen.getByRole('textbox', { name: 'Bistec' })).toHaveAccessibleDescription('+ $10.00');
  });
});
