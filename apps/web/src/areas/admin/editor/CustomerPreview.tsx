/**
 * La vista previa del cliente en el editor (CU-022 paso 3): el producto como lo vería quien pide, con sus preguntas y el
 * precio que pagaría, calculado en vivo con lo que se está editando, antes de guardar.
 *
 * Cómo funciona: arma un menú de un solo producto con el documento (`previewMenuOf`) y le pregunta a `@umami/domain`
 * el precio (`priceItem`) y qué opciones se pueden elegir (`offeredOptions`), con las mismas reglas que el servidor
 * (pasan los mismos casos de `contracts/examples/pricing/`). Con «Como en la sucursal», usa además los ajustes de la
 * sucursal: lo que no vende, sus precios propios y lo agotado del día.
 *
 * Por qué así: un error de precio se ve aquí, eligiendo como el cliente, y no en la caja con alguien esperando.
 *
 * @packageDocumentation
 */

import {
  EDITING_PRODUCT_ID,
  offeredOptions,
  previewMenuOf,
  priceItem,
  type BranchAdjustments,
  type EditorProduct,
  type ItemPrice,
} from '@umami/domain';
import {
  Card,
  Choice,
  ChoiceGroup,
  Icon,
  Money,
  RepeatChoice,
  RepeatChoiceGroup,
  SectionTitle,
  Switch,
} from '@umami/ui';
import { useState } from 'react';

/** Una sucursal para ver el precio como en ella. */
export interface PreviewBranch {
  readonly id: string;
  readonly name: string;
  readonly adjustments: BranchAdjustments;
}

/** Props de {@link CustomerPreview}. */
export interface CustomerPreviewProps {
  readonly doc: EditorProduct;
  /** El id del producto guardado (sus precios propios en la sucursal apuntan a él); sin él, uno provisional. */
  readonly productId?: string;
  /** La sucursal, si ya se conocen sus ajustes (solo para un producto guardado). */
  readonly branch?: PreviewBranch;
}

/** El nombre que se muestra de una pieza: el suyo o, si está vacío, «Grupo 2», «Opción 3»… */
function shownName(name: string, fallback: string): string {
  return name.trim() === '' ? fallback : name;
}

/** Por qué no hay precio, en palabras del administrador. */
function whyNoPrice(result: Extract<ItemPrice, { ok: false }>, doc: EditorProduct): string {
  const group = doc.option_groups.find((g) => g.id === result.error.groupId);
  const groupName = group === undefined ? 'una pregunta' : `«${shownName(group.name, 'un grupo')}»`;
  switch (result.error.code) {
    case 'MISSING_REQUIRED_OPTION':
      return `Falta elegir en ${groupName}.`;
    case 'TOO_MANY_OPTIONS':
      return `En ${groupName} se eligen menos opciones.`;
    case 'NOT_OFFERED':
      return 'Esta combinación no tiene precio: el cliente no la puede pedir.';
    case 'PRODUCT_UNAVAILABLE':
      return 'No se puede pedir aquí: no está a la venta, la sucursal no lo vende o está agotado.';
    case 'AMBIGUOUS_RULES':
      return 'Dos precios dicen lo mismo para esta combinación: corrige la tabla.';
    case 'MISSING_VARIANT':
      return 'Elige una presentación.';
    default:
      return 'Todavía no se puede calcular el precio: revisa los avisos de arriba.';
  }
}

/** La tarjeta «Así lo ve el cliente». */
export function CustomerPreview({ doc, productId, branch }: CustomerPreviewProps) {
  const [variantChoice, setVariantChoice] = useState<string | null>(null);
  // Lo que eligió la persona por grupo. Un grupo que no está aquí usa su opción por omisión, como en el menú.
  const [picked, setPicked] = useState<Readonly<Record<string, readonly string[]>>>({});
  const [asBranch, setAsBranch] = useState(false);

  // Lo elegido se ajusta al documento de ahora: una presentación o una opción borrada deja de contar.
  const variant = doc.variants.find((v) => v.id === variantChoice) ?? doc.variants[0];
  if (variant === undefined) {
    return (
      <Card className="grid gap-3">
        <SectionTitle>Así lo ve el cliente</SectionTitle>
        <p className="text-ink-secondary">Agrega una presentación para ver el precio.</p>
      </Card>
    );
  }
  const groups = doc.option_groups.filter(
    (g) => g.variant_ids === null || g.variant_ids.includes(variant.id),
  );
  const selections: Record<string, string[]> = {};
  for (const g of groups) {
    const ids = picked[g.id] ?? (g.default_option_id === null ? [] : [g.default_option_id]);
    selections[g.id] = ids.filter((id) => g.options.some((o) => o.id === id));
  }

  const useBranch = asBranch && branch !== undefined;
  const id = productId ?? EDITING_PRODUCT_ID;
  const menu = previewMenuOf(doc, {
    productId: id,
    ...(useBranch ? { branch: { id: branch.id, adjustments: branch.adjustments } } : {}),
  });
  const request = {
    productId: id,
    variantId: variant.id,
    selections,
    ...(useBranch ? { branchId: branch.id } : {}),
  };
  const price = priceItem(menu, request);
  const offered = offeredOptions(menu, request);

  return (
    <Card className="grid gap-4">
      <SectionTitle>Así lo ve el cliente</SectionTitle>
      {branch !== undefined && (
        <Switch
          label={`Como en ${branch.name}`}
          description="Con lo que esa sucursal no vende, sus precios propios y lo agotado hoy."
          isSelected={asBranch}
          onChange={setAsBranch}
        />
      )}
      {doc.variants.length > 1 && (
        <ChoiceGroup
          label="Presentación"
          value={[variant.id]}
          onChange={(ids) => {
            const next = ids[0];
            if (next !== undefined) setVariantChoice(next);
          }}
        >
          {doc.variants.map((v, i) => (
            <Choice
              key={v.id}
              value={v.id}
              label={shownName(v.name, `Presentación ${String(i + 1)}`)}
            />
          ))}
        </ChoiceGroup>
      )}
      {groups.map((g, i) => {
        const canPick = offered.ok ? offered.offered.get(g.id) : undefined;
        const chosen = selections[g.id] ?? [];
        const groupName = shownName(g.name, `Grupo ${String(i + 1)}`);
        if (g.allow_repeats) {
          // Una pregunta que deja repetir («3 tacos, de los que quieras»): un contador por opción (P-088). Una opción que
          // ya no tiene precio con lo elegido no deja agregar otra, pero sí quitar las que lleva.
          return (
            <RepeatChoiceGroup
              key={g.id}
              label={groupName}
              description={`${g.min > 0 ? 'Obligatorio' : 'Opcional'} · se puede repetir`}
              max={g.max}
              value={chosen}
              onChange={(ids) => {
                setPicked({ ...picked, [g.id]: ids });
              }}
            >
              {g.options.map((o, j) => (
                <RepeatChoice
                  key={o.id}
                  value={o.id}
                  label={shownName(o.name, `Opción ${String(j + 1)}`)}
                  extraCents={o.price_delta_cents}
                  canAdd={canPick === undefined || canPick.includes(o.id)}
                />
              ))}
            </RepeatChoiceGroup>
          );
        }
        return (
          <ChoiceGroup
            key={g.id}
            label={groupName}
            description={g.min > 0 ? 'Obligatorio' : 'Opcional'}
            selectionMode={g.max === 1 ? 'single' : 'multiple'}
            // Opcional de una respuesta: lo elegido se puede quitar, como en la hoja del platillo de apps/pedidos.
            isClearable={g.min === 0}
            value={chosen}
            onChange={(ids) => {
              setPicked({ ...picked, [g.id]: ids });
            }}
          >
            {g.options.map((o, j) => (
              <Choice
                key={o.id}
                value={o.id}
                label={shownName(o.name, `Opción ${String(j + 1)}`)}
                extraCents={o.price_delta_cents}
                // Una opción sin precio con lo elegido se apaga (como en el menú del cliente), salvo si ya está elegida:
                // así se puede quitar.
                isDisabled={
                  canPick !== undefined && !canPick.includes(o.id) && !chosen.includes(o.id)
                }
              />
            ))}
          </ChoiceGroup>
        );
      })}
      <div aria-live="polite" className="rounded-md bg-surface-sunken p-3">
        {price.ok ? (
          <p className="flex items-baseline justify-between gap-3">
            <span className="font-semibold">Precio para el cliente</span>
            <Money cents={price.unitPriceCents} className="text-2xl font-bold" />
          </p>
        ) : (
          <p className="flex items-center gap-2 text-ink-secondary">
            <Icon name="info" />
            {whyNoPrice(price, doc)}
          </p>
        )}
      </div>
    </Card>
  );
}
