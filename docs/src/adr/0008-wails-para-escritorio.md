# ADR-0008: Wails v3 para la app de escritorio

- **Estado:** Aceptado (se implementa en el sprint 2.5) — sesión 0.1.1
- **Fecha:** 2026-11-27

## Contexto

La caja necesita cosas que un navegador hace mal: imprimir comandas y tickets en impresoras térmicas (ESC/POS) sin
diálogos, abrir el cajón de dinero, pantalla completa estable en cocina, arrancar con la computadora y, en el futuro,
**seguir operando si se cae el internet**. No queremos una segunda interfaz.

## Decisión

`apps/desktop` usa **Wails v3**: una ventana nativa con el WebView del sistema que carga `apps/web`, y un lado nativo
**en Go** que habla con impresoras, cajón y, en el sprint 3.6, corre el «hub» local (el mismo código del backend)
para operar sin conexión.

Estado al 2026-11-27: **Wails v3.0.0 es estable desde el 2026-10-26** y la más reciente es v3.1.0 (2026-11-01). Pide
Go 1.26 o más (usamos 1.27). Su soporte para Android e iOS sigue experimental: **no se usa**; el móvil es Expo
(ADR-0009). Se fija la versión exacta en `go.mod` y se revisa la última estable al empezar el sprint 2.5.

## Alternativas consideradas

| Opción | A favor | En contra |
|---|---|---|
| **Wails v3 (elegida)** | Lado nativo en Go: reutiliza el backend para el modo sin conexión y la impresión; instaladores pequeños; mismo enfoque que cargo-3d | v3 estable desde octubre de 2026 (todavía joven); el WebView varía por sistema |
| Tauri 2 | Muy maduro, también tiene móvil | Lado nativo en Rust: un tercer lenguaje; el hub en Go iría como proceso aparte |
| Electron | El más probado | Instaladores de 150 MB+; lado nativo en Node |
| Solo navegador + agente de impresión | Nada que instalar en tablets | Impresión y cajón frágiles; no hay modo sin conexión |

## Consecuencias

- **Positivas:** caja y cocina confiables con la misma interfaz que la web.
- **Negativas:** instalar y actualizar una app en las computadoras del restaurante.
- **Revertir:** como la interfaz es web, se puede envolver con Tauri sin reescribirla.
