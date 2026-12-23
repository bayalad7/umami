// Pantallas del CLIENTE (web de pedidos, celular de 390 px). Marca blanca: manda el restaurante; Umami va al pie.

import {
  BottomBar,
  Button,
  Card,
  Choice,
  ChoiceGroup,
  Icon,
  IconButton,
  Logo,
  Money,
  StatusBadge,
  Stepper,
  SumRow,
  TextField,
  formatMoney,
} from '@umami/ui';
import type { CSSProperties, ReactNode } from 'react';

import { cart, dishOptions, machin, menu } from '../data';

/**
 * Envoltura de las pantallas del cliente: aplica el color del restaurante (data-brand) y pone el pie «Pedidos con
 * Umami». `bar` es la barra inferior con la acción principal: va DESPUÉS del pie, pegada abajo.
 *
 * Concepto — `style` con variables de CSS: `{ '--brand-action': … }` define variables solo dentro de este elemento;
 * styles.css las usa para reemplazar el acento. `as CSSProperties` le dice a TypeScript que es un estilo válido
 * (TypeScript no conoce nuestras variables `--brand-*`).
 */
function Brand({ children, bar }: { children: ReactNode; bar?: ReactNode }) {
  const style = {
    '--brand-action': machin.action,
    '--brand-action-hover': machin.actionHover,
    '--brand-on-action': machin.onAction,
    '--brand-action-subtle': machin.actionSubtle,
  } as CSSProperties;
  return (
    <div data-brand="" style={style} className="flex min-h-full flex-col bg-surface-canvas">
      {children}
      <p className="mt-auto flex items-center justify-center gap-1 py-3 text-xs text-ink-muted">
        <Logo size={14} title={null} tone="mono" />
        Pedidos con Umami
      </p>
      {bar}
    </div>
  );
}

/** Encabezado del restaurante: su nombre manda (no hay logo de Umami aquí). */
function RestaurantHeader({ back, title }: { back?: boolean; title?: string }) {
  return (
    <header className="flex items-center gap-2 border-b border-border-subtle bg-surface-raised px-2 py-2">
      {back === true && <IconButton icon="back" label="Regresar" size="customer" />}
      <div className={back === true ? '' : 'px-2'}>
        <p className="text-lg font-bold">{title ?? machin.name}</p>
        {title === undefined && (
          <p className="text-sm text-ink-muted">Abierto · cierra a las 18:00</p>
        )}
      </div>
    </header>
  );
}

/** 1. Menú: categorías, platillos con precio «desde», agotados visibles pero sin poder pedirlos. */
export function MenuScreen() {
  const categories = [...new Set(menu.map((d) => d.category))];
  return (
    <Brand
      bar={
        <BottomBar>
          <Button size="customer" className="w-full" icon="pickup">
            Ver pedido · 5 platillos · {formatMoney(83000)}
          </Button>
        </BottomBar>
      }
    >
      <RestaurantHeader />
      <div className="flex gap-2 overflow-x-auto px-4 py-3">
        {categories.map((c, i) => (
          <span
            key={c}
            className={
              i === 0
                ? 'shrink-0 rounded-full bg-accent px-4 py-2 text-sm font-semibold text-on-accent'
                : 'shrink-0 rounded-full border border-border-strong px-4 py-2 text-sm'
            }
          >
            {c}
          </span>
        ))}
      </div>
      <div className="grid gap-3 px-4 pb-4">
        {menu.map((d) => (
          <Card key={d.id} className="flex items-center justify-between gap-3">
            <div className="grid gap-1">
              <p className="text-lg font-bold">{d.name}</p>
              <p className="text-sm text-ink-secondary">{d.description}</p>
              {d.soldOut === true ? (
                <p className="text-sm font-semibold text-ink-muted">Agotado por hoy</p>
              ) : (
                <p className="text-base font-semibold">
                  Desde <Money cents={d.fromCents} />
                </p>
              )}
            </div>
            {d.soldOut !== true && (
              <IconButton
                icon="add"
                label={`Agregar ${d.name}`}
                variant="secondary"
                size="customer"
              />
            )}
          </Card>
        ))}
      </div>
    </Brand>
  );
}

/** 2. Platillo con opciones: grupos con su regla, precio que se actualiza, nota para cocina. */
export function DishScreen() {
  return (
    <Brand
      bar={
        <BottomBar>
          <Button size="customer" className="w-full" icon="add">
            Agregar al pedido · {formatMoney(30000)}
          </Button>
          <p className="mt-2 text-center text-xs text-ink-muted">
            Precio «Mixto» por elegir dos mariscos.
          </p>
        </BottomBar>
      }
    >
      <RestaurantHeader back title="Aguachile verde" />
      <div className="grid gap-5 p-4">
        <p className="text-ink-secondary">Camarón, pepino, cebolla morada y chile serrano.</p>
        {dishOptions.map((g) => (
          <ChoiceGroup
            key={g.id}
            label={g.title}
            description={g.rule}
            selectionMode={g.mode}
            defaultValue={g.selected}
            size="customer"
          >
            {g.options.map((o) => (
              <Choice key={o.id} value={o.id} label={o.label} extraCents={o.extraCents} />
            ))}
          </ChoiceGroup>
        ))}
        <TextField
          label="Nota para la cocina"
          placeholder="Por ejemplo: sin cebolla"
          icon="edit"
          size="customer"
        />
        <Stepper label="Cantidad" defaultValue={1} size="customer" />
      </div>
    </Brand>
  );
}

/** 3. Carrito: líneas con detalle, cantidades, subtotal; envío se calcula en el siguiente paso. */
export function CartScreen() {
  const subtotal = cart.reduce((sum, l) => sum + l.cents, 0);
  return (
    <Brand
      bar={
        <BottomBar>
          <Button size="customer" className="w-full" icon="forward">
            Continuar · {formatMoney(subtotal)}
          </Button>
        </BottomBar>
      }
    >
      <RestaurantHeader back title="Tu pedido" />
      <div className="grid gap-3 p-4">
        {cart.map((l) => (
          <Card key={l.name} className="grid gap-2">
            <div className="flex justify-between gap-3">
              <p className="text-lg font-bold">{l.name}</p>
              <Money cents={l.cents} className="text-lg font-semibold" />
            </div>
            {l.detail !== undefined && <p className="text-sm text-ink-secondary">{l.detail}</p>}
            <div className="flex items-center justify-between">
              <Button variant="ghost" size="customer" icon="edit">
                Cambiar
              </Button>
              <Stepper
                label={`Cantidad de ${l.name}`}
                hideLabel
                defaultValue={l.qty}
                size="customer"
              />
            </div>
          </Card>
        ))}
        <Card className="grid gap-2">
          <SumRow label="Subtotal" cents={subtotal} />
          <p className="text-sm text-ink-muted">
            El envío se calcula con tu ubicación en el siguiente paso.
          </p>
        </Card>
      </div>
    </Brand>
  );
}

/** 4. Pago (checkout): recoger o domicilio, datos, horario, forma de pago y total con envío. */
export function CheckoutScreen() {
  return (
    <Brand
      bar={
        <BottomBar>
          <Button size="customer" className="w-full" icon="send" isDisabled>
            Enviar pedido · {formatMoney(87500)}
          </Button>
          <p className="mt-2 text-center text-xs text-ink-muted">
            Corrige la dirección para poder enviarlo.
          </p>
        </BottomBar>
      }
    >
      <RestaurantHeader back title="Confirmar pedido" />
      <div className="grid gap-5 p-4">
        <ChoiceGroup label="¿Cómo lo quieres?" defaultValue={['delivery']} size="customer">
          <Choice value="delivery" label="A domicilio" />
          <Choice value="pickup" label="Paso a recogerlo" />
        </ChoiceGroup>
        <TextField
          label="Tu nombre"
          defaultValue="Cliente de ejemplo"
          icon="user"
          size="customer"
        />
        <TextField
          label="Teléfono (WhatsApp)"
          type="tel"
          icon="phone"
          defaultValue="+52 312 000 0000"
          description="Te avisamos por WhatsApp cuando salga."
          size="customer"
        />
        <TextField
          label="Dirección"
          icon="location"
          defaultValue="Calle de ejemplo 123, Colima"
          errorMessage="Esta dirección está fuera de la zona de reparto. Elige recoger o cambia la dirección."
          size="customer"
        />
        <ChoiceGroup label="¿Cuándo?" defaultValue={['asap']} size="customer">
          <Choice value="asap" label="Lo antes posible · 35 a 45 min" />
          <Choice value="later" label="Programar" />
        </ChoiceGroup>
        <section className="grid gap-2">
          <ChoiceGroup label="Forma de pago" defaultValue={['cash']} size="customer">
            <Choice value="cash" label="Efectivo al recibir" />
            <Choice value="card" label="Tarjeta al recibir" />
          </ChoiceGroup>
          <TextField
            label="¿Con cuánto pagas?"
            icon="cash"
            defaultValue="$1 000.00"
            description="Para llevarte el cambio."
            size="customer"
          />
        </section>
        <Card className="grid gap-2">
          <SumRow label="Subtotal" cents={83000} />
          <SumRow label="Envío (3.2 km)" cents={4500} />
          <SumRow label="Total" cents={87500} strong />
        </Card>
      </div>
    </Brand>
  );
}

/** 5. Seguimiento: folio grande, estado actual con línea de tiempo, contacto por WhatsApp, factura. */
export function TrackingScreen() {
  const steps: { label: string; time: string; done: boolean }[] = [
    { label: 'Recibido', time: '13:02', done: true },
    { label: 'En preparación', time: '13:05', done: true },
    { label: 'En camino', time: '—', done: false },
    { label: 'Entregado', time: '—', done: false },
  ];
  return (
    <Brand>
      <RestaurantHeader />
      <div className="grid gap-5 p-4">
        <Card className="grid justify-items-center gap-2 text-center">
          <p className="text-sm text-ink-muted">Tu pedido</p>
          <p className="text-4xl font-bold tabular-nums">#132</p>
          <StatusBadge status="preparing" size="lg" />
          <p className="text-lg">
            Llega entre las <b className="tabular-nums">13:40 y 13:50</b>
          </p>
        </Card>
        <ol className="grid gap-3">
          {steps.map((s) => (
            <li key={s.label} className="flex items-center gap-3">
              <span
                className={
                  s.done
                    ? 'grid size-8 place-items-center rounded-full bg-status-ready text-status-ready-on'
                    : 'grid size-8 place-items-center rounded-full border border-border-strong text-ink-muted'
                }
              >
                {s.done ? <Icon name="ready" size={18} /> : <Icon name="pending" size={18} />}
              </span>
              <span className={s.done ? 'font-semibold' : 'text-ink-muted'}>{s.label}</span>
              <span className="ml-auto text-sm text-ink-muted tabular-nums">{s.time}</span>
            </li>
          ))}
        </ol>
        <Card className="grid gap-2">
          <SumRow label="Total a pagar al recibir" cents={87500} strong />
          <p className="text-sm text-ink-secondary">Efectivo · pagas con $1 000.00</p>
        </Card>
        <div className="grid gap-2">
          <Button size="customer" variant="secondary" icon="message">
            Escribir al restaurante por WhatsApp
          </Button>
          <Button size="customer" variant="ghost" icon="receipt">
            Pedir factura
          </Button>
        </div>
      </div>
    </Brand>
  );
}
