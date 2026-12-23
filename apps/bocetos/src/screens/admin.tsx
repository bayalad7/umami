// Pantalla de ADMINISTRACIÓN (computadora de 1440 × 900): editor de producto.

import {
  Button,
  Card,
  Choice,
  ChoiceGroup,
  Icon,
  IconButton,
  Money,
  SectionTitle,
  TextField,
} from '@umami/ui';

import { StaffBar } from './mesero';

/** Una fila de la tabla de precios por combinación (marisco × tamaño), con la regla «Mixto». */
const PRICES: { seafood: string; half: number; kilo: number }[] = [
  { seafood: 'Camarón', half: 26000, kilo: 50000 },
  { seafood: 'Pulpo', half: 28000, kilo: 54000 },
  { seafood: 'Callo de hacha', half: 34000, kilo: 66000 },
  { seafood: 'Mixto (2 mariscos)', half: 30000, kilo: 58000 },
];

/** 11. Editor de producto: datos, grupos de opciones, precios por combinación, disponibilidad. */
export function ProductEditorScreen() {
  return (
    <div className="flex h-full flex-col bg-surface-canvas">
      <StaffBar
        title="Menú · Aguachile verde"
        right={<span>Administración · Sucursal Centro</span>}
      />
      <div className="grid flex-1 grid-cols-[1fr_1fr] gap-4 overflow-auto p-4">
        <div className="grid content-start gap-4">
          <Card className="grid gap-3">
            <SectionTitle>Datos</SectionTitle>
            <TextField label="Nombre" defaultValue="Aguachile verde" />
            <TextField
              label="Descripción"
              defaultValue="Camarón, pepino, cebolla morada y chile serrano"
            />
            <div className="grid grid-cols-2 gap-3">
              <TextField label="Categoría" defaultValue="Aguachiles" />
              <TextField label="Estación de cocina" defaultValue="Fría" />
            </div>
            <TextField
              label="Clave SAT (producto)"
              defaultValue="90101500 · Establecimientos para comer y beber"
              description="Se usa al facturar (CFDI 4.0)."
            />
          </Card>
          <Card className="grid gap-3">
            <ChoiceGroup
              label="Disponible en"
              selectionMode="multiple"
              defaultValue={['dine-in', 'counter', 'online']}
            >
              <Choice value="dine-in" label="Sala" />
              <Choice value="counter" label="Mostrador" />
              <Choice value="online" label="Web y WhatsApp" />
              <Choice value="rappi" label="Rappi" />
              <Choice value="ubereats" label="Uber Eats" />
            </ChoiceGroup>
            <div className="flex items-center justify-between rounded-md bg-surface-sunken p-3">
              <span className="flex items-center gap-2">
                <Icon name="warning" /> Marcar como agotado hoy
              </span>
              <Button variant="secondary">Agotar</Button>
            </div>
          </Card>
        </div>
        <div className="grid content-start gap-4">
          <Card className="grid gap-3">
            <SectionTitle aside="El cliente elige en este orden">Grupos de opciones</SectionTitle>
            {[
              { t: 'Tamaño', r: 'Obligatorio · elige 1', o: 'Medio kilo, Kilo' },
              {
                t: 'Marisco',
                r: 'Obligatorio · elige de 1 a 2',
                o: 'Camarón, Pulpo, Callo de hacha',
              },
              { t: 'Picor', r: 'Obligatorio · elige 1', o: 'Sin chile, Nivel 1, Nivel 2, Nivel 3' },
            ].map((g) => (
              <div
                key={g.t}
                className="flex items-center gap-3 rounded-md border border-border-subtle p-3"
              >
                <div className="grid flex-1">
                  <p className="font-semibold">{g.t}</p>
                  <p className="text-sm text-ink-secondary">
                    {g.r} · {g.o}
                  </p>
                </div>
                <IconButton icon="edit" label={`Editar grupo ${g.t}`} />
              </div>
            ))}
            <Button variant="ghost" icon="add">
              Agregar grupo de opciones
            </Button>
          </Card>
          <Card className="grid gap-3">
            <SectionTitle aside="IVA incluido">Precios por combinación</SectionTitle>
            <table className="w-full text-left tabular-nums">
              <thead className="text-sm text-ink-muted">
                <tr>
                  <th className="py-1 font-semibold">Marisco</th>
                  <th className="py-1 text-right font-semibold">Medio kilo</th>
                  <th className="py-1 text-right font-semibold">Kilo</th>
                </tr>
              </thead>
              <tbody>
                {PRICES.map((p) => (
                  <tr key={p.seafood} className="border-t border-border-subtle">
                    <td className="py-2">{p.seafood}</td>
                    <td className="py-2 text-right">
                      <Money cents={p.half} />
                    </td>
                    <td className="py-2 text-right">
                      <Money cents={p.kilo} />
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
            <p className="text-sm text-ink-muted">
              Si el cliente elige 2 mariscos se cobra la fila «Mixto». Un marisco sin precio no se
              ofrece.
            </p>
          </Card>
          <div className="flex justify-end gap-2">
            <Button variant="ghost">Descartar cambios</Button>
            <Button icon="ready">Guardar producto</Button>
          </div>
        </div>
      </div>
    </div>
  );
}
