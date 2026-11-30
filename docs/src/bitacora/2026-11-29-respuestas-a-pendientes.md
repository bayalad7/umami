# 29 nov 2026 · Moneda por sucursal y respuestas a pendientes

**Sesión:** fuera del plan (al iniciar la sesión, antes de la 1.1.1) · **Área:** docs, contratos

## Qué se hizo

Benjamín movió la moneda de la empresa a la sucursal y contestó los pendientes que dependían de él o de una decisión.
Sus respuestas quedaron en los documentos:

| Tema | Respuesta de Benjamín | Dónde quedó |
|---|---|---|
| Moneda | Es de la sucursal y sale del catálogo `c_Moneda` del SAT | `modelo-de-datos.md` (`branches.currency → currencies`, sin `companies.currency`), ADR-0023 §11 y el prompt de la 1.1.1 |
| P-036 | «Atender pedidos» es un permiso aparte, por persona; el envío va aparte del consumo | Ya estaba así en el modelo y en los casos; P-036 cerrado |
| P-033 | La tarifa de lluvia la encienden o apagan el cajero o el administrador; se apaga sola o a mano | CU-017, `estados.md`, `delivery_settings.rain_until` y `rain_default_minutes` y el prompt de la 1.4.4; P-033 cerrado |
| P-032 | Los pedidos de WhatsApp y teléfono se capturan en una pantalla de `apps/web`; en la fase 1 la cocina recibe la comanda impresa | CU-005, CU-009, índice de casos y prompt de la 1.5.3; P-032 se reduce a programados y agotado |
| P-031 | Pedidos en línea de jueves a sábado, de 13:00 a 17:00 (igual que hoy) | `pilotos/el-machin.md`; queda abierto qué significa el corte de las 21 h |
| P-045 | El repositorio se hará privado cuando el código esté estable | `LICENSE` propietario, `info.license` en `openapi.yaml` y regla `info-license` encendida; P-045 cerrado |

Además, `brew install mdbook-mermaid` le falló a Benjamín (Homebrew no tiene esa fórmula). Se escribió
[Ver y escribir la documentación](../desarrollo/entorno/documentacion.md) (no había una guía para ver mdBook en local) y
`instalacion.md` ahora trae los comandos para instalar `mdbook-mermaid` y agregar `~/.local/bin` al `PATH`.

## Decisiones

- **La moneda es de la sucursal**, con llave foránea al catálogo del SAT (`currencies`, global y sin RLS). Las
  órdenes, los pagos y los movimientos de caja guardan una copia al crearse. Se corrigió el ADR-0023 en vez de
  escribir uno nuevo, porque es un ajuste de una convención que todavía no tiene código.
- **La tarifa de lluvia se guarda con una hora de fin** (`rain_until`) y no con un `bool`. Así se apaga sola sin un
  trabajo programado: está encendida mientras `now() < rain_until`.
- **Licencia propietaria ahora y repositorio privado después.** Hacer privado el repositorio no retira las copias que
  ya se hayan hecho; el archivo `LICENSE` deja claro desde hoy que nadie puede reutilizar el código.

- **Catálogos del SAT sin prefijo `sat_`** (pedido de Benjamín): las tablas se llaman por lo que guardan
  (`currencies`, `payment_forms`, `payment_methods`, `tax_regimes`, `cfdi_uses`, `product_service_keys`, `unit_keys`)
  y su comentario dice de qué catálogo salen. Las columnas `sat_form_code`, `sat_object_code` y `sat_tax_code`
  pasaron a `payment_form_code`, `tax_object_code` y `tax_code`. ADR-0023 §13 y convención 12 del modelo.
- **Comentarios obligatorios en español** en cada tabla y columna (`COMMENT ON`), con una prueba que falla si falta
  alguno (pedido de Benjamín). ADR-0023 §12, convención 11 del modelo, regla 3 de `CLAUDE.md` y prompt de la 1.1.1.

## Verificación

- `pnpm --filter @umami/contracts lint`: `openapi.yaml` sin advertencias, con la regla `info-license` encendida, y
  `asyncapi.yaml` válido.
- `pnpm --filter @umami/contracts test`: 236 comprobaciones de precio, coherencia de contratos y documentación, y
  ejemplos de eventos.
- `pnpm format:check` sin cambios pendientes.
- `mdbook build docs` arma el sitio con `mdbook-mermaid` 0.17.1 (suma SHA-256 comprobada) y el ancla
  `#macos-apple-silicon-o-intel` existe.

## Pendientes

P-036, P-033 y P-045 cerrados. P-031 y P-032 se redujeron. Siguen abiertos P-035 y P-040 (Benjamín).
