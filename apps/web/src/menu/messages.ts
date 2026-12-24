/**
 * Los mensajes del editor del menú cuando la API dice que no: en español de México y diciendo qué hacer (ux/voz.md).
 * Se decide por el `code` del problema, nunca por su texto (contrato, «Errores»).
 *
 * @packageDocumentation
 */

import { ApiError, firstFieldMessage, networkMessage } from '../messages';

/** El mensaje de un error de una escritura del menú (crear, renombrar, ordenar, archivar o guardar). */
export function menuErrorMessage(error: unknown): string {
  if (!(error instanceof ApiError)) {
    return networkMessage;
  }
  switch (error.code) {
    case 'VALIDATION_FAILED':
      // La API ya escribe cada dato inválido en español («Ese nombre ya lo usa otra cosa del menú.»).
      return firstFieldMessage(error.problem) ?? 'Revisa los datos marcados.';
    case 'CATEGORY_NOT_EMPTY':
      return 'Esta sección tiene productos: muévelos a otra sección o archívalos primero.';
    case 'INVALID_STATE_TRANSITION':
      return 'Ya estaba así: alguien más lo cambió. La lista se actualizó.';
    case 'FORBIDDEN':
      return 'Solo quien es administrador en todas tus sucursales cambia el menú de la empresa.';
    case 'EDIT_CONFLICT':
      return 'Alguien más guardó este producto mientras lo editabas. Tus cambios no se guardaron.';
    case 'MENU_INVALID':
      return 'El producto tiene errores: corrige los marcados para guardar.';
    case 'NOT_FOUND':
      return 'Ya no existe: alguien más lo quitó. La lista se actualizó.';
    case 'MENU_VERSION_NOT_RESTORABLE':
      return 'Esa versión no se puede restaurar: es la actual o viene de la carga inicial del menú.';
    case 'STATION_IN_USE':
      return 'La estación está en uso: un producto la tiene elegida o es la única de su tipo con productos a la venta. Cambia esos productos primero.';
    case 'RATE_LIMITED':
      return 'Demasiados intentos seguidos. Espera un momento y vuelve a intentarlo.';
    default:
      return networkMessage;
  }
}
