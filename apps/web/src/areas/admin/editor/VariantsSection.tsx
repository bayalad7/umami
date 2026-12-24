/**
 * Las presentaciones del producto en el editor (½ litro, litro, kilo): agregar, nombrar, elegir su unidad, ordenar y
 * quitar. Cada una es una columna de la tabla de precios.
 *
 * @packageDocumentation
 */

import type { EditorProduct } from '@umami/domain';
import { Button, Card, IconButton, SectionTitle, Select, TextField } from '@umami/ui';

import type { MenuProblem } from '../../../menu/api';
import { addVariant, move, removeVariant, updateVariant, type MakeId } from '../../../menu/doc';
import { optionsOf, unitLabels } from '../../../menu/labels';
import { problemsAt } from '../../../menu/problems';
import { ProblemNote } from './ProblemNote';

/** Cuántas presentaciones caben en un producto (`ProductInput.variants`, máximo 20). */
const MAX_VARIANTS = 20;

/** Props de {@link VariantsSection}. */
export interface VariantsSectionProps {
  readonly doc: EditorProduct;
  readonly onDoc: (doc: EditorProduct) => void;
  readonly makeId: MakeId;
  readonly problems: readonly MenuProblem[];
  readonly fieldErrors: ReadonlyMap<string, string>;
}

/** La tarjeta «Presentaciones». */
export function VariantsSection({
  doc,
  onDoc,
  makeId,
  problems,
  fieldErrors,
}: VariantsSectionProps) {
  return (
    <Card className="grid gap-3">
      <SectionTitle aside="Cada una es una columna de precios">Presentaciones</SectionTitle>
      <ol className="grid gap-3">
        {doc.variants.map((v, i) => {
          const name = v.name.trim() === '' ? `la presentación ${String(i + 1)}` : `«${v.name}»`;
          return (
            <li
              key={v.id}
              className="grid gap-2 border-b border-border-subtle pb-3 last:border-b-0"
            >
              <div className="flex flex-wrap items-end gap-2">
                <TextField
                  label={`Nombre de la presentación ${String(i + 1)}`}
                  value={v.name}
                  onChange={(text) => {
                    onDoc(updateVariant(doc, v.id, { name: text }));
                  }}
                  maxLength={80}
                  errorMessage={fieldErrors.get(`/variants/${String(i)}/name`)}
                  className="min-w-48 flex-1"
                />
                <Select
                  label="Se vende por"
                  value={v.unit}
                  onChange={(unit) => {
                    onDoc(updateVariant(doc, v.id, { unit: unit as typeof v.unit }));
                  }}
                  options={optionsOf(unitLabels)}
                  className="min-w-48"
                />
                <IconButton
                  icon="moveUp"
                  variant="ghost"
                  label={`Subir ${name}`}
                  isDisabled={i === 0}
                  onPress={() => {
                    onDoc({ ...doc, variants: move(doc.variants, v.id, -1) });
                  }}
                />
                <IconButton
                  icon="moveDown"
                  variant="ghost"
                  label={`Bajar ${name}`}
                  isDisabled={i === doc.variants.length - 1}
                  onPress={() => {
                    onDoc({ ...doc, variants: move(doc.variants, v.id, 1) });
                  }}
                />
                <IconButton
                  icon="delete"
                  variant="ghost"
                  label={`Quitar ${name}`}
                  // Todo producto tiene al menos una presentación.
                  isDisabled={doc.variants.length === 1}
                  onPress={() => {
                    onDoc(removeVariant(doc, v.id));
                  }}
                />
              </div>
              <ProblemNote problems={problemsAt(problems, { variantId: v.id })} />
            </li>
          );
        })}
      </ol>
      <Button
        variant="secondary"
        icon="add"
        isDisabled={doc.variants.length >= MAX_VARIANTS}
        onPress={() => {
          onDoc(addVariant(doc, makeId));
        }}
      >
        Agregar presentación
      </Button>
    </Card>
  );
}
