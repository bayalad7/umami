// Pruebas de los componentes de @umami/ui.
//
// Cómo se prueba: Testing Library pinta el componente en un navegador simulado (jsdom) y lo busca COMO LO HARÍA UNA
// PERSONA: por su papel («botón», «imagen») y por su nombre accesible, no por clases de CSS. Si una prueba no
// encuentra un botón por su nombre, un lector de pantalla tampoco.

import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';

import { Button, IconButton, LinkButton } from './Button';
import { Icon, appIcons } from './icons';
import { Logo } from './Logo';
import { Money } from './Money';
import { LateBadge, StatusBadge, statusLabels } from './StatusBadge';
import type { OperationStatus } from './StatusBadge';
import { colors, themeNames } from './tokens';

describe('StatusBadge', () => {
  // Prueba de tabla: los cinco estados, cada uno con su texto en español y su ícono.
  it.each<[OperationStatus, string]>([
    ['pending', 'Pendiente'],
    ['preparing', 'En preparación'],
    ['ready', 'Listo'],
    ['delivered', 'Entregado'],
    ['cancelled', 'Cancelado'],
  ])('el estado %s se lee «%s» y lleva ícono (nunca solo color)', (status, label) => {
    const { container } = render(<StatusBadge status={status} />);
    // El texto está visible…
    expect(screen.getByText(label)).toBeInTheDocument();
    // …y hay un ícono (un <svg>), oculto para el lector porque el texto ya lo dice.
    const svg = container.querySelector('svg');
    expect(svg).not.toBeNull();
    expect(svg).toHaveAttribute('aria-hidden', 'true');
  });

  it('acepta el texto y el ícono de quien lo lee, con el color del estado', () => {
    render(<StatusBadge status="ready" label="Listo para recoger" icon="pickup" />);
    expect(screen.getByText('Listo para recoger')).toHaveClass('bg-status-ready');
    expect(screen.queryByText('Listo')).toBeNull();
  });

  it('statusLabels tiene el mismo texto que la insignia', () => {
    expect(statusLabels.cancelled).toBe('Cancelado');
  });

  it('«retrasado» no es un estado: es una condición que se muestra con LateBadge (conceptos/estados.md)', () => {
    expect(Object.keys(statusLabels)).toEqual([
      'pending',
      'preparing',
      'ready',
      'delivered',
      'cancelled',
    ]);
  });
});

describe('LateBadge', () => {
  it('dice «Retrasado» con su ícono y el color de la condición', () => {
    const { container } = render(<LateBadge />);
    const badge = screen.getByText('Retrasado');
    expect(badge).toHaveClass('bg-status-late');
    expect(container.querySelector('svg')).toHaveAttribute('aria-hidden', 'true');
  });

  // Prueba de tabla: los minutos solo se muestran si son un entero mayor que cero.
  it.each<[number | undefined, string]>([
    [8, 'Retrasado · +8 min'],
    [undefined, 'Retrasado'],
    [0, 'Retrasado'],
    [-3, 'Retrasado'],
    [2.5, 'Retrasado'],
  ])('con minutes=%s se lee «%s»', (minutes, text) => {
    const { container } = render(<LateBadge minutes={minutes} />);
    expect(container.textContent).toBe(text);
  });

  it('va junto a la insignia del estado: un platillo puede estar en preparación y retrasado a la vez', () => {
    render(
      <>
        <StatusBadge status="preparing" />
        <LateBadge minutes={8} />
      </>,
    );
    expect(screen.getByText('En preparación')).toBeInTheDocument();
    expect(screen.getByText('Retrasado · +8 min')).toBeInTheDocument();
  });
});

describe('Money', () => {
  it('muestra los centavos con el formato de Umami y cifras tabulares', () => {
    const { container } = render(<Money cents={125000} />);
    const el = container.querySelector('span');
    // Se compara el texto exacto: getByText normaliza los espacios y no distinguiría el espacio que no se parte.
    expect(el?.textContent).toBe('$1 250.00');
    expect(el).toHaveClass('tabular-nums');
  });

  it('con un importe que no es de centavos enteros muestra «—» y registra el error, sin romper la pantalla', () => {
    // vi.spyOn reemplaza console.error durante la prueba para comprobar que se llamó (y no ensuciar la salida).
    const spy = vi.spyOn(console, 'error').mockImplementation(() => undefined);
    const { container } = render(<Money cents={185.5} />);
    expect(container.textContent).toBe('—');
    expect(container.querySelector('span')).toHaveAttribute('aria-label', 'Importe no disponible');
    expect(spy).toHaveBeenCalled();
    spy.mockRestore();
  });
});

describe('Button', () => {
  it('llama a onPress al tocarlo', async () => {
    const onPress = vi.fn();
    render(<Button onPress={onPress}>Enviar a cocina</Button>);
    await userEvent.click(screen.getByRole('button', { name: 'Enviar a cocina' }));
    expect(onPress).toHaveBeenCalledTimes(1);
  });

  it('mientras carga ignora más toques: un cajero que toca dos veces no cobra dos veces', async () => {
    const onPress = vi.fn();
    render(
      <Button onPress={onPress} isPending>
        Cobrar $1 250.00
      </Button>,
    );
    const button = screen.getByRole('button', { name: /Cobrar/ });
    await userEvent.click(button);
    await userEvent.click(button);
    expect(onPress).not.toHaveBeenCalled();
  });

  it('variante peligro usa el color de sistema «error», no el del estado «cancelado»', () => {
    render(<Button variant="danger">Cancelar pedido</Button>);
    const button = screen.getByRole('button', { name: 'Cancelar pedido' });
    expect(button).toHaveClass('bg-error');
    expect(button).not.toHaveClass('bg-status-cancelled');
  });

  it('deshabilitado no responde', async () => {
    const onPress = vi.fn();
    render(
      <Button onPress={onPress} isDisabled>
        Dividir cuenta
      </Button>,
    );
    const button = screen.getByRole('button', { name: 'Dividir cuenta' });
    expect(button).toBeDisabled();
    await userEvent.click(button);
    expect(onPress).not.toHaveBeenCalled();
  });

  it('responde al teclado (Enter) igual que al toque', async () => {
    const onPress = vi.fn();
    render(<Button onPress={onPress}>Enviar a cocina</Button>);
    await userEvent.tab();
    await userEvent.keyboard('{Enter}');
    expect(onPress).toHaveBeenCalledTimes(1);
  });
});

describe('IconButton', () => {
  it('un botón de solo ícono tiene nombre para el lector de pantalla', () => {
    render(<IconButton icon="close" label="Cerrar" />);
    expect(screen.getByRole('button', { name: 'Cerrar' })).toBeInTheDocument();
  });
});

describe('Icon', () => {
  it('sin label es decoración; con label es una imagen con nombre', () => {
    const { container } = render(<Icon name="ready" />);
    expect(container.querySelector('svg')).toHaveAttribute('aria-hidden', 'true');
    render(<Icon name="close" label="Cerrar" />);
    expect(screen.getByRole('img', { name: 'Cerrar' })).toBeInTheDocument();
  });

  it('el vocabulario tiene los íconos de campos y botones de los bocetos (0.2.5)', () => {
    for (const s of ['search', 'phone', 'location', 'cash', 'edit', 'forward', 'split', 'pickup']) {
      expect(appIcons).toHaveProperty(s);
    }
  });

  it('los cinco estados de operación y la condición «retrasado» están en el vocabulario', () => {
    for (const s of ['pending', 'preparing', 'ready', 'delivered', 'cancelled', 'late']) {
      expect(appIcons).toHaveProperty(s);
    }
  });
});

describe('Logo', () => {
  it('es una imagen llamada «Umami» con el punto de acento en pitaya y el resto en tinta', () => {
    const { container } = render(<Logo />);
    expect(screen.getByRole('img', { name: 'Umami' })).toBeInTheDocument();
    const fills = [...container.querySelectorAll('circle')].map((c) => c.getAttribute('fill'));
    expect(fills).toEqual([
      'var(--color-accent)',
      'var(--color-ink)',
      'var(--color-ink)',
      'var(--color-ink)',
      'var(--color-ink)',
    ]);
  });

  // Prueba de tabla: las tres versiones; las que llevan nombre tienen un trazo y son más anchas que altas.
  it.each<['isotipo' | 'horizontal' | 'apilado', boolean]>([
    ['isotipo', false],
    ['horizontal', true],
    ['apilado', true],
  ])('la versión %s lleva el nombre escrito: %s', (variant, withName) => {
    const { container } = render(<Logo variant={variant} size={40} />);
    const svg = container.querySelector('svg');
    expect(svg?.getAttribute('height')).toBe('40');
    expect(container.querySelectorAll('circle')).toHaveLength(5);
    expect(container.querySelector('path') !== null).toBe(withName);
    if (variant === 'horizontal') expect(Number(svg?.getAttribute('width'))).toBeGreaterThan(40);
  });

  it('junto al nombre escrito (title={null}) queda oculto para no leerse dos veces', () => {
    const { container } = render(<Logo title={null} />);
    expect(container.querySelector('svg')).toHaveAttribute('aria-hidden', 'true');
  });
});

describe('tokens para React Native', () => {
  it('cada tema tiene los mismos colores, en hexadecimal #RRGGBB', () => {
    const names = Object.keys(colors.light);
    for (const theme of themeNames) {
      expect(Object.keys(colors[theme])).toEqual(names);
      for (const hex of Object.values(colors[theme])) expect(hex).toMatch(/^#[0-9A-F]{6}$/);
    }
  });

  it('la tinta y la pitaya del tema claro son las de la marca', () => {
    expect(colors.light.ink).toBe('#16213A');
    expect(colors.light.accent).toBe('#D6336C');
  });
});

describe('LinkButton', () => {
  it('es un enlace de verdad, con su dirección y el tamaño táctil de un botón', () => {
    render(
      <LinkButton href="https://wa.me/520000000000" target="_blank" size="customer" icon="message">
        Escribir por WhatsApp
      </LinkButton>,
    );
    const link = screen.getByRole('link', { name: 'Escribir por WhatsApp' });
    expect(link).toHaveAttribute('href', 'https://wa.me/520000000000');
    expect(link).toHaveAttribute('target', '_blank');
    expect(link).toHaveClass('min-h-touch-customer');
  });
});
