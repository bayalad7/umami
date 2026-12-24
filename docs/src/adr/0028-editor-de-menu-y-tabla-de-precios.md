# ADR-0028: El editor de menú en `apps/web`: un documento, la tabla de precios y la revisión del servidor

- **Estado:** Aceptado
- **Fecha:** 2026-12-24 (sesión 1.3.5)

## Contexto

La sesión 1.3.5 construye el editor de menú de `apps/web` (CU-022). La API ya estaba hecha (sesiones 1.3.1 y 1.3.2):

- **Guardar es publicar** y se guarda el **producto completo** (`PUT /v1/menu/products/{id}`), con `Idempotency-Key`
  e `If-Match`. No hay borrador (contrato 0.6.0, `contracts/README.md`, «El menú»).
- Los precios son **reglas**: cada una tiene una presentación (o «cualquiera»), condiciones sobre las opciones
  («incluye Pulpo», «elige 2 de Mariscos») y un importe. Si dos reglas piden lo mismo, el menú es inválido; si una
  combinación no tiene regla, el servidor da un aviso.
- `POST /v1/menu/products/validate` revisa un producto sin guardarlo y dice qué problema tiene cada pieza.
- `@umami/domain` calcula la vista previa del precio con los mismos casos que Go (sesión 1.3.3).

Faltaba decidir cómo se ve y se edita todo eso. El ADR-0022 ya lo anticipaba: «el editor de la 1.3 tiene que mostrar
qué combinaciones no tienen precio y avisar de reglas que se traslapan». Los catálogos reales lo complican: el ceviche de El Machín tiene
3 presentaciones, 5 mariscos y la fila «Mixto», y el taquero del segundo catálogo de ejemplo cobra distinto según
cuántas proteínas se eligen. Una lista de reglas sueltas es exacta, pero nadie la lee de un vistazo.

## Decisión

1. **El editor trabaja sobre un documento.** Lo que se edita es el `ProductInput` del contrato, completo, en el estado
   de la pantalla. Nada se manda hasta «Guardar cambios». Ese botón abre una confirmación con el resumen de lo que
   cambia («3 precios cambian, 1 opción nueva», con `summarizeChanges` y `describeChanges` de `@umami/domain`) y la
   nota «lo ya pedido conserva su precio». Los ids de las piezas nuevas son UUIDv7 creados en la pantalla. Así,
   «Copiar grupo de otro producto» solo copia en la pantalla, con ids nuevos, y no necesita una ruta en la API.
2. **Los precios se ven como tabla, pero se guardan como reglas.** En la tabla, cada presentación es una columna (más
   «Cualquier presentación» si alguna regla la usa) y cada conjunto de condiciones es una fila; la celda es el
   importe. Una celda vacía es una combinación que no se vende. La tabla vive en `@umami/domain`, probada con los dos
   catálogos de ejemplo:
   - `priceTableOf` y `rulesOfTable` convierten las reglas en tabla y la tabla en reglas;
   - `setCell` cambia una celda;
   - `reconcileTable` rehace la tabla cuando cambian las piezas;
   - `addMissingRows` es «Crear filas faltantes»;
   - `addRow` y `removeRow` agregan y quitan filas.

   Hay dos reglas para que la tabla y el documento no digan cosas distintas:
   - el estado guarda los dos juntos (`EditorState`), y cada cambio entra por `withDoc` (cambió una pieza) o por
     `withTable` (cambió un precio);
   - una celda que se vacía y se vuelve a llenar recupera el id de su regla guardada (`ruleIdForCell`). Así, para el
     resumen y para el servidor es un precio que cambia, no uno que se quita y otro que se crea.
3. **El servidor dice qué está mal; la pantalla no repite sus reglas.** Medio segundo después de la última tecla, el
   documento se manda a `validate` y cada problema se marca junto a su pieza (presentación, grupo, opción o celda,
   según los ids del problema; P-042). Con errores, «Guardar» se apaga; los avisos dejan guardar. Lo que solo se sabe
   al guardar llega en la respuesta: un nombre ocupado (`400` con su campo), un `422 MENU_INVALID` o un
   `412 EDIT_CONFLICT`, que pide «Volver a abrir». La vista previa del cliente sí calcula en la pantalla, con
   `priceItem` y `offeredOptions`, porque pasa los mismos casos que el servidor.
4. **Lo de una sucursal se guarda al momento, aparte del documento.** Si se vende, la estación, los precios propios y
   «Agotar por hoy» son escrituras propias. No esperan a «Guardar cambios», porque son de la operación de la sucursal
   y no del producto de la empresa. Trabajan con el producto **guardado**, porque un precio propio apunta a una regla
   que ya existe. Después de una de esas escrituras solo se vuelven a pedir los datos de la sucursal
   (`['menu','branch',id]`), nunca el producto, para no rehacer el formulario a media edición.

   Por lo mismo, ninguna actualización de fondo toca el formulario: las escrituras del menú no vuelven a pedir el
   producto abierto ni sus revisiones (`invalidateMenu`), una actualización que falla no cambia la pantalla por un
   error si ya hay datos, y el producto sale de la caché al cerrar el editor (`gcTime: 0`), para que abrirlo otra vez
   lo lea con su `ETag` de ahora. El formulario solo se rehace al guardar, al descartar o con «Volver a abrir».
5. **El permiso se explica antes de intentar.** Las pantallas del menú se abren solo con `ADM` en todas las sucursales
   de la persona (`menuEditAccess`, igual que `CanEverywhere` en Go). A los demás se les dice en qué sucursales les
   falta. Las estaciones son de cada sucursal: basta con ser `ADM` de ella.
6. **Un reintento repite su llave.** Las escrituras de las pantallas del menú pasan por `useWrite`: si se repite la
   misma escritura y la anterior no recibió una respuesta definitiva (se cortó la red, un `5xx` o
   `409 IDEMPOTENCY_IN_PROGRESS`), va la misma `Idempotency-Key` y el servidor no la hace dos veces. Después de una
   respuesta definitiva (un `4xx`), la llave cambia: el servidor ya guardó esa respuesta con ella y la repetiría.

## Alternativas consideradas

| Opción | A favor | En contra |
|---|---|---|
| Lista de reglas (cada regla en su renglón) | Es exactamente lo que se guarda | Ilegible con 20 o más reglas; no se ve qué combinación falta |
| Tabla calculada en el servidor (otra ruta) | Una sola fuente de la tabla | Una ruta y un formato más en el contrato; la pantalla esperaría a la red con cada tecla |
| **Tabla en `@umami/domain` sobre las reglas del documento** | Se lee como la lista de precios del restaurante; funciona sin red; probada con los dos catálogos | Hay que mantener tabla y reglas de acuerdo (de eso se encargan `EditorState` y `ruleIdForCell`) |
| Repetir la validación en TypeScript | Respuesta instantánea | Dos implementaciones de las mismas reglas que tarde o temprano dirían cosas distintas |
| Guardar cada cambio al momento (también el producto) | Nada se pierde al cerrar | Un menú a medias en la caja mientras alguien edita; contradice «guardar es publicar» del producto completo |

## Consecuencias

- **Positivas:**
  - la tabla se parece a la lista de precios del restaurante y hace visible lo que falta;
  - la revisión es la del servidor, así que lo marcado en la pantalla y lo que rechaza el guardado coinciden;
  - una celda vuelta a llenar no reemplaza su regla;
  - los cambios de sucursal no se mezclan con los del producto.
- **Negativas / costos:**
  - mientras alguien escribe se manda una revisión cada medio segundo, a lo más una por pausa; las respuestas se
    guardan por documento y la petición anterior se cancela;
  - la tarjeta de la sucursal vive en el editor, así que un administrador de una sola sucursal todavía no tiene
    dónde poner sus precios propios (P-087);
  - «Agregar fila» solo arma condiciones «incluye»; las de «cuántas» llegan con los catálogos que ya las traen.
- **Qué tendríamos que hacer para revertirla:** la tabla es solo una forma de ver las reglas. Cambiarla por otra
  vista (o por la lista) no toca el contrato ni Go: se reemplazan `PricesSection` y el módulo `price-table` de
  `@umami/domain`.
