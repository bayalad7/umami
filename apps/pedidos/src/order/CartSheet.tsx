/**
 * La hoja «Tu pedido» (CU-043, boceto `ux/bocetos/cliente-carrito.png`): cada platillo con su detalle, su nota, su
 * cantidad y su importe; «Cambiar» y «Quitar»; los extras que se agregan con un toque y el subtotal.
 *
 * Se abre sobre el menú con `?paso=pedido` en la dirección, como la hoja del platillo: «Atrás» la cierra (ADR-0029 §7).
 *
 * El foco: al quitar un platillo o agregar un extra, el botón que se tocó desaparece. El foco pasa a la lista del pedido
 * y un aviso dice qué cambió; si no, quien usa teclado o lector de pantalla se quedaría en ningún lado.
 *
 * @packageDocumentation
 */

import { fromPublicMenu } from '@umami/domain';
import {
  Button,
  Card,
  Icon,
  IconButton,
  Money,
  SectionTitle,
  Sheet,
  Stepper,
  SumRow,
  cx,
} from '@umami/ui';
import { useMemo, useRef, useState } from 'react';

import type { Storefront } from '../storefront/api';
import { buildCart, suggestedExtras, type CartLine, type LineStatus } from './cart';
import { useOrder } from './order';
import { FULL_ORDER, MAX_LINE_QUANTITY } from './store';

/** Props de {@link CartSheet}. */
export interface CartSheetProps {
  readonly page: Storefront;
  /** Volver al menú: la flecha, Esc o el botón «Atrás» del celular. */
  readonly onClose: () => void;
  /** Seguir a «Confirmar pedido». */
  readonly onContinue: () => void;
  /** Abrir la hoja de un platillo del pedido para cambiarlo. */
  readonly onEdit: (line: CartLine) => void;
}

/** La hoja «Tu pedido». */
export function CartSheet({ page, onClose, onContinue, onEdit }: CartSheetProps) {
  const order = useOrder(page.slug);
  const menu = useMemo(() => fromPublicMenu(page.menu), [page.menu]);
  const cart = buildCart(page, menu, order.lines);
  const extras = suggestedExtras(page, order.lines);
  // Lo último que cambió, para el lector de pantalla.
  const [notice, setNotice] = useState('');
  const listRef = useRef<HTMLDivElement>(null);
  // Lo que ya no se puede pedir así, ni hoy ni otro día. Lo agotado hoy no detiene: puede haber para el día que elija.
  const blocked = cart.lines.some((l) => l.status.kind === 'gone' || l.status.kind === 'changed');
  const [triedToContinue, setTriedToContinue] = useState(false);

  /** Dice qué cambió y lleva el foco a la lista (el botón que se tocó ya no va a estar). */
  const announce = (message: string) => {
    setNotice(message);
    listRef.current?.focus();
  };

  const footer = cart.lines.length > 0 && (
    <>
      {triedToContinue && blocked && (
        <p role="alert" className="text-sm font-semibold text-error-text">
          Cambia o quita los platillos marcados para continuar.
        </p>
      )}
      <Button
        size="customer"
        icon="forward"
        className="w-full"
        onPress={() => {
          if (blocked) {
            setTriedToContinue(true);
            listRef.current?.focus();
          } else onContinue();
        }}
      >
        {/* Con todo agotado hoy se puede seguir (puede haber para otro día), pero «$0.00» sería falso. */}
        {cart.count === 0 ? (
          'Continuar'
        ) : (
          <>
            Continuar · <Money cents={cart.totalCents} />
          </>
        )}
      </Button>
    </>
  );

  return (
    <Sheet
      isOpen
      title="Tu pedido"
      backLabel="Volver al menú"
      onClose={onClose}
      // Sin platillos no hay a dónde continuar: `undefined` quita el pie.
      footer={footer === false ? undefined : footer}
    >
      <p role="status" className="sr-only">
        {notice}
      </p>
      <div
        ref={listRef}
        // `tabIndex={-1}`: recibe el foco desde el código, pero Tab no se detiene aquí. `role="group"` con nombre: al
        // llegar el foco, el lector de pantalla dice dónde está.
        tabIndex={-1}
        role="group"
        aria-label="Platillos de tu pedido"
        className="grid gap-3 outline-none"
      >
        {cart.lines.length === 0 ? (
          <div className="grid justify-items-start gap-4">
            <p className="text-lg text-ink-secondary">Tu pedido está vacío.</p>
            <Button size="customer" onPress={onClose}>
              Ver el menú
            </Button>
          </div>
        ) : (
          cart.lines.map((item) => (
            <CartLineCard
              key={item.line.id}
              item={item}
              onEdit={() => {
                onEdit(item);
              }}
              onQuantity={(quantity) => {
                order.setQuantity(item.line.id, quantity);
              }}
              onRemove={() => {
                order.remove(item.line.id);
                announce(`Quitaste ${item.name}.`);
              }}
            />
          ))
        )}
      </div>

      {cart.lines.length > 0 && (
        <Card>
          {/* El subtotal cambia con cada cantidad; el lector de pantalla lo lee sin mover el foco. */}
          <div aria-live="polite">
            <SumRow label="Subtotal" cents={cart.totalCents} strong />
          </div>
        </Card>
      )}

      {cart.lines.length > 0 && extras.length > 0 && (
        <section aria-labelledby="extras-titulo" className="grid gap-4">
          <h2 id="extras-titulo" className="text-xl font-bold">
            ¿Se te antoja algo más?
          </h2>
          {extras.map((section) => (
            <div key={section.id} className="grid gap-2">
              <SectionTitle level={3}>{section.name}</SectionTitle>
              <ul className="grid gap-2">
                {section.products.map(({ product, cents }) => (
                  <li
                    key={product.id}
                    className="flex items-center gap-3 rounded-md border border-border-subtle bg-surface-raised py-1 pr-1 pl-4"
                  >
                    <span className="min-w-0 flex-1 text-base">{product.name}</span>
                    <Money cents={cents} />
                    <IconButton
                      icon="add"
                      label={`Agregar ${product.name}`}
                      size="customer"
                      onPress={() => {
                        const added = order.add({
                          productId: product.id,
                          productName: product.name,
                          variantId: product.variants[0]?.id ?? '',
                          selections: {},
                          notes: '',
                          quantity: 1,
                        });
                        announce(added ? `Agregaste ${product.name}.` : FULL_ORDER);
                      }}
                    />
                  </li>
                ))}
              </ul>
            </div>
          ))}
        </section>
      )}
    </Sheet>
  );
}

/** Lo que se dice de un platillo que hoy no se puede pedir; `null` si sí se puede. */
function statusMessage(status: LineStatus): string | null {
  switch (status.kind) {
    case 'ok':
      return null;
    case 'sold-out':
      return 'Se agotó por hoy.';
    case 'changed':
      return 'El menú cambió: vuelve a elegir tus opciones.';
    case 'gone':
      return 'Ya no está en el menú. Quítalo para seguir.';
  }
}

/** Un platillo del pedido. */
function CartLineCard({
  item,
  onEdit,
  onQuantity,
  onRemove,
}: {
  item: CartLine;
  onEdit: () => void;
  onQuantity: (quantity: number) => void;
  onRemove: () => void;
}) {
  const { line, product, name, detail, status } = item;
  const message = statusMessage(status);
  // Un platillo que ya no está o que se agotó completo no se puede cambiar: su hoja no se abre.
  const canEdit = product !== undefined && !product.sold_out;
  return (
    <Card className="grid gap-2">
      <div className="flex items-baseline justify-between gap-3">
        <h3 className="text-lg font-bold">{name}</h3>
        {status.kind === 'ok' && <Money cents={status.cents} className="text-lg font-semibold" />}
      </div>
      {detail !== '' && <p className="text-sm text-ink-secondary">{detail}</p>}
      {line.notes !== '' && (
        // `whitespace-pre-line`: respeta los renglones que escribió el cliente.
        <p className="text-sm whitespace-pre-line text-ink-secondary">Nota: {line.notes}</p>
      )}
      {message !== null && (
        <p className="flex items-center gap-1 text-sm font-semibold text-error-text">
          <Icon name="warning" size={16} className="shrink-0" />
          {message}
        </p>
      )}
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className={cx('flex', (canEdit || status.kind === 'gone') && '-ml-4')}>
          {canEdit && (
            // El nombre completo para el lector de pantalla: con varios platillos, «Cambiar» solo no dice cuál.
            <Button
              variant="ghost"
              size="customer"
              icon="edit"
              aria-label={`Cambiar ${name}`}
              onPress={onEdit}
            >
              Cambiar
            </Button>
          )}
          {status.kind === 'gone' ? (
            // Es lo único que se puede hacer con él: el botón lo dice con texto.
            <Button
              variant="ghost"
              size="customer"
              icon="delete"
              aria-label={`Quitar ${name}`}
              onPress={onRemove}
            >
              Quitar
            </Button>
          ) : (
            // Solo el ícono, para que «Cambiar», quitar y la cantidad quepan en una fila en un celular.
            <IconButton icon="delete" size="customer" label={`Quitar ${name}`} onPress={onRemove} />
          )}
        </div>
        {status.kind !== 'gone' && (
          <Stepper
            label={`Cantidad de ${name}`}
            hideLabel
            size="customer"
            minValue={1}
            maxValue={MAX_LINE_QUANTITY}
            value={line.quantity}
            // Si se borra el número y se sale del campo, React Aria manda NaN: se queda en 1.
            onChange={(n) => {
              onQuantity(Number.isNaN(n) ? 1 : n);
            }}
          />
        )}
      </div>
    </Card>
  );
}
