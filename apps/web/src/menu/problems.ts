/**
 * Cómo se leen los problemas que encuentra el servidor en un producto, para mostrarlos junto a la pieza que los tiene
 * (P-042): los de la validación del menú (`MenuProblem`, con el id de la pieza) y los datos inválidos de un `400`
 * (`FieldError`, con un JSON Pointer como `/variants/0/name`).
 *
 * @packageDocumentation
 */

import { isProblem, type Schemas } from '@umami/api-client';

import { ApiError } from '../messages';
import type { MenuProblem } from './api';

/** Dónde está un problema: una presentación, un grupo, una opción o una regla (por su id). */
export interface ProblemPlace {
  readonly variantId?: string;
  readonly groupId?: string;
  readonly optionId?: string;
  readonly ruleId?: string;
}

/**
 * Los problemas de un lugar. Una opción pide su id de opción; un grupo, los problemas del grupo que no son de una de
 * sus opciones; una presentación, los suyos que no son de un grupo. Sin lugar, los del producto entero (sin pieza).
 */
export function problemsAt(problems: readonly MenuProblem[], place: ProblemPlace): MenuProblem[] {
  return problems.filter((p) => {
    if (place.optionId !== undefined) return p.option_id === place.optionId;
    if (place.groupId !== undefined) return p.group_id === place.groupId && p.option_id === null;
    if (place.variantId !== undefined)
      return p.variant_id === place.variantId && p.group_id === null;
    if (place.ruleId !== undefined) return p.rule_ids.includes(place.ruleId);
    return (
      p.variant_id === null &&
      p.group_id === null &&
      p.option_id === null &&
      p.rule_ids.length === 0
    );
  });
}

/** Si hay algún error (no aviso): con uno, el producto no se puede guardar. */
export function hasErrors(problems: readonly MenuProblem[]): boolean {
  return problems.some((p) => p.severity === 'error');
}

/** Los datos inválidos de un `400 VALIDATION_FAILED`, por JSON Pointer: `/name` → «El nombre lleva de 1 a 120…». */
export function fieldErrorsOf(error: unknown): ReadonlyMap<string, string> {
  const problem = error instanceof ApiError ? error.problem : error;
  const out = new Map<string, string>();
  if (isProblem(problem) && problem.code === 'VALIDATION_FAILED') {
    for (const e of problem.errors ?? []) out.set(e.pointer, e.message);
  }
  return out;
}

/** Los problemas del menú de un `422 MENU_INVALID` (al guardar), o ninguno. */
export function menuProblemsOf(error: unknown): Schemas['MenuProblem'][] {
  const problem = error instanceof ApiError ? error.problem : error;
  return isProblem(problem) && problem.code === 'MENU_INVALID' ? (problem.problems ?? []) : [];
}
