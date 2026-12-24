/**
 * Los grupos de opciones del producto en el editor (marisco, sabor, picor): sus reglas (mínimo, máximo, repetir, la
 * que viene elegida y en qué presentaciones se pregunta), sus opciones con su recargo, y copiar un grupo de otro
 * producto (aprobado para la fase 1 en la 1.3.5).
 *
 * @packageDocumentation
 */

import type { EditorProduct } from '@umami/domain';
import {
  Button,
  Card,
  Choice,
  ChoiceGroup,
  IconButton,
  MoneyField,
  SectionTitle,
  Select,
  Stepper,
  Switch,
  TextField,
} from '@umami/ui';
import { useState } from 'react';

import type { MenuProblem, MenuProduct } from '../../../menu/api';
import {
  addGroup,
  addOption,
  copyGroup,
  docOfProduct,
  groupRuleText,
  moveGroup,
  moveOption,
  removeGroup,
  removeOption,
  updateGroup,
  updateOption,
  type EditorGroup,
  type MakeId,
} from '../../../menu/doc';
import { problemsAt } from '../../../menu/problems';
import { ProblemNote } from './ProblemNote';

/** Cuántos grupos caben en un producto y cuántas opciones en un grupo (`ProductInput`). */
const MAX_GROUPS = 20;
const MAX_OPTIONS = 100;
/** La llave de «Ninguna» en «Viene elegida» (un id nunca es «none»). */
const NO_DEFAULT = 'none';

/** Props de {@link GroupsSection}. */
export interface GroupsSectionProps {
  readonly doc: EditorProduct;
  readonly onDoc: (doc: EditorProduct) => void;
  readonly makeId: MakeId;
  readonly problems: readonly MenuProblem[];
  readonly fieldErrors: ReadonlyMap<string, string>;
  /** Los demás productos del menú, de donde se puede copiar un grupo. */
  readonly otherProducts: readonly MenuProduct[];
}

/** La tarjeta «Grupos de opciones». */
export function GroupsSection(props: GroupsSectionProps) {
  const { doc, onDoc, makeId } = props;
  return (
    <Card className="grid gap-3">
      <SectionTitle aside="El cliente responde en este orden">Grupos de opciones</SectionTitle>
      {doc.option_groups.length === 0 && (
        <p className="text-ink-secondary">
          Sin preguntas: el cliente solo elige la presentación. Agrega un grupo si elige algo más
          (marisco, sabor, picor).
        </p>
      )}
      {doc.option_groups.map((g, i) => (
        <GroupCard key={g.id} group={g} index={i} {...props} />
      ))}
      <Button
        variant="secondary"
        icon="add"
        isDisabled={doc.option_groups.length >= MAX_GROUPS}
        onPress={() => {
          onDoc(addGroup(doc, makeId));
        }}
      >
        Agregar grupo de opciones
      </Button>
      <CopyGroup {...props} />
    </Card>
  );
}

/** Un grupo con sus reglas y sus opciones. */
function GroupCard({
  group: g,
  index: i,
  doc,
  onDoc,
  makeId,
  problems,
  fieldErrors,
}: GroupsSectionProps & { group: EditorGroup; index: number }) {
  const at = `/option_groups/${String(i)}`;
  const name = g.name.trim() === '' ? `el grupo ${String(i + 1)}` : `«${g.name}»`;
  const allVariants = doc.variants.map((v) => v.id);
  return (
    <section
      aria-label={g.name.trim() === '' ? `Grupo ${String(i + 1)}` : `Grupo ${g.name}`}
      className="grid gap-3 rounded-md border border-border-subtle p-3"
    >
      <div className="flex flex-wrap items-end gap-2">
        <TextField
          label={`Nombre del grupo ${String(i + 1)}`}
          placeholder="Por ejemplo: Marisco"
          value={g.name}
          onChange={(text) => {
            onDoc(updateGroup(doc, g.id, { name: text }));
          }}
          maxLength={80}
          errorMessage={fieldErrors.get(`${at}/name`)}
          className="min-w-48 flex-1"
        />
        <IconButton
          icon="moveUp"
          variant="ghost"
          label={`Subir ${name}`}
          isDisabled={i === 0}
          onPress={() => {
            onDoc(moveGroup(doc, g.id, -1));
          }}
        />
        <IconButton
          icon="moveDown"
          variant="ghost"
          label={`Bajar ${name}`}
          isDisabled={i === doc.option_groups.length - 1}
          onPress={() => {
            onDoc(moveGroup(doc, g.id, 1));
          }}
        />
        <IconButton
          icon="delete"
          variant="ghost"
          label={`Quitar ${name}`}
          onPress={() => {
            onDoc(removeGroup(doc, g.id));
          }}
        />
      </div>

      <div className="flex flex-wrap items-end gap-3">
        <Stepper
          label="Mínimo"
          value={g.min}
          minValue={0}
          maxValue={50}
          onChange={(min) => {
            // Un campo de número vacío da NaN: no se guarda hasta que haya un número.
            if (Number.isInteger(min)) onDoc(updateGroup(doc, g.id, { min }));
          }}
        />
        <Stepper
          label="Máximo"
          value={g.max}
          minValue={0}
          maxValue={50}
          onChange={(max) => {
            if (Number.isInteger(max)) onDoc(updateGroup(doc, g.id, { max }));
          }}
        />
        <p className="pb-3 text-ink-secondary">{groupRuleText(g)}</p>
      </div>
      {fieldErrors.get(at) !== undefined && (
        <p className="text-sm font-semibold text-error-text">{fieldErrors.get(at)}</p>
      )}

      <div className="grid gap-3 md:grid-cols-2">
        <Select
          label="Viene elegida"
          value={g.default_option_id ?? NO_DEFAULT}
          onChange={(id) => {
            onDoc(updateGroup(doc, g.id, { default_option_id: id === NO_DEFAULT ? null : id }));
          }}
          options={[
            { id: NO_DEFAULT, label: 'Ninguna' },
            ...g.options.map((o, j) => ({
              id: o.id,
              label: o.name.trim() === '' ? `Opción ${String(j + 1)}` : o.name,
            })),
          ]}
          description="La que se elige sola si el cliente no elige otra («Sin chile»)."
        />
        <Switch
          label="Se puede repetir una opción"
          description="Por ejemplo, 3 tacos de pastor en un combo."
          isSelected={g.allow_repeats}
          onChange={(allow_repeats) => {
            onDoc(updateGroup(doc, g.id, { allow_repeats }));
          }}
        />
      </div>

      {doc.variants.length > 1 && (
        <ChoiceGroup
          label="Se pregunta en"
          selectionMode="multiple"
          value={g.variant_ids ?? allVariants}
          onChange={(ids) => {
            // Sin ninguna no tiene sentido (el contrato pide al menos una): se queda como estaba.
            if (ids.length === 0) return;
            onDoc(
              updateGroup(doc, g.id, {
                variant_ids: ids.length === allVariants.length ? null : ids,
              }),
            );
          }}
        >
          {doc.variants.map((v, j) => (
            <Choice
              key={v.id}
              value={v.id}
              label={v.name.trim() === '' ? `Presentación ${String(j + 1)}` : v.name}
            />
          ))}
        </ChoiceGroup>
      )}

      <ol className="grid gap-2" aria-label={`Opciones de ${name}`}>
        {g.options.map((o, j) => {
          const oat = `${at}/options/${String(j)}`;
          const optionName = o.name.trim() === '' ? `la opción ${String(j + 1)}` : `«${o.name}»`;
          return (
            <li key={o.id} className="grid gap-1">
              <div className="flex flex-wrap items-end gap-2">
                <TextField
                  label={`Opción ${String(j + 1)} de ${name}`}
                  value={o.name}
                  onChange={(text) => {
                    onDoc(updateOption(doc, g.id, o.id, { name: text }));
                  }}
                  maxLength={80}
                  errorMessage={fieldErrors.get(`${oat}/name`)}
                  className="min-w-48 flex-1"
                />
                <MoneyField
                  label={`Recargo de ${optionName}`}
                  valueCents={o.price_delta_cents}
                  minCents={0}
                  onChange={(cents) => {
                    if (cents !== null)
                      onDoc(updateOption(doc, g.id, o.id, { price_delta_cents: cents }));
                  }}
                  description="Se suma al precio; 0 si no cambia."
                  className="w-40"
                />
                <IconButton
                  icon="moveUp"
                  variant="ghost"
                  label={`Subir ${optionName}`}
                  isDisabled={j === 0}
                  onPress={() => {
                    onDoc(moveOption(doc, g.id, o.id, -1));
                  }}
                />
                <IconButton
                  icon="moveDown"
                  variant="ghost"
                  label={`Bajar ${optionName}`}
                  isDisabled={j === g.options.length - 1}
                  onPress={() => {
                    onDoc(moveOption(doc, g.id, o.id, 1));
                  }}
                />
                <IconButton
                  icon="delete"
                  variant="ghost"
                  label={`Quitar ${optionName}`}
                  onPress={() => {
                    onDoc(removeOption(doc, g.id, o.id));
                  }}
                />
              </div>
              <ProblemNote problems={problemsAt(problems, { optionId: o.id })} />
            </li>
          );
        })}
      </ol>
      <Button
        variant="ghost"
        icon="add"
        isDisabled={g.options.length >= MAX_OPTIONS}
        onPress={() => {
          onDoc(addOption(doc, g.id, makeId));
        }}
        className="w-fit"
      >
        Agregar opción a {name}
      </Button>
      <ProblemNote problems={problemsAt(problems, { groupId: g.id })} />
    </section>
  );
}

/**
 * «Copiar grupo de otro producto»: elegir el producto, después su grupo, y copiarlo al final con ids nuevos
 * ({@link copyGroup}). Solo aparece si algún otro producto tiene grupos.
 */
function CopyGroup({ doc, onDoc, makeId, otherProducts }: GroupsSectionProps) {
  const sources = otherProducts.filter((p) => p.option_groups.length > 0);
  const [productId, setProductId] = useState<string | null>(null);
  const [groupId, setGroupId] = useState<string | null>(null);
  if (sources.length === 0) return null;
  const product = sources.find((p) => p.id === productId);
  const group = product?.option_groups.find((g) => g.id === groupId);
  return (
    <div className="grid gap-2 border-t border-border-subtle pt-3">
      <p className="font-semibold">Copiar un grupo de otro producto</p>
      <div className="flex flex-wrap items-end gap-2">
        <Select
          label="Producto"
          value={productId}
          onChange={(id) => {
            setProductId(id);
            setGroupId(null);
          }}
          options={sources.map((p) => ({ id: p.id, label: p.name }))}
          className="min-w-48 flex-1"
        />
        <Select
          label="Grupo"
          value={groupId}
          onChange={setGroupId}
          options={(product?.option_groups ?? []).map((g) => ({
            id: g.id,
            label: g.name,
            description: `${groupRuleText(g)} · ${g.options.map((o) => o.name).join(', ')}`,
          }))}
          isDisabled={product === undefined}
          className="min-w-48 flex-1"
        />
        <Button
          variant="secondary"
          icon="copy"
          isDisabled={group === undefined || doc.option_groups.length >= MAX_GROUPS}
          onPress={() => {
            if (product === undefined || group === undefined) return;
            // El grupo se toma del documento del otro producto (la misma forma que los de este).
            const source = docOfProduct(product).option_groups.find((g) => g.id === group.id);
            if (source !== undefined) onDoc(copyGroup(doc, source, makeId));
            setGroupId(null);
          }}
        >
          Copiar grupo
        </Button>
      </div>
    </div>
  );
}
