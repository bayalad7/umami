/**
 * Las piezas de la hoja «Confirmar pedido» ({@link CheckoutSheet} en `CheckoutSheet.tsx`): solo pintan lo que reciben.
 *
 * @packageDocumentation
 */

import { Button, Icon, Notice } from '@umami/ui';
import type { ReactNode } from 'react';

import type { ItemIssue } from './checkout';

/**
 * Un campo del checkout: marca si tiene error, para llevar ahí el foco, y con `showError` lo dice debajo (los grupos de
 * opciones; los campos de texto ya lo dicen ellos mismos).
 */
export function FormField({
  error,
  showError = false,
  children,
}: {
  error: string | undefined;
  showError?: boolean;
  children: ReactNode;
}) {
  return (
    <div
      tabIndex={-1}
      data-invalid={error !== undefined}
      className="grid scroll-mt-4 gap-2 rounded-md outline-none"
    >
      {children}
      {showError && error !== undefined && (
        <p role="alert" className="flex items-center gap-1 text-sm font-semibold text-error-text">
          <Icon name="error" size={16} className="shrink-0" />
          {error}
        </p>
      )}
    </div>
  );
}

/** «Reintentar», dentro de un aviso. */
export function RetryButton({ onPress }: { onPress: () => void }) {
  return (
    <Button variant="secondary" size="customer" className="w-fit" onPress={onPress}>
      Reintentar
    </Button>
  );
}

/** Por qué falta un día, un renglón por día. */
export function MissingDays({ reasons }: { reasons: readonly string[] }) {
  if (reasons.length === 0) return null;
  return (
    <ul className="grid gap-1 text-sm text-ink-secondary">
      {reasons.map((reason) => (
        <li key={reason} className="flex items-start gap-1">
          <Icon name="info" size={16} className="mt-0.5 shrink-0" />
          <span>{reason}</span>
        </li>
      ))}
    </ul>
  );
}

/** Los platillos que no se pueden pedir para ese día. */
export function Issues({ issues, onFix }: { issues: readonly ItemIssue[]; onFix: () => void }) {
  return (
    <Notice tone="error" isLive>
      <p className="font-semibold">Para ese día no se puede pedir:</p>
      <ul className="grid gap-1">
        {issues.map((issue, i) => (
          <li key={`${issue.name}-${String(i)}`}>
            {issue.name}: {issue.message}
          </li>
        ))}
      </ul>
      <p>Elige otro día o cambia tu pedido.</p>
      <Button variant="secondary" size="customer" className="w-fit" onPress={onFix}>
        Volver a tu pedido
      </Button>
    </Notice>
  );
}
