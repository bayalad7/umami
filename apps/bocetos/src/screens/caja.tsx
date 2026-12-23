// Pantallas de CAJA (computadora de 1440 × 900 con impresora y cajón): cobro y mostrador.

import {
  Button,
  Card,
  Choice,
  ChoiceGroup,
  DishTile,
  Icon,
  IconButton,
  Money,
  SectionTitle,
  StatusBadge,
  SumRow,
  TextField,
  formatMoney,
} from '@umami/ui';

import { cart, incoming, menu } from '../data';
import { StaffBar } from './mesero';

/** Barra del turno: quién cobra, desde cuándo y el fondo. */
function ShiftInfo() {
  return (
    <>
      <span>Cajera: Ana</span>
      <span>Turno desde 09:00</span>
      <span className="tabular-nums">Fondo {formatMoney(150000)}</span>
    </>
  );
}

/** 9. Cobro: la cuenta a la izquierda, los pagos a la derecha, el total enorme y una sola acción. */
export function PayScreen() {
  return (
    <div className="flex h-full flex-col bg-surface-canvas">
      <StaffBar title="Cobrar · Mesa 3" right={<ShiftInfo />} />
      <div className="grid flex-1 grid-cols-[1fr_520px] gap-4 overflow-hidden p-4">
        <Card className="grid content-start gap-3 overflow-auto">
          <SectionTitle aside="4 personas · 41 min">Cuenta</SectionTitle>
          {[...cart, { qty: 2, name: 'Cóctel campechano', detail: 'Grande', cents: 42000 }].map(
            (l) => (
              <div
                key={l.name}
                className="flex justify-between gap-3 border-b border-border-subtle pb-2"
              >
                <div>
                  <p className="text-lg font-semibold">
                    {l.qty} {l.name}
                  </p>
                  {l.detail !== undefined && (
                    <p className="text-sm text-ink-secondary">{l.detail}</p>
                  )}
                </div>
                <Money cents={l.cents} className="text-lg" />
              </div>
            ),
          )}
          <SumRow label="Subtotal" cents={125000} />
          <SumRow
            label={
              <span className="flex items-center gap-1">
                Descuento 10 % <span className="text-sm text-ink-muted">(autorizó Admin)</span>
              </span>
            }
            cents={-12500}
          />
          <SumRow label="Propina sugerida 10 %" cents={11250} />
          <p className="text-sm text-ink-muted">IVA incluido: {formatMoney(15517)}</p>
        </Card>
        <div className="grid content-start gap-4">
          <Card className="grid gap-1">
            <p className="text-ink-secondary">Total a cobrar</p>
            <Money cents={123750} className="text-6xl font-bold" />
          </Card>
          <Card className="grid gap-3">
            <SectionTitle aside="Puede ser más de una">Formas de pago</SectionTitle>
            <div className="flex items-center justify-between gap-2">
              <span className="flex items-center gap-2 text-lg">
                <Icon name="card" /> Tarjeta
              </span>
              <Money cents={80000} className="text-lg font-semibold" />
              <IconButton icon="delete" label="Quitar pago con tarjeta" />
            </div>
            <div className="flex items-center justify-between gap-2">
              <span className="flex items-center gap-2 text-lg">
                <Icon name="cash" /> Efectivo
              </span>
              <Money cents={43750} className="text-lg font-semibold" />
              <IconButton icon="delete" label="Quitar pago en efectivo" />
            </div>
            <TextField
              label="Recibido en efectivo"
              icon="cash"
              defaultValue="$500.00"
              description="Cambio: $62.50"
            />
            <ChoiceGroup
              label="Formas de pago"
              hideLabel
              selectionMode="multiple"
              defaultValue={['cash', 'card']}
            >
              <Choice value="cash" label="Efectivo" />
              <Choice value="card" label="Tarjeta" />
              <Choice value="transfer" label="Transferencia" />
            </ChoiceGroup>
            <p className="flex items-center gap-2 font-semibold text-success-text">
              <Icon name="success" size={18} /> Pagos completos: falta {formatMoney(0)}
            </p>
          </Card>
          <Button icon="print" className="w-full text-xl">
            Cobrar e imprimir ticket · {formatMoney(123750)}
          </Button>
          <Button variant="ghost" className="w-full" icon="split">
            Dividir cuenta
          </Button>
        </div>
      </div>
    </div>
  );
}

/** 10. Mostrador: capturar rápido una orden de mostrador y atender los pedidos que llegan en línea. */
export function CounterScreen() {
  return (
    <div className="flex h-full flex-col bg-surface-canvas">
      <StaffBar title="Mostrador" right={<ShiftInfo />} />
      <div className="grid flex-1 grid-cols-[1fr_420px] gap-4 overflow-hidden p-4">
        <div className="grid content-start gap-4 overflow-auto">
          <Card className="grid gap-3 border-2 border-accent">
            <SectionTitle aside="Aceptar antes de 5 min">Pedidos por aceptar</SectionTitle>
            {incoming.map((p) => (
              <div key={p.id} className="flex items-center gap-3 rounded-md bg-surface-sunken p-3">
                <div className="grid">
                  <p className="text-lg font-bold">
                    {p.folio} · {p.channel}
                  </p>
                  <p className="text-sm text-ink-secondary">
                    {p.mode} · {p.who} · hace {p.minutes} min
                  </p>
                </div>
                <Money cents={p.cents} className="ml-auto text-lg font-semibold" />
                <Button variant="secondary">Ver</Button>
                <Button variant="secondary" icon="ready">
                  Aceptar
                </Button>
              </div>
            ))}
          </Card>
          <TextField
            label="Buscar platillo"
            type="search"
            icon="search"
            placeholder="Escribe: agua, cev, mich…"
          />
          <div className="grid grid-cols-3 gap-3">
            {menu.map((d) => (
              <DishTile key={d.id} name={d.name} cents={d.fromCents} soldOut={d.soldOut} />
            ))}
          </div>
        </div>
        <Card className="flex flex-col gap-3">
          <SectionTitle aside="Turno 42">Orden de mostrador</SectionTitle>
          <TextField label="Nombre para llamar" defaultValue="Ana" icon="user" />
          <ChoiceGroup label="Para dónde" hideLabel defaultValue={['togo']}>
            <Choice value="here" label="Para comer aquí" />
            <Choice value="togo" label="Para llevar" />
          </ChoiceGroup>
          <div className="grid flex-1 content-start gap-2">
            <div className="flex justify-between">
              <span>1 Ceviche de pescado</span>
              <Money cents={18000} />
            </div>
            <div className="flex justify-between">
              <span>2 Michelada</span>
              <Money cents={17000} />
            </div>
            <div className="flex items-center justify-between gap-2">
              <span>Estado en cocina</span>
              <StatusBadge status="pending" />
            </div>
          </div>
          <SumRow label="Total" cents={35000} strong />
          <Button icon="kitchen" className="w-full text-lg">
            Enviar a cocina y cobrar · {formatMoney(35000)}
          </Button>
        </Card>
      </div>
    </div>
  );
}
