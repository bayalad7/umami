# Permisos por rol

Las rutas de la API no piden roles: piden **permisos**, y cada permiso dice qué roles lo dan en una sucursal. Así, si
un día un cajero también puede registrar dispositivos, se cambia una fila de esta tabla y no cada ruta.

- **La tabla vive en Go**, en un solo lugar: `backend/internal/identity/permissions.go` (`identity.Permission` y
  `Access.Can`). Esta página la repite para leerla; `contracts/scripts/check-routes.mjs` comprueba que las dos digan lo
  mismo.
- **Se revisa por sucursal:** un rol en una sucursal no da permisos en otra (una cajera de Centro no es cajera de
  Norte), y una asignación dada de baja no da nada.
- **Se leen en cada petición** (`store.LoadAccess`): quitar un rol surte efecto en la siguiente petición (ADR-0026 §1).
- **El permiso «Atender pedidos»** (`memberships.can_take_orders`) no es de un rol sino de la persona: un mesero que lo
  tiene puede ver y atender los pedidos en línea sin ser cajero. Da los permisos marcados en su columna (`orderTakers` en Go,
  desde la 1.5.2) y el canal de pedidos en línea (1.5.1). Desde la 1.5.3 también dará `MarkUnavailable`, para marcar lo
  agotado desde el panel.

## Permisos y roles

Los roles son los del [Glosario](glosario.md): `ADM` administrador, `CAJ` cajero, `MES` mesero, `COC` cocinero, `BAR`
bartender, `REP` repartidor.

| Permiso | ADM | CAJ | MES | COC | BAR | REP | Atender pedidos | Qué deja hacer |
|---|---|---|---|---|---|---|---|---|
| `ManageStaff` | ✔ | — | — | — | — | — | — | Dar de alta al personal con PIN y ponerle un PIN temporal (CU-023) |
| `ManageDevices` | ✔ | — | — | — | — | — | — | Registrar, emparejar, listar y dar de baja los dispositivos de la sucursal |
| `RequestApproval` | ✔ | ✔ | ✔ | ✔ | ✔ | ✔ | — | Pedir la autorización del administrador para una acción delicada (CU-024) |
| `DecideApprovals` | ✔ | — | — | — | — | — | — | Ver, aprobar o negar las solicitudes de autorización (CU-024) |
| `Invite` | ✔ | — | — | — | — | — | — | Invitar por correo a una persona a la sucursal (ADR-0026 §4, CU-040; desde la 1.3.4) |
| `ManageMenu` | ✔ | — | — | — | — | — | — | Editar el menú de la empresa y sus ajustes en la sucursal: qué vende, sus precios propios y sus estaciones (CU-022; desde la 1.3.2) |
| `MarkUnavailable` | ✔ | ✔ | — | ✔ | ✔ | — | — | Marcar productos u opciones agotados y volver a ofrecerlos (CU-011; desde la 1.3.2) |
| `ManageStorefront` | ✔ | — | — | — | — | — | — | La página de pedidos: la marca del restaurante (logo y color) y la dirección pública de la sucursal (ADR-0029; desde la 1.4.1) |
| `ManageOnlineOrdering` | ✔ | — | — | — | — | — | — | Los pedidos en línea de la sucursal: horarios, hora de corte, formas de pago, días cerrados y pausa (CU-025, ADR-0030; desde la 1.4.3), y la cuenta para transferir y el WhatsApp (ADR-0033; desde la 1.4.6) |
| `ManageDelivery` | ✔ | — | — | — | — | — | — | El tarifario de envío de la sucursal y su punto de partida (CU-017, ADR-0032; desde la 1.4.5) |
| `SetRainRate` | ✔ | ✔ | — | — | — | — | — | Ver, encender y apagar la tarifa de lluvia del envío (CU-017; desde la 1.4.5) |
| `ViewOrders` | ✔ | ✔ | — | — | — | — | ✔ | Ver los pedidos de la sucursal, con los datos del cliente (CU-004; desde la 1.5.2) |
| `TakeOrders` | ✔ | — | — | — | — | — | ✔ | Confirmar o rechazar un pedido, ponerle hora y llevar su preparación (CU-004, CU-030; desde la 1.5.2) |
| `DeliverOrders` | ✔ | ✔ | — | — | — | — | ✔ | Pedir repartidor, entregar, cobrar el efectivo del pedido y cancelarlo (CU-017, CU-018, CU-030; desde la 1.5.2) |
| `ConfirmTransfers` | ✔ | ✔ | — | — | — | — | — | Decir si una transferencia llegó y registrar una devolución (CU-031; desde la 1.5.2) |

## Qué pide cada ruta

Toda operación de `contracts/openapi.yaml` declara qué pide, también las que todavía no se implementan: el permiso se
decide junto con el contrato. La tabla completa, generada por la prueba de Go `TestRouteTableIsExported`, está en
`contracts/fixtures/routes.json`; el router registra las rutas **desde esa misma tabla** (`backend/internal/httpapi/
routes.go`), así que no puede existir una ruta sin permiso declarado. La única excepción son las páginas de la web de
pedidos que sirve la API con `UMAMI_PEDIDOS_DIR` (`GET /`, `GET /{slug}` y `GET /assets/…`, desde la 1.4.1, y
`GET /seguimiento/{enlace}`, desde la 1.4.6): no son
operaciones de la API sino HTML y archivos, públicos y de solo lectura, con los mismos datos que la ruta pública
`GET /v1/storefronts/{slug}` (ADR-0029 §4, [Arquitectura](arquitectura.md)).

| Lo que pide | Qué significa | Ejemplos |
|---|---|---|
| Nada (`public`) | Cualquiera puede llamarla | `/health`, `/ready`, iniciar sesión, emparejar un dispositivo, el menú y la página de pedidos, el seguimiento del cliente, abrir el WebSocket (`GET /v1/realtime`: la llave es el boleto) |
| Una sesión (`session`) | Cualquier persona con sesión; solo toca lo suyo | Ver o cerrar su sesión, elegir empresa, cambiar su contraseña o su PIN |
| Un dispositivo (`device`) | El token de un dispositivo emparejado, sin persona | La lista del personal del dispositivo, entrar con PIN |
| Un permiso | Sesión con empresa elegida y el permiso en la sucursal de la ruta | Personal y dispositivos (`ManageStaff`, `ManageDevices`), autorizaciones, ajustes del menú de la sucursal, agotados |
| Un permiso en todas sus sucursales (`all_branches`) | Sesión con empresa elegida y el permiso en **cada** sucursal donde trabaja la persona | El menú de la empresa (`/v1/menu/…`, `ManageMenu`) y la marca del restaurante (`/v1/storefront`, `ManageStorefront`) |

### Cómo decide el backend una ruta con permiso

```mermaid
flowchart TD
    A["Petición a /v1/branches/{branch_id}/…"] --> B{"¿Sesión válida?<br/>(cookie o Bearer, no las dos)"}
    B -->|no| R401["401 UNAUTHENTICATED"]
    B -->|sí| C{"¿PIN temporal?<br/>(must_change_pin)"}
    C -->|"sí y la ruta no lo permite"| R403P["403 PIN_CHANGE_REQUIRED"]
    C -->|no| D{"¿Eligió empresa?"}
    D -->|no| R403C["403 COMPANY_NOT_SELECTED"]
    D -->|sí| E["LoadAccess: roles frescos<br/>de la persona en la empresa"]
    E --> F{"¿Trabaja en esa sucursal?"}
    F -->|"no, o no existe, o es de otra empresa"| R404["404 NOT_FOUND"]
    F -->|sí| G{"¿Sesión de PIN de otro<br/>dispositivo/sucursal?"}
    G -->|sí| R404
    G -->|no| H{"¿Algún rol suyo ahí, o<br/>«Atender pedidos»,<br/>da el permiso?"}
    H -->|no| R403["403 FORBIDDEN"]
    H -->|sí| OK["El handler hace la acción"]
```

Las respuestas de una ruta con permiso: sin empresa elegida, `403 COMPANY_NOT_SELECTED`; una sucursal donde la persona
no trabaja (o que no existe, o de otra empresa), `404 NOT_FOUND` sin decir cuál; un rol sin el permiso,
`403 FORBIDDEN`.

Tres reglas más para las sesiones de PIN y el PIN (1.2.3):

- **Solo en la sucursal de su dispositivo.** Una sesión de PIN con una ruta de otra sucursal responde `404 NOT_FOUND`,
  aunque la persona trabaje ahí: la tablet de Centro no administra Playa.
- **PIN temporal: solo cambiarlo.** Mientras la sesión tenga `must_change_pin`, toda ruta responde
  `403 PIN_CHANGE_REQUIRED`, salvo las marcadas con `AllowTemporaryPIN` en `routeTable`: cerrar sesión, ver la sesión y
  cambiar el PIN.
- **Resetear un PIN pide más que la sucursal de la ruta.** El PIN es de la empresa: quien lo resetea necesita
  `ManageStaff` en **todas** las sucursales donde trabaja la persona (si no, `403 FORBIDDEN`). Así el gerente de una
  sucursal no puede ponerle PIN a alguien de otra y entrar como esa persona allá.

**Lo que es de la empresa pide el permiso en todas las sucursales** (contrato 1.3.1; implementado en la 1.3.2,
`requireCompanyPermission` e `identity.Access.CanEverywhere`).
El menú no lleva `{branch_id}`: cambiarlo cambia lo que venden todas las sucursales. Por eso `/v1/menu/…` pide
`ManageMenu` en **cada** sucursal donde trabaja la persona (`AllBranches` en `routeTable`); si en alguna no lo tiene,
`403 FORBIDDEN`. Así el gerente de una sucursal no cambia el menú de las demás, con el mismo criterio que el reseteo del
PIN. Los ajustes de una sucursal (`/v1/branches/{branch_id}/menu/…`, estaciones) piden `ManageMenu` solo ahí. La página
de pedidos sigue la misma regla (ADR-0029): la marca del restaurante (`/v1/storefront`) pide `ManageStorefront` en todas
las sucursales, y la dirección pública de una sucursal (`/v1/branches/{branch_id}/storefront`), solo en ella.
`TestRouteTableIsExported` exige que toda ruta con permiso sin `{branch_id}` sea `AllBranches` y que solo esas lo sean.
Una sesión de PIN recibe `403` en estas rutas: la tablet es de una sucursal y lo de toda la empresa se hace con correo y
contraseña.

```mermaid
flowchart TD
    A["Petición a /v1/menu/…"] --> B{"¿Sesión válida y<br/>empresa elegida?"}
    B -->|no| R4["401 / 403 COMPANY_NOT_SELECTED"]
    B -->|sí| P{"¿Sesión de PIN?"}
    P -->|sí| R403P["403 FORBIDDEN<br/>(entra con contraseña)"]
    P -->|no| E["LoadAccess: roles frescos"]
    E --> C{"¿El permiso en CADA sucursal<br/>donde trabaja?"}
    C -->|"no, o no trabaja en ninguna"| R403["403 FORBIDDEN"]
    C -->|sí| OK["El handler hace la acción"]
```

## Los canales del tiempo real

Una pantalla se suscribe a canales, y el servidor le da solo los que le tocan (implementado en la 1.5.1, ADR-0034). La misma tabla
está en `x-subscribers` de `contracts/asyncapi.yaml` y en `internal/realtime/channels.go`, y una prueba las compara.

| Canal | Quién entra | Qué llega |
|---|---|---|
| `branch.{id}.orders` | «Atender pedidos», sea cual sea su rol, y `ADM` | Pedidos en línea: los `order.*`, `payment.*` y `delivery.*` de cada paso (1.5.2) |
| `branch.{id}.cashier` | `CAJ`, `ADM` | Lo de caja: los mismos `order.*`, `payment.*` y `delivery.*` (1.5.2) |
| `branch.{id}.floor` | `MES`, `CAJ`, `ADM` | Mesas y platillos listos (fase 2) |
| `branch.{id}.kitchen.{estación}` | `COC`, `BAR`, `ADM` | Comandas de esa estación (fase 2) |
| `branch.{id}.approvals` | `ADM` | Autorizaciones que pide el personal (2.2.3) |
| `user.{id}` | Solo esa persona | Avisos para ella (2.2.3) |
| `tracking.{enlace}` | Quien tiene el enlace del pedido | El estado y la revisión de ese pedido |

- El rol cuenta **en esa sucursal**. Una sesión de PIN solo entra a los canales de la sucursal de su dispositivo.
- Los permisos se vuelven a leer en cada latido (25 segundos): si a alguien le quitan el rol, sale del canal y se le avisa.
- Pedir un canal que no toca no cierra la conexión: `subscribed` dice cuáles se dieron y cuáles no.

## Qué área ve cada rol en `apps/web` (1.3.4)

La app del personal tiene una **guarda** por área (`apps/web/src/access.ts`): antes de mostrar una pantalla revisa la
sesión y decide si se entra o a dónde se lleva a la persona. La guarda solo decide **qué se ve**; lo que se puede
**hacer** dentro lo sigue decidiendo la API con los permisos de arriba, así que una guarda equivocada nunca abre una
acción ([ADR-0027](../adr/0027-apps-web-base.md)).

| Área | Dirección | Roles que entran | Sus pantallas llegan en |
|---|---|---|---|
| Administración | `/s/<id>/admin` | `ADM` | 1.3.5: el menú, su historial y las estaciones |
| Caja | `/s/<id>/caja` | `CAJ`, `ADM` | 2.3 |
| Mesas | `/s/<id>/mesas` | `MES`, `ADM` | 2.1 |
| Cocina y barra | `/s/<id>/cocina` | `COC`, `BAR`, `ADM` | 2.2 |
| Reparto | `/s/<id>/reparto` | `REP`, `ADM` | 3.5 |

```mermaid
flowchart TD
    A["Abrir /s/&lt;id&gt;/&lt;área&gt;"] --> S{"¿Hay sesión?"}
    S -->|"no, y es una tablet emparejada"| T["/tablet"]
    S -->|"no"| L["/entrar?redirect=…"]
    S -->|sí| P{"¿PIN temporal?"}
    P -->|sí| CP["/tablet/cambiar-pin"]
    P -->|no| C{"¿Eligió empresa?"}
    C -->|no| E["/empresa"]
    C -->|sí| B{"¿Trabaja en esa sucursal?"}
    B -->|no| NF["«No encontramos esa sucursal»"]
    B -->|sí| R{"¿Alguno de sus roles<br/>abre el área?"}
    R -->|no| D["«No tienes acceso a esta área»"]
    R -->|sí| OK["La pantalla del área"]
```

Dentro de la administración, el menú de la empresa (`/admin/menu`, el editor y el historial) pide además `ADM` en
**todas** las sucursales de la persona, como `CanEverywhere` en la API (`menuEditAccess` en `access.ts`); si le falta
alguna, la pantalla dice en cuáles en lugar de pedir el menú. Las estaciones (`/admin/estaciones`) son de la sucursal:
basta con `ADM` en ella (sesión 1.3.5, [ADR-0028](../adr/0028-editor-de-menu-y-tabla-de-precios.md)).

El administrador entra a todas: supervisa la operación y cubre a quien falte. La guarda usa los roles que trae la
sesión (se vuelve a pedir cada 30 segundos como máximo); si un rol se quitó hace un momento, la API ya lo niega aunque
la pantalla todavía se vea.

## Agregar un permiso o una ruta

1. Si es una ruta nueva, primero el contrato (`/cambiar-contrato`).
2. Su fila en `routeTable` (`routes.go`): método, ruta, qué pide y, si aún no se implementa, en qué sesión llega.
3. Si hace falta un permiso nuevo: la constante y su fila en `permissionInfo` (`permissions.go`), su caso en
   `TestEveryRoleAgainstEveryPermission` y su fila en la tabla de arriba.
4. `go test ./internal/httpapi -update` regenera `contracts/fixtures/routes.json`, y `pnpm --filter @umami/contracts
   test` comprueba que todo cuadre.
