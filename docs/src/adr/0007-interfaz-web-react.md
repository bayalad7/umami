# ADR-0007: Pantallas web con React, Vite y TanStack

- **Estado:** Aceptado — sesión 0.1.1
- **Fecha:** 2026-11-27

## Contexto

Hay dos públicos muy distintos: el **personal** (operación rápida, muchas pantallas por rol, tablets y escritorio,
tiempo real) y los **clientes** (celular, conexión mala, carga rápida, que se pueda compartir el enlace del menú).

## Decisión

- TypeScript + **React** + **Vite**, con **TanStack Router** (rutas tipadas y guardas por rol) y **TanStack Query**
  (estado del servidor, reintentos, actualizaciones optimistas).
- **`apps/web`**: el personal, con rutas por rol cargadas bajo demanda. Se instala como PWA en tablets y es la misma
  interfaz que envuelve `apps/desktop`.
- **`apps/pedidos`**: los clientes, separada para que el cliente no descargue nada del personal; PWA ligera con la
  página del menú prerenderizada para que cargue rápido y se vea bien al compartirse por WhatsApp.

## Alternativas consideradas

| Opción | A favor | En contra |
|---|---|---|
| **React + Vite + TanStack (elegida)** | El ecosistema más grande; mismo conocimiento sirve para React Native (móvil); ya se usó en umami | Hay que elegir piezas |
| Next.js | SSR y SEO integrados | Más complejo de empaquetar dentro de Wails; el personal no necesita SSR |
| Vue / Svelte | Más simples | No se reutiliza para móvil como React → React Native |
| Una sola app para personal y clientes | Menos carpetas | El cliente descargaría código del personal; despliegues acoplados |

## Consecuencias

- **Positivas:** una interfaz del personal para navegador, tablet y escritorio.
- **Negativas:** cuidar el tamaño del paquete de `apps/pedidos`.
- **Revertir:** `apps/pedidos` se podría pasar a un framework con SSR sin tocar `apps/web`.
