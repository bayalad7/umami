import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { Notice } from './Notice';

describe('Notice', () => {
  it('muestra el mensaje con su ícono, sin interrumpir al lector de pantalla', () => {
    const { container } = render(<Notice>Hoy cerramos a las 17:00.</Notice>);
    expect(screen.getByText('Hoy cerramos a las 17:00.')).toBeInTheDocument();
    expect(container.querySelector('svg')).toHaveAttribute('aria-hidden', 'true');
    expect(screen.queryByRole('alert')).toBeNull();
  });

  it('vivo, se lee en cuanto aparece, sea un error o no', () => {
    render(
      <>
        <Notice isLive tone="error">
          No se pudo enviar.
        </Notice>
        <Notice isLive tone="warning">
          El precio cambió.
        </Notice>
      </>,
    );
    expect(screen.getAllByRole('alert').map((a) => a.textContent)).toEqual([
      'No se pudo enviar.',
      'El precio cambió.',
    ]);
  });
});
