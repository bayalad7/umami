# 28 nov 2026 · Patrones por rol y voz

**Sesión:** 0.2.5 · **Área:** ui, docs

## Qué se hizo

- Nuevo paquete `apps/bocetos` (Vite + React + `@umami/ui`, solo presentación y datos de ejemplo): **once pantallas** por
  rol: cliente (menú, platillo con opciones, carrito, confirmar pedido, seguimiento), mesero (mapa de mesas, orden),
  cocina (tablero de comandas, tema `kitchen`), caja (cobro, mostrador) y administración (editor de producto). Cada una
  con tamaño objetivo, qué se ve a un metro y su única acción principal. Marca blanca del cliente con los colores de
  El Machín (`data-brand`).
- `docs/src/ux/pantallas.md` con las capturas (`docs/src/ux/bocetos/`) y ocho reglas que salieron de los bocetos.
- Guía de **voz y textos** en `ux/sistema-diseno.md`: tono, botones (verbo + objeto), íconos en botones y campos,
  formatos (dinero, hora, fecha, teléfono, folio, distancia), errores, estados vacíos y WhatsApp.
- Tres íconos nuevos en `@umami/ui` (`location`, `forward`, `split`) y soporte de ícono en los campos del kit.
- **Design System «Umami UI»:** secciones «Patrones por rol» y «Voz y textos», grupo «Pantallas» con las 11 capturas,
  bundle con los íconos nuevos. Con esto tiene logo, tokens, componentes, patrones y voz.
- `/revisar` encontró cinco puntos (ningún bloqueante); se corrigieron cuatro y uno quedó como pendiente:
  - «Agotado» con `opacity-60` quedaba en 2.5:1: ahora es `DishTile`, sin transparencia; el script de contraste revisa
    también la tinta sobre fondo hundido (161 parejas);
  - el total de la orden del mesero no sumaba: corregido a $1 480.00;
  - un contraste citado en un comentario (7.0:1) era 7.5:1;
  - las capturas se tomaban con un comando suelto: `pnpm --filter @umami/bocetos capturas` las rehace, y falla si no
    se escribe una (con ruta relativa Firefox no escribía nada y no avisaba).
- Guía `docs/src/desarrollo/entorno/apps.md` (cómo levantar, compilar y revisar las apps de TypeScript) y comandos de
  TypeScript en la sección «Comandos» de `CLAUDE.md`.
- Se comprobó el CI de la 0.2.4: TypeScript con tareas reales, en verde.

## Decisiones

- **Opción A (aprobada):** el código de los bocetos vive en `apps/bocetos` y en `docs/src/ux/bocetos/` solo las capturas.
  Cambia el acuerdo de la 0.1.5 («bocetos en `docs/src/ux/bocetos/`»); es porque usan los componentes reales y el CI los
  revisa.
- Los bocetos usan piezas propias (`kit.tsx`: campo, opción, contador, tarjeta, barra inferior, renglón de importe,
  `DishTile`) que no son componentes todavía (P-028).
- **Regla nueva en `CLAUDE.md`:** artifacts de claude.ai solo cuando sea muy importante que algo quede guardado o
  publicado; para revisar basta con archivos, capturas y chat (a petición de Benjamín).
- Un elemento con `data-theme` fija también `text-ink`: el color del texto se hereda ya calculado desde `<body>`.
- El ícono acompaña al texto y nunca lo reemplaza (excepto `IconButton`, con `label` obligatorio).

## Verificación

- `pnpm turbo run lint test build`: 5 tareas en verde; 36 pruebas en `@umami/ui`; contraste 161 de 161 parejas.
- `pnpm format:check` y `mdbook build docs` sin errores. Cada boceto se revisó renderizado en el navegador, y los
  comandos de modo desarrollo se probaron antes de documentarlos (5173 y 5174).

## Pendientes

- Nuevos: P-028 (pasar a `@umami/ui` las piezas del kit; 1.3.1) y P-029 (paquete de configuración compartida de
  TypeScript y ESLint; 1.3.1).
- Siguen abiertos: P-003 (de Benjamín, bloquea el logotipo), P-025 (logotipo con el nombre) y P-027 (TypeScript 7).
- Por decidir: borrar o no la vista rápida anterior (`docs/src/ux/sistema/index.html` y su artifact).
