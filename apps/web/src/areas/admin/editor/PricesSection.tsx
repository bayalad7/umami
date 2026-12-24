/**
 * La tabla de precios del editor (CU-022 paso 2, ADR-0028): una columna por presentación, una fila por combinación y
 * en cada celda su precio. Una celda vacía es una combinación que no se vende.
 *
 * Cómo funciona: la tabla vive en el estado del editor (`EditorState.table`) y sale de `@umami/domain`
 * (`priceTableOf`, `setCell`); cada precio que se escribe se vuelve una regla del documento al momento. Una celda
 * con un problema de la validación (por ejemplo, dos precios para la misma combinación) se marca con su mensaje.
 *
 * Debajo de la tabla:
 * - «Crear filas faltantes» (`addMissingRows`): si unas filas solo se distinguen por la opción de un grupo, agrega
 *   vacías las de las opciones que faltan, para que ninguna se quede sin poder elegirse por olvido.
 * - «Agregar fila»: una combinación nueva, eligiendo una opción (o «Cualquiera») en cada grupo.
 *
 * @packageDocumentation
 */

import { newId } from '@umami/api-client';
import {
  addMissingRows,
  addRow,
  ANY_VARIANT,
  conditionLabels,
  MAX_PRICE_ROWS,
  removeRow,
  ruleIdForCell,
  setCell,
  type EditorCondition,
  type EditorRule,
  type EditorProduct,
  type PriceColumn,
  type PriceTable,
} from '@umami/domain';
import { Button, Card, IconButton, MoneyField, SectionTitle, Select } from '@umami/ui';
import { useState } from 'react';

import type { MenuProblem } from '../../../menu/api';
import { problemsAt } from '../../../menu/problems';

/** Props de {@link PricesSection}. */
export interface PricesSectionProps {
  readonly doc: EditorProduct;
  readonly table: PriceTable;
  readonly onTable: (table: PriceTable) => void;
  /** Las reglas del producto como está guardado (vacío si es nuevo): una celda vaciada y vuelta a llenar recupera su id. */
  readonly savedRules: readonly EditorRule[];
  readonly problems: readonly MenuProblem[];
}

/** Cómo se llama una columna: la presentación, «Cualquier presentación» o, si ya no existe, «Presentación borrada». */
function columnLabel(column: PriceColumn, doc: EditorProduct): string {
  if (column.key === ANY_VARIANT) return 'Cualquier presentación';
  const index = doc.variants.findIndex((v) => v.id === column.variantId);
  const variant = doc.variants[index];
  if (variant === undefined) return 'Presentación borrada';
  return variant.name.trim() === '' ? `Presentación ${String(index + 1)}` : variant.name;
}

/** La tarjeta «Precios por combinación». */
export function PricesSection({ doc, table, onTable, savedRules, problems }: PricesSectionProps) {
  return (
    <Card className="grid gap-3">
      <SectionTitle aside="IVA incluido">Precios por combinación</SectionTitle>
      {/* overflow-x-auto: con muchas presentaciones, la tabla se desliza de lado en lugar de romper la pantalla. */}
      <div className="overflow-x-auto">
        <table className="w-full border-collapse">
          <thead>
            <tr className="border-b border-border-subtle text-left text-sm text-ink-secondary">
              <th scope="col" className="py-2 pr-3 font-semibold">
                Combinación
              </th>
              {table.columns.map((c) => (
                <th key={c.key} scope="col" className="px-2 py-2 text-right font-semibold">
                  {columnLabel(c, doc)}
                </th>
              ))}
              <th scope="col" className="w-0">
                <span className="sr-only">Quitar</span>
              </th>
            </tr>
          </thead>
          <tbody>
            {table.rows.map((row) => {
              const labels = conditionLabels(row.conditions, doc);
              const rowLabel = labels.length === 0 ? 'Cualquier combinación' : labels.join(' · ');
              return (
                <tr
                  key={row.id}
                  className="border-b border-border-subtle align-top last:border-b-0"
                >
                  <th scope="row" className="py-3 pr-3 text-left font-medium">
                    {rowLabel}
                  </th>
                  {table.columns.map((c) => {
                    const cell = row.cells[c.key];
                    const cellProblems =
                      cell === undefined ? [] : problemsAt(problems, { ruleId: cell.ruleId });
                    return (
                      <td key={c.key} className="px-2 py-1">
                        <MoneyField
                          label={`Precio de ${rowLabel}, ${columnLabel(c, doc)}`}
                          hideLabel
                          allowEmpty
                          minCents={1}
                          valueCents={cell?.priceCents ?? null}
                          onChange={(cents) => {
                            onTable(
                              setCell(
                                table,
                                row.id,
                                c.key,
                                cents,
                                ruleIdForCell(table, savedRules, row.id, c.key, newId()),
                              ),
                            );
                          }}
                          {...(cellProblems.length === 0
                            ? {}
                            : { errorMessage: cellProblems.map((p) => p.message).join(' ') })}
                          className="min-w-32"
                        />
                      </td>
                    );
                  })}
                  <td className="py-1">
                    <IconButton
                      icon="delete"
                      variant="ghost"
                      label={`Quitar la fila ${rowLabel}`}
                      // La última fila se queda: sin filas no hay dónde escribir el primer precio.
                      isDisabled={table.rows.length === 1}
                      onPress={() => {
                        onTable(removeRow(table, row.id));
                      }}
                    />
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
      <p className="text-sm text-ink-secondary">
        Una celda vacía es una combinación que no se vende. Si una opción no tiene fila, el cliente
        no la puede elegir.
      </p>
      {doc.option_groups.length > 0 && <RowTools doc={doc} table={table} onTable={onTable} />}
    </Card>
  );
}

/** Lo que se elige en «Agregar fila»: por grupo, el id de la opción o {@link ANY_OPTION}. */
type RowChoice = Readonly<Record<string, string>>;

/** «Cualquiera» en un grupo: la fila no pregunta por ese grupo. */
const ANY_OPTION = 'any';

/** Las condiciones como texto ordenado: dos filas con el mismo texto piden lo mismo. */
function conditionsKey(conditions: readonly EditorCondition[]): string {
  return conditions
    .map((c) =>
      c.kind === 'includes'
        ? `${c.group_id}|i|${c.option_id}`
        : `${c.group_id}|${c.kind}|${String(c.n)}`,
    )
    .sort()
    .join('&');
}

/** «Crear filas faltantes» y «Agregar fila». */
function RowTools({
  doc,
  table,
  onTable,
}: {
  doc: EditorProduct;
  table: PriceTable;
  onTable: (table: PriceTable) => void;
}) {
  const [choice, setChoice] = useState<RowChoice>({});
  const [message, setMessage] = useState<string | null>(null);

  const conditions: EditorCondition[] = doc.option_groups.flatMap((g) => {
    const optionId = choice[g.id] ?? ANY_OPTION;
    // Una opción que se borró después de elegirla cuenta como «Cualquiera».
    if (optionId === ANY_OPTION || !g.options.some((o) => o.id === optionId)) return [];
    return [{ group_id: g.id, kind: 'includes', option_id: optionId }];
  });
  const key = conditionsKey(conditions);
  const exists = table.rows.some((r) => conditionsKey(r.conditions) === key);
  const full = table.rows.length >= MAX_PRICE_ROWS;

  return (
    <div className="grid gap-3 border-t border-border-subtle pt-3">
      <div className="flex flex-wrap items-center gap-3">
        <Button
          variant="secondary"
          icon="add"
          isDisabled={full}
          onPress={() => {
            const result = addMissingRows(table, doc, newId);
            onTable(result.table);
            setMessage(
              result.added === 0
                ? 'No falta ninguna fila: cada opción ya tiene la suya.'
                : `Se ${result.added === 1 ? 'agregó 1 fila' : `agregaron ${String(result.added)} filas`}: ponles precio o quítalas.${result.truncated ? ` Se llegó al máximo de ${String(MAX_PRICE_ROWS)} filas.` : ''}`,
            );
          }}
        >
          Crear filas faltantes
        </Button>
        {message !== null && (
          <p role="status" className="text-sm text-ink-secondary">
            {message}
          </p>
        )}
      </div>

      <fieldset className="grid gap-3">
        <legend className="mb-2 font-semibold">Agregar una fila</legend>
        <div className="flex flex-wrap items-end gap-3">
          {doc.option_groups.map((g, i) => {
            const name = g.name.trim() === '' ? `Grupo ${String(i + 1)}` : g.name;
            return (
              <Select
                key={g.id}
                label={name}
                className="min-w-48"
                value={choice[g.id] ?? ANY_OPTION}
                onChange={(id) => {
                  setChoice({ ...choice, [g.id]: id });
                }}
                options={[
                  { id: ANY_OPTION, label: 'Cualquiera' },
                  ...g.options.map((o, j) => ({
                    id: o.id,
                    label: o.name.trim() === '' ? `Opción ${String(j + 1)}` : o.name,
                  })),
                ]}
              />
            );
          })}
          <Button
            variant="secondary"
            icon="add"
            isDisabled={exists || full}
            onPress={() => {
              onTable(addRow(table, doc, conditions, newId()));
              setMessage(null);
            }}
          >
            Agregar fila
          </Button>
        </div>
        {exists && (
          <p className="text-sm text-ink-secondary">
            Esa combinación ya tiene su fila en la tabla.
          </p>
        )}
      </fieldset>
    </div>
  );
}
