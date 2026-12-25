// La hoja del platillo (CU-042, sesión 1.4.2) con los menús de verdad que guarda el servidor: cada tipo de producto de
// El Machín (aguachile con sabor y picor obligatorios, ceviche mixto, tacos de una sola presentación, michelada, producto
// simple) y el combo taquero.
//
// Los precios esperados salen de la calculadora de referencia de contracts/examples/pricing/ con los mismos catálogos;
// la hoja los calcula con @umami/domain, que pasa esos mismos casos.

import { act, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';

import { storefrontKey, type Storefront } from './api';
import { elMachin, productNamed, taqueria, withChanges } from '../test/fixtures';
import { problem, renderApp } from '../test/render-app';

/** La API falsa: responde la página por su dirección. */
function serve(page: Storefront) {
  return (path: string) =>
    path === `/v1/storefronts/${page.slug}`
      ? { status: 200, body: page }
      : { status: 404, body: problem(404, 'NOT_FOUND') };
}

/**
 * El enlace de la tarjeta de un platillo. Se busca por su `?producto=`: una sección puede llamarse igual que su único
 * platillo («Micheladas»), y la barra de secciones también tiene un enlace con ese nombre.
 */
async function cardLink(name: string) {
  const links = await screen.findAllByRole('link', { name });
  const card = links.find((link) => link.getAttribute('href')?.includes('?producto=') === true);
  if (card === undefined) throw new Error(`No hay tarjeta con enlace para «${name}»`);
  return card;
}

/** Abre el menú de una página y toca la tarjeta de un platillo; regresa la hoja abierta. */
async function openFromMenu(page: Storefront, name: string) {
  const app = renderApp(`/${page.slug}`, serve(page));
  await userEvent.click(await cardLink(name));
  const sheet = await screen.findByRole('dialog', { name });
  return { ...app, sheet };
}

/** El botón principal de la hoja («Agregar al pedido», con el precio cuando ya se puede). */
const addButton = () => screen.getByRole('button', { name: /^Agregar al pedido/ });

describe('aguachile: sabor y picor obligatorios', () => {
  it('no se agrega hasta elegir marisco, sabor y picor; cada vez dice qué falta y lleva el foco ahí', async () => {
    await openFromMenu(elMachin, 'Aguachile Mariposa');
    // El tamaño ya viene elegido (el primero), como en el boceto.
    expect(screen.getByRole('radio', { name: '½ litro' })).toBeChecked();
    expect(screen.getByRole('radiogroup', { name: 'Tamaño' })).toBeInTheDocument();

    await userEvent.click(addButton());
    const marisco = screen.getByRole('alert');
    expect(marisco).toHaveTextContent('Falta elegir Marisco.');
    // El foco va al contenedor de la pregunta que falta.
    expect(marisco.parentElement).toHaveFocus();

    await userEvent.click(screen.getByRole('checkbox', { name: 'Pescado' }));
    await userEvent.click(addButton());
    expect(screen.getByRole('alert')).toHaveTextContent('Falta elegir Sabor.');
    await userEvent.click(screen.getByRole('radio', { name: 'Verde' }));
    await userEvent.click(addButton());
    expect(screen.getByRole('alert')).toHaveTextContent('Falta elegir Picor.');
    await userEvent.click(screen.getByRole('radio', { name: 'Nivel 2' }));

    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    expect(addButton()).toHaveTextContent('Agregar al pedido · $160.00');
  });

  it('cada pregunta dice su regla: «Obligatorio · hasta 4», «Elige 1»', async () => {
    await openFromMenu(elMachin, 'Aguachile Mariposa');
    expect(screen.getByRole('group', { name: 'Marisco' })).toHaveAccessibleDescription(
      'Obligatorio · hasta 4',
    );
    expect(screen.getByRole('radiogroup', { name: 'Sabor' })).toHaveAccessibleDescription(
      'Elige 1',
    );
  });

  it('la cantidad multiplica el precio', async () => {
    await openFromMenu(elMachin, 'Aguachile Mariposa');
    await userEvent.click(screen.getByRole('checkbox', { name: 'Pescado' }));
    await userEvent.click(screen.getByRole('radio', { name: 'Verde' }));
    await userEvent.click(screen.getByRole('radio', { name: 'Nivel 2' }));
    await userEvent.click(screen.getByRole('button', { name: 'Agregar uno Cantidad' }));
    expect(addButton()).toHaveTextContent('Agregar al pedido · $320.00');
  });
});

describe('ceviche: el precio «Mixto»', () => {
  it('con dos mariscos se cobra el litro mixto ($320.00); el picor ya viene elegido', async () => {
    await openFromMenu(elMachin, 'Ceviche');
    await userEvent.click(screen.getByRole('radio', { name: 'Litro' }));
    await userEvent.click(screen.getByRole('checkbox', { name: 'Pescado' }));
    // El picor tiene respuesta por omisión: con un marisco ya hay precio.
    expect(addButton()).toHaveTextContent('Agregar al pedido · $230.00');
    await userEvent.click(screen.getByRole('checkbox', { name: 'Pulpo' }));
    expect(addButton()).toHaveTextContent('Agregar al pedido · $320.00');
  });

  it('un marisco agotado dice «Agotado» y no se puede elegir', async () => {
    const page = withChanges(elMachin, (copy) => {
      const ceviche = productNamed(copy, 'Ceviche');
      const pulpo = ceviche.option_groups[0]?.options.find((o) => o.name === 'Pulpo');
      if (pulpo === undefined) throw new Error('El ceviche no trae pulpo');
      pulpo.sold_out = true;
    });
    await openFromMenu(page, 'Ceviche');
    expect(screen.getByRole('checkbox', { name: 'Pulpo Agotado' })).toBeDisabled();
    expect(screen.getByRole('checkbox', { name: 'Pescado' })).toBeEnabled();
  });
});

describe('tacos empanizados: una sola presentación con preguntas', () => {
  it('no pregunta la presentación; el pescado cuesta $35.00, el camarón $45.00 y los dos juntos $45.00', async () => {
    await openFromMenu(elMachin, 'Tacos Empanizados');
    // Con una sola presentación («Pieza») no hay nada que elegir: la pregunta no se muestra.
    expect(screen.queryByRole('radiogroup', { name: /Tamaño|Presentación/ })).toBeNull();
    await userEvent.click(screen.getByRole('checkbox', { name: 'Pescado empanizado' }));
    expect(addButton()).toHaveTextContent('Agregar al pedido · $35.00');
    await userEvent.click(screen.getByRole('checkbox', { name: 'Camarón empanizado' }));
    expect(addButton()).toHaveTextContent('Agregar al pedido · $45.00');
    await userEvent.click(screen.getByRole('checkbox', { name: 'Pescado empanizado' }));
    expect(addButton()).toHaveTextContent('Agregar al pedido · $45.00');
  });
});

describe('michelada: la presentación cambia las preguntas', () => {
  it('la sencilla no pregunta el camarón; «Con Camarón» sí, y su precio cambia', async () => {
    await openFromMenu(elMachin, 'Micheladas');
    expect(screen.getByRole('radiogroup', { name: 'Presentación' })).toBeInTheDocument();
    expect(screen.queryByRole('radiogroup', { name: 'Camarón' })).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('radio', { name: 'Victoria' }));
    await userEvent.click(screen.getByRole('radio', { name: 'Chelada' }));
    expect(addButton()).toHaveTextContent('Agregar al pedido · $75.00');

    await userEvent.click(screen.getByRole('radio', { name: 'Con Camarón' }));
    expect(screen.getByRole('radiogroup', { name: 'Camarón' })).toBeInTheDocument();
    await userEvent.click(addButton());
    expect(screen.getByRole('alert')).toHaveTextContent('Falta elegir Camarón.');
    await userEvent.click(screen.getByRole('radio', { name: 'Camarón cocido en agua' }));
    expect(addButton()).toHaveTextContent('Agregar al pedido · $185.00');
  });
});

describe('producto simple y el pedido', () => {
  it('sin preguntas se agrega de una vez; la hoja se cierra y la barra resume el pedido', async () => {
    await openFromMenu(elMachin, 'Paquete de tostadas');
    expect(screen.queryByRole('radiogroup')).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Agregar uno Cantidad' }));
    await userEvent.click(addButton());

    await waitFor(() => {
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    });
    expect(screen.getByText('Agregaste 2 × Paquete de tostadas')).toBeInTheDocument();
    // El aviso para el lector de pantalla se escribe ya con la hoja cerrada (mientras está abierta, lo de afuera está
    // escondido y no se leería).
    expect(screen.getByRole('status')).toHaveTextContent(
      'Agregaste 2 × Paquete de tostadas. Tu pedido: 2 platillos, $30.00.',
    );
    const summary = screen.getByText(/^Tu pedido/).parentElement;
    expect(summary).toHaveTextContent('Tu pedido · 2 platillos');
    expect(summary).toHaveTextContent('$30.00');

    // Otro platillo se suma al mismo pedido.
    await userEvent.click(await cardLink('Coca Cola'));
    await screen.findByRole('dialog', { name: 'Coca Cola' });
    await userEvent.click(addButton());
    await waitFor(() => {
      expect(screen.getByText(/^Tu pedido/).parentElement).toHaveTextContent(
        'Tu pedido · 3 platillos$75.00',
      );
    });
  });

  it('el aviso del pedido existe desde el principio, vacío, para que el lector lea su primer cambio', async () => {
    renderApp(`/${elMachin.slug}`, serve(elMachin));
    await cardLink('Coca Cola');
    expect(screen.getByRole('status')).toBeEmptyDOMElement();
    // Abrir y cerrar sin agregar no dice nada.
    await userEvent.click(await cardLink('Coca Cola'));
    await userEvent.click(await screen.findByRole('button', { name: 'Volver al menú' }));
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    });
    expect(screen.getByRole('status')).toBeEmptyDOMElement();
  });

  it('una nota para la cocina se escribe con su contador', async () => {
    await openFromMenu(elMachin, 'Paquete de tostadas');
    const note = screen.getByRole('textbox', { name: 'Nota para la cocina' });
    await userEvent.type(note, 'Bien doradas');
    expect(screen.getByText('12 / 200')).toBeInTheDocument();
  });
});

describe('combo taquero: opciones que se repiten', () => {
  it('se arma con 3 tacos repetidos y una bebida; el bistec y el agua fresca suman', async () => {
    await openFromMenu(taqueria, 'Combo taquero');
    const tacos = screen.getByRole('group', { name: 'Tacos (3)' });
    expect(tacos).toHaveAccessibleDescription('Elige 3 · puedes repetir');
    const add = (name: string) =>
      within(tacos).getByRole('button', { name: `Agregar uno ${name}` });
    for (let i = 0; i < 3; i++) await userEvent.click(add('Pastor'));
    expect(add('Bistec')).toBeDisabled();
    await userEvent.click(screen.getByRole('radio', { name: 'Refresco' }));
    expect(addButton()).toHaveTextContent('Agregar al pedido · $120.00');

    await userEvent.click(within(tacos).getByRole('button', { name: 'Quitar uno Pastor' }));
    await userEvent.click(add('Bistec'));
    await userEvent.click(screen.getByRole('radio', { name: /^Agua fresca/ }));
    expect(addButton()).toHaveTextContent('Agregar al pedido · $140.00');
  });
});

describe('abrir y cerrar la hoja', () => {
  it('si el platillo se agota con la hoja abierta, la hoja se queda y dice que ya no se puede pedir', async () => {
    const { queryClient } = await openFromMenu(elMachin, 'Paquete de tostadas');
    // La página se actualizó sola (pasó un minuto) y ahora el paquete de tostadas está agotado.
    const soldOut = withChanges(elMachin, (copy) => {
      productNamed(copy, 'Paquete de tostadas').sold_out = true;
    });
    act(() => {
      queryClient.setQueryData(storefrontKey(elMachin.slug), soldOut);
    });
    const sheet = screen.getByRole('dialog', { name: 'Paquete de tostadas' });
    await userEvent.click(addButton());
    expect(within(sheet).getByRole('alert')).toHaveTextContent(
      'Se agotó por hoy: ya no se puede pedir.',
    );
    expect(screen.getByRole('dialog', { name: 'Paquete de tostadas' })).toBeInTheDocument();
  });

  it('un platillo agotado no abre nada: su nombre no es enlace', async () => {
    renderApp(`/${elMachin.slug}`, serve(elMachin));
    await screen.findByRole('heading', { name: 'Tostiaguachile' });
    expect(screen.queryByRole('link', { name: 'Tostiaguachile' })).not.toBeInTheDocument();
  });

  it('«Volver al menú» cierra la hoja regresando en el historial, sin mover la página', async () => {
    const { router } = await openFromMenu(elMachin, 'Ceviche');
    expect(router.state.location.search).toEqual({
      producto: productNamed(elMachin, 'Ceviche').id,
    });
    await userEvent.click(screen.getByRole('button', { name: 'Volver al menú' }));
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    });
    expect(router.state.location.search).toEqual({});
  });

  it('con el enlace del platillo se abre directo; al cerrarla se queda en el menú del restaurante', async () => {
    const ceviche = productNamed(elMachin, 'Ceviche');
    const { router } = renderApp(`/${elMachin.slug}?producto=${ceviche.id}`, serve(elMachin));
    await screen.findByRole('dialog', { name: 'Ceviche' });
    await userEvent.keyboard('{Escape}');
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    });
    expect(router.state.location.pathname).toBe(`/${elMachin.slug}`);
    expect(screen.getByRole('heading', { level: 1 })).toBeInTheDocument();
  });

  it('un producto que no está en el menú (un enlace viejo) solo muestra el menú', async () => {
    renderApp(`/${elMachin.slug}?producto=00000000-0000-7000-8000-000000000000`, serve(elMachin));
    await screen.findByRole('heading', { level: 1 });
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });
});
