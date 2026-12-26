// Vista previa de @umami/ui: todos los componentes en los tres temas, lado a lado.
//
// Cómo funciona: cada panel lleva `data-theme` (light, dark o kitchen). Los tokens cambian de valor según ese
// atributo (tokens.css), así que el MISMO componente se pinta con los colores de cada tema.

import { StrictMode, useState } from 'react';
import { createRoot } from 'react-dom/client';

import {
  BottomBar,
  Button,
  Card,
  Choice,
  ChoiceGroup,
  ConfirmDialog,
  DishTile,
  IconButton,
  LinkButton,
  LateBadge,
  Logo,
  Money,
  MoneyField,
  PinPad,
  RepeatChoice,
  RepeatChoiceGroup,
  SectionTitle,
  Select,
  StatusBadge,
  Stepper,
  Notice,
  SumRow,
  Switch,
  TextArea,
  TextField,
} from '../src';
import type { OperationStatus, ThemeName } from '../src';

import './preview.css';

const STATUSES: OperationStatus[] = ['pending', 'preparing', 'ready', 'delivered', 'cancelled'];
const PANELS: { theme: ThemeName; title: string; use: string }[] = [
  { theme: 'light', title: 'Claro', use: 'Caja y administración' },
  { theme: 'dark', title: 'Oscuro', use: 'Según el sistema' },
  { theme: 'kitchen', title: 'Cocina', use: 'Alto contraste' },
];

/**
 * Un botón que simula cobrar: al tocarlo queda «cargando» 1.5 s.
 *
 * Concepto — `useState`: un «hook» de React que guarda un valor que puede cambiar (aquí, si está cobrando). Cuando
 * cambia con `setPending`, React vuelve a pintar el componente con el valor nuevo.
 */
function PayButton() {
  const [pending, setPending] = useState(false);
  return (
    <Button
      icon="cash"
      isPending={pending}
      onPress={() => {
        setPending(true);
        setTimeout(() => {
          setPending(false);
        }, 1500);
      }}
    >
      Cobrar $1 250.00
    </Button>
  );
}

/** Un panel con todos los componentes en un tema. */
function Panel({ theme, title, use }: { theme: ThemeName; title: string; use: string }) {
  return (
    <section
      data-theme={theme}
      aria-label={`Tema ${title.toLowerCase()}`}
      className="grid content-start gap-5 rounded-xl border border-border-subtle bg-surface-canvas p-5 text-ink"
    >
      <header className="flex items-center gap-3">
        <Logo size={40} />
        <div>
          <p className="text-lg font-bold">Tema {title.toLowerCase()}</p>
          <p className="text-sm text-ink-muted">{use}</p>
        </div>
      </header>

      <div className="grid gap-2">
        <p className="text-sm font-semibold text-ink-secondary">Botones (48 px, personal)</p>
        <div className="flex flex-wrap gap-2">
          <PayButton />
          <Button variant="secondary">Dividir cuenta</Button>
          <Button variant="danger" icon="delete">
            Cancelar pedido
          </Button>
          <Button variant="ghost">Ver más</Button>
          <Button isDisabled>Enviar a cocina</Button>
          <LinkButton href="https://wa.me/520000000000" target="_blank" icon="message">
            Escribir por WhatsApp
          </LinkButton>
          <IconButton icon="close" label="Cerrar" />
          <IconButton icon="add" label="Agregar platillo" variant="secondary" />
        </div>
        <p className="text-sm font-semibold text-ink-secondary">Botón para clientes (44 px)</p>
        <div>
          <Button size="customer">Agregar al pedido</Button>
        </div>
      </div>

      <div className="grid gap-2">
        <p className="text-sm font-semibold text-ink-secondary">Estados</p>
        <div className="flex flex-wrap gap-2">
          {STATUSES.map((s) => (
            <StatusBadge key={s} status={s} />
          ))}
        </div>
        <p className="text-sm font-semibold text-ink-secondary">
          La condición «retrasado», junto al estado
        </p>
        <div className="flex flex-wrap gap-2">
          <StatusBadge status="preparing" size="lg" />
          <LateBadge minutes={8} size="lg" />
        </div>
      </div>

      <Card className="grid gap-3">
        <SectionTitle aside="Campos y opciones">Controles</SectionTitle>
        <TextField label="Teléfono" type="tel" icon="phone" description="10 dígitos" />
        <TextField
          label="Recibido en efectivo"
          icon="cash"
          defaultValue="$50.00"
          errorMessage="Falta $300.00 para cubrir el total"
        />
        <ChoiceGroup label="Tamaño" description="Obligatorio · elige 1" defaultValue={['half']}>
          <Choice value="half" label="Medio kilo" />
          <Choice value="kilo" label="Kilo" extraCents={25000} />
        </ChoiceGroup>
        <ChoiceGroup
          label="Formas de pago"
          description="Puede ser más de una"
          selectionMode="multiple"
          defaultValue={['cash', 'card']}
        >
          <Choice value="cash" label="Efectivo" />
          <Choice value="card" label="Tarjeta" />
          <Choice value="transfer" label="Transferencia" isDisabled />
        </ChoiceGroup>
        <Stepper label="Cantidad" defaultValue={2} />
        <ComboDemo />
      </Card>

      <Card>
        <PinDemo />
      </Card>

      <Card className="grid gap-3">
        <SectionTitle aside="Sesión 1.3.5">Editor del menú</SectionTitle>
        <EditorDemo />
      </Card>

      <div className="grid grid-cols-2 gap-2">
        <DishTile name="Aguachile verde" cents={30000} />
        <DishTile name="Tostada de pulpo" cents={9500} soldOut />
      </div>

      <Card className="grid gap-2">
        <SumRow label="Subtotal" cents={125000} />
        <SumRow label="Descuento 10 %" cents={-12500} />
        <SumRow label="Total" cents={112500} strong />
      </Card>

      <div className="grid gap-2">
        <Notice>Puedes programar para el viernes.</Notice>
        <Notice tone="warning">El precio cambió: ahora son $680.00.</Notice>
        <Notice tone="error">No se pudo enviar. Inténtalo otra vez.</Notice>
        <Notice tone="success">Recibimos tu pedido.</Notice>
      </div>

      <BottomBar className="rounded-lg">
        <Button size="customer" className="w-full" icon="forward">
          Continuar · $1 125.00
        </Button>
      </BottomBar>

      <div className="grid gap-1 rounded-lg bg-surface-raised p-4 shadow-sm">
        <p className="text-sm text-ink-muted">Total a cobrar</p>
        <Money cents={125000} className="text-5xl font-bold" />
        <div className="grid justify-end text-right text-lg">
          <Money cents={18500} />
          <Money cents={99950} />
          <Money cents={-3500} className="text-status-cancelled-text" />
        </div>
      </div>
    </section>
  );
}

/** Las opciones que se repiten (el combo taquero), con su estado: 3 tacos, una opción con recargo y otra agotada. */
function ComboDemo() {
  const [tacos, setTacos] = useState<string[]>(['pastor', 'pastor']);
  return (
    <RepeatChoiceGroup
      label="Tacos (3)"
      description="Elige 3 · puedes repetir"
      max={3}
      value={tacos}
      onChange={setTacos}
    >
      <RepeatChoice value="pastor" label="Pastor" />
      <RepeatChoice value="bistec" label="Bistec" extraCents={1000} />
      <RepeatChoice value="suadero" label="Suadero" soldOut />
    </RepeatChoiceGroup>
  );
}

/** El teclado del PIN con su estado; «Entrar» lo borra, como haría la pantalla tras revisarlo. */
function PinDemo() {
  const [pin, setPin] = useState('');
  return (
    <PinPad
      label="PIN de ejemplo"
      value={pin}
      onChange={setPin}
      onSubmit={() => {
        setPin('');
      }}
    />
  );
}

/**
 * Los controles del editor del menú con su estado. Ojo: la lista de `Select` y la ventana de `ConfirmDialog` se pintan
 * en un portal dentro de `<body>`, fuera del panel, así que salen con el tema del sistema y no con el del panel (P-086).
 */
function EditorDemo() {
  const [category, setCategory] = useState<string | null>('ceviches');
  const [onSale, setOnSale] = useState(true);
  const [description, setDescription] = useState('Pescado, limón y chile');
  const [price, setPrice] = useState<number | null>(23000);
  const [asking, setAsking] = useState(false);
  return (
    <>
      <Select
        label="Sección"
        value={category}
        onChange={setCategory}
        options={[
          { id: 'ceviches', label: 'Ceviches' },
          { id: 'aguachiles', label: 'Aguachiles' },
          { id: 'bebidas', label: 'Bebidas', description: 'Archivada', isDisabled: true },
        ]}
      />
      <Switch
        label="A la venta"
        description="Los clientes lo ven en el menú"
        isSelected={onSale}
        onChange={setOnSale}
      />
      <TextArea label="Descripción" value={description} onChange={setDescription} maxLength={500} />
      <MoneyField
        label="Precio del litro con pescado"
        valueCents={price}
        onChange={setPrice}
        minCents={1}
      />
      <Button
        variant="secondary"
        onPress={() => {
          setAsking(true);
        }}
      >
        Guardar cambios
      </Button>
      <ConfirmDialog
        isOpen={asking}
        title="¿Guardar los cambios del ceviche?"
        confirmLabel="Guardar y publicar"
        onConfirm={() => {
          setAsking(false);
        }}
        onCancel={() => {
          setAsking(false);
        }}
      >
        <p>3 precios cambian · 1 opción nueva</p>
        <p>Aplica en cuanto guardes; lo ya pedido conserva su precio.</p>
      </ConfirmDialog>
    </>
  );
}

function Preview() {
  return (
    <main className="mx-auto grid max-w-[90rem] gap-6 p-6">
      <header className="grid gap-1">
        <h1 className="text-3xl font-bold">Umami UI · componentes</h1>
        <p className="text-ink-secondary">
          Vista previa de @umami/ui en los tres temas. Toca «Cobrar» para ver el estado de carga.
        </p>
      </header>
      <div className="grid gap-4 lg:grid-cols-3">
        {PANELS.map((p) => (
          <Panel key={p.theme} {...p} />
        ))}
      </div>
    </main>
  );
}

// Monta la página en <div id="root">. StrictMode revisa en desarrollo que los componentes no tengan efectos raros.
const root = document.getElementById('root');
if (root === null) throw new Error('Falta <div id="root"> en preview/index.html');
createRoot(root).render(
  <StrictMode>
    <Preview />
  </StrictMode>,
);
