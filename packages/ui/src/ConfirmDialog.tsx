// ConfirmDialog.tsx — pregunta antes de una acción que importa («¿Guardar los cambios?», «¿Restaurar la versión 12?»).

import type { ReactNode } from 'react';
import { Dialog, Heading, Modal, ModalOverlay } from 'react-aria-components';

import { Button } from './Button';

/** Props de {@link ConfirmDialog}. */
export interface ConfirmDialogProps {
  /** Si está abierta. La pantalla la abre (con su estado) y la cierra en `onConfirm` u `onCancel`. */
  isOpen: boolean;
  /** La pregunta, con verbo: «¿Guardar los cambios del ceviche?». */
  title: string;
  /** Lo que conviene saber antes de decidir (el resumen de cambios, qué pasa después). */
  children?: ReactNode;
  /** El botón que confirma, con verbo + objeto: «Guardar y publicar», «Restaurar la versión 12». */
  confirmLabel: string;
  /** El botón que no hace nada. Por omisión, «Cancelar». */
  cancelLabel?: string;
  /** `danger` si la acción quita o reemplaza algo (restaurar, archivar). Por omisión, `primary`. */
  variant?: 'primary' | 'danger';
  /** Mientras la acción está en curso: el botón dice que espera y la ventana no se cierra sola. */
  isPending?: boolean;
  /** Se confirma. La pantalla hace la acción y cierra la ventana cuando termina. */
  onConfirm: () => void;
  /** No se confirma: «Cancelar», la tecla Esc o tocar fuera de la ventana. */
  onCancel: () => void;
}

/**
 * Ventana de confirmación sobre `Modal` y `Dialog` de React Aria.
 *
 * Cómo funciona:
 * - `ModalOverlay` oscurece la pantalla y `Modal` pone la ventana encima. React Aria encierra el foco dentro de la
 *   ventana mientras está abierta (Tab no se sale), lo regresa al botón que la abrió al cerrarla y la cierra con Esc.
 * - `Dialog` con `role="alertdialog"`: el lector de pantalla anuncia que es una pregunta que pide respuesta y lee su
 *   título (`Heading slot="title"`).
 * - «Cancelar» va primero y recibe el foco: con prisa, Enter no confirma algo por accidente.
 *
 * Por qué así: una sola forma de preguntar en todo Umami, con los botones táctiles de 48 px del personal.
 *
 * @example
 * <ConfirmDialog isOpen={open} title="¿Guardar los cambios?" confirmLabel="Guardar y publicar"
 *   onConfirm={save} onCancel={() => setOpen(false)}>3 precios cambian</ConfirmDialog>
 */
export function ConfirmDialog({
  isOpen,
  title,
  children,
  confirmLabel,
  cancelLabel = 'Cancelar',
  variant = 'primary',
  isPending = false,
  onConfirm,
  onCancel,
}: ConfirmDialogProps) {
  return (
    <ModalOverlay
      isOpen={isOpen}
      // Esc o tocar fuera piden cerrar: es lo mismo que «Cancelar», salvo mientras la acción está en curso.
      onOpenChange={(open) => {
        if (!open && !isPending) onCancel();
      }}
      isDismissable={!isPending}
      isKeyboardDismissDisabled={isPending}
      className="fixed inset-0 z-50 flex items-center justify-center bg-ink/40 p-4"
    >
      <Modal className="w-full max-w-md rounded-lg bg-surface-overlay text-ink shadow-lg">
        <Dialog role="alertdialog" className="grid gap-4 p-6 outline-none">
          <Heading slot="title" className="text-xl font-bold">
            {title}
          </Heading>
          {children !== undefined && (
            <div className="grid gap-2 text-base text-ink-secondary">{children}</div>
          )}
          <div className="flex flex-wrap justify-end gap-3">
            <Button variant="secondary" autoFocus isDisabled={isPending} onPress={onCancel}>
              {cancelLabel}
            </Button>
            <Button variant={variant} isPending={isPending} onPress={onConfirm}>
              {confirmLabel}
            </Button>
          </div>
        </Dialog>
      </Modal>
    </ModalOverlay>
  );
}
