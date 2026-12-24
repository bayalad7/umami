/**
 * La caja: se carga bajo demanda (cada área es un archivo aparte al compilar, ver router.tsx).
 *
 * @packageDocumentation
 */

import { AreaPlaceholder } from './AreaPlaceholder';

/** El área completa. `export default`: así la pide `lazyRouteComponent` en el router. */
export default function CashierArea() {
  return <AreaPlaceholder area="caja" />;
}
