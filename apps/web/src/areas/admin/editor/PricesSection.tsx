/**
 * La tabla de precios del editor (CU-022 paso 2, ADR-0028): una columna por presentación, una fila por combinación y
 * en cada celda su precio. Una celda vacía es una combinación que no se vende.
 *
 * Cómo funciona: la tabla vive en el estado del editor (`EditorState.table`) y sale de `@umami/domain`
 * (`priceTableOf`, `setCell`); cada precio que se escribe se vuelve una regla del documento al momento. Una celda
 * con un problema de la validación (por ejemplo, dos precios para la misma combinación) se marca con su mensaje.
 *
 * @packageDocumentation
 */

import { newId } from '@umami/api-client';
import {
  ANY_VARIANT,
  conditionLabels,
  removeRow,
  ruleIdForCell,
  setCell,
  type EditorRule,
  type EditorProduct,
  type PriceColumn,
  type PriceTable,
} from '@umami/domain';
import { Card, IconButton, MoneyField, SectionTitle } from '@umami/ui';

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
    </Card>
  );
}
