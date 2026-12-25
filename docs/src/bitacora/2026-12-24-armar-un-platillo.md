# 24 dic 2026 · Armar un platillo

**Sesión:** 1.4.2 · **Área:** pedidos, ui, web, api, contratos, docs

## Qué se hizo

- **La hoja del platillo (`apps/pedidos`, CU-042):** al tocar un producto se abre a pantalla completa en
  `?producto=<id>`, con la presentación, las preguntas con su regla, solo las opciones que tienen precio, lo agotado
  con texto e ícono, nota para la cocina, cantidad y el precio en vivo de `@umami/domain`. Si falta algo, dice qué y
  lleva el foco ahí.
- **El pedido en memoria:** lo agregado se resume en una barra («Tu pedido · N platillos · $X»). Se pierde al
  recargar hasta la 1.4.4.
- **`@umami/ui`:** `RepeatChoiceGroup` para las opciones que se repiten (P-088, también en la vista previa del editor),
  `Sheet`, `Choice` con `soldOut` e `isClearable` en `ChoiceGroup`.
- **Precio desde (tramo A):** los casos compartidos dicen si un producto se puede pedir (`sold_out`). El hallazgo
  P-096 de la 1.4.1 resultó no ser un error: el servidor ya lo marcaba agotado.
- **Revisión:** sin bloqueantes; se corrigió todo. Lo de más peso: el aviso «Agregaste…» no lo leía el lector de
  pantalla, una opción elegida que se agotaba quedaba trabada y una pregunta opcional de una respuesta no se podía
  desmarcar (también en el editor, desde la 1.3.5). Se cambió «Elige hasta N» por «Obligatorio · hasta N».
- **Design System «Umami UI»** actualizado en claude.ai (24 fichas).

## Decisiones

- ADR-0029 §7: la hoja va en la dirección, la tarjeta es un enlace también en el HTML que escribe Go, y el pedido vive
  en memoria hasta la 1.4.4.
- La hoja no se carga aparte con `React.lazy`: medido, no hace falta (P-100).

## Verificación

- `gofmt` vacío, `go vet` sin errores y `probar-go.sh` con la base de datos.
- `pnpm turbo run lint test build` (20 de 20; 111 pruebas en `@umami/ui`, 62 en `apps/pedidos`, 120 en `apps/web`),
  Prettier, contrato (84 respuestas) y `mdbook build docs`. Quedan 0 bases de prueba.
- **Lighthouse** 13.9.1, celular, 4G lenta y CPU 4×, con gzip, mediana de 3: primer dibujo 1.30 s y 100 puntos. El
  JavaScript pesa 162 kB comprimido (129 kB en la 1.4.1).
- **«Terminada cuando»** (cada tipo de producto de El Machín se arma): cumplido con una prueba por tipo.
- **No se probó en un celular real ni con un lector de pantalla** (P-097 y P-101).

## Pendientes

P-098 (agendado en la 1.4.3), P-099 y P-101; P-088 y P-100 (cerrados); P-096 (cerrado: no era un error); P-097 (sigue
abierto).
