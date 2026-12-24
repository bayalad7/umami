// Pruebas de los controles que pide el editor del menú (sesión 1.3.5): ConfirmDialog, Select, Switch, TextArea y
// MoneyField. Como en controls.test.tsx, todo se busca por su papel y su nombre accesible, como lo haría una persona o
// un lector de pantalla.

import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it, vi } from 'vitest';

import { ConfirmDialog } from './ConfirmDialog';
import { MoneyField } from './MoneyField';
import { Select } from './Select';
import { Switch } from './Switch';
import { TextArea } from './TextArea';

describe('ConfirmDialog', () => {
  it('pregunta con su título, «Cancelar» recibe el foco y cada botón avisa lo suyo', async () => {
    const onConfirm = vi.fn();
    const onCancel = vi.fn();
    render(
      <ConfirmDialog
        isOpen
        title="¿Guardar los cambios?"
        confirmLabel="Guardar y publicar"
        onConfirm={onConfirm}
        onCancel={onCancel}
      >
        3 precios cambian
      </ConfirmDialog>,
    );
    const dialog = screen.getByRole('alertdialog', { name: '¿Guardar los cambios?' });
    expect(dialog).toHaveTextContent('3 precios cambian');
    expect(screen.getByRole('button', { name: 'Cancelar' })).toHaveFocus();
    await userEvent.click(screen.getByRole('button', { name: 'Guardar y publicar' }));
    expect(onConfirm).toHaveBeenCalledOnce();
    await userEvent.click(screen.getByRole('button', { name: 'Cancelar' }));
    expect(onCancel).toHaveBeenCalledOnce();
  });

  it('Esc es lo mismo que «Cancelar», salvo mientras la acción está en curso', async () => {
    const onCancel = vi.fn();
    const { rerender } = render(
      <ConfirmDialog
        isOpen
        title="¿Restaurar?"
        confirmLabel="Restaurar"
        onConfirm={vi.fn()}
        onCancel={onCancel}
      />,
    );
    await userEvent.keyboard('{Escape}');
    expect(onCancel).toHaveBeenCalledOnce();
    rerender(
      <ConfirmDialog
        isOpen
        isPending
        title="¿Restaurar?"
        confirmLabel="Restaurar"
        onConfirm={vi.fn()}
        onCancel={onCancel}
      />,
    );
    await userEvent.keyboard('{Escape}');
    expect(onCancel).toHaveBeenCalledOnce();
    expect(screen.getByRole('button', { name: 'Cancelar' })).toBeDisabled();
  });

  it('cerrada no pinta nada', () => {
    render(
      <ConfirmDialog
        isOpen={false}
        title="¿Guardar?"
        confirmLabel="Guardar"
        onConfirm={vi.fn()}
        onCancel={vi.fn()}
      />,
    );
    expect(screen.queryByRole('alertdialog')).not.toBeInTheDocument();
  });
});

describe('Select', () => {
  const options = [
    { id: 'c1', label: 'Ceviches' },
    { id: 'c2', label: 'Aguachiles' },
    { id: 'c3', label: 'Bebidas', isDisabled: true },
  ];

  it('muestra lo elegido, abre la lista y avisa la opción nueva por su id', async () => {
    const onChange = vi.fn();
    render(<Select label="Sección" options={options} value="c1" onChange={onChange} />);
    const button = screen.getByRole('button', { name: /Sección/ });
    expect(button).toHaveTextContent('Ceviches');
    await userEvent.click(button);
    await userEvent.click(screen.getByRole('option', { name: 'Aguachiles' }));
    expect(onChange).toHaveBeenCalledWith('c2');
  });

  it('una opción deshabilitada no se puede elegir', async () => {
    render(<Select label="Sección" options={options} value={null} onChange={vi.fn()} />);
    expect(screen.getByRole('button', { name: /Sección/ })).toHaveTextContent('Elige una opción');
    await userEvent.click(screen.getByRole('button', { name: /Sección/ }));
    expect(screen.getByRole('option', { name: 'Bebidas' })).toHaveAttribute(
      'aria-disabled',
      'true',
    );
  });

  it('con errorMessage dice qué hacer', () => {
    render(
      <Select
        label="Sección"
        options={options}
        value={null}
        onChange={vi.fn()}
        errorMessage="Elige la sección."
      />,
    );
    expect(screen.getByText('Elige la sección.')).toBeInTheDocument();
  });
});

describe('Switch', () => {
  it('es un interruptor con nombre y descripción; dice «Sí» o «No» además del color', async () => {
    const onChange = vi.fn();
    render(
      <Switch
        label="A la venta"
        description="Los clientes lo ven en el menú"
        isSelected={false}
        onChange={onChange}
      />,
    );
    const toggle = screen.getByRole('switch', { name: /A la venta/ });
    expect(toggle).not.toBeChecked();
    expect(toggle).toHaveAccessibleDescription('Los clientes lo ven en el menú');
    expect(screen.getByText('No')).toBeInTheDocument();
    await userEvent.click(toggle);
    expect(onChange).toHaveBeenCalledWith(true);
  });
});

describe('TextArea', () => {
  it('cuenta caracteres como el servidor («ñ» cuenta uno)', async () => {
    function Description() {
      const [value, setValue] = useState('');
      return <TextArea label="Descripción" value={value} onChange={setValue} maxLength={500} />;
    }
    render(<Description />);
    await userEvent.type(screen.getByRole('textbox', { name: 'Descripción' }), 'Piña');
    expect(screen.getByText('4 / 500')).toBeInTheDocument();
  });

  it('con errorMessage el campo es inválido', () => {
    render(<TextArea label="Descripción" errorMessage="Quita los caracteres raros." />);
    expect(screen.getByRole('textbox', { name: 'Descripción' })).toHaveAttribute(
      'aria-invalid',
      'true',
    );
  });
});

describe('MoneyField', () => {
  /** Un campo controlado, como en el editor: guarda los centavos y los muestra. */
  function Price({
    allowEmpty = false,
    minCents = 1,
  }: {
    allowEmpty?: boolean;
    minCents?: number;
  }) {
    const [cents, setCents] = useState<number | null>(23000);
    return (
      <>
        <MoneyField
          label="Precio de Pescado, Litro"
          valueCents={cents}
          onChange={setCents}
          allowEmpty={allowEmpty}
          minCents={minCents}
        />
        <output>{cents === null ? 'sin precio' : String(cents)}</output>
        <button
          type="button"
          onClick={() => {
            setCents(31000);
          }}
        >
          Restaurar
        </button>
      </>
    );
  }

  it('lo escrito llega en centavos y al salir se ve con dos decimales', async () => {
    render(<Price />);
    const input = screen.getByRole('textbox', { name: 'Precio de Pescado, Litro' });
    expect(input).toHaveValue('230.00');
    await userEvent.clear(input);
    await userEvent.type(input, '240.5');
    expect(screen.getByRole('status')).toHaveTextContent('24050');
    await userEvent.tab();
    expect(input).toHaveValue('240.50');
  });

  it('lo que no es un importe se queda con el último importe bueno y dice cómo escribirlo', async () => {
    render(<Price />);
    const input = screen.getByRole('textbox', { name: 'Precio de Pescado, Litro' });
    await userEvent.clear(input);
    // Al teclear, «2.3» ya era un importe ($2.30): el valor se queda con el último importe bueno.
    await userEvent.type(input, '2.3.0');
    expect(screen.getByRole('status')).toHaveTextContent(/^230$/);
    expect(input).toHaveAttribute('aria-invalid', 'true');
    expect(input).toHaveAccessibleDescription('Escribe el importe en pesos, por ejemplo 230.50.');
  });

  it('un precio de cero no se acepta', async () => {
    render(<Price />);
    const input = screen.getByRole('textbox', { name: 'Precio de Pescado, Litro' });
    await userEvent.clear(input);
    await userEvent.type(input, '0');
    expect(screen.getByRole('status')).toHaveTextContent('23000');
    expect(input).toHaveAccessibleDescription('El precio tiene que ser mayor que cero.');
  });

  it('con allowEmpty, vaciarlo es «sin precio»', async () => {
    render(<Price allowEmpty />);
    await userEvent.clear(screen.getByRole('textbox', { name: 'Precio de Pescado, Litro' }));
    expect(screen.getByRole('status')).toHaveTextContent('sin precio');
  });

  it('si el valor cambia desde afuera, el texto se rehace', async () => {
    render(<Price />);
    await userEvent.click(screen.getByRole('button', { name: 'Restaurar' }));
    expect(screen.getByRole('textbox', { name: 'Precio de Pescado, Litro' })).toHaveValue('310.00');
  });

  it('con hideLabel la etiqueta no se ve, pero sigue nombrando al campo', () => {
    render(
      <MoneyField
        label="Precio de Pulpo, Kilo"
        hideLabel
        valueCents={null}
        allowEmpty
        onChange={vi.fn()}
      />,
    );
    expect(screen.getByRole('textbox', { name: 'Precio de Pulpo, Kilo' })).toHaveValue('');
    expect(screen.getByText('Precio de Pulpo, Kilo')).toHaveClass('sr-only');
  });
});
