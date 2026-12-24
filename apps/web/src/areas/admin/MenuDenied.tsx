/**
 * Lo que ve quien no puede editar el menú de la empresa: por qué no y qué sí puede hacer.
 *
 * @packageDocumentation
 */

import type { SessionBranch } from '../../access';
import { Notice } from '../../screens/common';

/**
 * El aviso de «el menú es de toda la empresa». Nombra las sucursales donde la persona no es administradora: así sabe a
 * quién pedirle el cambio o qué rol le falta.
 */
export function MenuDenied({ missingIn }: { missingIn: readonly SessionBranch[] }) {
  // Intl.ListFormat une los nombres como se dice en español: «Centro», «Centro y Playa», «Centro, Playa y Norte».
  const names = new Intl.ListFormat('es-MX', { type: 'conjunction' }).format(
    missingIn.map((b) => b.name),
  );
  return (
    <Notice icon="info" title="El menú es de toda la empresa">
      <p>
        Lo cambia quien es administrador en todas las sucursales donde trabaja, porque un cambio se
        ve en todas.
        {missingIn.length > 0 && ` Tú no eres administrador en ${names}.`}
      </p>
      <p>Si hace falta un cambio, pídeselo a quien administra todas las sucursales.</p>
    </Notice>
  );
}
