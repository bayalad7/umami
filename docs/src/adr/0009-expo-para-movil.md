# ADR-0009: React Native con Expo para la app móvil

- **Estado:** Aceptado (se implementa en el sprint 3.5) — sesión 0.1.1
- **Fecha:** 2026-11-27

## Contexto

Después de la web de pedidos vendrá una app de cliente (pedir de nuevo en dos toques, notificaciones del estado,
programa de lealtad) y una app del repartidor (ubicación, entregas). Las tiendas de apps piden calidad nativa.

## Decisión

`apps/mobile` con **React Native + Expo** (EAS para compilar y actualizar). Reutiliza `packages/api-client`,
`packages/domain` y los tokens de `packages/ui`; solo las pantallas son propias. El personal no necesita app nativa:
usa `apps/web` como PWA.

## Alternativas consideradas

| Opción | A favor | En contra |
|---|---|---|
| **Expo (elegida)** | Mismo React y TypeScript; actualizaciones sin pasar por la tienda; notificaciones y ubicación resueltas | Pantallas distintas a las web |
| Solo PWA | Cero trabajo extra | Notificaciones push limitadas en iOS; sin presencia en tiendas |
| Flutter | Muy buen rendimiento | Otro lenguaje (Dart); nada se comparte con la web |
| Tauri móvil | Reutiliza la web | Menos maduro en móvil; experiencia menos nativa |

## Consecuencias

- **Positivas:** se comparte toda la lógica y el cliente de la API.
- **Negativas:** cuentas de desarrollador de Apple y Google, revisión de tiendas.
- **Revertir:** la PWA de `apps/pedidos` sigue existiendo como alternativa.
