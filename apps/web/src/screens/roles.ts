/**
 * Los nombres de los roles para la pantalla, en español (docs/src/conceptos/glosario.md).
 *
 * @packageDocumentation
 */

import type { BranchRole } from '../access';

/** El nombre de cada rol de sucursal. */
export const roleLabels: Readonly<Record<BranchRole, string>> = {
  ADM: 'Administrador',
  CAJ: 'Cajero',
  MES: 'Mesero',
  COC: 'Cocinero',
  BAR: 'Bartender',
  REP: 'Repartidor',
};

/** Los roles de una persona como texto: «Cajero · Mesero». */
export function rolesText(roles: readonly BranchRole[]): string {
  return roles.map((role) => roleLabels[role]).join(' · ');
}
