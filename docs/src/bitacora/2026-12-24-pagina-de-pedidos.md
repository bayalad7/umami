# 24 dic 2026 · La página de pedidos: dirección, marca y menú

**Sesión:** 1.4.1 · **Área:** pedidos, api, ui, bd, contratos, dominio, docs

## Qué se hizo

- **Servidor (P-089):** cada empresa tiene logo y color, y cada sucursal una dirección pública, única en todo Umami
  (migración `00013`, permiso `ManageStorefront`, contrato 0.7.0). `GET /v1/storefronts/{slug}` es público y trae el
  restaurante, la sucursal y el menú del día, con el «precio desde» de cada producto. La semilla acepta `--slug`,
  `--logo-url` y `--brand-color`, y los datos ficticios tienen la escena `pedidos`.
- **La web (`apps/pedidos`):** la página de una sucursal con el color y el logo del restaurante sobre Umami UI, barra de
  secciones, tarjetas con precio y foto, y lo agotado. El color solo llena el encabezado si el texto encima se lee.
- **La API sirve la página** (con `UMAMI_PEDIDOS_DIR`): título y etiquetas para la vista previa de WhatsApp, los datos
  dentro del HTML y el menú ya escrito por Go, que React vuelve a pintar igual.
- **Caso de uso CU-041** «Ver el menú y compartirlo», con las situaciones 8 a 10 de `ux/referentes.md` (P-024).
- **Design System «Umami UI»** actualizado en claude.ai con los tres tokens del color del restaurante.
- **Revisión:** sin bloqueantes; se corrigió todo. Lo de más peso: un logo escrito con `HTTPS://` en mayúsculas daba un
  error 500. Dos huecos quedaron anotados (P-096 y P-079 ampliado).

## Decisiones

- ADR-0029: la marca va en la empresa y la dirección en la sucursal; el HTML lo prepara Go; el «precio desde» lo calcula
  el servidor; la página todavía no se instala como app (P-092).
- La primera vista la escribe Go (con el sí de Benjamín, P-095) en lugar de un prerenderizado con Node. Para que no se
  separe de React hay páginas guardadas en `contracts/fixtures/pages/` que las dos pruebas comparan, y la regla del
  color tiene casos compartidos en `contracts/examples/brand-color/`.

## Verificación

- `gofmt` vacío, `go vet` sin errores y `probar-go.sh` con la base de datos.
- `pnpm turbo run lint test build` (20 de 20), Prettier, contrato (84 respuestas; 57 de 62 operaciones implementadas) y
  `mdbook build docs`.
- **Lighthouse** 13.9.1 con Chrome 159, como celular, 4G lenta y CPU 4× (`--throttling-method=devtools`), mediana de 3
  corridas con el menú de El Machín. Primer dibujo:

  | | Con gzip | Sin comprimir |
  |---|---|---|
  | Antes de que Go escribiera el HTML | 2.02 s | 3.58 s |
  | Ahora | **1.30 s** (100 puntos) | 1.52 s |

  El gzip se midió con un proxy temporal: la API no comprime, y en producción lo hará Caddy (P-093).
- **Menú público con «precio desde»:** 5.4 ms por petición (meta: menos de 100 ms).
- **No se probó en un celular real**, así que el «Terminada cuando» de la 1.4.1 queda cumplido a medias: el presupuesto
  de carga pasa; falta ver el menú de El Machín en el teléfono (P-097).

## Pendientes

P-091 a P-094, P-096 y P-097 (nuevos); P-079 (ampliado); P-031 (reprogramado); P-024, P-089 y P-095 (cerrados).
