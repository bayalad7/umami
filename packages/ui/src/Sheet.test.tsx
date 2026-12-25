// Pruebas de Sheet: la hoja a pantalla completa donde el cliente arma un platillo (1.4.2). Como en las demás pruebas
// de @umami/ui, todo se busca por su papel y su nombre accesible, como lo haría un lector de pantalla.

import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';

import { Button } from './Button';
import { Sheet } from './Sheet';

describe('Sheet', () => {
  it('se anuncia con su título y muestra el contenido y la barra de abajo', () => {
    render(
      <Sheet
        isOpen
        title="Ceviche"
        onClose={vi.fn()}
        footer={<Button variant="primary">Agregar al pedido</Button>}
      >
        Elige el tamaño
      </Sheet>,
    );
    // El diálogo toma su nombre del encabezado (Heading slot="title").
    const sheet = screen.getByRole('dialog', { name: 'Ceviche' });
    expect(sheet).toHaveTextContent('Elige el tamaño');
    expect(screen.getByRole('heading', { name: 'Ceviche' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Agregar al pedido' })).toBeInTheDocument();
  });

  it('la flecha de arriba y la tecla Esc avisan que se quiere cerrar', async () => {
    const onClose = vi.fn();
    render(
      <Sheet isOpen title="Ceviche" backLabel="Volver al menú" onClose={onClose}>
        Elige el tamaño
      </Sheet>,
    );
    await userEvent.click(screen.getByRole('button', { name: 'Volver al menú' }));
    expect(onClose).toHaveBeenCalledOnce();
    await userEvent.keyboard('{Escape}');
    expect(onClose).toHaveBeenCalledTimes(2);
  });

  it('sin barra de abajo no dibuja el pie, y cerrada no dibuja nada', () => {
    const { rerender } = render(
      <Sheet isOpen title="Ceviche" onClose={vi.fn()}>
        Elige el tamaño
      </Sheet>,
    );
    // Por omisión, la flecha se llama «Volver».
    expect(screen.getByRole('button', { name: 'Volver' })).toBeInTheDocument();
    expect(screen.getByRole('dialog').querySelector('footer')).toBeNull();
    rerender(
      <Sheet isOpen={false} title="Ceviche" onClose={vi.fn()}>
        Elige el tamaño
      </Sheet>,
    );
    expect(screen.queryByRole('dialog')).toBeNull();
  });
});
