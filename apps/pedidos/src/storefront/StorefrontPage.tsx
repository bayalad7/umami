/**
 * La página de pedidos de una sucursal: el encabezado con la marca del restaurante, las secciones del menú con sus
 * productos y «Pedidos con Umami» en el pie (ADR-0029).
 *
 * Por qué así:
 * - **Marca blanca ligera** (`ux/marca.md`): manda la marca del restaurante; Umami solo aparece en el pie, en una línea
 *   discreta (situaciones 9 y 10 de `ux/referentes.md`).
 * - **El color del restaurante no tapa lo legible** (situación 8): {@link restaurantTheme} decide si llena el
 *   encabezado o solo va de adorno.
 * - **El nombre primero** (situación 9): el nombre del restaurante es el título y va antes que el logo, que es solo
 *   una imagen de adorno (`alt=""`) dentro de una caja fija que acepta logos horizontales, cuadrados o ninguno.
 * - **Precios del servidor:** cada tarjeta muestra el `from_price_cents` que calculó la API ({@link priceLabel}).
 * - **Cada platillo abre su hoja** (1.4.2, CU-042): el nombre de la tarjeta es un enlace a `?producto=<id>` y toda la
 *   tarjeta responde al toque. Lo agregado se resume en la barra de abajo ({@link OrderBar}).
 *
 * @packageDocumentation
 */

import { Link } from '@tanstack/react-router';
import { formatMoney, fromPublicMenu } from '@umami/domain';
import {
  BottomBar,
  Button,
  Icon,
  Money,
  cx,
  focusRingNative,
  restaurantTheme,
  type BrandMode,
} from '@umami/ui';
import { useEffect, useId, useMemo, useRef, useState } from 'react';

import { buildCart } from '../order/cart';
import { useOrder, useSending } from '../order/order';
import type { PublicCategory, PublicProduct, Storefront } from './api';
import { priceLabel } from './price';

/**
 * El anillo de foco dentro del encabezado lleno con el color del restaurante: usa el color del texto (`outline-current`,
 * que ya se lee a 4.5:1 sobre ese fondo) y no el de Umami, que sobre un rojo o un azul podría perderse.
 */
const FOCUS_ON_BRAND =
  'outline-none focus-visible:outline-3 focus-visible:outline-offset-2 focus-visible:outline-solid focus-visible:outline-current';

/** El texto del pie: la única mención de Umami en la página (situaciones 9 y 10). */
export const POWERED_BY = 'Pedidos con Umami';

/** El `id` de una sección en la página, para los enlaces de la barra de secciones (`#seccion-<id>`). */
export function sectionAnchor(categoryId: string): string {
  return `seccion-${categoryId}`;
}

/**
 * El título de la pestaña: el restaurante y, si tiene más de una sucursal con página, la sucursal.
 *
 * En producción la API ya lo escribe en el HTML (tramo C); esto lo mantiene al día al pasar a otra sucursal.
 */
export function pageTitle(page: Storefront): string {
  return page.other_branches.length > 0
    ? `${page.restaurant.name} · ${page.branch.name}`
    : page.restaurant.name;
}

/**
 * La página completa de una sucursal. Recibe los datos ya cargados (el router los pide antes de pintarla), si hay una
 * hoja abierta encima (`sheetOpen`: mientras lo está, la barra del pedido espera para avisar lo agregado,
 * {@link OrderBar}), el aviso de los horarios y cómo abrir el carrito.
 */
export function StorefrontPage({
  page,
  sheetOpen = false,
  notice = null,
  onOpenOrder,
  onOpenPending,
  onOpenReceived,
}: {
  page: Storefront;
  sheetOpen?: boolean;
  /** Lo que hay que saber antes de armar un pedido («Hoy ya no recibimos pedidos…», CU-035); `null` si nada. */
  notice?: string | null;
  onOpenOrder: () => void;
  /** Volver a un envío que quedó sin respuesta (CU-034). */
  onOpenPending: () => void;
  /** Volver a ver el folio de la última orden. */
  onOpenReceived: () => void;
}) {
  const theme = restaurantTheme(page.restaurant.brand_color);
  // Concepto — `useEffect`: corre después de pintar, y otra vez si cambia lo que dice el arreglo del final. Aquí cambia
  // el título de la pestaña, que no es parte de lo que React pinta.
  useEffect(() => {
    document.title = pageTitle(page);
  }, [page]);
  // Las secciones vacías no se muestran: no hay nada que pedir en ellas.
  const categories = page.menu.categories.filter((c) => c.products.length > 0);
  return (
    // `style`: las variables del color del restaurante valen para todo lo de adentro (CSS las hereda).
    <div style={theme.style} className="flex min-h-dvh flex-col bg-surface-canvas text-ink">
      <RestaurantHeader page={page} mode={theme.mode} />
      {categories.length > 0 && <SectionNav categories={categories} />}
      <main className="mx-auto grid w-full max-w-3xl flex-1 content-start gap-8 px-4 py-6">
        {categories.length === 0 ? (
          <p className="text-lg text-ink-secondary">Este restaurante todavía no publica su menú.</p>
        ) : (
          categories.map((category) => (
            <MenuSection key={category.id} category={category} slug={page.slug} />
          ))
        )}
      </main>
      <footer className="px-4 py-6 text-center text-xs text-ink-muted">{POWERED_BY}</footer>
      <OrderBar
        page={page}
        sheetOpen={sheetOpen}
        notice={notice}
        onOpenOrder={onOpenOrder}
        onOpenPending={onOpenPending}
        onOpenReceived={onOpenReceived}
      />
    </div>
  );
}

/**
 * El logo del restaurante en una caja fija y clara: `object-contain` lo hace caber sin recortarlo (horizontal o
 * cuadrado) y el fondo claro respeta los logos hechos para fondo blanco. `alt=""`: el nombre ya está escrito.
 *
 * Si la imagen no carga (la dirección cambió o el sitio que la guarda no contesta), la caja se quita: una caja vacía
 * parece un error de la página (situación 9, CU-041). `useState` guarda ese «no cargó» entre un dibujo y otro; el
 * evento `onError` del `<img>` lo cambia y React vuelve a dibujar sin la caja.
 */
export function RestaurantLogo({ src }: { src: string }) {
  const [failed, setFailed] = useState(false);
  if (failed) return null;
  return (
    <img
      src={src}
      alt=""
      width={112}
      height={64}
      decoding="async"
      onError={() => {
        setFailed(true);
      }}
      className="h-16 w-28 shrink-0 rounded-md bg-surface-raised object-contain p-1"
    />
  );
}

/**
 * El encabezado: el nombre del restaurante (el título de la página), la sucursal con su domicilio y teléfono, el logo
 * y las otras sucursales.
 *
 * - `solid`: lleno con el color del restaurante y su texto (blanco o tinta, el que se lea).
 * - `decorative` y `none`: sobre la superficie de Umami con la tinta; con `decorative`, una franja del color arriba.
 */
function RestaurantHeader({ page, mode }: { page: Storefront; mode: BrandMode }) {
  const { restaurant, branch } = page;
  const solid = mode === 'solid';
  const focus = solid ? FOCUS_ON_BRAND : focusRingNative;
  return (
    <header
      className={cx(
        solid
          ? 'bg-brand text-on-brand'
          : 'border-b border-border-subtle bg-surface-raised text-ink',
      )}
    >
      {mode === 'decorative' && <div aria-hidden="true" className="h-1.5 bg-brand-stripe" />}
      <div className="mx-auto flex w-full max-w-3xl items-center gap-4 px-4 py-5">
        <div className="grid min-w-0 flex-1 gap-1">
          <h1 className="text-2xl font-bold">{restaurant.name}</h1>
          <p className="text-base">
            {branch.name}
            {branch.address !== null && <span> · {branch.address}</span>}
          </p>
          {branch.phone !== null && (
            <a
              href={`tel:${branch.phone}`}
              className={cx('flex w-fit items-center gap-1 text-base underline', focus)}
            >
              <Icon name="phone" size={16} />
              {branch.phone}
            </a>
          )}
        </div>
        {restaurant.logo_url !== null && (
          // `key`: si cambia el logo, React crea un RestaurantLogo nuevo y su estado («no cargó») empieza de cero.
          <RestaurantLogo key={restaurant.logo_url} src={restaurant.logo_url} />
        )}
      </div>
      {page.other_branches.length > 0 && (
        <nav aria-label="Otras sucursales" className="mx-auto w-full max-w-3xl px-4 pb-4">
          <p className="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm">
            <span>También en:</span>
            {page.other_branches.map((other) => (
              <Link
                key={other.slug}
                to="/$slug"
                params={{ slug: other.slug }}
                className={cx('font-semibold underline', focus)}
              >
                {other.name}
              </Link>
            ))}
          </p>
        </nav>
      )}
    </header>
  );
}

/**
 * La barra de secciones: un enlace por sección que lleva a ella. Se queda arriba al bajar (`sticky`) y se desliza de
 * lado si no caben (el celular de una mano).
 */
function SectionNav({ categories }: { categories: readonly PublicCategory[] }) {
  return (
    <nav
      aria-label="Secciones del menú"
      className="sticky top-0 z-10 border-b border-border-subtle bg-surface-canvas"
    >
      <ul className="mx-auto flex w-full max-w-3xl gap-2 overflow-x-auto px-4 py-2">
        {categories.map((category) => (
          <li key={category.id} className="shrink-0">
            <a
              href={`#${sectionAnchor(category.id)}`}
              className={cx(
                'flex min-h-touch-customer items-center rounded-full border border-border-strong bg-surface-raised px-4 text-base font-semibold text-ink',
                focusRingNative,
              )}
            >
              {category.name}
            </a>
          </li>
        ))}
      </ul>
    </nav>
  );
}

/** Una sección del menú: su título y la lista de sus productos. */
function MenuSection({ category, slug }: { category: PublicCategory; slug: string }) {
  const anchor = sectionAnchor(category.id);
  return (
    // `scroll-mt-20`: al llegar desde la barra de secciones, el título no queda debajo de la barra fija.
    <section id={anchor} aria-labelledby={`${anchor}-titulo`} className="grid scroll-mt-20 gap-3">
      <h2 id={`${anchor}-titulo`} className="text-xl font-bold">
        {category.name}
      </h2>
      <ul className="grid gap-3">
        {category.products.map((product) => (
          <li key={product.id}>
            <ProductCard product={product} slug={slug} />
          </li>
        ))}
      </ul>
    </section>
  );
}

/**
 * La tarjeta de un producto: foto (si tiene), nombre, descripción y precio. Agotada se ve como el mosaico de
 * `@umami/ui` (`DishTile`): fondo hundido, tinta secundaria y «Agotado por hoy» con su ícono, nunca solo con color ni
 * con transparencia.
 *
 * El nombre es un enlace que abre la hoja del platillo (`?producto=<id>`, 1.4.2). Su `after:` (un recuadro invisible
 * del tamaño de la tarjeta, porque la tarjeta es `relative`) hace que toda la tarjeta responda al toque, y el lector de
 * pantalla oye un solo enlace con el nombre del platillo. `resetScroll={false}`: abrir la hoja no sube la página. Una
 * tarjeta agotada no es enlace: no hay nada que armar.
 */
export function ProductCard({ product, slug }: { product: PublicProduct; slug: string }) {
  const price = priceLabel(product);
  const soldOut = price.kind === 'sold-out';
  // Concepto — `useId`: un id único por tarjeta, estable entre pintadas; la tarjeta se nombra con su título para que un
  // lector de pantalla la anuncie como «Ceviche».
  const titleId = useId();
  return (
    <article
      aria-labelledby={titleId}
      className={cx(
        'relative flex gap-4 rounded-lg border border-border-subtle p-4',
        soldOut ? 'bg-surface-sunken text-ink-secondary' : 'bg-surface-raised text-ink',
      )}
    >
      <div className="grid min-w-0 flex-1 content-start gap-1">
        <h3 id={titleId} className="text-lg font-bold">
          {soldOut ? (
            product.name
          ) : (
            <Link
              to="/$slug"
              params={{ slug }}
              search={{ producto: product.id }}
              // Lo que se guarda en el historial: la hoja se abrió desde la app (para cerrarla regresando).
              state={{ openedInApp: true }}
              resetScroll={false}
              className={cx('after:absolute after:inset-0 after:rounded-lg', focusRingNative)}
            >
              {product.name}
            </Link>
          )}
        </h3>
        {product.description !== null && product.description !== '' && (
          <p className="line-clamp-2 text-sm text-ink-secondary">{product.description}</p>
        )}
        <p className="mt-1 text-base">
          <PriceText price={price} />
        </p>
      </div>
      {product.image_url !== null && (
        // `loading="lazy"`: las fotos de abajo se descargan al acercarse, para que la página cargue rápido en 4G.
        // `alt=""`: el nombre ya está escrito junto a la foto.
        <img
          src={product.image_url}
          alt=""
          width={96}
          height={96}
          loading="lazy"
          decoding="async"
          className="size-24 shrink-0 rounded-md bg-surface-sunken object-cover"
        />
      )}
    </article>
  );
}

/** El precio de la tarjeta en palabras (ver {@link priceLabel}). */
function PriceText({ price }: { price: ReturnType<typeof priceLabel> }) {
  switch (price.kind) {
    case 'sold-out':
      return (
        <span className="flex items-center gap-1 font-semibold">
          <Icon name="warning" size={16} />
          Agotado por hoy
        </span>
      );
    case 'exact':
      return <Money cents={price.cents} className="font-semibold" />;
    case 'from':
      return (
        <span>
          Desde <Money cents={price.cents} className="font-semibold" />
        </span>
      );
    case 'unknown':
      return <span className="text-ink-secondary">El precio depende de lo que elijas</span>;
  }
}

/**
 * La barra de abajo con el pedido de la sucursal: el último platillo agregado y el botón que abre el carrito, con cuántos
 * van y su total («Ver pedido · 3 platillos · $660.00», CU-001). También dice si hoy no se puede pedir (CU-035) y si un
 * envío quedó sin respuesta (CU-034). Sin nada que decir, no aparece.
 *
 * Por qué el aviso de los horarios va aquí y no arriba: llega después del primer dibujo, y arriba empujaría el menú
 * justo cuando el cliente va a tocar un platillo.
 *
 * El total es la vista previa de `@umami/domain` con el menú de la página ({@link buildCart}); el servidor vuelve a
 * calcular al confirmar. Un platillo que ya no se puede pedir no cuenta; el carrito lo dice y deja quitarlo.
 *
 * El aviso para el lector de pantalla («Agregaste Ceviche. Tu pedido: 1 platillo, $230.00.») va aparte, en un
 * `role="status"` que existe desde el principio, aunque el pedido esté vacío:
 * - Una región que aparece ya con su texto casi nunca se lee: el lector solo anuncia los cambios de una región que ya
 *   conocía.
 * - Mientras una hoja está abierta, React Aria esconde del lector todo lo que está fuera de ella (`aria-hidden`), y un
 *   cambio en una región escondida se pierde. Por eso el aviso se escribe cuando la hoja ya se cerró (`sheetOpen` en
 *   `false`), en un efecto: después de que la hoja se quitó y el menú volvió a ser visible.
 */
function OrderBar({
  page,
  sheetOpen,
  notice,
  onOpenOrder,
  onOpenPending,
  onOpenReceived,
}: {
  page: Storefront;
  sheetOpen: boolean;
  notice: string | null;
  onOpenOrder: () => void;
  onOpenPending: () => void;
  /** Volver a ver el folio de la última orden. */
  onOpenReceived: () => void;
}) {
  const { pending, expired, received, sendingFrom, rejection, receivedUnseen } = useSending(
    page.slug,
  );
  // Un envío del que no se sabe va antes que todo: hasta resolverlo, el pedido no se puede cambiar.
  const isUnresolved = pending !== null || expired !== null;
  const wasRejected = rejection?.seen === false;
  const { lines, added } = useOrder(page.slug);
  const menu = useMemo(() => fromPublicMenu(page.menu), [page.menu]);
  const { count, totalCents } = buildCart(page, menu, lines);
  // Al abrir la página con un pedido guardado, o después de cambiarlo en el carrito, nadie acaba de agregar nada.
  const addedText =
    added === null
      ? ''
      : `${added.quantity > 1 ? `${String(added.quantity)} × ` : ''}${added.productName}`;
  const dishes = `${String(count)} ${count === 1 ? 'platillo' : 'platillos'}`;
  // Un pedido que llegó mientras el cliente hacía otra cosa importa más que lo último que agregó.
  const arrivedText =
    receivedUnseen && received !== null
      ? `Recibimos tu pedido. Tu folio es ${received.folio}.`
      : '';
  const message =
    arrivedText !== ''
      ? arrivedText
      : added === null
        ? ''
        : `Agregaste ${addedText}. Tu pedido: ${dishes}, ${formatMoney(totalCents)}.`;
  // El aviso se escribe directo en el DOM, desde un efecto: es un anuncio para el lector de pantalla, algo de afuera
  // de lo que React pinta (como el título de la pestaña). React no toca el texto de ese `<p>` porque no le da hijos.
  const statusRef = useRef<HTMLParagraphElement>(null);
  useEffect(() => {
    // Con la hoja cerrada, el aviso dice lo último; mientras está abierta, se queda como estaba. Si no cambió (se
    // cerró la hoja sin agregar), el texto es el mismo y no se lee nada.
    const status = statusRef.current;
    if (!sheetOpen && status !== null && status.textContent !== message)
      status.textContent = message;
  }, [sheetOpen, message]);

  return (
    <>
      <p ref={statusRef} role="status" className="sr-only" />
      {(lines.length > 0 || notice !== null || isUnresolved || received !== null) && (
        <BottomBar>
          <div className="mx-auto grid w-full max-w-3xl gap-2">
            {arrivedText !== '' && (
              <p className="flex items-start gap-1 text-sm font-semibold text-success-text">
                <Icon name="success" size={16} className="mt-0.5 shrink-0" />
                {arrivedText}
              </p>
            )}
            {addedText !== '' && (
              <p className="text-sm text-ink-secondary">Agregaste {addedText}</p>
            )}
            {wasRejected && (
              <p
                role="alert"
                className="flex items-start gap-1 text-sm font-semibold text-error-text"
              >
                <Icon name="error" size={16} className="mt-0.5 shrink-0" />
                Tu pedido no se envió. Ábrelo y toca «Continuar» para ver por qué.
              </p>
            )}
            {notice !== null && !isUnresolved && (
              <p className="flex items-start gap-1 text-sm text-ink-secondary">
                <Icon name="info" size={16} className="mt-0.5 shrink-0" />
                {notice}
              </p>
            )}
            {isUnresolved ? (
              // Mientras va en camino todavía no hay nada que lamentar: se dice que se está enviando.
              <Button
                size="customer"
                icon={sendingFrom === null ? 'warning' : 'send'}
                className="w-full"
                onPress={onOpenPending}
              >
                {sendingFrom === null
                  ? 'No sabemos si tu pedido llegó · Revisar'
                  : 'Enviando pedido…'}
              </Button>
            ) : (
              <>
                {received !== null && (
                  // Se puede volver a ver el folio aunque se haya cerrado su hoja.
                  <Button variant="ghost" size="customer" icon="receipt" onPress={onOpenReceived}>
                    Tu último pedido: {received.folio}
                  </Button>
                )}
                {lines.length > 0 && (
                  <Button size="customer" icon="pickup" className="w-full" onPress={onOpenOrder}>
                    Ver pedido · {dishes} · <Money cents={totalCents} />
                  </Button>
                )}
              </>
            )}
          </div>
        </BottomBar>
      )}
    </>
  );
}
