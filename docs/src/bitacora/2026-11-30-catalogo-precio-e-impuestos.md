# 30 nov 2026 · Catálogo, cálculo de precio e impuestos del SAT

**Sesión:** 1.1.3 · **Área:** bd, dominio, contratos, docs

## Qué se hizo

- **Contrato primero:** la calculadora de referencia (`price-calculator.mjs`) tiene `offeredOptions` («solo se ofrece lo
  que tiene precio» con una selección a medias) y un tope de cantidad (`MAX_QUANTITY`, 999). Casos nuevos: los de
  `offered_options` en los dos negocios, una torta ficticia cuya milanesa solo se vende grande, y los de cantidad máxima.
  `verify.mjs` corre 81 casos (263 comprobaciones). Los valores esperados se escribieron a partir del menú antes de
  correr el código.
- **Migraciones:**
  - `00004_tax_catalogs`: los catálogos de impuestos del SAT (`taxes`, `tax_factor_types`, `tax_rates`, `tax_objects`),
    generados del archivo del Anexo 20 con `scripts/sat/c_impuestos.py`.
  - `00005_catalog`: el menú de la empresa, más `tax_profile_lines`.
  - `00006_branch_catalog`: los ajustes por sucursal, más `device_stations`.
  - Llaves compuestas que impiden mezclar piezas de productos, grupos o sucursales distintos. Las condiciones de una
    regla no se editan: para cambiarla se desactiva y se crea otra.
- **Go:**
  - `internal/catalog`: `Quote`, `OfferedOptions`, `Validate` (20 problemas con código), `ValidateTaxProfile`,
    `FindTaxRate` y la interfaz `MenuSource`.
  - `internal/money`: `TaxBreakdown`.
  - `store.LoadMenu`: carga el menú con nueve consultas.
  - Las pruebas leen los casos JSON compartidos: los 74 de precio y de opciones, y los 7 de IVA.
- **Impuestos con los catálogos del SAT** (pedido de Benjamín):
  - El perfil de un producto tiene un renglón por impuesto que traslada: impuesto (`c_Impuesto`), tipo de factor
    (`c_TipoFactor`) y renglón de `c_TasaOCuota`, con el valor en millonésimas.
  - El objeto de impuesto apunta a `c_ObjetoImp`.
  - El archivo del SAT vive en `docs/SAT/Anexo 20/v4.0/`, fuera de git.
  - `c_moneda.py` lee de ahí por omisión.
- **CI:** el job de Go también corre cuando cambian los casos de precio.
- **Documentación:**
  - modelo de datos (catálogo, impuestos, `availability_blocks` con dos columnas y tope de cantidad);
  - ADR-0022, `base-de-datos.md`, el README de los casos y el capítulo `aprendizaje/go/03-interfaces-y-pruebas-de-tabla.md`.
- **Revisión (`/revisar`), sin bloqueantes. Se corrigieron los ocho hallazgos:**
  - el tope de cantidad (una cantidad enorme desbordaba el total);
  - el mensaje de un valor de impuesto fuera del catálogo, y el ISR exento, que ya no se acepta;
  - en `LoadMenu`: una sucursal cerrada, los productos de una sección archivada y una opción por omisión archivada;
  - el límite de combinaciones por presentación, y un comentario con un dato falso.

## Decisiones

- **`availability_blocks` con `product_id` y `option_id`**, en lugar de `target_type` y `target_id`: así cada columna
  tiene su llave foránea.
- **`offeredOptions` en la referencia antes que en Go**, para que la vista previa de las apps dé lo mismo.
- **Impuestos:**
  - El perfil del producto solo traslada.
  - Las retenciones dependen del receptor de la factura y van en la 3.1 (P-057).
  - Las tasas van en millonésimas porque el SAT usa seis decimales.
  - El cálculo del precio no cambia, porque los precios ya incluyen los impuestos.
- **El archivo del SAT no se sube al repositorio** (48.8 MB; confirmado por Benjamín). Las migraciones guardan solo los
  datos, con el nombre y la suma SHA-256 del archivo.
- **Los catálogos de impuestos van en la migración `00004`**, y por eso las del catálogo se renumeraron a `00005` y
  `00006`. No estaban en git; se bajaron y se volvieron a subir en la base de desarrollo, que tenía esas tablas vacías.
- **Tope de 999 por artículo:** está en la referencia y en Go.

## Verificación

- `gofmt -l backend` vacío; `go vet ./backend/...` y `go test -race -count=1 ./backend/...` pasan contra `umami-db-1`,
  sin bases `umami_test_…` huérfanas. `sqlc diff` limpio.
- **Las pruebas se comprobaron contra errores puestos a propósito:**
  - sin el ajuste de precio por sucursal, fallan justo los dos casos de la sucursal norte;
  - un grupo enorme se detiene en el límite (antes tardaba 8.6 s; ahora, centésimas).
- `pnpm --filter @umami/contracts test` (81 casos y 28 códigos de error), `pnpm format:check` y `mdbook build docs` sin
  errores.
- **Lo que el capítulo 03 dice de `errors.As` se comprobó con un programa.**
- **Contratiempos:** Docker estaba apagado y la carpeta temporal se había vaciado. Benjamín encendió Docker y sqlc se
  volvió a descargar, comprobando su suma SHA-256.

## Nota de Benjamín

(Sin nota.)

## Pendientes

- **Nuevos:** P-057 (retenciones al facturar), P-058 (agotados al cotizar) y P-059 (dos guardados del menú a la vez).
- **Agendado:** P-060 (vista previa en TypeScript, 1.3.3).
- **Actualizados:** P-041 (desglose con varios impuestos) y P-042 (el editor ya tiene `Validate`).
- **Siguen de Benjamín:** P-052, P-053 y P-054.
