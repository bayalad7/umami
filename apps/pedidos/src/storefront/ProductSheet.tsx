/**
 * La hoja de un platillo (CU-042, boceto `ux/bocetos/cliente-platillo.png`): el cliente elige la presentación y sus
 * respuestas, escribe una nota para la cocina, elige cuántos y lo agrega al pedido con el precio a la vista.
 *
 * Cómo funciona:
 * - Se abre a pantalla completa sobre el menú cuando la dirección trae `?producto=<id>` (`router.tsx`): el botón
 *   «atrás» del celular la cierra y el enlace se puede compartir (ADR-0029 §7).
 * - El precio y lo que se puede elegir los calcula `@umami/domain` con el menú de la página (`fromPublicMenu`):
 *   `priceItem` da el precio de lo elegido y `offeredOptions` qué respuestas todavía tienen precio. Son las mismas reglas
 *   que el servidor (pasan los casos de `contracts/examples/pricing/`), y el servidor vuelve a calcular al recibir la
 *   orden (1.4.3 y 1.4.4).
 * - También cambia un platillo que ya está en el pedido (`editing`, desde el carrito, 1.4.4).
 * - Lo agotado se ve con «Agotado» y no se puede elegir (ni cuenta como elegido, `selectionsFor`); lo que no tiene precio
 *   con lo elegido se apaga.
 * - Si falta algo, «Agregar al pedido» no se apaga: al tocarlo dice qué falta junto a la pregunta y lleva el foco ahí.
 *   Un botón apagado no dice por qué, y el lector de pantalla ni siquiera llega a él.
 *
 * Por qué una hoja ({@link Sheet} de `@umami/ui`) y no otra página: el menú se queda debajo, en el mismo lugar, y al
 * cerrar la hoja el cliente sigue donde iba. La hoja encierra el foco, se cierra con Esc y regresa el foco al platillo
 * que la abrió.
 *
 * @packageDocumentation
 */

import { fromPublicMenu, offeredOptions, priceItem } from '@umami/domain';
import {
  Button,
  Choice,
  ChoiceGroup,
  Money,
  RepeatChoice,
  RepeatChoiceGroup,
  Sheet,
  Stepper,
  TextArea,
} from '@umami/ui';
import { useMemo, useRef, useState } from 'react';

import type { NewOrderLine, OrderLine } from '../order/order';
import { MAX_LINE_QUANTITY } from '../order/store';
import type { PublicProduct, Storefront } from './api';
import {
  MAX_NOTE_LENGTH,
  groupRule,
  groupsFor,
  pickedFromSaved,
  selectionsFor,
  variantQuestion,
  whatIsMissing,
} from './product';

/** Props de {@link ProductSheet}. */
export interface ProductSheetProps {
  /** La página de la sucursal: su menú es con el que se calcula el precio. */
  readonly page: Storefront;
  /** El platillo que se arma (a la venta: uno agotado no abre la hoja). */
  readonly product: PublicProduct;
  /**
   * El platillo del pedido que se está cambiando (1.4.4): la hoja abre con lo que ya tenía elegido y el botón dice
   * «Guardar cambios». Sin él, se arma uno nuevo.
   */
  readonly editing?: OrderLine;
  /** Cerrar sin guardar: la flecha, Esc o el botón «atrás» del celular. */
  readonly onClose: () => void;
  /**
   * Agregar lo armado, o guardar el cambio. Quien abrió la hoja guarda la línea y la cierra; si no se pudo, regresa por
   * qué y la hoja lo dice.
   */
  readonly onSave: (line: NewOrderLine) => string | null;
}

/** La hoja de un platillo. */
export function ProductSheet({ page, product, editing, onClose, onSave }: ProductSheetProps) {
  // Concepto — `useMemo`: guarda un cálculo y solo lo repite si cambia lo que dice el arreglo. El menú para calcular se
  // arma una vez por página, no en cada toque.
  const menu = useMemo(() => fromPublicMenu(page.menu), [page.menu]);

  // `useState` con una función: lo inicial se calcula una sola vez. Al cambiar un platillo, su presentación puede ya no
  // existir en el menú: entonces se empieza con la primera, como en uno nuevo.
  const [variantId, setVariantId] = useState(() => {
    const saved = product.variants.find((v) => v.id === editing?.variantId);
    return (saved ?? product.variants[0])?.id ?? '';
  });
  // Lo que tocó el cliente en cada pregunta; las que no ha tocado usan su respuesta por omisión (`selectionsFor`).
  const [picked, setPicked] = useState<Readonly<Record<string, readonly string[]>>>(() =>
    editing === undefined ? {} : pickedFromSaved(product, editing.selections),
  );
  const [notes, setNotes] = useState(editing?.notes ?? '');
  const [quantity, setQuantity] = useState(editing?.quantity ?? 1);
  // Si ya tocó «Agregar al pedido» con algo pendiente: desde entonces se dice qué falta junto a la pregunta.
  const [triedToAdd, setTriedToAdd] = useState(false);
  const [saveError, setSaveError] = useState<string | null>(null);
  // Concepto — `useRef`: una caja que guarda algo entre pintadas sin volver a pintar. Aquí, el contenedor de cada
  // pregunta, para llevar el foco a la que falta.
  const groupRefs = useRef(new Map<string, HTMLElement>());

  const groups = groupsFor(product, variantId);
  const selections = selectionsFor(groups, picked);
  const request = {
    productId: product.id,
    branchId: page.menu.branch_id,
    variantId,
    selections,
    quantity,
  };
  const price = priceItem(menu, request);
  const offered = offeredOptions(menu, request);
  const missing = whatIsMissing(price, groups);

  const action = editing === undefined ? 'Agregar al pedido' : 'Guardar cambios';
  const save = () => {
    if (missing !== null) {
      setTriedToAdd(true);
      // Lleva al cliente a la pregunta que falta: la pantalla se mueve hasta ella y el lector de pantalla lee su nombre
      // y el aviso.
      const target =
        missing.groupId === undefined ? undefined : groupRefs.current.get(missing.groupId);
      target?.focus();
      return;
    }
    const error = onSave({
      productId: product.id,
      productName: product.name,
      variantId,
      selections,
      notes: notes.trim(),
      quantity,
    });
    setSaveError(error);
  };

  // El pie: lo que falta (si no es de una pregunta), el precio para el lector de pantalla y el botón.
  const footer = (
    <>
      {triedToAdd && missing !== null && missing.groupId === undefined && (
        <p role="alert" className="text-sm font-semibold text-error-text">
          {missing.message}
        </p>
      )}
      {saveError !== null && (
        <p role="alert" className="text-sm font-semibold text-error-text">
          {saveError}
        </p>
      )}
      {/* El precio cambia con cada toque; el lector de pantalla lo lee sin mover el foco. */}
      <p aria-live="polite" className="sr-only">
        {price.ok ? (
          <>
            Total: <Money cents={price.lineTotalCents} />
          </>
        ) : (
          (missing?.message ?? '')
        )}
      </p>
      <Button
        variant="primary"
        size="customer"
        icon={editing === undefined ? 'add' : 'ready'}
        className="w-full"
        onPress={save}
      >
        {price.ok ? (
          <>
            {action} · <Money cents={price.lineTotalCents} />
          </>
        ) : (
          action
        )}
      </Button>
    </>
  );

  return (
    <Sheet
      isOpen
      title={product.name}
      backLabel={editing === undefined ? 'Volver al menú' : 'Volver a tu pedido'}
      onClose={onClose}
      footer={footer}
    >
      {product.image_url !== null && (
        <img
          src={product.image_url}
          alt=""
          className="aspect-video w-full rounded-lg bg-surface-sunken object-cover"
        />
      )}
      {product.description !== null && product.description !== '' && (
        <p className="text-base text-ink-secondary">{product.description}</p>
      )}

      {product.variants.length > 1 && (
        <ChoiceGroup
          label={variantQuestion(product)}
          description="Elige 1"
          size="customer"
          value={[variantId]}
          onChange={(ids) => {
            const next = ids[0];
            if (next !== undefined) setVariantId(next);
          }}
        >
          {product.variants.map((v) => (
            <Choice key={v.id} value={v.id} label={v.name} />
          ))}
        </ChoiceGroup>
      )}

      {groups.map((g) => {
        const chosen = selections[g.id] ?? [];
        const canPick = offered.ok ? offered.offered.get(g.id) : undefined;
        const showMissing = triedToAdd && missing?.groupId === g.id;
        const setChosen = (ids: string[]) => {
          setPicked({ ...picked, [g.id]: ids });
        };
        return (
          <div
            key={g.id}
            // `tabIndex={-1}`: se le puede dar el foco desde el código (para llevar ahí al cliente), pero Tab no
            // se detiene en él.
            tabIndex={-1}
            ref={(element) => {
              if (element === null) groupRefs.current.delete(g.id);
              else groupRefs.current.set(g.id, element);
            }}
            className="grid scroll-mt-4 gap-2 rounded-md outline-none"
          >
            {g.allow_repeats ? (
              <RepeatChoiceGroup
                label={g.name}
                description={groupRule(g)}
                max={g.max}
                size="customer"
                value={chosen}
                onChange={setChosen}
              >
                {g.options.map((o) => (
                  <RepeatChoice
                    key={o.id}
                    value={o.id}
                    label={o.name}
                    extraCents={o.price_delta_cents}
                    soldOut={o.sold_out}
                    canAdd={canPick === undefined || canPick.includes(o.id)}
                  />
                ))}
              </RepeatChoiceGroup>
            ) : (
              <ChoiceGroup
                label={g.name}
                description={groupRule(g)}
                selectionMode={g.max === 1 ? 'single' : 'multiple'}
                // Una pregunta opcional de una respuesta («¿Con queso?»): lo elegido se puede quitar.
                isClearable={g.min === 0}
                size="customer"
                value={chosen}
                onChange={setChosen}
              >
                {g.options.map((o) => (
                  <Choice
                    key={o.id}
                    value={o.id}
                    label={o.name}
                    extraCents={o.price_delta_cents}
                    soldOut={o.sold_out}
                    // Sin precio con lo elegido, se apaga; si ya estaba elegida, se deja para poder quitarla.
                    isDisabled={
                      canPick !== undefined && !canPick.includes(o.id) && !chosen.includes(o.id)
                    }
                  />
                ))}
              </ChoiceGroup>
            )}
            {/* `role="alert"`: el lector de pantalla lo lee en cuanto aparece, junto con la pregunta que recibe el foco. */}
            {showMissing && (
              <p role="alert" className="text-sm font-semibold text-error-text">
                {missing.message}
              </p>
            )}
          </div>
        );
      })}

      <TextArea
        label="Nota para la cocina"
        placeholder="Por ejemplo: sin cebolla"
        maxLength={MAX_NOTE_LENGTH}
        rows={2}
        value={notes}
        onChange={setNotes}
      />
      <Stepper
        label="Cantidad"
        size="customer"
        minValue={1}
        maxValue={MAX_LINE_QUANTITY}
        value={quantity}
        // Si se borra el número y se sale del campo, React Aria manda NaN: se queda en 1.
        onChange={(n) => {
          setQuantity(Number.isNaN(n) ? 1 : n);
        }}
      />
    </Sheet>
  );
}
