/**
 * Piezas comunes de las pantallas de apps/web: el marco de la raíz, la página centrada de la entrada y las pantallas de
 * espera, error, «no encontrado» y «sin acceso».
 *
 * Todo con componentes y tokens de @umami/ui: ningún color ni tamaño escrito a mano (ADR-0010).
 *
 * @packageDocumentation
 */

import { Button, Card, Icon, Logo } from '@umami/ui';
import { Link, Outlet, useRouter, type ErrorComponentProps } from '@tanstack/react-router';
import type { ReactNode } from 'react';

/** El marco de la raíz: solo pinta la ruta que toque. */
export function RootLayout() {
  return <Outlet />;
}

/**
 * La página de las pantallas sin sucursal (entrar, elegir empresa o sucursal): el logo arriba y una tarjeta centrada
 * que en el celular ocupa el ancho y en tablet o computadora se queda angosta.
 */
export function CenteredPage({ title, children }: { title: string; children: ReactNode }) {
  return (
    <main className="grid min-h-dvh place-items-center bg-surface-canvas p-4">
      <div className="grid w-full max-w-md gap-6">
        <div className="flex justify-center">
          <Logo variant="horizontal" size={32} />
        </div>
        <Card className="grid gap-4 p-6">
          <h1 className="text-2xl font-bold">{title}</h1>
          {children}
        </Card>
      </div>
    </main>
  );
}

/** Lo que se ve mientras una guarda espera a la API o se descarga el código de un área. */
export function PendingScreen() {
  return (
    <div role="status" className="flex items-center justify-center gap-2 p-8 text-ink-secondary">
      <Icon name="loading" className="animate-spin" />
      <span>Cargando…</span>
    </div>
  );
}

/**
 * Un aviso de pantalla completa o dentro de un área: ícono, título, explicación y qué hacer.
 * El ícono siempre va con texto (nunca se comunica solo con color).
 */
export function Notice({
  icon,
  title,
  children,
}: {
  icon: 'error' | 'warning' | 'info';
  title: string;
  children: ReactNode;
}) {
  return (
    <div className="mx-auto grid max-w-lg justify-items-center gap-3 p-8 text-center">
      <Icon name={icon} size={32} className="text-ink-secondary" />
      <h1 className="text-xl font-bold">{title}</h1>
      <div className="grid justify-items-center gap-4 text-ink-secondary">{children}</div>
    </div>
  );
}

/** «No encontrado»: una dirección que no existe o una sucursal donde la persona no trabaja (misma respuesta). */
export function NotFoundScreen() {
  return (
    <Notice icon="info" title="No encontramos esta página">
      <p>La dirección no existe o no tienes acceso a esta sucursal.</p>
      {/* A la raíz, que decide a dónde va cada quien; «..» desde una sucursal ajena regresaba a esa misma sucursal. */}
      <Link to="/" className="font-semibold text-accent-text underline">
        Ir al inicio
      </Link>
    </Notice>
  );
}

/**
 * El error que lanza la guarda de un área cuando la persona trabaja en la sucursal pero ninguno de sus roles abre esa
 * área. Es una clase propia para que {@link AreaError} lo distinga de un error de red.
 *
 * Concepto — `class … extends Error`: un tipo de error con nombre; `error instanceof AccessDeniedError` dice si es este.
 */
export class AccessDeniedError extends Error {
  constructor() {
    super('No tienes acceso a esta área');
    this.name = 'AccessDeniedError';
  }
}

/** Lo que se ve si una pantalla falla: qué pasó y cómo reintentar. */
export function ErrorScreen({ error, reset }: ErrorComponentProps) {
  const router = useRouter();
  if (error instanceof AccessDeniedError) {
    return <AccessDenied />;
  }
  return (
    <Notice icon="error" title="Algo salió mal">
      <p>No pudimos cargar esta pantalla. Revisa la conexión e inténtalo otra vez.</p>
      <Button
        variant="secondary"
        onPress={() => {
          // `invalidate` vuelve a correr las guardas y cargas; `reset` limpia el error de esta ruta.
          reset();
          void router.invalidate();
        }}
      >
        Reintentar
      </Button>
    </Notice>
  );
}

/** Sin acceso: trabaja en la sucursal, pero ninguno de sus roles abre esta área. */
export function AccessDenied() {
  return (
    <Notice icon="warning" title="No tienes acceso a esta área">
      <p>
        Tu rol en esta sucursal no la incluye. Si la necesitas, pídele al administrador que te la
        asigne.
      </p>
      <Link to=".." className="font-semibold text-accent-text underline">
        Ver mis áreas
      </Link>
    </Notice>
  );
}

/** El error de un área: se pinta dentro del marco de la sucursal. */
export function AreaError(props: ErrorComponentProps) {
  return <ErrorScreen {...props} />;
}
