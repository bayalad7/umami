# Casos del color del restaurante

Qué hace la página de pedidos con el color de un restaurante (ADR-0029 §4, situación 8 de `ux/referentes.md`):

- **`solid`**: llena el encabezado con el color y escribe encima blanco (`color-on-accent`) o la tinta (`color-ink`), el
  que tenga más contraste. Solo si ese texto llega a **4.5:1** y el color se distingue del lienzo claro
  (`color-surface-canvas`) a **3:1**.
- **`decorative`**: si no, el color va solo de adorno (una franja) y el encabezado conserva la superficie y la tinta de
  Umami.
- **`none`**: sin color, o con uno mal escrito, la página de Umami tal cual.

Los pasan las dos implementaciones de la regla, que tienen que dar lo mismo porque el HTML que escribe Go y lo que
después pinta React deben verse igual:

| Implementación | Dónde | Prueba |
| --- | --- | --- |
| `restaurantTheme()` | `packages/ui/src/restaurant-theme.ts` | `restaurant-theme.test.ts` |
| `storefront.ThemeFor` | `backend/internal/storefront/theme.go` | `theme_test.go` |

Los colores de referencia (`on_brand`, `text_candidates`, `canvas`) son **nombres de tokens** del tema claro, no
valores: cada prueba los busca en los tokens de Umami (`@umami/ui/tokens` en TypeScript y
`packages/ui/design-system/project/tokens.json` en Go). Si cambia un token, los casos siguen valiendo y las dos
implementaciones lo notan.
