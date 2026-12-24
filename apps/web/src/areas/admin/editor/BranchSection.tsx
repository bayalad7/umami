/**
 * Lo de un producto en **esta sucursal** (CU-022 paso 5 y CU-011): si se vende aquí, en qué estación se prepara, sus
 * precios propios y «Agotar por hoy».
 *
 * Cómo funciona: a diferencia del resto del editor, cada cambio de aquí se guarda al momento con su propia escritura
 * (y su `Idempotency-Key`): son ajustes de la operación de la sucursal, no del producto de la empresa, y no esperan a
 * «Guardar cambios». Por eso trabajan con el producto **guardado** (sus reglas con sus ids), no con lo que se está
 * editando: un precio propio apunta a una regla que ya existe en el servidor.
 *
 * Después de cada cambio se marca vieja solo la parte de la sucursal en la caché (`invalidateBranchMenu`), nunca el
 * producto: volver a pedirlo rehace el formulario y perdería lo que no se ha guardado.
 *
 * @packageDocumentation
 */

import { conditionLabels, formatMoney, type EditorProduct } from '@umami/domain';
import { Button, Card, Icon, MoneyField, SectionTitle, Select, Switch } from '@umami/ui';
import { useQuery } from '@tanstack/react-query';
import { useRouteContext } from '@tanstack/react-router';
import { useState } from 'react';

import type { MenuProduct } from '../../../menu/api';
import {
  availabilityQuery,
  branchSettingsQuery,
  invalidateBranchMenu,
  releaseBlock,
  removePriceOverride,
  setBranchProduct,
  setPriceOverride,
  soldOutForToday,
  stationsQuery,
  type AvailabilityBlock,
  type BranchProduct,
} from '../../../menu/branch-api';
import { docOfProduct } from '../../../menu/doc';
import { stationKindLabels } from '../../../menu/labels';
import { menuErrorMessage } from '../../../menu/messages';
import { useWrite } from '../../../menu/useWrite';

/** El valor del `Select` de estación que quiere decir «la estación por omisión de su tipo». */
const DEFAULT_STATION = 'default';

/** Props de {@link BranchSection}. */
export interface BranchSectionProps {
  /** El producto como está guardado. */
  readonly product: MenuProduct;
}

/** Cómo se lee una regla guardada: «Litro», «Litro · Pescado», «Cualquier presentación». */
function ruleLabel(rule: MenuProduct['price_rules'][number], doc: EditorProduct): string {
  const variant = doc.variants.find((v) => v.id === rule.variant_id);
  const head =
    rule.variant_id === null ? 'Cualquier presentación' : (variant?.name ?? 'Presentación borrada');
  return [head, ...conditionLabels(rule.conditions, doc)].join(' · ');
}

/** La tarjeta «En la sucursal». */
export function BranchSection({ product }: BranchSectionProps) {
  const { api, queryClient, branch } = useRouteContext({ from: '/s/$branchId/admin' });
  const settings = useQuery(branchSettingsQuery(api, branch.id));
  const stations = useQuery(stationsQuery(api, branch.id, false));
  const blocks = useQuery(availabilityQuery(api, branch.id));

  // Una sola escritura para todos los cambios de aquí (useWrite repite la llave si se reintenta lo mismo) y, al terminar
  // (bien o mal), se vuelve a pedir lo de la sucursal para mostrar lo que guardó el servidor.
  const change = useWrite(() => invalidateBranchMenu(queryClient, branch.id));

  const title = <SectionTitle aside="Se guarda al momento">{`En ${branch.name}`}</SectionTitle>;
  if (settings.isPending || stations.isPending || blocks.isPending) {
    return (
      <Card className="grid gap-3">
        {title}
        <p role="status" className="text-ink-secondary">
          Cargando lo de la sucursal…
        </p>
      </Card>
    );
  }
  // Solo sin datos se muestra el error en lugar de la tarjeta: un fallo al actualizar de fondo deja ver lo de antes.
  if (settings.data === undefined || stations.data === undefined || blocks.data === undefined) {
    return (
      <Card className="grid gap-3">
        {title}
        <p role="alert" className="flex items-center gap-2 text-error-text">
          <Icon name="error" />
          {menuErrorMessage(settings.error ?? stations.error ?? blocks.error)}
        </p>
        <Button
          variant="secondary"
          className="justify-self-start"
          onPress={() => {
            void invalidateBranchMenu(queryClient, branch.id);
          }}
        >
          Volver a intentar
        </Button>
      </Card>
    );
  }

  const doc = docOfProduct(product);
  // Sin ajuste, el producto se vende en la estación por omisión de su tipo (contrato, «getBranchMenuSettings»).
  const current: BranchProduct = settings.data.products.find(
    (p) => p.product_id === product.id,
  ) ?? {
    product_id: product.id,
    enabled: true,
    station_id: null,
    sort: null,
  };
  const ofKind = stations.data.filter((s) => s.kind === product.station_kind);
  // La estación elegida solo cuenta si sigue vigente y es del tipo del producto. Si no (la archivaron, o la eligieron
  // con otro tipo), se manda «la de siempre»: la API rechazaría una estación que ya no sirve y ni siquiera se podría
  // dejar de vender el producto.
  const chosenStation = ofKind.some((s) => s.id === current.station_id) ? current.station_id : null;
  const save = (patch: Partial<Pick<BranchProduct, 'enabled' | 'station_id'>>) => {
    const input = {
      enabled: current.enabled,
      station_id: chosenStation,
      sort: current.sort,
      ...patch,
    };
    change.mutate({
      id: `producto:${product.id}:${JSON.stringify(input)}`,
      run: (key) => setBranchProduct(api, key, branch.id, product.id, input),
    });
  };
  const overrides = new Map(settings.data.price_overrides.map((o) => [o.rule_id, o.price_cents]));
  const active = blocks.data.filter((b) => b.archived_at === null);
  const productBlock = active.find((b) => b.product_id === product.id);

  return (
    <Card className="grid gap-4">
      {title}
      {change.isError && (
        <p
          role="alert"
          className="flex items-center gap-2 rounded-md bg-error-subtle p-3 text-error-text"
        >
          <Icon name="error" />
          {menuErrorMessage(change.error)}
        </p>
      )}

      <Switch
        label={`Se vende en ${branch.name}`}
        description="Apagado, no sale en el menú de esta sucursal; las demás no cambian."
        isSelected={current.enabled}
        isDisabled={change.isPending}
        onChange={(enabled) => {
          save({ enabled });
        }}
      />
      <Select
        label="Se prepara en"
        value={chosenStation ?? DEFAULT_STATION}
        isDisabled={change.isPending}
        onChange={(id) => {
          save({ station_id: id === DEFAULT_STATION ? null : id });
        }}
        options={[
          {
            id: DEFAULT_STATION,
            label: `La de siempre (${stationKindLabels[product.station_kind].toLowerCase()})`,
          },
          ...ofKind.map((s) => ({ id: s.id, label: s.name })),
        ]}
        {...(current.station_id !== null && chosenStation === null
          ? { description: 'La estación que tenía ya no está o es de otro tipo: elige otra.' }
          : {})}
      />

      <div className="grid gap-2">
        <h3 className="font-semibold">Agotados de hoy</h3>
        <SoldOutRow
          label={product.name}
          block={productBlock}
          isPending={change.isPending}
          onSoldOut={() => {
            change.mutate({
              id: `agotar:${product.id}`,
              run: (key) => soldOutForToday(api, key, branch.id, { productIds: [product.id] }),
            });
          }}
          onRelease={(block) => {
            change.mutate({
              id: `ofrecer:${block.id}`,
              run: (key) => releaseBlock(api, key, branch.id, block.id),
            });
          }}
        />
        {doc.option_groups.flatMap((g) =>
          g.options.map((o) => (
            <SoldOutRow
              key={o.id}
              label={`${o.name} (${g.name})`}
              block={active.find((b) => b.option_id === o.id)}
              isPending={change.isPending}
              onSoldOut={() => {
                change.mutate({
                  id: `agotar:${o.id}`,
                  run: (key) => soldOutForToday(api, key, branch.id, { optionIds: [o.id] }),
                });
              }}
              onRelease={(block) => {
                change.mutate({
                  id: `ofrecer:${block.id}`,
                  run: (key) => releaseBlock(api, key, branch.id, block.id),
                });
              }}
            />
          )),
        )}
      </div>

      {product.price_rules.length > 0 && (
        <div className="grid gap-2">
          <h3 className="font-semibold">Precios propios de {branch.name}</h3>
          <p className="text-sm text-ink-secondary">
            Solo cambia el importe; las combinaciones son las de la empresa. Son de lo guardado: un
            precio nuevo de la tabla aparece aquí después de guardar.
          </p>
          {product.price_rules.map((rule) => {
            const override = overrides.get(rule.id) ?? null;
            return (
              <OverrideRow
                // Concepto — `key` con el valor: si el servidor cambia el precio propio, la fila empieza de nuevo con él.
                key={`${rule.id}:${String(override)}`}
                label={ruleLabel(rule, doc)}
                companyCents={rule.price_cents}
                override={override}
                isPending={change.isPending}
                onSave={(cents) => {
                  change.mutate({
                    id: `precio:${rule.id}:${String(cents)}`,
                    run: (key) => setPriceOverride(api, key, branch.id, rule.id, cents),
                  });
                }}
                onRemove={() => {
                  change.mutate({
                    id: `quitar-precio:${rule.id}`,
                    run: (key) => removePriceOverride(api, key, branch.id, rule.id),
                  });
                }}
              />
            );
          })}
        </div>
      )}
    </Card>
  );
}

/** Una fila de «Agotados de hoy»: el nombre y «Agotar por hoy» o «Volver a ofrecer». */
function SoldOutRow({
  label,
  block,
  isPending,
  onSoldOut,
  onRelease,
}: {
  label: string;
  block: AvailabilityBlock | undefined;
  isPending: boolean;
  onSoldOut: () => void;
  onRelease: (block: AvailabilityBlock) => void;
}) {
  return (
    <div className="flex flex-wrap items-center justify-between gap-2">
      <span className="flex items-center gap-2">
        {block !== undefined && <Icon name="cancelled" />}
        {label}
        {block !== undefined && (
          <span className="text-sm text-ink-secondary">
            {block.to_date === null ? 'Agotado hasta que se regrese' : 'Agotado hoy'}
          </span>
        )}
      </span>
      {block === undefined ? (
        <Button variant="secondary" isDisabled={isPending} onPress={onSoldOut}>
          {`Agotar «${label}» por hoy`}
        </Button>
      ) : (
        <Button
          variant="secondary"
          isDisabled={isPending}
          onPress={() => {
            onRelease(block);
          }}
        >
          {`Volver a ofrecer «${label}»`}
        </Button>
      )}
    </div>
  );
}

/** Una fila de «Precios propios»: el precio de la empresa, el de la sucursal y sus botones. */
function OverrideRow({
  label,
  companyCents,
  override,
  isPending,
  onSave,
  onRemove,
}: {
  label: string;
  companyCents: number;
  override: number | null;
  isPending: boolean;
  onSave: (cents: number) => void;
  onRemove: () => void;
}) {
  // Lo escrito, antes de guardar. Empieza con el precio propio (o vacío si usa el de la empresa).
  const [draft, setDraft] = useState<number | null>(override);
  return (
    <div className="flex flex-wrap items-end gap-3">
      <MoneyField
        label={`Precio de ${label} en la sucursal`}
        description={`Empresa: ${formatMoney(companyCents)}`}
        allowEmpty
        minCents={1}
        valueCents={draft}
        onChange={setDraft}
        className="min-w-48"
      />
      <Button
        aria-label={`Guardar el precio de ${label}`}
        variant="secondary"
        isDisabled={isPending || draft === null || draft === override}
        onPress={() => {
          if (draft !== null) onSave(draft);
        }}
      >
        Guardar precio
      </Button>
      {override !== null && (
        <Button
          aria-label={`Usar el precio de la empresa en ${label}`}
          variant="ghost"
          isDisabled={isPending}
          onPress={onRemove}
        >
          Usar el de la empresa
        </Button>
      )}
    </div>
  );
}
