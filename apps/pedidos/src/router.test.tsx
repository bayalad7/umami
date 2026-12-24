// La página de pedidos completa, por el router y con la API falsa, con las páginas reales de la taquería y de El Machín.
//
// Cómo se prueba: como en apps/web, Testing Library busca lo que se ve COMO LO HARÍA UNA PERSONA (por su papel y su
// nombre), no por clases de CSS.

import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { EMBEDDED_STOREFRONT_ID } from './storefront/embedded';
import { elMachin, productNamed, taqueria, withChanges } from './test/fixtures';
import { problem, renderApp } from './test/render-app';

/** La API falsa que responde una página por su dirección y 404 a lo demás. */
function serve(...pages: (typeof taqueria)[]) {
  return (path: string) => {
    const page = pages.find((p) => path.toLowerCase() === `/v1/storefronts/${p.slug}`);
    return page !== undefined
      ? { status: 200, body: page }
      : { status: 404, body: problem(404, 'NOT_FOUND') };
  };
}

afterEach(() => {
  document.getElementById(EMBEDDED_STOREFRONT_ID)?.remove();
  document.title = '';
});

describe('la página de la taquería (color que se lee, dos sucursales)', () => {
  it('pone el nombre del restaurante como título, la sucursal y la otra sucursal con su enlace', async () => {
    renderApp('/tacos-del-centro', serve(taqueria));
    expect(
      await screen.findByRole('heading', { level: 1, name: 'Taquería (ficticia)' }),
    ).toBeInTheDocument();
    expect(screen.getByText('Centro')).toBeInTheDocument();
    const others = screen.getByRole('navigation', { name: 'Otras sucursales' });
    expect(within(others).getByRole('link', { name: 'Norte' })).toHaveAttribute(
      'href',
      '/tacos-norte',
    );
    // Con dos sucursales, la pestaña dice cuál es.
    expect(document.title).toBe('Taquería (ficticia) · Centro');
  });

  it('llena el encabezado con el color del restaurante (se lee: blanco a 5.4:1)', async () => {
    renderApp('/tacos-del-centro', serve(taqueria));
    const title = await screen.findByRole('heading', { level: 1 });
    // El contenedor de la página lleva las variables del color; el encabezado usa `bg-brand`.
    const page = title.closest('div[style]');
    expect(page).toHaveStyle({ '--color-brand': '#0e7490', '--color-on-brand': '#FFFFFF' });
    expect(title.closest('header')).toHaveClass('bg-brand', 'text-on-brand');
  });

  it('muestra cada sección en la barra y cada producto con su precio del servidor', async () => {
    renderApp('/tacos-del-centro', serve(taqueria));
    const nav = await screen.findByRole('navigation', { name: 'Secciones del menú' });
    expect(
      within(nav)
        .getAllByRole('link')
        .map((link) => link.textContent),
    ).toEqual(['Tacos', 'Tortas', 'Bebidas', 'Combos']);
    // Cada enlace lleva a su sección (por el id de la sección).
    const tacos = within(nav).getByRole('link', { name: 'Tacos' });
    const section = screen.getByRole('region', { name: 'Tacos' });
    expect(tacos).toHaveAttribute('href', `#${section.id}`);

    const taco = screen.getByRole('article', { name: 'Taco' });
    expect(taco).toHaveTextContent('Desde $25.00');
    // Una presentación y sin preguntas: el precio exacto, sin «Desde».
    expect(screen.getByRole('article', { name: 'Refresco' })).toHaveTextContent(
      /^Refresco\$35\.00$/,
    );
  });

  it('pasa a la otra sucursal con su enlace y pide su página', async () => {
    const norte = withChanges(taqueria, (copy) => {
      copy.slug = 'tacos-norte';
      copy.branch.name = 'Norte';
      copy.other_branches = [{ slug: 'tacos-del-centro', name: 'Centro' }];
    });
    const { calls } = renderApp('/tacos-del-centro', serve(taqueria, norte));
    await userEvent.click(await screen.findByRole('link', { name: 'Norte' }));
    expect(await screen.findByRole('link', { name: 'Centro' })).toBeInTheDocument();
    expect(calls).toEqual(['/v1/storefronts/tacos-del-centro', '/v1/storefronts/tacos-norte']);
  });
});

describe('la página de El Machín (color de poco contraste, una sucursal)', () => {
  it('pinta las 9 secciones y los 16 productos; la tostiaguachile dice «Agotado por hoy»', async () => {
    renderApp('/mariscos-ficticios', serve(elMachin));
    await screen.findByRole('heading', { level: 1, name: 'Mariscos (ficticia)' });
    expect(screen.getAllByRole('heading', { level: 2 })).toHaveLength(9);
    expect(screen.getAllByRole('article')).toHaveLength(16);
    expect(screen.getByRole('article', { name: 'Tostiaguachile' })).toHaveTextContent(
      'Agotado por hoy',
    );
    expect(screen.getByRole('article', { name: 'Ceviche' })).toHaveTextContent('Desde $150.00');
    // Sin otras sucursales: ni la lista ni la sucursal en la pestaña.
    expect(screen.queryByRole('navigation', { name: 'Otras sucursales' })).not.toBeInTheDocument();
    expect(document.title).toBe('Mariscos (ficticia)');
  });

  it('usa el amarillo solo de adorno: el encabezado conserva la superficie y la tinta (situación 8)', async () => {
    renderApp('/mariscos-ficticios', serve(elMachin));
    const title = await screen.findByRole('heading', { level: 1 });
    const page = title.closest('div[style]');
    expect(page).toHaveStyle({ '--color-brand-stripe': '#facc15' });
    // `--color-brand` no se toca: los botones de la 1.4.4 quedarán con la tinta, que siempre se lee.
    expect(page?.getAttribute('style')).not.toContain('--color-brand:');
    expect(title.closest('header')).toHaveClass('bg-surface-raised', 'text-ink');
  });
});

describe('la marca blanca (situaciones 9 y 10)', () => {
  it('Umami solo aparece en el pie, una vez: «Pedidos con Umami»', async () => {
    renderApp('/mariscos-ficticios', serve(elMachin));
    await screen.findByRole('heading', { level: 1 });
    expect(screen.getByRole('contentinfo')).toHaveTextContent('Pedidos con Umami');
    expect(document.body.textContent.match(/Umami/g)).toHaveLength(1);
  });

  it('con logo, el nombre va primero y el logo es solo una imagen de adorno', async () => {
    const page = withChanges(taqueria, (copy) => {
      copy.restaurant.logo_url = 'https://imagenes.example/taqueria.png';
    });
    renderApp('/tacos-del-centro', serve(page));
    const title = await screen.findByRole('heading', { level: 1 });
    // `alt=""`: un lector de pantalla no repite el nombre; su papel es «presentation».
    const logo = screen.getByRole('presentation');
    expect(logo).toHaveAttribute('src', 'https://imagenes.example/taqueria.png');
    // `compareDocumentPosition`: el logo viene DESPUÉS del título en la página.
    expect(title.compareDocumentPosition(logo) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
  });

  it('sin logo, solo el nombre (no queda una caja vacía)', async () => {
    renderApp('/tacos-del-centro', serve(taqueria));
    await screen.findByRole('heading', { level: 1 });
    expect(screen.queryByRole('presentation')).not.toBeInTheDocument();
  });

  it('si el logo no carga, se quita la caja (no queda un hueco blanco)', async () => {
    const page = withChanges(taqueria, (copy) => {
      copy.restaurant.logo_url = 'https://imagenes.example/ya-no-existe.png';
    });
    renderApp('/tacos-del-centro', serve(page));
    await screen.findByRole('heading', { level: 1 });
    // jsdom no descarga imágenes: `fireEvent.error` hace lo que haría el navegador si la dirección no responde.
    fireEvent.error(screen.getByRole('presentation'));
    expect(screen.queryByRole('presentation')).not.toBeInTheDocument();
  });
});

describe('fotos, domicilio y teléfono', () => {
  it('la foto de un producto se descarga al acercarse; el teléfono se puede marcar', async () => {
    const page = withChanges(elMachin, (copy) => {
      productNamed(copy, 'Ceviche').image_url = 'https://imagenes.example/ceviche.jpg';
      copy.branch.address = 'Calle Ficticia 123';
      copy.branch.phone = '555 000 0000';
    });
    renderApp('/mariscos-ficticios', serve(page));
    const ceviche = await screen.findByRole('article', { name: 'Ceviche' });
    const photo = within(ceviche).getByRole('presentation');
    expect(photo).toHaveAttribute('loading', 'lazy');
    expect(screen.getByText(/Calle Ficticia 123/)).toBeInTheDocument();
    expect(screen.getByRole('link', { name: '555 000 0000' })).toHaveAttribute(
      'href',
      'tel:555 000 0000',
    );
  });
});

describe('carga, errores y datos dentro del HTML', () => {
  it('una dirección que no existe dice «No encontramos esta página»', async () => {
    renderApp('/no-existe', serve(taqueria));
    expect(
      await screen.findByRole('heading', { name: 'No encontramos esta página' }),
    ).toBeInTheDocument();
  });

  it('sin red, dice que no pudo cargar y «Reintentar» vuelve a pedir la página', async () => {
    // El error viaja hasta la pantalla de error del router; React y el router lo anuncian en la consola. Aquí es lo
    // esperado, así que se calla solo en esta prueba (`mockRestore` devuelve la consola como estaba).
    const quiet = [
      vi.spyOn(console, 'error').mockImplementation(() => undefined),
      vi.spyOn(console, 'warn').mockImplementation(() => undefined),
    ];
    let fail = true;
    const { calls } = renderApp('/tacos-del-centro', (path) =>
      fail ? { status: 503, body: problem(503, 'UNAVAILABLE') } : serve(taqueria)(path),
    );
    expect(
      await screen.findByRole('heading', { name: 'No pudimos cargar el menú' }),
    ).toBeInTheDocument();
    fail = false;
    await userEvent.click(screen.getByRole('button', { name: 'Reintentar' }));
    expect(
      await screen.findByRole('heading', { level: 1, name: 'Taquería (ficticia)' }),
    ).toBeInTheDocument();
    expect(calls).toHaveLength(2);
    quiet.forEach((spy) => {
      spy.mockRestore();
    });
  });

  it('con los datos dentro del HTML (producción), pinta sin pedir nada a la API', async () => {
    const script = document.createElement('script');
    script.id = EMBEDDED_STOREFRONT_ID;
    script.type = 'application/json';
    script.textContent = JSON.stringify(elMachin);
    document.body.append(script);
    const { calls } = renderApp('/mariscos-ficticios', serve());
    expect(
      await screen.findByRole('heading', { level: 1, name: 'Mariscos (ficticia)' }),
    ).toBeInTheDocument();
    await waitFor(() => {
      expect(calls).toEqual([]);
    });
  });

  it('en «/» explica que hay que abrir el enlace del restaurante', async () => {
    renderApp('/', serve());
    expect(
      await screen.findByText(/Abre el enlace que te compartió el restaurante/),
    ).toBeInTheDocument();
  });
});
