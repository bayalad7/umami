/**
 * La cocina y la barra: se carga bajo demanda (cada área es un archivo aparte al compilar, ver router.tsx).
 *
 * Usa el tema de cocina (`data-theme="kitchen"`): siempre oscuro y con contraste de 7:1 o más, para leer de lejos con
 * vapor y poca luz (ADR-0019).
 *
 * @packageDocumentation
 */

import { AreaPlaceholder } from './AreaPlaceholder';

/** El área completa. `export default`: así la pide `lazyRouteComponent` en el router. */
export default function KitchenArea() {
  return (
    <div data-theme="kitchen" className="min-h-full bg-surface-canvas text-ink">
      <AreaPlaceholder area="cocina" />
    </div>
  );
}
