// Sheet.tsx — una hoja a pantalla completa sobre la pantalla de abajo (el platillo que se arma en el celular).

import type { ReactNode } from 'react';
import { Dialog, Heading, Modal, ModalOverlay } from 'react-aria-components';

import { IconButton } from './Button';
import type { ButtonSize } from './Button';

/** Props de {@link Sheet}. */
export interface SheetProps {
  /** Si está abierta. La pantalla la abre y la cierra con su estado (o con la dirección, como la hoja del platillo). */
  isOpen: boolean;
  /** El título: lo que se está viendo («Ceviche»). Nombra a la hoja para el lector de pantalla. */
  title: string;
  /** Cerrar: la flecha de arriba o la tecla Esc. */
  onClose: () => void;
  /** Lo que dice la flecha de arriba al lector de pantalla. Por omisión, «Volver». */
  backLabel?: string;
  /** El contenido, que se desliza si no cabe. */
  children: ReactNode;
  /** Lo que se queda fijo abajo: la acción principal («Agregar al pedido · $300.00»). */
  footer?: ReactNode;
  /** Para quién es: la flecha mide 48 px (`staff`) o 44 px (`customer`, por omisión). */
  size?: ButtonSize;
}

/**
 * Hoja a pantalla completa sobre `Modal` y `Dialog` de React Aria: un encabezado con la flecha para volver y el
 * título, el contenido que se desliza y una barra fija abajo.
 *
 * Cómo funciona:
 * - `ModalOverlay` cubre toda la pantalla y `Modal` pone la hoja encima. Mientras está abierta, React Aria encierra el
 *   foco en ella (Tab no se sale al menú de abajo), la cierra con Esc y, al cerrarla, regresa el foco a lo que la abrió.
 * - `Dialog` con su `Heading slot="title"`: el lector de pantalla anuncia la hoja con su título.
 * - No se cierra al tocar fuera: no hay «fuera», ocupa toda la pantalla.
 *
 * Por qué así: en el celular, armar un platillo necesita toda la pantalla, pero el cliente no debe perder su lugar en el
 * menú. Con la hoja, el menú se queda debajo tal como estaba.
 *
 * @example
 * <Sheet isOpen title="Ceviche" backLabel="Volver al menú" onClose={close}
 *   footer={<Button variant="primary">Agregar al pedido</Button>}>…</Sheet>
 */
export function Sheet({
  isOpen,
  title,
  onClose,
  backLabel = 'Volver',
  children,
  footer,
  size = 'customer',
}: SheetProps) {
  return (
    <ModalOverlay
      isOpen={isOpen}
      isDismissable={false}
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      className="fixed inset-0 z-50 bg-surface-canvas"
    >
      <Modal className="h-full w-full">
        <Dialog className="mx-auto flex h-full w-full max-w-3xl flex-col text-ink outline-none">
          <header className="flex items-center gap-2 border-b border-border-subtle px-2 py-2">
            <IconButton icon="back" label={backLabel} size={size} onPress={onClose} />
            <Heading slot="title" className="text-xl font-bold">
              {title}
            </Heading>
          </header>
          <div className="grid flex-1 content-start gap-6 overflow-y-auto px-4 py-4">
            {children}
          </div>
          {footer !== undefined && (
            <footer className="grid gap-2 border-t border-border-subtle bg-surface-raised p-4">
              {footer}
            </footer>
          )}
        </Dialog>
      </Modal>
    </ModalOverlay>
  );
}
