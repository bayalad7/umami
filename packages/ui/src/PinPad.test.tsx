// Pruebas del teclado del PIN (PinPad.tsx). Se usa como en una pantalla: con el valor guardado en un estado de React.

import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it, vi } from 'vitest';

import { PinPad, type PinPadProps } from './PinPad';

/** Un PinPad con su estado, como lo usa una pantalla; `onSubmit` recibe el PIN escrito. */
function Harness(props: Partial<PinPadProps> & { onSubmitPin?: (pin: string) => void }) {
  const [pin, setPin] = useState('');
  return (
    <PinPad
      label="PIN de Lupe"
      value={pin}
      onChange={setPin}
      onSubmit={() => props.onSubmitPin?.(pin)}
      {...props}
    />
  );
}

/** Toca las teclas de los números de `digits`, uno por uno. */
async function press(digits: string) {
  for (const digit of digits) {
    await userEvent.click(screen.getByRole('button', { name: digit }));
  }
}

describe('PinPad', () => {
  it('nunca muestra los números: dice cuántos van', async () => {
    render(<Harness />);
    await press('482');
    expect(screen.getByText('3 de 6 números')).toBeInTheDocument();
    // Los números solo están en las teclas, no en lo escrito.
    expect(screen.queryByText('482')).not.toBeInTheDocument();
  });

  it('enviar se habilita con 4 números y entrega el PIN', async () => {
    const onSubmitPin = vi.fn();
    render(<Harness onSubmitPin={onSubmitPin} />);
    const enter = screen.getByRole('button', { name: 'Entrar' });
    await press('482');
    expect(enter).toBeDisabled();
    await press('6');
    expect(enter).toBeEnabled();
    await userEvent.click(enter);
    expect(onSubmitPin).toHaveBeenCalledWith('4826');
  });

  it('con 6 números no agrega más y los ceros a la izquierda se conservan', async () => {
    const onSubmitPin = vi.fn();
    render(<Harness onSubmitPin={onSubmitPin} />);
    await press('0012345');
    expect(screen.getByRole('button', { name: '9' })).toBeDisabled();
    await userEvent.click(screen.getByRole('button', { name: 'Entrar' }));
    expect(onSubmitPin).toHaveBeenCalledWith('001234');
  });

  it('borrar quita el último número y «Borrar todo» los quita todos', async () => {
    render(<Harness />);
    await press('4826');
    await userEvent.click(screen.getByRole('button', { name: 'Borrar un número' }));
    expect(screen.getByText('3 de 6 números')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Borrar todo' }));
    expect(screen.getByText('0 de 6 números')).toBeInTheDocument();
  });

  it('con el foco en el teclado se escribe con un teclado físico', async () => {
    render(<Harness />);
    screen.getByRole('group', { name: 'PIN de Lupe' }).focus();
    await userEvent.keyboard('73{Backspace}9');
    expect(screen.getByText('2 de 6 números')).toBeInTheDocument();
  });

  it('el error se anuncia con su texto y deshabilitado no deja escribir', () => {
    render(<Harness errorMessage="PIN incorrecto. Vuelve a intentarlo." isDisabled />);
    expect(screen.getByRole('alert')).toHaveTextContent('PIN incorrecto. Vuelve a intentarlo.');
    expect(screen.getByRole('button', { name: '5' })).toBeDisabled();
  });
});
