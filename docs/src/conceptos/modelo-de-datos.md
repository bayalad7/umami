# Modelo de datos v1

El modelo **lógico** de Umami: qué se guarda, con qué campos, cómo se relaciona y qué pertenece a cada empresa y
sucursal. **No es SQL**: las migraciones se escriben a partir de este documento, desde la sesión 1.1.1, en
`backend/internal/store/migrations/` (hoy, de la `00001` a la `00018`: ver «Qué existe hoy en la base»). Si una
migración y este documento no coinciden, se corrige el que esté mal en el mismo cambio. Sale de los casos de
uso ([Casos de uso](../casos/README.md)), de los estados ([Estados y transiciones](estados.md)), de los ADR 0011, 0012
y 0013 y del menú real de El Machín.

Decisiones nuevas de esta sesión: [ADR-0022](../adr/0022-catalogo-opciones-y-reglas-de-precio.md) (catálogo, opciones
y reglas de precio) y [ADR-0023](../adr/0023-convenciones-del-modelo-de-datos.md) (convenciones del modelo).

## Cómo leer este documento

- **Nombres:** las tablas van en inglés, en plural y en `snake_case` (ADR-0016); en el texto se habla en singular y en
  español, con la equivalencia del [Glosario](glosario.md). Tres palabras son reservadas en SQL y por eso cambian:
  la **orden** es `orders`, la **cuenta** es `checks` y la **mesa** es `dining_tables`.
- **Alcance:** `[E]` = la fila es de la **empresa** (lleva `company_id`); `[S]` = es de una **sucursal** (lleva además
  `branch_id`); `[G]` = global: la misma para todas las empresas (catálogos del SAT, ver convención 12).
- **Columnas estándar** (no se repiten en cada tabla): `id uuid` (UUIDv7, llave primaria), `company_id uuid`, `branch_id
  uuid` si es `[S]`, `created_at` y `updated_at` (`timestamptz`) y `created_by` (`user_id`). Las tablas con estado
  llevan además `version int` (§Convenciones).
- **Tipos:** `text`, `int`, `bigint`, `bool`, `date`, `timestamptz`, `uuid`, `jsonb`, `numeric` (solo para
  cantidades de inventario y coordenadas, **nunca dinero**) y `cents` = `bigint` con un importe en **centavos**.
- **Llaves foráneas** se escriben `→ tabla`; todas las que unen tablas de negocio son **compuestas con `company_id`**
  (ADR-0023). **Únicos** se escriben `UNIQUE (…)`.

## Convenciones

1. **Ids:** UUIDv7 en todas las tablas de negocio (ADR-0013); los catálogos globales del SAT usan su clave oficial
   (`code`) como llave primaria (convención 12). Los folios legibles son aparte: un contador por sucursal y día
   (`folio_counters`), únicos por sucursal.
2. **Multiempresa (ADR-0011):** toda tabla de negocio lleva `company_id`, y las de sucursal también `branch_id`. Row
   Level Security (forzado) filtra por empresa; la sucursal la filtra cada consulta y su prueba de separación. Las
   tablas **sin RLS** son estas, y cada una dice por qué: los catálogos del SAT (públicos e iguales para todos; lista en la convención 12),
   `idempotency_keys` (se escribe antes de saber la empresa de la petición), las de River (ADR-0006) y
   `goose_db_version` (las migraciones aplicadas, ADR-0025). La prueba `TestEveryBusinessTableHasForcedRowLevelSecurity`
   tiene la lista: una tabla nueva sin RLS que no esté en ella hace fallar la prueba. `users` es global (sin
   `company_id`) pero **sí** lleva RLS: solo se ve a quien tiene una asignación en la empresa declarada (ADR-0023 §9).
3. **Llaves compuestas con empresa (ADR-0023):** cada tabla padre tiene `UNIQUE (company_id, id)` y cada hija la
   referencia con `(company_id, parent_id)`. Aunque alguien se equivoque en una consulta, una fila de una empresa no
   puede apuntar a una de otra.
4. **Dinero (ADR-0012):** `cents` (`bigint`), con IVA incluido en los precios de menú. La moneda (`currency`, código
   del catálogo `c_Moneda` del SAT, MXN por omisión) es de la **sucursal** (`branches.currency`); `orders`, `payments`
   y `cash_movements` guardan una copia al crearse y las demás la heredan de ellas. Un total guardado se actualiza en
   la misma transacción que sus partes y una prueba comprueba que suman (invariantes, abajo).
5. **Tiempo:** `timestamptz` (UTC). Cada sucursal tiene su `timezone` y su **día de operación** (`business_date`):
   la operación pasa de la medianoche, así que la fecha de una orden no es la del calendario sino la del turno.
6. **Estados:** columna `status` de tipo `text` con `CHECK` (no tipos `enum` de PostgreSQL, que no se pueden cambiar
   sin un bloqueo); los valores son los de [Estados y transiciones](estados.md). Una transición actualiza con
   `WHERE status = <origen>` y sube `version` (control de concurrencia, CU-004).
7. **Nada se borra:** lo cancelado, anulado o rechazado se queda con motivo, persona y hora. Lo que deja de usarse se
   archiva (`archived_at`). Los datos de negocio no tienen `DELETE`.
8. **Instantáneas (snapshots):** lo que el cliente vio o pagó se copia en el momento: nombre del producto, de la
   variante y de cada opción, precio, tasa de impuesto y domicilio de entrega. Cambiar el menú después no reescribe la
   historia (el precio se congela, regla transversal de [Operación](operacion.md)).
9. **Eventos y auditoría:** cada transición escribe un evento (`domain_events`) en la misma transacción
   (ADR-0006) y las acciones delicadas, una fila en `audit_log` (§Auditoría). Son dos cosas distintas.
10. **Idempotencia (ADR-0013):** `idempotency_keys` guarda la respuesta de cada escritura; `orders` tiene además su
    llave única `(branch_id, idempotency_key)` para que un reintento no cree otra orden (CU-034, ADR-0030): quien pide en
    la web no tiene sesión, y `idempotency_keys` es por persona.

11. **Comentarios obligatorios en español:** toda tabla y toda columna lleva `COMMENT ON TABLE` / `COMMENT ON COLUMN`
    en español de México, escrito en la misma migración que la crea. El comentario dice qué guarda, en qué unidad
    (centavos, minutos, por mil…) y, si es llave foránea o código de un catálogo, a qué apunta. Es la documentación
    que se ve desde cualquier cliente de PostgreSQL; una prueba del `store` falla si una tabla o columna no lo tiene.
12. **Catálogos del SAT:** sus tablas **no llevan el prefijo `sat_`**; se nombran por lo que guardan, y su comentario
    dice de qué catálogo del SAT salen. Son globales `[G]`, sin RLS, y su llave es la clave del SAT (`code`):

    | Tabla | Catálogo del SAT (CFDI 4.0) | Qué guarda |
    |---|---|---|
    | `currencies` | `c_Moneda` | Monedas (`MXN`, `USD`…): `code char(3)`, `name text`, `decimals smallint`, `variation_percent smallint null`, `valid_from date`, `valid_to date null`. Las 183 del catálogo `catCFDI_V_4_20261120` (migración `00001`); la usa `branches.currency` |
    | `payment_forms` | `c_FormaPago` | Forma de pago (`01` efectivo, `03` transferencia) |
    | `payment_methods` | `c_MetodoPago` | Método de pago del CFDI: `PUE` (una sola exhibición) o `PPD` (en parcialidades). No es el efectivo o la transferencia de `payments.method`, que corresponde a `payment_forms` |
    | `tax_regimes` | `c_RegimenFiscal` | Régimen fiscal del emisor y del receptor |
    | `cfdi_uses` | `c_UsoCFDI` | Uso que el receptor le da a la factura |
    | `product_service_keys` | `c_ClaveProdServ` | Clave de producto o servicio de cada concepto |
    | `unit_keys` | `c_ClaveUnidad` | Clave de unidad de medida |
    | `taxes` | `c_Impuesto` | Impuestos (`001` ISR, `002` IVA, `003` IEPS) y si se pueden retener o trasladar. Migración `00004` |
    | `tax_factor_types` | `c_TipoFactor` | Tasa, Cuota o Exento. Migración `00004` |
    | `tax_rates` | `c_TasaOCuota` | Los 19 valores fijos o rangos permitidos por impuesto y factor, en millonésimas, y si sirven para traslado o retención. Es el único catálogo sin clave propia: su `id` lo pone PostgreSQL y su llave natural es un `UNIQUE`. Migración `00004` |
    | `tax_objects` | `c_ObjetoImp` | Si un concepto es objeto de impuesto (`01` a `08`). Migración `00004` |

    Los datos salen del archivo del Anexo 20 (`catCFDI_V_4_20261120.xls`), que se guarda en `docs/SAT/Anexo 20/v4.0/`
    y no se sube a git (pesa unos 50 MB); los generan `scripts/sat/c_moneda.py` y `scripts/sat/c_impuestos.py`.

    Ejemplo del comentario:

    ```sql
    COMMENT ON TABLE currencies IS 'Catálogo c_Moneda del SAT (CFDI 4.0): monedas en las que opera una sucursal.';
    COMMENT ON COLUMN currencies.code IS 'Clave de la moneda en el catálogo c_Moneda del SAT (ISO 4217), por ejemplo MXN.';
    COMMENT ON COLUMN branches.currency IS 'Moneda funcional de la sucursal; clave del catálogo c_Moneda del SAT (currencies.code).';
    ```

## Qué existe hoy en la base

Desde la sesión 1.5.2 hay 55 tablas en el esquema `public` (50 con RLS forzado; las 5 sin RLS son catálogos del SAT),
34 funciones en el esquema `auth` y, desde la 1.4.1, tres en `public` (`open_branch_company`,
`open_storefront` y, desde la 1.4.6, `open_tracking`: las puertas que dicen de qué empresa es una sucursal o un pedido antes de
declarar la empresa). Lo demás de este documento es diseño y se
crea en su sprint.

Este documento es el **diseño**. **Cómo está la base hoy**, tabla por tabla y columna por columna (aunque varias
migraciones la hayan alterado), con sus restricciones, índices, políticas de RLS, permisos y funciones, está en
[«El esquema actual (generado)»](../desarrollo/entorno/base-de-datos.md#el-esquema-actual-generado) y en
`backend/internal/store/schema/schema.sql`. Esos dos los genera una prueba desde el catálogo de PostgreSQL: si no
coinciden con este documento, manda la base y se corrige aquí.

| Migración | Sesión | Tablas que crea |
|---|---|---|
| `00001_currencies` | 1.1.1 | `currencies` |
| `00002_companies_and_branches` | 1.1.1 | `companies`, `branches` |
| `00003_identity` | 1.1.2 | `users`, `memberships`, `membership_roles`, `devices` |
| `00004_tax_catalogs` | 1.1.3 | `taxes`, `tax_factor_types`, `tax_rates`, `tax_objects` |
| `00005_catalog` | 1.1.3 | `tax_profiles`, `tax_profile_lines`, `categories`, `products`, `variants`, `option_groups`, `options`, `option_group_variants`, `price_rules`, `price_rule_conditions`, `menu_snapshots` |
| `00006_branch_catalog` | 1.1.3 | `stations`, `branch_products`, `branch_price_overrides`, `availability_blocks`, `device_stations` |
| `00007_auth` | 1.2.2 | `user_credentials`, `sessions`, `login_attempts`, `auth_events` y el esquema `auth` |
| `00008_devices_and_pins` | 1.2.3 | `staff_pins`, `device_pairing_codes` (y columnas nuevas en `devices`, `sessions` y `auth_events`) |
| `00009_approvals` | 1.2.3 | `approvals` |
| `00010_pin_hardening` | 1.2.3 | Ninguna: `auth.set_pin` revisa la asignación y `auth.revoke_user_pin_sessions` |
| `00011_menu_api` | 1.3.2 | `idempotency_keys`; `menu_snapshots.format`; la función `open_branch_company` (con su política de lectura en `branches`); nombres únicos solo entre lo no archivado en categorías, productos, presentaciones, grupos, opciones y estaciones |
| `00012_invitations` | 1.3.4 | `invitations`; la función `auth.invitation_company` y los tipos `invitation_created` e `invitation_accepted` en `auth_events` |
| `00013_storefront` | 1.4.1 | La página de pedidos (ADR-0029): `companies.logo_url` y `companies.brand_color`; `branches.slug`, única en todo Umami entre las sucursales no archivadas (`branches_slug_key`); la función `open_storefront`, que busca una dirección sin declarar empresa |
| `00014_online_ordering` | 1.4.3 | Los pedidos en línea de una sucursal (ADR-0030): `branch_settings`, `branch_payment_options`, `service_hours` y `closed_days` |
| `00015_orders` | 1.4.3 | La orden en línea (ADR-0030): `orders`, `deliveries`, `order_items`, `order_item_options`, `order_item_taxes` y `folio_counters` |
| `00016_ordering_review` | 1.4.3 | Ninguna: `closed_days.updated_by` y la API ya no puede modificar `order_item_taxes` |
| `00017_delivery_rates` | 1.4.5 | El tarifario de envío (ADR-0032): `delivery_settings`, `delivery_rate_tables` y `delivery_rate_bands`; y en `deliveries`, el punto de entrega y cómo se calculó el envío |
| `00018_order_tracking` | 1.4.6 | El seguimiento del pedido (ADR-0033): `branch_transfer_accounts`; `orders.tracking_token_hash`, única en todo Umami; `branch_settings.whatsapp_phone`; y la función `open_tracking`, que busca un enlace sin declarar empresa |
| `00019_events` | 1.5.1 | El tiempo real (ADR-0034): `event_counters`, `domain_events` y `realtime_tickets`; y las funciones `auth.issue_realtime_ticket`, `auth.use_realtime_ticket` y `auth.session_by_id` |
| `00020_order_progress` | 1.5.2 | Atender los pedidos (ADR-0035): `payments` y `audit_log`; las columnas de cada paso en `orders`, `order_items` y `deliveries`; y la acción `dispatch_without_payment` en `approvals` |

El comentario en español del esquema `public` (P-075) no está en una migración sino en `bootstrap/roles.sql`: el
esquema es del dueño de la base y solo el bootstrap, que corre como superusuario, lo puede comentar.

### Identidad y autenticación, como están hoy

```mermaid
erDiagram
    companies ||--o{ branches : tiene
    branches ||--o{ memberships : asigna
    users ||--o{ memberships : trabaja
    memberships ||--o{ membership_roles : tiene
    users ||--o| user_credentials : "contraseña"
    companies ||--o{ staff_pins : "PIN por empresa"
    users ||--o{ staff_pins : "su PIN"
    branches ||--o{ devices : registra
    devices ||--o{ device_pairing_codes : "se empareja con"
    users ||--o{ sessions : abre
    devices ||--o{ sessions : "sesiones pin"
    companies ||--o{ sessions : "empresa elegida"
    sessions ||--o{ approvals : "pide"
    users ||--o{ approvals : "pide o autoriza"
    branches ||--o{ approvals : "en"
    users ||--o{ auth_events : "registro"
    devices ||--o{ auth_events : "en"
    branches ||--o{ invitations : "invita a"
    users ||--o{ invitations : "invita o acepta"
    sessions ||--o{ realtime_tickets : "abre el WebSocket con"
```

`login_attempts` no se relaciona con nadie a propósito: guarda la huella del correo, exista o no la cuenta.

## Vista general

El diseño completo de los dominios principales (la mayoría todavía no existe; ver «Qué existe hoy en la base»).

```mermaid
erDiagram
    companies ||--o{ branches : tiene
    branches ||--o{ memberships : asigna
    users ||--o{ memberships : trabaja
    branches ||--o{ stations : tiene
    products ||--o{ variants : se_vende_en
    products ||--o{ option_groups : pregunta
    option_groups ||--o{ options : ofrece
    products ||--o{ price_rules : cuesta
    price_rules ||--o{ price_rule_conditions : si
    branches ||--o{ orders : atiende
    customers ||--o{ orders : pide
    orders ||--o{ order_items : contiene
    order_items ||--o{ order_item_options : elegido
    orders ||--o{ checks : se_cobra_en
    checks ||--o{ payments : recibe
    orders ||--o{ tickets : se_envia_en
    tickets ||--o{ order_items : agrupa
    stations ||--o{ tickets : prepara
    orders ||--o| deliveries : se_entrega_en
    shifts ||--o{ payments : incluye
    shifts ||--o{ cash_movements : mueve
    checks ||--o{ invoices : se_factura
```

## Identidad y configuración (`identity`)

| Tabla | Alcance | Para qué |
|---|---|---|
| `companies` | [E] | El negocio que contrata Umami |
| `branches` | [S] | Un local con su menú, horario y personal |
| `users` | [G] | Persona que entra al sistema: **identidad global**, puede trabajar en varias empresas; con RLS por asignación |
| `user_credentials` | [G] | Contraseña de la persona (argon2id); sin acceso para la API, solo por el esquema `auth` (ADR-0026) |
| `staff_pins` | [E] | PIN de la persona en la empresa (argon2id), si es temporal y su bloqueo |
| `sessions` | [G] | Sesiones `password` y `pin`: huella del token, empresa elegida, dispositivo, caducidades |
| `device_pairing_codes` | [S] | Códigos de emparejamiento de un solo uso (10 min) |
| `login_attempts` | [G] | Intentos fallidos por correo normalizado, exista o no la cuenta |
| `invitations` | [S] | Invitaciones por correo, con roles; la asignación se crea al aceptar |
| `approvals` | [S] | Autorizaciones del administrador (CU-024): solicitud, decisión y uso |
| `realtime_tickets` | [G] | Boletos del WebSocket (30 s, un solo uso) |
| `auth_events` | [E] | Registro de accesos; 12 meses |
| `memberships` | [S] | Un usuario en una sucursal, con el permiso «Atender pedidos» |
| `membership_roles` | [S] | Los roles de un usuario en esa sucursal |
| `devices` | [S] | Tablet, pantalla de cocina o caja registrada |
| `branch_settings` | [S] | Configuración de la sucursal, una fila |
| `branch_payment_options` | [S] | Formas de pago de los pedidos en línea, por modalidad |
| `branch_transfer_accounts` | [S] | La cuenta que se enseña a quien paga por transferencia; una vigente por sucursal |
| `service_hours` | [S] | Días y horas de pedidos en línea |
| `closed_days` | [S] | Festivos y cierres |

**`companies`:** `name text`, `legal_name text`, `rfc text null`, `plan text`,
`archived_at timestamptz`. `UNIQUE (id)`. Desde la `00013` (1.4.1, ADR-0029), la marca de la página de pedidos:
`logo_url text null` (solo `https`, hasta 2048) y `brand_color text null` (`#rrggbb` en minúsculas). La marca es de la
empresa porque el cliente reconoce al restaurante, no al local.

**`branches`:** `name text`, `folio_prefix text` (`MACH`), `timezone text = 'America/Mexico_City'`,
`business_day_starts_at time` (cuándo empieza el día de operación), `currency char(3) = 'MXN' → currencies`
(moneda funcional de la sucursal, del catálogo `c_Moneda` del SAT; las órdenes, los pagos y los movimientos de caja
guardan una copia al crearse), `address text`, `lat/lng numeric`, `phone text`, `archived_at`.
`UNIQUE (company_id, folio_prefix)`. Desde la `00013` (1.4.1, ADR-0029), `slug text null`: la dirección pública de su
página de pedidos (`/la-ola-centro`), de 3 a 40 letras minúsculas, números y guiones; **única en todo Umami** entre las
sucursales no archivadas (índice parcial `branches_slug_key`), porque el enlace no dice de qué empresa es. Las palabras
reservadas (`admin`, `v1`…) las revisa Go. La moneda es de la sucursal y no de la empresa porque una misma empresa puede
tener sucursales que operan en monedas distintas (decisión de Benjamín, 2026-11-29).

**`users`** `[G]` (sin `company_id`, porque una persona puede trabajar en más de una empresa: un contador, un gerente
que lleva dos restaurantes): `name text`, `email text null` (el administrador entra con correo; el personal que entra con
PIN no lo necesita), `phone text null`, `is_platform_admin bool = false` (el superadministrador `SUP`, que no tiene
asignaciones), `archived_at`. Correo único **sin importar mayúsculas** (`UNIQUE (lower(email))` donde no es nulo).
**Con RLS** (sesión 1.1.2, ADR-0023 §9): una persona solo se ve y se modifica si tiene una asignación en la empresa
declarada (activa o archivada: el nombre se sigue mostrando en lo que hizo); crearla exige haber declarado una empresa,
y su asignación se crea en la misma transacción (por eso el id lo genera Go y `CreateUser` no lee la fila). **Modificar**
exige una asignación **activa** y la API solo puede cambiar `name` y `phone` (permisos por columna): la fila es una sola
para todas las empresas, así que ninguna puede cambiar el correo ni archivar a la persona en todo Umami (eso se hace por
un camino controlado en la 1.2.1, P-056). Una persona archivada en todo Umami pierde sus permisos aunque sus asignaciones
sigan activas. `user_id` en las demás tablas es una llave simple (no compuesta con
`company_id`).

**`memberships`** (asignación) `[S]`: `user_id → users`, `(company_id, branch_id) → branches`, `can_take_orders bool =
false` (el permiso «Atender pedidos», P-036: **uno por usuario y sucursal**, no por rol), `archived_at` (dar de baja
quita la entrada sin borrar nada, CU-023), `created_by`. `UNIQUE (user_id, branch_id)`: si alguien se va y vuelve, se
reactiva la misma fila (`ReactivateMembership`). `UNIQUE (company_id, branch_id, id)` para las hijas.
**`membership_roles`** `[S]`: `(company_id, branch_id, membership_id) → memberships`, `role text CHECK
(ADM|CAJ|MES|COC|BAR|REP)`, `archived_at` (quitar un rol lo archiva; volver a darlo lo reactiva), `created_by`. `PK
(membership_id, role)`. Una persona puede tener varios roles en la misma sucursal (CU-023) y roles distintos en
sucursales distintas. Las claves son las mismas que `identity.AllRoles` (una prueba lo vigila).

**`devices`** `[S]`: `(company_id, branch_id) → branches`, `name text`, `kind text CHECK
(tablet|kitchen_screen|register|phone)`, `token_hash text null` (huella del token; nula hasta emparejar el dispositivo;
única donde no es nula), `last_seen_at`, `archived_at`, `created_by`; desde la `00008`, la ventana de PIN fallidos y
`paused_until`. `UNIQUE (company_id, branch_id, id)`.
Qué estaciones muestra cada pantalla está en `device_stations` (ver §Catálogo).

### Autenticación (diseño de la 1.2.1; existen desde las migraciones `00007` a `00010` e `invitations` desde la `00012`, de la 1.3.4, y `realtime_tickets`, desde la `00019`, de la 1.5.1)

Decisión completa en el [ADR-0026](../adr/0026-autenticacion-sesiones-y-autorizaciones.md) y explicación en
[Autenticación](autenticacion.md). Lo común a todas estas tablas:

- **Ningún secreto en claro.** Los tokens se guardan como huella SHA-256 (`token_hash`); contraseñas y PIN, con
  argon2id en formato PHC (`$argon2id$v=19$m=19456,t=2,p=1$…`).
- **Las globales (`[G]`) y las que se leen antes de saber la empresa** (`user_credentials`, `sessions`,
  `login_attempts`, `realtime_tickets`, y los códigos, invitaciones y dispositivos cuando se buscan por su token) se
  tocan solo por funciones `SECURITY DEFINER` del esquema `auth`. Llevan RLS forzado con una única política para
  `umami_owner`, y `umami_app` no tiene permisos sobre ellas. La prueba de esquema lo vigila.

**`user_credentials`** `[G]`: `user_id → users` (PK), `password_hash text CHECK (LIKE '$argon2id$%')`,
`password_changed_at`, `created_at`, `updated_at`. **Creada en la `00007`.**
**`staff_pins`** `[E]`: `(company_id, user_id)` PK, `pin_hash text`, `is_temporary bool` (lo puso el administrador; hay
que cambiarlo al entrar), `failed_count int`, `locked_until timestamptz null`, `disabled_at timestamptz null` (tras 10
fallidos), `changed_at`. Un PIN sirve en todas las sucursales de la empresa donde la persona tenga asignación.
**Creada en la `00008`**; `umami_app` tiene permisos por columna **sin** `pin_hash` (el hash solo lo leen las funciones
de `auth`). La `00010` hace que `auth.set_pin` exija una asignación activa en esa empresa y agrega
`auth.revoke_user_pin_sessions` (cambiar o resetear el PIN cierra sus sesiones en todos los dispositivos).
**`sessions`** `[G]`: `token_hash text UNIQUE` (64 hexadecimales), `kind text CHECK (password|pin|customer)`,
`user_id → users`, `company_id null → companies` (la elegida), `created_at`, `last_used_at`, `idle_timeout interval
null`, `expires_at`, `revoked_at null`, `revoked_reason text null CHECK (logged_out|logged_out_everywhere|
password_changed|company_changed|access_removed)`, `ip inet`, `user_agent text` (≤ 512). **Creada en la `00007`**;
la `00008` agregó `device_id` (obligatorio en las `pin`, llave compuesta `(company_id, device_id) → devices`),
`must_change_pin bool` (sesión con PIN temporal: solo puede cambiarlo) y los motivos de cierre `device_revoked`,
`replaced_on_device` y `pin_changed`.
**`device_pairing_codes`** `[S]`: `device_id → devices`, `code_hash text UNIQUE`, `expires_at`, `used_at null`,
`created_at`. **Creada en la `00008`.** La `00008` también agregó a **`devices`** la ventana de PIN fallidos
(`pin_failures_window_start`, `pin_failures_count`) y `paused_until` (20 fallidos en 15 min pausan el dispositivo).
**`login_attempts`** `[G]`: `email_hash text` PK (huella del correo normalizado), `failed_count int`, `locked_until`,
`last_failed_at`, `updated_at`. **Creada en la `00007`.**
**`invitations`** `[S]`: `email text` (≤ 254), `name text` (≤ 120), `roles text[]` (al menos uno, solo roles conocidos),
`can_take_orders bool`, `token_hash` UNIQUE, `invited_by → users`, `expires_at` (7 días), `accepted_at null`,
`accepted_by null → users`, `superseded_at null`, `created_at`. **Creada en la `00012`** con RLS por empresa. Está
pendiente mientras no tenga `accepted_at` ni `superseded_at` y no haya vencido; invitar otra vez al mismo correo en la
misma sucursal llena `superseded_at` de las pendientes anteriores (índice parcial por `lower(email)`). Por su token solo
se averigua la empresa, con `auth.invitation_company`; lo demás se lee y se escribe como `umami_app`, dentro de esa
empresa. Ciclo de vida en [Autenticación](autenticacion.md#el-ciclo-de-vida-de-una-invitación).
**`approvals`** `[S]`: `action text`, `subject_type text null`, `subject_id uuid null`, `amount_cents bigint null`,
`mode text CHECK (local|remote)`, `status text CHECK (pending|granted|denied|expired|used)`, `requested_by → users`,
`requested_session_id → sessions` (llave compuesta con la empresa), `decided_by null → users`, `reason text null` (≤ 200),
`token_hash null UNIQUE`, `token_expires_at null` (2 min), `expires_at null` (solo las remotas pendientes),
`decided_at null`, `used_at null`, `created_at`. **Creada en la `00009`** con RLS por empresa; hoy solo se escribe
el modo `local` (nace `granted`); el remoto llega en la 2.2.3 (P-066), y con él la columna para «reclamar» el token.
Transiciones en [Estados](estados.md#autorización).
**`realtime_tickets`** `[G]`: `token_hash text` PK, `session_id null → sessions` o `order_id null → orders` (el del cliente;
siempre uno de los dos), `created_at`, `expires_at` (30 s). **Creada en la `00019`.** Usar un boleto lo borra, y al emitir otro se
borran los vencidos: la tabla se queda casi vacía.
**`auth_events`** `[E]` (con `company_id` nulo cuando todavía no se sabe la empresa): `kind text CHECK (…)` (20 tipos desde la `00012`),
`user_id null`, `company_id null`, `email_hash null`, `ip inet`, `user_agent text`, `created_at`. **Creada en la
`00007`** con RLS solo para `umami_owner` (leerla desde la API llega con su pantalla); la `00008` agregó `device_id`
y los tipos `pin_*`, `device_paired`, `device_revoked` y `staff_created`, la `00009`, `approval_granted`, y la `00012`, `invitation_created` e `invitation_accepted` (20 tipos).
Se borra a los 12 meses (P-068).

Los nombres de columnas son el diseño; la migración de cada sesión puede ajustarlos y lo anota aquí. Las funciones del
esquema `auth` (16 en la `00007`, 30 desde la `00010` y 31 desde la `00012`, con `invitation_company`: `find_login`, `session_by_token`, `create_session`,
`device_by_token`, `set_pin`, `record_pin_failure`, `revoke_user_pin_sessions`…) están comentadas en sus migraciones y
se llaman desde `store/auth.go` y `store/devices.go`.

`companies` y `branches` también llevan `created_by → users` (nulo si lo creó la semilla o el sistema), desde la
migración `00003`.

**`branch_settings`** (una fila por sucursal; **creada en la `00014`**; sin fila valen los valores de fábrica):
`online_orders_paused bool`, `online_cutoff_time time null` (hasta esa hora del día anterior se puede pedir para un día;
nula = sin corte), `prep_minutes int = 30` (CU-010), `max_days_ahead int = 14`, `online_version int` (de aquí sale el
`ETag`), `updated_by` y, desde la `00018`, `whatsapp_phone text null` (con código de país; aparte de `branches.phone`, que puede
ser fijo). Llegan en la 1.5: `unattended_level1_minutes int = 5`, `unattended_level2_minutes int = 10`
(CU-027) y `duplicate_window_minutes int` (CU-034). Los umbrales de retraso viven en `stations`.

**`branch_payment_options`** (`00014`): `service_mode`, `method CHECK (cash|transfer)`, `timing CHECK
(prepay|on_receipt)`, `archived_at`. `PK (branch_id, service_mode, method, timing)`. Reemplaza al
`accepted_payment_methods text[]` del diseño original, que no decía en qué modalidad ni cuándo se paga; el efectivo
siempre es `on_receipt` (`CHECK`). La tarjeta llega en la 3.2.

**`branch_transfer_accounts`** (`00018`, ADR-0033): `bank_name text`, `holder_name text`, `clabe char(18)`, `archived_at`,
`created_by` y `archived_by`. Una vigente por sucursal (índice único parcial). Decide a dónde llega el dinero, así que la API
puede agregar y archivar, pero no cambiar una ya guardada. El dígito verificador lo revisa Go (`ordering.ValidCLABE`).

**`service_hours`** (`00014`): `weekday smallint` (0–6, 0 es domingo; **día de operación**), `service_mode`, `starts_at
time`, `ends_at time` (incluida; si es menor que `starts_at`, es del día siguiente del calendario), `slot_minutes int`
(cada cuánto se ofrece una hora) y `archived_at`. El diseño original tenía una fila por hora (`slot_time`); ver
ADR-0030. Guardar horarios nuevos archiva los anteriores. Que no se encimen lo revisa Go (`ordering.Settings.Validate`).

**`closed_days`** (`00014`): `day date`, `reason text null`, `archived_at` (se volvió a abrir), `created_by` (quién lo cerró
primero) y `updated_by` (quién hizo el último cambio, `00016`). `PK (branch_id, day)`.

## Catálogo (`catalog`)

El corazón del modelo. Ver [ADR-0022](../adr/0022-catalogo-opciones-y-reglas-de-precio.md).

**El menú es de la empresa** `[E]`; cada sucursal solo guarda sus **ajustes** `[S]`: qué productos vende, en qué
estación se preparan y si cambia el precio de alguna regla. Una empresa con una sola sucursal no crea ningún ajuste;
una cadena de diez edita el menú **una vez**.

```mermaid
erDiagram
    products ||--|{ variants : "se vende en"
    products ||--o{ option_groups : pregunta
    option_groups ||--|{ options : ofrece
    option_groups ||--o{ option_group_variants : "aplica a"
    variants ||--o{ option_group_variants : "tiene grupos"
    products ||--|{ price_rules : cuesta
    variants ||--o{ price_rules : "de una variante"
    price_rules ||--o{ price_rule_conditions : "solo si"
    option_groups ||--o{ price_rule_conditions : "mira el grupo"
    options ||--o{ price_rule_conditions : "incluye"
    categories ||--o{ products : agrupa
    branches ||--o{ branch_products : ajusta
    products ||--o{ branch_products : "vende o no"
    price_rules ||--o{ branch_price_overrides : "otro precio en"
    stations ||--o{ branch_products : "se prepara en"
    tax_profiles ||--o{ products : "tasa de"
    products {
        uuid id PK
        uuid category_id FK
        text station_kind "cold, hot o bar"
        uuid tax_profile_id FK
        text name
    }
    branch_products {
        uuid branch_id FK
        uuid product_id FK
        bool enabled
        uuid station_id FK
    }
    branch_price_overrides {
        uuid branch_id FK
        uuid rule_id FK
        bigint price_cents
    }
    variants {
        uuid id PK
        uuid product_id FK
        text name
        text unit "size, piece o unit"
    }
    option_groups {
        uuid id PK
        uuid product_id FK
        int min
        int max
        bool allow_repeats
        uuid default_option_id FK
    }
    options {
        uuid id PK
        uuid group_id FK
        text name
        bigint price_delta_cents
    }
    price_rules {
        uuid id PK
        uuid product_id FK
        uuid variant_id FK "nulo = cualquiera"
        bigint price_cents
    }
    price_rule_conditions {
        uuid rule_id FK
        uuid group_id FK
        text kind "includes, count o count_at_least"
        uuid option_id FK
        int n
    }
```

| Tabla | Alcance | Para qué |
|---|---|---|
| `categories` | [E] | Sección del menú (Ceviches, Micheladas, Refrescos) |
| `products` | [E] | Lo que se vende |
| `variants` | [E] | Presentación con nombre propio (½ litro, litro, kilo, pieza, tipo de michelada) |
| `option_groups` | [E] | Una pregunta al pedir (marisco, sabor, picor) con mínimo y máximo |
| `options` | [E] | Una respuesta posible de un grupo |
| `option_group_variants` | [E] | Variantes a las que aplica un grupo (si no hay filas, a todas) |
| `price_rules` | [E] | Cuánto cuesta una combinación |
| `price_rule_conditions` | [E] | Las condiciones que debe cumplir la combinación |
| `tax_profiles` | [E] | Perfil de impuesto de un producto: si es objeto de impuesto (`c_ObjetoImp`) |
| `tax_profile_lines` | [E] | Los impuestos que traslada un perfil (`c_Impuesto`, `c_TipoFactor`, `c_TasaOCuota`) |
| `menu_snapshots` | [E] | Versión guardada del menú completo y de los ajustes de cada sucursal |
| `branch_products` | [S] | Qué productos vende una sucursal y dónde se preparan |
| `branch_price_overrides` | [S] | Otro precio para una regla en una sucursal |
| `stations` | [S] | Dónde se prepara (frío, caliente, barra) |
| `availability_blocks` | [S] | Producto u opción agotado, por día |

**`categories`:** `name text`, `sort int`, `archived_at`.

**`products`:** `category_id → categories`, `name text`, `description text`, `station_kind text CHECK (cold|hot|bar)`
(a qué tipo de estación va), `tax_profile_id → tax_profiles`, `sort int`, `image_url text null`, `active bool`,
`archived_at`. Nombre único entre los productos no archivados de la empresa (índice parcial desde la `00011`: archivar
un producto libera su nombre; lo mismo vale para categorías, presentaciones, grupos, opciones y estaciones).

**`branch_products`:** `product_id → products`, `enabled bool = true` (una sucursal puede **no vender** un producto),
`station_id → stations null` (si es nulo, se usa la estación de la sucursal del tipo `station_kind`; si la sucursal
tiene dos estaciones frías, aquí se elige), `sort int null`. `PK (branch_id, product_id)`. Sin fila = vende el producto en
la estación por omisión. **`branch_price_overrides`:** `rule_id → price_rules`, `price_cents cents > 0`. `PK (branch_id,
rule_id)`, `archived_at` (quitar el ajuste regresa al precio de la empresa). Cambia **solo el importe** de una regla en
esa sucursal: sus condiciones son las mismas, así que sigue coincidiendo exactamente una regla.

**`variants`:** `product_id → products`, `name text`, `unit text CHECK (size|piece|unit)` (tamaño, pieza o unidad),
`sort int`, `archived_at`. Todo producto tiene **al menos una** variante: un extra («Coca Cola») tiene una sola
(`unit`) que el sistema elige por sí mismo.

**`option_groups`:** `product_id → products`, `name text`, `min int ≥ 0`, `max int ≥ min`, `default_option_id → options
null` (lo que ya viene elegido: «sin picante»), `allow_repeats bool = false` (si es `true`, la misma opción se puede
elegir varias veces: «3 tacos de pastor» en un combo), `sort int`. Los grupos pertenecen al **producto** (ADR-0022).

**`options`:** `group_id → option_groups`, `name text`, `price_delta_cents cents = 0` (recargo; El Machín no lo usa),
`sort int`, `archived_at`. **`option_group_variants`:** `(company_id, product_id, group_id) → option_groups`,
`(company_id, product_id, variant_id) → variants` (el grupo y la presentación tienen que ser del mismo producto),
`archived_at` (dejar de aplicar un grupo lo archiva; volver a aplicarlo lo reactiva), `PK (group_id, variant_id)`.

**`price_rules`:** `product_id → products`, `variant_id → variants null` (nulo = cualquier variante; tiene que ser del
mismo producto), `price_cents cents > 0` (con IVA incluido), `active bool`. **`price_rule_conditions`:** `(company_id,
product_id, rule_id) → price_rules`, `(company_id, product_id, group_id) → option_groups` (del mismo producto que la
regla), `kind text CHECK (includes|count|count_at_least)`, `option_id → options null` (solo `includes`; tiene que ser del
mismo grupo), `n int null` (solo `count` y `count_at_least`; un `CHECK` exige que cada tipo lleve solo lo suyo). Una regla
coincide cuando se cumplen **todas** sus condiciones; **exactamente una** regla activa coincide con cada combinación
completa (se valida al guardar el menú: `catalog.Validate`). **Las condiciones no se editan** (la API solo puede
insertarlas): para cambiar una regla se desactiva (`active = false`) y se crea otra, así un artículo ya pedido conserva la
regla con la que se calculó. El precio de una regla sí se puede cambiar en la misma fila.

**Llaves que impiden mezclar piezas** (sesión 1.1.3): además de la empresa, cada llave repite el producto o el grupo.
Una regla del ceviche no puede mirar el grupo «sabor» del aguachile, el picor por omisión de un grupo tiene que ser una
opción de ese grupo (`option_groups.default_option_id`, llave `(company_id, id, default_option_id) → options
(company_id, group_id, id)`) y una pantalla solo muestra estaciones de su misma sucursal.

**`stations`:** `name text`, `kind text CHECK (cold|hot|bar)`, `late_enabled bool = true`, `late_after_minutes int`
(de fábrica: frío 20, caliente 20, barra 10; D4), `sort int`. **`tax_profiles`:** `name text`,
`tax_object_code char(2) → tax_objects` (catálogo `c_ObjetoImp`: 01 no objeto, 02 sí objeto…), `included_in_price bool
= true`. Un producto tiene **un** perfil, y el perfil tiene **un renglón por impuesto que traslada** en
**`tax_profile_lines`** (sesión 1.1.3, a pedido de Benjamín): `tax_code → taxes` (`c_Impuesto`: 002 IVA, 003 IEPS),
`factor_type → tax_factor_types` (`c_TipoFactor`: Tasa, Cuota o Exento), `tax_rate_id → tax_rates` (el renglón de
`c_TasaOCuota`; la llave exige el mismo impuesto, el mismo factor y que permita el traslado) y `rate_micros bigint` (la
tasa o cuota en **millonésimas**: 0.160000 = 160000; el SAT usa seis decimales). Exento no lleva renglón ni valor.
`UNIQUE (profile_id, tax_code)`. La cerveza es un perfil con dos renglones, IEPS 26.5 % e IVA 16 %; `sort` dice el orden
de cálculo. `catalog.ValidateTaxProfile` revisa que el valor sea el fijo del renglón o esté dentro de su rango.

**Las retenciones no van en el perfil del producto**: dependen de quién recibe la factura (por ejemplo, una persona
moral) y del régimen de quien la emite, no de lo que se vendió. Se resuelven al facturar (sesión 3.1, P-057). El
desglose con varios impuestos (la base del IVA incluye el IEPS) también se confirma en la 3.1 con el PAC (P-041); hasta
entonces el cálculo del desglose usa un solo impuesto de tasa.

**`availability_blocks`:** `product_id → products null` y `option_id → options null` (**exactamente uno**:
`CHECK (num_nonnulls(product_id, option_id) = 1)`), `from_date date`, `to_date date null` (nulo = hasta que se reactive),
`reason text`, `archived_at`, `created_by`. *Cambio de la sesión 1.1.3:* el modelo tenía `target_type` y `target_id`,
pero `target_id` no podía tener llave foránea y una fila podría haber apuntado a un producto de otra empresa; con dos
columnas, cada una tiene su llave compuesta. **La disponibilidad se mide por día de
entrega**: un platillo «agotado por hoy» no bloquea un pedido programado para el viernes (resuelve H6). Las opciones
y combinaciones **sin precio** no se ofrecen por la regla de precio, no por un bloqueo.

**`device_stations`** `[S]` (sesión 1.1.3): `(company_id, branch_id, device_id) → devices`, `(company_id, branch_id,
station_id) → stations` (la pantalla y la estación son de la misma sucursal), `archived_at`, `PK (device_id,
station_id)`.

**`menu_snapshots`:** `version int`, `data jsonb` (el menú de la empresa **y** los ajustes de cada sucursal), `label
text`, `published_by`. La API solo inserta y lee: una versión guardada no cambia. `UNIQUE (company_id, version)`. Cada «Guardar» del administrador crea una versión que se puede consultar y restaurar
(CU-022). **Formato de `data` (diseñado en el contrato 0.6.0, sesión 1.3.1; implementado en la 1.3.2, migración `00011`):**
el campo `format` dice cómo se guardó. Cada cambio del menú (un producto, una sección, archivar, restaurar) toma el
candado del menú de la empresa (`pg_advisory_xact_lock`, P-059) y guarda una versión `umami.menu/1` con el menú
completo en la misma transacción; la semilla guarda su versión `seed` y enseguida una `umami.menu/1`. `umami.menu/1` es el documento de `MenuVersionData` (categorías, productos con sus
ids y solo sus reglas activas, y los ajustes de cada sucursal) y se puede restaurar; `seed` es el `catalog.json` que
guarda la semilla de la 1.1.4 (llaves de texto, sin ids de la base) y no se restaura. Restaurar no reescribe la
historia: crea una versión nueva.

## Clientes (`customers`)

| Tabla | Alcance | Para qué |
|---|---|---|
| `customers` | [E] | Quien pide; se identifica por su teléfono |
| `customer_addresses` | [E] | Domicilios de un cliente |
| `customer_tax_profiles` | [E] | Datos fiscales para facturar |

**`customers`:** `phone_key char(10)` (**los últimos 10 dígitos** del teléfono), `phone text`, `name text`, `nickname
text null` (el **alias** que usa el personal, CU-005; reemplaza los «grupos» de el-machin), `notes text`,
`archived_at`. `UNIQUE (company_id, phone_key)`. Los datos personales de clientes **nunca** van al repositorio.

**`customer_addresses`:** `customer_id → customers`, `label text`, `text text`, `lat/lng numeric`, `references text`.
Regla de duplicados (de el-machin): un domicilio es nuevo si el texto cambia o queda a más de 60 m de uno guardado.

**`customer_tax_profiles`:** `customer_id → customers`, `rfc text`, `legal_name text`, `postal_code text`,
`regime_code text`, `cfdi_use_code text`, `email text`. `UNIQUE (company_id, customer_id, rfc)`.

## Pedidos (`ordering`)

```mermaid
erDiagram
    orders ||--|{ order_items : contiene
    order_items ||--o{ order_item_options : "opciones elegidas"
    orders ||--o{ order_tables : "ocupa"
    dining_tables ||--o{ order_tables : "en"
    orders ||--|{ checks : "se cobra en"
    checks ||--o{ order_items : "por platillo"
    orders ||--o{ tickets : "se envia en"
    tickets ||--o{ order_items : agrupa
    checks ||--o{ payments : recibe
    shifts ||--o{ payments : "confirma"
    checks ||--o{ check_tax_lines : desglosa
    orders ||--o| deliveries : "se entrega en"
    deliveries ||--o{ courier_settlements : liquida
    customers ||--o{ orders : pide
    orders {
        uuid id PK
        text folio
        text channel
        text service_mode
        text status
        uuid customer_id FK
        uuid taken_by FK
        bigint total_cents
    }
    order_items {
        uuid id PK
        uuid order_id FK
        uuid check_id FK
        uuid ticket_id FK
        uuid product_id FK
        int quantity
        bigint unit_price_cents
        text status
        bool charged
    }
    checks {
        uuid id PK
        uuid order_id FK
        text status
        bigint due_cents
    }
    payments {
        uuid id PK
        uuid check_id FK
        uuid shift_id FK
        text method
        text status
        bigint amount_cents
        bigint tip_cents
    }
    tickets {
        uuid id PK
        uuid order_id FK
        uuid station_id FK
        text status
        timestamptz sent_at
    }
```

| Tabla | Alcance | Para qué |
|---|---|---|
| `areas` | [S] | Parte del local (terraza, salón) |
| `dining_tables` | [S] | Mesa física |
| `orders` | [S] | Un servicio completo |
| `order_tables` | [S] | Las mesas de una orden (se pueden unir varias) |
| `order_items` | [S] | **Un artículo**, con id propio |
| `order_item_options` | [S] | Las opciones elegidas de un artículo |
| `order_item_taxes` | [S] | Los impuestos de un artículo, copiados al pedir |
| `folio_counters` | [S] | Contador de folios por sucursal y día |

**`areas`:** `name text`, `sort int`. **`dining_tables`:** `area_id → areas`, `number text`, `seats int`, `archived_at`.
`UNIQUE (branch_id, number)`.

**`orders`** (**creada en la `00015`** con lo que usa un pedido de la web; las columnas marcadas con † llegan con su
sesión: clientes en la 1.5.4, sala en la 2.2, plataformas en la 3.3; lo de atender el pedido llegó en la `00020`):

| Campo | Tipo | Notas |
|---|---|---|
| `folio` | `text` | `MACH-20261127-003`. `UNIQUE (branch_id, folio)` |
| `business_date` | `date` | Día de operación en que se recibió (y el del folio) |
| `delivery_date` | `date` | Día de operación en que se entrega: con su menú y lo agotado de ese día se revisó |
| `channel` | `text CHECK (floor\|counter\|web\|whatsapp\|phone\|rappi\|uber_eats\|didi_food)` | De dónde vino |
| `service_mode` | `text CHECK (dine_in\|pickup\|delivery)` | Modalidad |
| `status` | `text CHECK (received\|open\|closed\|rejected\|cancelled)` | [Orden](estados.md#orden) |
| `payment_method`, `payment_timing` | `text CHECK (cash\|transfer)`, `text CHECK (prepay\|on_receipt)` | Cómo y cuándo paga; por adelantado retiene la orden. Cambia a efectivo si su transferencia no llegó (CU-031). No es un pago (`payments`) |
| `customer_name`, `customer_phone`, `customer_phone_key` | `text`, `text`, `char(10)` | Quién pide, como lo escribió, y los últimos 10 dígitos. Obligatorios en la web |
| `notes` | `text null` | Nota para todo el pedido (hasta 200) |
| `menu_version` | `int` | Versión del menú con la que se cotizó |
| `customer_id` † | `uuid null → customers` | Nulo en sala y mostrador sin nombre |
| `counter_name` † | `text null` | Nombre o turno del mostrador («Juan», «#14») |
| `guests` † | `int null` | Comensales |
| `taken_by` | `uuid null → users` | **Quién atendió** (CU-004); nulo hasta que alguien confirma un pedido de la web |
| `confirmed_at` | `timestamptz null` | Cuando pasó de `received` a `open` |
| `released_at` | `timestamptz null` | Cuando salió de la retención por pago (`order.released`) |
| `scheduled_for` | `timestamptz null` | Pedido programado |
| `promised_from`, `promised_to` | `timestamptz null` | Hora estimada («entre 14:00 y 14:10»): las dos o ninguna |
| `bill_requested_at` † | `timestamptz null` | «Pidió la cuenta» |
| `items_total_cents` | `cents` | Consumo: suma de artículos cobrables |
| `delivery_fee_cents` | `cents null` | Envío (no entra a la cuenta, CU-018); 0 si no es a domicilio y nulo mientras esté por confirmar |
| `total_cents` | `cents` | Consumo + envío, si ya se conoce: lo que ve el cliente |
| `currency` | `char(3)` | `MXN` |
| `closed_at` | `timestamptz null` | Cuando quedó entregada y pagada |
| `ended_at`, `ended_by`, `reason` | `timestamptz null`, `uuid null → users`, `text null` | Cuándo, quién y por qué se rechazó o se canceló; los tres o ninguno. El cliente ve el motivo. Quién lo autorizó está en `audit_log` |
| `idempotency_key`, `request_hash` | `text null` | `UNIQUE (branch_id, idempotency_key)` (CU-034) y la huella de la petición: la misma llave con otro contenido es un error |
| `tracking_token_hash` | `char(64) null` | Huella del enlace de seguimiento, única en todo Umami (`00018`, ADR-0033). El enlace lo genera el celular y no se guarda |
| `source_ref` † | `text null` | Id de origen en una plataforma (Rappi…): ver `external_orders` |
| `version` | `int` | Control de concurrencia, y la `revision` que ve el cliente en su seguimiento |

**`order_tables`:** `order_id`, `table_id → dining_tables`, `PK (order_id, table_id)`. Una mesa solo puede estar en
**una** orden abierta (índice único parcial sobre `status = 'open'`, CU-007).

**`order_items`** (**creada en la `00015`**; las columnas marcadas con † llegan en la fase 2) — corrige la llave primaria del esquema anterior (`sucursal, orden, cuenta, producto`, que impedía
pedir dos aguachiles distintos):

| Campo | Tipo | Notas |
|---|---|---|
| `id` | `uuid` | Propio. **Dos aguachiles con distinto picor son dos filas** |
| `order_id` | `uuid → orders` | |
| `seq` | `int` | Número de renglón. `UNIQUE (order_id, seq)` |
| `check_id` † | `uuid null → checks` | A qué cuenta pertenece (solo si se dividió por platillo) |
| `ticket_id` † | `uuid null → tickets` | Comanda que lo lleva; nulo mientras `draft` |
| `product_id`, `variant_id` | `uuid → products, variants` | Referencias; el texto es la instantánea |
| `product_name`, `variant_name` | `text` | Instantánea |
| `quantity` | `int` de 1 a 999 | El tope es `MAX_QUANTITY` de los casos de precio y `catalog.MaxQuantity` (sesión 1.1.3): con él, el total nunca se sale de los enteros |
| `unit_price_cents` | `cents` | Congelado, **ya con los recargos de opciones** |
| `price_rule_id` | `uuid → price_rules` | Con qué regla se calculó (para auditar) |
| `line_total_cents` | `cents` | `unit_price_cents × quantity` |
| `tax_object_code`, `tax_included` | `char(2) → tax_objects`, `bool` | Datos fiscales del perfil del producto al pedir; sus impuestos, en `order_item_taxes` |
| `notes` | `text null` | Texto libre (lo que no tiene opción: «sin cebolla») |
| `course` † | `text CHECK (starter\|main\|other)` | El tiempo («entradas», «fuertes») |
| `status` | `text CHECK (draft\|pending\|preparing\|ready\|delivered\|cancelled)` | [Artículo](estados.md#artículo-de-la-orden) |
| `station_id` † | `uuid → stations` | A dónde va (instantánea del ruteo) |
| `charged` † | `bool = true` | En `cancelled`: `true` = se sigue cobrando (A9); `false` = no |
| `is_addition` † | `bool` | Enviado a una comanda ya abierta («Agregado») |
| `sent_at`, `started_at`, `ready_at`, `delivered_at` | `timestamptz null` | Los relojes de cocina (`00020`) |
| `cancel_reason` † | `text null` | |
| `cancelled_by`, `authorized_by` † | `uuid null → users` | |
| `version` | `int` | |

**`order_item_options`** (`00015`): `order_item_id → order_items`, `group_id`, `option_id` (referencias), `seq`,
`group_name`, `option_name` (instantánea), `quantity int` y `price_delta_cents cents`. `PK (order_item_id, group_id,
option_id)`. Guarda también la opción por omisión que se puso sola. `quantity` no estaba en el diseño original: sin ella,
un combo con dos tacos de pastor no cabía en la llave.

**`order_item_taxes`** (`00015`): `order_item_id`, `tax_code → taxes`, `factor_type`, `rate_micros null` (nula si es
Exento), `seq`. `PK (order_item_id, tax_code)`. Los impuestos que tenía el perfil del producto al pedir: si la tasa
cambia, la venta se factura con la suya (3.1). La API solo puede agregarlos, no modificarlos.

**Cambiar una
opción** (CU-028) cambia estas filas y el precio, y la versión anterior queda en `audit_log` (`item.changed`).

**`folio_counters`** (`00015`): `business_date date`, `kind text` (`order`; `ticket` llega en la 2.3), `last_value int`. `PK (branch_id,
business_date, kind)`. Se incrementa con `UPDATE … RETURNING` dentro de la transacción que crea la orden.

## Cocina (`kitchen`)

| Tabla | Alcance | Para qué |
|---|---|---|
| `tickets` | [S] | Comanda: artículos enviados juntos a **una** estación |

**`tickets`:** `order_id → orders`, `station_id → stations`, `number int` (número de comanda del día, `UNIQUE (branch_id,
business_date, number)`), `business_date date`, `status text CHECK (scheduled|pending|preparing|ready|completed|
cancelled)` ([Comanda](estados.md#comanda): se **deriva** de sus artículos, pero se guarda para consultarla y para
publicar su evento), `scheduled_for timestamptz null` (hora a la que pasa a `pending`, CU-010), `sent_at timestamptz`
(**el reloj de la comanda empieza aquí**, en 0), `addition bool`, `late_notified_at timestamptz null` (el evento
`ticket.late` se publica una sola vez), `version`. Los artículos se unen por `order_items.ticket_id`.

## Cobro (`billing`)

| Tabla | Alcance | Para qué |
|---|---|---|
| `cash_registers` | [S] | Una caja |
| `shifts` | [S] | Turno de una caja |
| `cash_movements` | [S] | Entradas y salidas de efectivo |
| `cash_counts` | [S] | Cortes parciales (X) y final (Z) |
| `checks` | [S] | Cuenta: lo que paga una persona o grupo |
| `payments` | [S] | Un cobro (o una devolución) |
| `check_tax_lines` | [S] | Desglose de impuestos de una cuenta cobrada |

**`cash_registers`:** `name text`, `archived_at`.

**`shifts`:** `register_id → cash_registers`, `status text CHECK (open|closed)`, `opened_by → users`, `opened_at`,
`opening_float_cents cents`, `closed_by → users null`, `closed_at null`, `closed_with_difference bool`, `version`.
Un solo turno `open` por caja: índice único parcial.

**`cash_movements`:** `shift_id → shifts`, `kind text CHECK (in|out)`, `reason text CHECK (supplier|courier_fee|
withdrawal|other)`, `amount_cents cents > 0`, `currency`, `note text`, `evidence_url text null`, `order_id uuid null`
(el envío al repartidor, CU-015), `authorized_by → users null`. No se edita ni se borra.

**`cash_counts`:** `shift_id → shifts`, `kind text CHECK (partial|final)`, `counted_cents cents`, `expected_cents
cents`, `difference_cents cents` (con signo), `explanation text null`, `authorized_by → users null`, `counted_by`,
`counted_at`. El esperado se calcula con la fórmula de [Estados y transiciones](estados.md#turno).

**`checks`:** `order_id → orders`, `seq int` (`UNIQUE (order_id, seq)`), `label text null` («Cuenta 2»), `split_kind
text CHECK (single|by_item|equal|custom)`, `due_cents cents` (lo que debe cobrar: solo consumo), `status text CHECK
(open|paid|void)`, `paid_at null`, `version`. Los artículos de una cuenta `by_item` se unen por
`order_items.check_id`; en `equal` y `custom`, `due_cents` se fija al dividir (el sobrante de centavos va a la primera
cuenta, CU-014). **Si se agrega un artículo a una orden dividida:** si **ninguna** cuenta tiene pagos confirmados, las
partes se **recalculan** en la misma transacción (`equal` se vuelve a repartir; `by_item` asigna el artículo a una
cuenta o a una nueva; `custom` pide ajustar los montos y la orden no se puede cobrar hasta que sumen); si alguna **ya
tiene pagos**, el artículo va a una cuenta nueva (C1) con su propio `due_cents`. Así la invariante 2 se cumple siempre.

**`payments`** (**creada en la `00020`** con lo que usa un pedido de la web; las columnas marcadas con † llegan con el turno, en la 2.1, y
con las cuentas, en la 2.4):

| Campo | Tipo | Notas |
|---|---|---|
| `check_id` † | `uuid → checks` | |
| `order_id` | `uuid → orders` | Para el corte y los reportes |
| `shift_id` † | `uuid null → shifts` | Turno en el que se **confirmó** (D3) |
| `kind` | `text CHECK (sale\|refund)` | Devolución (P6). **`amount_cents` siempre es positivo y `kind` decide el signo**: en el corte, una `refund` confirmada resta; en el desglose de impuestos nunca entra |
| `method` | `text CHECK (cash\|transfer)` | `card` y `online`, en la 3.2 |
| `payment_form_code` † | `text → payment_forms` | Catálogo `c_FormaPago` del SAT (`01` efectivo, `03` transferencia) |
| `status` | `text CHECK (pending\|confirmed\|cancelled)` | [Pago](estados.md#pago); `voided` (P5), en la 2.4 |
| `currency` | `char(3) → currencies` | La de la orden |
| `amount_cents` | `cents` | Lo que se **aplica a la cuenta** (consumo) |
| `delivery_fee_cents` | `cents = 0` | Parte del pago que es envío «por pagar al repartidor» (CU-018) |
| `tip_cents` † | `cents = 0` | Propina: aparte, sin IVA |
| `received_cents`, `change_cents` † | `cents null` | Efectivo recibido y cambio |
| `received_from` | `text CHECK (customer\|courier)` | Quién entregó el dinero; en una devolución, a quién se le regresa |
| `reference` † | `text null` | Referencia bancaria |
| `confirmed_by`, `confirmed_at` | `uuid null → users`, `timestamptz null` | Quién recibió el efectivo, vio la transferencia o devolvió el dinero. Van juntos y solo en `confirmed` |
| `last_checked_by`, `last_checked_at` | `uuid null → users`, `timestamptz null` | «Aún no llega»: quién revisó el banco por última vez, y cuándo (CU-031) |
| `voided_by`, `voided_at`, `void_reason` † | | P5 |

No tiene `version`: todo cambio de un pago pasa por el candado de su orden y sube la de ella. Quién autorizó una devolución está en
`audit_log`, y la llave de idempotencia, en `idempotency_keys`.

Una transferencia de consumo + envío es **un** pago con `amount_cents` y `delivery_fee_cents` separados: la parte del
envío no cuenta para la cuenta y queda como «por pagar al repartidor» hasta que sale la salida de caja
(`cash_movements.reason = courier_fee`).

**`check_tax_lines`:** `check_id → checks`, `tax_profile_id → tax_profiles`, `rate_bps int` (*se ajusta en la 3.1 a un
renglón por impuesto, en millonésimas, como `tax_profile_lines`*), `gross_cents cents`,
`base_cents cents`, `tax_cents cents`. Se escribe cuando la cuenta pasa a `paid`: agrupa las líneas **cobrables** por
perfil de impuesto y desglosa el total del grupo (no cada unidad) con la regla del ADR-0022. `base + tax = gross`
siempre. La propina y el envío no entran.

## Reparto (`delivery`)

| Tabla | Alcance | Para qué |
|---|---|---|
| `delivery_settings` | [S] | Factor de calles, distancia máxima y tarifa de lluvia |
| `delivery_rate_tables` | [S] | Tarifario normal y de lluvia |
| `delivery_rate_bands` | [S] | Renglones del tarifario |
| `couriers` | [S] | Repartidor o proveedor externo |
| `deliveries` | [S] | La entrega de una orden a domicilio |
| `delivery_attempts` | [S] | Cada viaje del repartidor para esa entrega |
| `courier_settlements` | [S] | Quién le paga qué a quién |

**`delivery_settings`** (**creada en la `00017`**; una fila por sucursal): `street_factor_permille int = 1300` (1.3, sin
decimales), `max_km int null` (distancia máxima; nula = sin límite), `rain_minutes int = 120` (cuánto dura encendida la
lluvia si nadie la apaga; de 15 a 720), `rain_until timestamptz null` (encendida mientras `now() < rain_until`; nula =
apagada), `rain_changed_at` y `rain_changed_by` (quién la movió por última vez), `version`. La encienden o apagan el cajero o
el administrador (CU-017). El **punto de partida** es la ubicación de la sucursal (`branches.lat/lng`), no una columna de aquí.

**`delivery_rate_tables`** (`00017`): `kind text CHECK (normal|rain)`, `extra_km_cents cents` (cada kilómetro después del
último renglón), `archived_at`. Guardar un tarifario archiva las tablas anteriores y crea otras; hay una vigente por tipo
(índice único parcial sobre `archived_at IS NULL`). **`delivery_rate_bands`** (`00017`): `table_id`, `up_to_km int`,
`price_cents cents`. `PK (table_id, up_to_km)`; no se modifican. Los kilómetros cobrados son enteros y al menos uno: a partir
de medio kilómetro se cobra el siguiente (5.4 → 5, 5.5 → 6). Los valores de El Machín están en CU-017.

**`couriers`:** `name text`, `phone text`, `provider text` (el proveedor externo; después, `own`), `archived_at`.

**`deliveries`** (**creada en la `00015`**; el punto y el cálculo del envío, en la `00017`; las columnas marcadas con † llegan con
su sesión): `order_id → orders` (**una** por orden, `UNIQUE (order_id)`), `status text CHECK (pending|requested|out|
delivered|failed|cancelled)`, `courier_id → couriers null` † (el del intento actual), `address_text text`,
`address_references text` (señas; instantánea del domicilio), `address_lat/lng numeric(9,6) null` (el punto que marcó el
cliente), `customer_address_id → customer_addresses null` †, `distance_m int null` (metros por calle), `charged_km int null`,
`rate_kind text null CHECK (normal|rain)`, `attempts int` (cuántas veces se ha pedido repartidor), `requested_at`,
`out_at`, `delivered_at` y `failure_reason` (nulos; `00020`). Tampoco lleva `version`: la cubre la de su orden. Los tres datos del cálculo van juntos y son nulos
si el envío quedó por confirmar. **Lo que se le cobra al cliente** por el envío está en `orders.delivery_fee_cents`.

**`delivery_attempts`** (3.4; hasta entonces solo se cuentan en `deliveries.attempts`): `delivery_id → deliveries`, `attempt int` (`UNIQUE (delivery_id, attempt)`), `courier_id →
couriers`, `fee_cents cents` (**lo que cobra el repartidor por ese viaje**), `paid_by text CHECK (customer|business)`
(quién absorbe el costo de ese viaje: el primero lo paga el cliente con su envío; un reintento lo acuerda quien atiende,
CU-039), `status text CHECK (requested|out|delivered|failed)`, `requested_at`, `out_at`, `ended_at` (todos `null`),
`failure_reason text null`. Un reintento (E7) vuelve la entrega a `requested` y **agrega una fila**: así cada viaje deja
su costo y el corte y la liquidación del repartidor cuadran.

**`courier_settlements`:** `delivery_id → deliveries`, `attempt_id → delivery_attempts null`, `kind text CHECK (courier_pays_order|business_pays_fee)`,
`amount_cents cents`, `payment_id → payments null` (el efectivo recibido) o `cash_movement_id → cash_movements null`
(el envío pagado), `status text CHECK (pending|settled)`. Es lo que muestra el corte (CU-016, CU-018).

## Canales (`channels`)

| Tabla | Alcance | Para qué |
|---|---|---|
| `channel_accounts` | [S] | La cuenta de un canal externo (WhatsApp, Rappi…) |
| `external_orders` | [S] | Lo que llegó de afuera, procesado una sola vez |
| `notices` | [S] | Mensajes preparados para el cliente |

**`channel_accounts`:** `channel text`, `external_account_id text`, `secret_ref text` (**nombre** del secreto en el
gestor de secretos, nunca el secreto), `active bool`. **`external_orders`:** `channel text`, `external_id text`,
`payload jsonb`, `order_id → orders null`, `received_at`, `processed_at null`. `UNIQUE (company_id, channel,
external_id)`: un webhook repetido no crea otra orden (ADR-0013).

**`notices`** (avisos al cliente, CU-003, CU-030): `order_id → orders`, `kind text CHECK (transfer_waiting|confirmed|
preparing|ready|on_the_way|delayed|rejected|cancelled)`, `via text CHECK (whatsapp_link|whatsapp_api|none)`, `text
text`, `status text CHECK (prepared|sent|skipped)`, `prepared_at`, `sent_at null`, `sent_by → users null`. Alimenta la
condición «Avisar al cliente».

## Inventario (`inventory`) — resumen

Se completa en la sesión 2.6.1; aquí solo lo que condiciona lo demás.

`units` [E] (`kg`, `l`, `piece`), `suppliers` [E], `ingredients` [S] (`name`, `unit_id`, `stock numeric(14,3)`,
`min_stock numeric(14,3)`), `recipe_lines` [S] (`ingredient_id`, `quantity numeric(14,3)`, y **a qué cuelga**: `product_id`,
`variant_id` u `option_id`, para que «con camarón» descuente camarón), `stock_movements` [S] (`ingredient_id`,
`kind CHECK (purchase|sale|waste|count_adjustment)`, `quantity numeric(14,3)`, `cost_cents cents`, `order_item_id null`),
`stock_counts` [S]. El descuento al vender corre en segundo plano (River, ADR-0006), nunca en la transacción del cobro.

## Facturación (`invoicing`) — resumen

Se completa en la sesión 3.1.1, después de elegir PAC (ADR de la 3.1).

`invoices` [S] (`check_id`, `customer_tax_profile_id`, `source CHECK (self|cashier|global)`, `status CHECK
(draft|stamped|cancelled|failed)`, `cfdi_uuid`, `series`, `folio`, `subtotal_cents`, `tax_cents`, `total_cents`,
`issued_at`, `xml_ref`, `pdf_ref`), `invoice_lines` [S] (una por perfil de impuesto, de `check_tax_lines`),
`global_invoices` [S] (`period_from`, `period_to`, `status`) y `global_invoice_checks` [S]. Una cuenta se factura una
sola vez: `UNIQUE (check_id)` en `invoices` donde no está cancelada. Catálogos del SAT **[G]** (convención 12): `currencies`, `payment_forms`, `payment_methods`, `tax_regimes`,
`cfdi_uses`, `product_service_keys` y `unit_keys`.

## Eventos, auditoría e idempotencia

**`domain_events`** [E]: lo que las pantallas tienen que saber. **Creada en la `00019`** (sesión 1.5.1,
[ADR-0034](../adr/0034-tiempo-real-eventos-y-reconexion.md)).

| Campo | Notas |
|---|---|
| `company_id`, `seq bigint` | PK. El número del evento en su empresa: seguido, sin huecos y en el orden en que se confirmaron los cambios |
| `id uuid UNIQUE` | Para reconocer un evento recibido dos veces |
| `branch_id uuid null` | Nulo si es de toda la empresa, como el menú |
| `type text` | `order.received`, `item.ready`…, los de [Estados y transiciones](estados.md). Empieza con su `aggregate_type` |
| `aggregate_type text`, `aggregate_id uuid` | Qué cambió: `order`, `item`, `ticket`, `check`, `payment`, `delivery`, `shift` o `approval` |
| `version smallint` | La del formato de `data` |
| `actor_id uuid null → users` | Quién lo hizo; nulo si fue el cliente o el sistema |
| `data jsonb` | Los ids y lo que cambió, no el objeto completo, y nunca datos personales del cliente |
| `occurred_at` | |

Se escribe **en la misma transacción** que el cambio, con `store.InCompanyEmitting`. La API puede agregar y leer, no cambiar ni
borrar. El reparto a las pantallas lo hace el WebSocket; `NOTIFY` manda solo la empresa y el número. Se conservan todos hasta que
exista su limpieza (River, 2.6.2).

**`event_counters`** [E]: `company_id` PK, `last_seq bigint`, `updated_at`. **Creada en la `00019`.** El último número de cada empresa. Su
fila queda con candado hasta que la transacción termina: eso pone en orden los cambios que se confirman a la vez.

**`audit_log`** [E] (también con `branch_id` nulo para acciones de empresa: un cambio de precio del menú, CU-022) — la bitácora que **no se limpia ni se edita**. **Creada en la `00020`** (sesión 1.5.2,
[ADR-0035](../adr/0035-estados-del-pedido-pagos-y-bitacora.md)); hoy la escriben las acciones de los pedidos:

| Campo | Notas |
|---|---|
| `actor_id`, `device_id` | Quién y desde dónde |
| `action text` | `item.cancelled`, `payment.voided`, `check.reopened`, `order.cancelled`, `cash_movement.out`, `shift.closed_with_difference`, `item.changed`… |
| `entity_type`, `entity_id` | Sobre qué |
| `before jsonb`, `after jsonb` | Solo lo que cambió, antes y después (estado, precio, importe). Sin datos personales del cliente: no se pueden borrar |
| `reason text null` | El motivo que escribió quien lo hizo |
| `approval_id uuid null`, `authorized_by uuid null` | La autorización que se usó y quién la dio con su PIN (CU-024); las dos o ninguna |
| `occurred_at timestamptz`, `request_id text` | |

El rol de la API (`umami_app`) tiene **solo `INSERT` y `SELECT`** sobre `audit_log`: ni `UPDATE` ni `DELETE`.

**`idempotency_keys`** [E] (implementada en la 1.3.2, migración `00011`; ADR-0013): `company_id`, `user_id` (la llave
es de una persona: la de otra no choca), `key text`, `method`, `path`, `request_hash` (SHA-256 del método, la ruta y el
cuerpo), `status` (`in_progress`, `completed` o `failed`), `response_status`, `response_headers jsonb` (`Content-Type`,
`ETag`), `response_body bytea`, `created_at` y `completed_at`. `PK (company_id, user_id, key)`, RLS por empresa. Si la
misma llave llega con otra huella, es un error (`422 IDEMPOTENCY_KEY_REUSED`), no una repetición. La API nunca borra:
una llave fallida (403 o 5xx), caducada (24 horas) o abandonada en curso (60 segundos) se vuelve a tomar con
`INSERT … ON CONFLICT DO UPDATE`; borrar las viejas queda para el trabajo diario de River (P-068).

## Estados como columnas

| Entidad | Tabla y columna | Valores |
|---|---|---|
| Orden | `orders.status` | `received`, `open`, `closed`, `rejected`, `cancelled` |
| Artículo | `order_items.status` | `draft`, `pending`, `preparing`, `ready`, `delivered`, `cancelled` |
| Comanda | `tickets.status` | `scheduled`, `pending`, `preparing`, `ready`, `completed`, `cancelled` |
| Cuenta | `checks.status` | `open`, `paid`, `void` |
| Pago | `payments.status` | `pending`, `confirmed`, `cancelled`, `voided` |
| Entrega | `deliveries.status` | `pending`, `requested`, `out`, `delivered`, `failed`, `cancelled` |
| Turno | `shifts.status` | `open`, `closed` |
| Autorización | `approvals.status` | `pending`, `granted`, `denied`, `expired`, `used` |

Las **condiciones** (retrasada, sin atender, por cobrar, pagada a medias…) **no son columnas**: se calculan (con una
excepción: `tickets.late_notified_at`, para publicar el evento una sola vez).

## Invariantes (cada una será una prueba)

1. `orders.total_cents = items_total_cents + delivery_fee_cents`, y `items_total_cents` es la suma de `line_total_cents`
   de los artículos no cancelados **más** los cancelados con `charged = true`.
2. La suma de `checks.due_cents` es `orders.items_total_cents` (también después de agregar o cancelar un artículo,
   porque se recalcula en la misma transacción); una cuenta `paid` tiene pagos `confirmed` por al
   menos su `due_cents`.
3. Para cada cuenta `paid`, `Σ base_cents + Σ tax_cents = Σ gross_cents` en `check_tax_lines`.
4. Una mesa está en una sola orden `open`; un turno `open` por caja; una factura por cuenta.
5. Una fila de una empresa **no puede** referenciar una de otra (llaves compuestas con `company_id`).
6. El dinero de un turno es `Σ ventas confirmadas − Σ devoluciones confirmadas` (nunca se suman todos los pagos sin mirar
   `kind`).
7. `unit_price_cents` de un artículo es el que da el servidor con la regla `price_rule_id` y las opciones guardadas.

## Cómo se representa el menú de El Machín

Todo el menú cabe **sin ningún campo de «marisco»**: «marisco» es un grupo de opciones como cualquier otro. Lo comprueba
`contracts/examples/pricing/verify.mjs`, que convierte `menu-default.json` con `build-catalog.mjs` y recorre **150
combinaciones** (138 de la matriz original, las 3 micheladas y los 9 extras): lo que tenía precio da ese precio en
centavos y lo que no, «no se ofrece». Las **119 celdas de precio** de las 45 filas de la matriz se convierten en **65 reglas** (77 con las
micheladas y los extras), porque el sabor no cambia el precio y se junta en una sola regla. Los 5 ejemplos siguientes son reales (los importes salen del
menú; las llaves, del catálogo generado en `contracts/examples/pricing/el-machin/catalog.json`).

### 1. Ceviche de pescado, litro: $230.00

Producto `ceviche`. Variantes: `half_liter`, `liter`, `kilo` (`unit = size`). Grupo `seafood` (mín. 1, máx. 4, opciones
`pescado`, `camaron_cocido_en_limon`, `camaron_cocido_en_agua`, `pulpo`) y grupo `heat` (mín. 1, máx. 1, por omisión
`sin`). Regla:

| `price_rules` | |
|---|---|
| producto / variante | `ceviche` / `liter` |
| precio | `23000` |
| condiciones | `seafood` **incluye** `pescado` · `seafood` **cuenta** `1` |

El cliente elige «litro» y «pescado»; el picor ya viene en «sin picante». Una sola regla coincide: $230.00.

### 2. «Mixto»: dos o más mariscos, $320.00 el litro

No hay una opción «Mixto». Es **otra regla** del mismo producto y variante:

| `price_rules` | |
|---|---|
| producto / variante | `ceviche` / `liter` |
| precio | `32000` |
| condiciones | `seafood` **cuenta al menos** `2` |

Con pescado y pulpo, o con tres o con los cuatro mariscos, esa regla es la única que coincide (las reglas de «un solo
marisco» exigen `cuenta 1`): $320.00 siempre. Casos: `liter-mixed-two`, `liter-mixed-three`, `liter-mixed-four`.

### 2b. «Solo se ofrece lo que tiene precio»: aguachile mariposa con pulpo

El aguachile mariposa tiene **opción** `pulpo` (se puede combinar) pero **no tiene una regla** de pulpo solo. No hay
columna «solo combinado» ni bandera: la combinación sencillamente no tiene regla.

- Pulpo solo → ninguna regla coincide → **`NOT_OFFERED`** (la pantalla desactiva esa opción, caso
  `mariposa-octopus-alone-not-offered`).
- Pescado + pulpo → la regla `seafood ≥ 2` → **$320.00** el litro (caso `mariposa-fish-and-octopus-mixed`).
- Ceviche, aguachile en botana, tahitiana y tostiaguachile **sí** tienen pulpo solo (Benjamín decidió el 28 nov 2026
  que se puede pedir solo; la app provisional no lo permitía).

### 3. Tostiaguachile por pieza: tres piezas con tostitos

Producto `tostiaguachile`, una variante `piece` (`unit = piece`). Grupos: `seafood`, `flavor` (rojo, verde, negro),
`chips_flavor` (verde, morado) y `heat`. Regla de pescado: `120.00` por pieza. El artículo resultante
(`order_items` y sus opciones):

| `order_items` | |
|---|---|
| `product_name` / `variant_name` | Tostiaguachile / Pieza |
| `quantity` | `3` |
| `unit_price_cents` | `12000` |
| `line_total_cents` | `36000` |
| `price_rule_id` | la regla `tostiaguachile/piece/seafood=pescado/seafood#1` |
| `status` | `draft` → `pending` al enviar |

| `order_item_options` | `group_name` | `option_name` |
|---|---|---|
| | Marisco | Pescado |
| | Sabor | Rojo |
| | Sabor de tostitos | Morado |
| | Picor | Nivel 3 |

Si pide otro tostiaguachile con picor distinto en la **misma orden**, es **otra fila** con su propio `id` (lo que el
esquema anterior no permitía). Caso `tostiaguachile-three-pieces`.

### 4. Michelada con camarón: la variante lleva el precio y un grupo aplica solo a ella

Producto `micheladas`, tres variantes (el **tipo**): `sencilla` $75.00, `con_camaron` $185.00 y `con_camaron_y_pulpo`
$225.00. Grupos: `beer` (Victoria, Corona, Pacífico), `mix` (Chelada, Cielo Rojo, Salsas Negras) y `shrimp` (camarón en
limón o en agua) que **solo aplica** a las dos últimas variantes (`option_group_variants`). Reglas: una por variante, **sin
condiciones** (la cerveza y el preparado no cambian el precio).

- `con_camaron` sin elegir camarón → `MISSING_REQUIRED_OPTION` (`shrimp`).
- `sencilla` con camarón elegido → `OPTION_NOT_APPLICABLE`.
- Casos `with-shrimp`, `with-shrimp-missing-shrimp`, `plain-with-shrimp-not-applicable`.

### 5. Un extra de $2.50 y su desglose

«Plato desechable»: producto simple, variante `unit`, una regla de `250` centavos. Diez platos: `unit_price_cents = 250`,
`line_total_cents = 2500`. Al cobrar, el IVA se desglosa **sobre el total del grupo de impuesto de la cuenta**, no
por unidad (regla del [ADR-0022](../adr/0022-catalogo-opciones-y-reglas-de-precio.md)): para $2.50, base $2.16 e IVA
$0.34, y para $75.00, base $64.66 e IVA $10.34 (caso `tax-breakdown.json`).

### Lo que el modelo todavía no cubre

- **Descuentos** autorizados (CU-024 los menciona; sin caso todavía): se diseñan con su caso (P-039).
- **Más de un impuesto** por producto (IEPS de la cerveza): P-041 en la sesión 3.1.
- **Opciones compartidas entre productos** (la lista de mariscos o de picor está repetida por producto): se evita
  en v1 para no complicar el editor; una opción «copiar grupo de otro producto» lo resuelve sin cambiar el modelo
  (ADR-0022).
- **Pedidos de plataformas** (Rappi, Uber Eats, DiDi): la tabla `external_orders` está lista; sus campos reales
  se ven en la fase 3.
- **Precios por horario** (happy hour, menú de desayuno): no hay una condición de hora en las reglas de precio.
  Se puede agregar como un tipo más de condición sin cambiar el resto (P-044).
- **Combos que escogen productos reales** (un combo de «cualquier taco + cualquier bebida» que descuente el inventario
  de cada producto elegido): hoy un combo es un producto cuyas opciones son texto con recargo; no apunta a otro
  producto (P-044).
- **Propina sugerida y tarjeta con terminal:** la propina es libre (El Machín); la tarjeta se decide en la 3.2.

## Más de un negocio

El modelo se probó con **dos catálogos muy distintos**: el de El Machín (matriz de precios, mariscos, micheladas) y el
de una **taquería ficticia con dos sucursales** (`contracts/examples/pricing/taqueria/`, escrita a mano): tacos con
recargos por extras, un combo con tres tacos que pueden repetirse, aguas por tamaño y, en el norte, un precio distinto y
un producto que no se vende. Los mismos 64 casos corren con la misma calculadora. De esa prueba salieron **dos
ajustes** al modelo, ya incluidos arriba: `option_groups.allow_repeats` (un combo de tres tacos iguales no cabía) y el
menú **de la empresa** con ajustes por sucursal (`branch_products` y `branch_price_overrides`) en vez de un menú por
sucursal. Si llega un tercer negocio y algo no cabe, el cambio entra como un tipo nuevo de condición o de ajuste, no como
un campo propio de ese negocio.

Lo propio de cada negocio (su menú, horarios, tarifas, umbrales y quién autoriza qué) es **configuración y datos**, no
código ni documentación general: [Alta de un negocio nuevo](alta-de-un-negocio.md) y, para El Machín,
[Piloto: Mariscos El Machín](../pilotos/el-machin.md).

## Casos de uso que recorre cada dominio

| Dominio | Casos |
|---|---|
| `identity` | CU-012, CU-023, CU-024, CU-025, CU-035 |
| `catalog` | CU-001, CU-011, CU-022, CU-026, CU-028 |
| `customers` | CU-001, CU-005, CU-019, CU-020 |
| `ordering` | CU-001, CU-002, CU-004 a CU-008, CU-027 a CU-030, CU-034, CU-037 |
| `kitchen` | CU-009, CU-010, CU-036 |
| `billing` | CU-006, CU-013 a CU-016, CU-031, CU-032, CU-038 |
| `delivery` | CU-017, CU-018, CU-033, CU-039 |
| `channels` | CU-003, CU-004, CU-030 |
| `invoicing` | CU-019, CU-020, CU-021 |
| `inventory` | (fase 2, sesión 2.6) |
