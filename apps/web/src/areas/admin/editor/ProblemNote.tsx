/**
 * Los problemas que encontró la validación del servidor, junto a la pieza que los tiene (P-042) o en la lista de
 * arriba del editor. Siempre con ícono y texto: un error no se comunica solo con color.
 *
 * @packageDocumentation
 */

import { cx, Icon } from '@umami/ui';

import type { MenuProblem } from '../../../menu/api';

/** Los problemas de una pieza; nada si no tiene. */
export function ProblemNote({ problems }: { problems: readonly MenuProblem[] }) {
  if (problems.length === 0) return null;
  return (
    <ul className="grid gap-1">
      {problems.map((p, i) => (
        <li
          // Dos problemas pueden tener el mismo código en la misma pieza; el índice completa la llave.
          key={`${p.code}-${String(i)}`}
          className={cx(
            'flex items-start gap-2 text-sm font-semibold',
            p.severity === 'error' ? 'text-error-text' : 'text-warning-text',
          )}
        >
          <Icon
            name={p.severity === 'error' ? 'error' : 'warning'}
            size={16}
            className="mt-0.5 shrink-0"
          />
          {p.message}
        </li>
      ))}
    </ul>
  );
}

/** La lista de arriba: los errores (que impiden guardar) y los avisos (que no), con su explicación. */
export function ProblemSummary({ problems }: { problems: readonly MenuProblem[] }) {
  const errors = problems.filter((p) => p.severity === 'error');
  const warnings = problems.filter((p) => p.severity === 'warning');
  return (
    <div className="grid gap-3" aria-live="polite">
      {errors.length > 0 && (
        <div className="grid gap-2 rounded-md bg-error-subtle p-3">
          <p className="font-bold text-error-text">Para guardar, corrige esto:</p>
          <ProblemNote problems={errors} />
        </div>
      )}
      {warnings.length > 0 && (
        <div className="grid gap-2 rounded-md bg-warning-subtle p-3">
          <p className="font-bold text-warning-text">Avisos (se puede guardar):</p>
          <ProblemNote problems={warnings} />
        </div>
      )}
    </div>
  );
}
