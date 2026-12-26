// ARCHIVO GENERADO por packages/api-client/scripts/generate.mjs desde contracts/openapi.yaml. No se edita a mano:
// cambia el contrato y corre `pnpm --filter @umami/api-client generate` (ADR-0024).

export interface paths {
    "/health": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Estado del servicio
         * @description Responde `200` si el servidor está en pie. No requiere autenticación ni `Idempotency-Key` y no toca la base
         *     de datos. Lo usan Docker Compose, el balanceador y los monitores.
         */
        get: operations["getHealth"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/ready": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Si el servicio puede atender
         * @description Responde `200` si el servidor puede atender peticiones: hoy, si PostgreSQL contesta (un `ping` con tiempo
         *     máximo de 2 segundos). Si no contesta, `503 SERVICE_UNAVAILABLE`. No requiere autenticación.
         *
         *     **Diferencia con `/health`:** `/health` dice que el proceso está vivo y nunca toca la base; Docker lo usa para
         *     decidir si reinicia el contenedor (reiniciar la API no arregla una base caída). `/ready` lo usan el balanceador
         *     y los monitores para saber si mandarle tráfico.
         */
        get: operations["getReady"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/auth/login": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Iniciar sesión con correo y contraseña
         * @description Para quien entra desde un equipo que **no** está emparejado (en uno emparejado se entra con PIN). Si la persona
         *     tiene asignaciones en una sola empresa, la sesión sale con ella; si tiene en varias, sale sin empresa y con la
         *     lista en `companies` para elegir con `PUT /v1/auth/session/company`.
         *
         *     **No revela si el correo existe:** un correo desconocido y una contraseña incorrecta dan el mismo
         *     `401 INVALID_CREDENTIALS` y tardan lo mismo. Tras 5 fallidos seguidos del mismo correo (exista o no), responde
         *     `429 RATE_LIMITED` con `Retry-After`, que se duplica hasta 15 minutos.
         *
         *     Con `delivery = cookie` (web y escritorio), el token llega solo en `Set-Cookie` y **no** en el cuerpo. Con
         *     `delivery = bearer` (Expo), llega en `token` y no hay cookie.
         */
        post: operations["login"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/auth/logout": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Cerrar esta sesión
         * @description Cierra la sesión con la que se hace la petición y vence su cookie. En una sesión `pin` es «Cambiar de usuario»:
         *     solo vence la cookie de sesión, el dispositivo sigue emparejado y vuelve a la lista del personal. En una sesión
         *     `password` la respuesta lleva además `Clear-Site-Data: "cookies"`.
         */
        post: operations["logout"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/auth/logout-all": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Cerrar sesión en todos lados
         * @description Cierra **todas** las sesiones de la persona, en cualquier equipo, incluida esta. Las conexiones de WebSocket de
         *     esas sesiones reciben `session_ended` y se cierran.
         */
        post: operations["logoutAll"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/auth/session": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * La sesión actual
         * @description Quién está dentro, de qué empresa, en qué sucursales y con qué roles, y cuándo vence la sesión. Sirve para
         *     cualquier tipo de sesión (`password` o `pin`). Nunca devuelve el token. Los roles se leen frescos en cada
         *     petición: si el administrador quita uno, aquí ya no aparece.
         */
        get: operations["getSession"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/auth/session/company": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        /**
         * Elegir o cambiar la empresa de la sesión
         * @description Para quien tiene asignaciones en varias empresas. Emite un **token nuevo** (ADR-0026 §1: renovar al cambiar de
         *     privilegios) y cierra el anterior. Una empresa en la que la persona no tiene asignación activa responde
         *     `404 NOT_FOUND`, igual que una que no existe.
         */
        put: operations["selectCompany"];
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/auth/password": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        /**
         * Cambiar la contraseña
         * @description Pide la contraseña actual (OWASP: volver a autenticarse antes de cambiar una credencial). La nueva tiene de 15 a
         *     128 caracteres, sin reglas de composición, y no puede ser una de la lista de contraseñas comunes. Cierra las
         *     **demás** sesiones de la persona y emite un token nuevo para esta (con `delivery = bearer`, en `token`; con
         *     cookie, en `Set-Cookie`). Solo para sesiones `password`.
         *
         *     Errores: contraseña actual incorrecta, `401 INVALID_CREDENTIALS`; nueva inválida, `400 VALIDATION_FAILED` con
         *     `PASSWORD_TOO_SHORT`, `PASSWORD_TOO_LONG` o `PASSWORD_TOO_COMMON` en `errors`.
         */
        put: operations["changePassword"];
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/invitations": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Invitar a una persona con correo
         * @description Permiso `Invite` (rol `ADM` de la sucursal; CU-040). Esta respuesta es **igual** exista o no una cuenta con ese
         *     correo. La asignación se crea solo cuando la persona acepta. El enlace (`invite_url`) es de un solo uso y dura 7
         *     días; mientras no haya envío de correo (P-063), el administrador lo comparte a mano (por WhatsApp) y solo aparece
         *     en esta respuesta. Invitar otra vez al mismo correo en la misma sucursal deja sin efecto los enlaces anteriores
         *     que no se usaron: solo sirve el último.
         *
         *     Sin `Idempotency-Key`: la respuesta lleva un secreto (el enlace). Un doble toque crea dos invitaciones y la
         *     segunda reemplaza a la primera, así que la pantalla desactiva el botón mientras espera.
         *
         *     **Límite conocido (ADR-0026 §4):** mientras el administrador tenga el enlace, podría abrirlo él mismo e intentar
         *     crear la cuenta; la respuesta le diría si el correo ya existe. Cuando haya envío de correo, el enlace irá solo
         *     al correo de la persona y `invite_url` dejará de aparecer aquí.
         *
         *     Para el personal que solo entra con PIN (sin correo) no hay invitación: lo da de alta el administrador (CU-023,
         *     sesión 1.2.3).
         */
        post: operations["createInvitation"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/invitations/{invitation_token}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description El token del enlace de la invitación. No se puede adivinar; el servidor solo guarda su huella. */
                invitation_token: components["parameters"]["InvitationToken"];
            };
            cookie?: never;
        };
        /**
         * Ver una invitación
         * @description Lo que ve quien abre el enlace: qué empresa y sucursal lo invitan y quién. **No** dice si el correo ya tiene
         *     cuenta; la pantalla ofrece las dos opciones («Ya tengo cuenta» y «Crear mi contraseña»). Un enlace que no existe,
         *     ya se usó, venció o fue reemplazado por otro es `404 NOT_FOUND` (también si la empresa o la sucursal se dieron de
         *     baja).
         */
        get: operations["getInvitation"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/invitations/{invitation_token}/accept": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description El token del enlace de la invitación. No se puede adivinar; el servidor solo guarda su huella. */
                invitation_token: components["parameters"]["InvitationToken"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Aceptar una invitación
         * @description Dos formas:
         *
         *     - **Ya tiene cuenta:** con su sesión con contraseña (inició sesión antes con el correo de la invitación). El
         *       cuerpo no lleva `name` ni `password` (`{}` o solo `delivery`). Si el correo de la sesión no es el de la
         *       invitación, o la sesión es de PIN, `403 FORBIDDEN`. Mandar `name` y `password` junto con una sesión es
         *       `400 VALIDATION_FAILED`.
         *     - **No tiene cuenta:** sin sesión, con `name` y `password` (15 a 128 caracteres). Si resulta que el correo ya
         *       tiene cuenta, responde `401 INVALID_CREDENTIALS`, igual que un inicio de sesión fallido: hay que entrar con
         *       la contraseña de siempre. Sin sesión y sin `name` ni `password`, `401 UNAUTHENTICATED`.
         *
         *     Al aceptar se crea la asignación con los roles de la invitación (si la persona ya había estado en esa sucursal,
         *     se reactiva su asignación y sus roles quedan exactamente los de la invitación) y responde una sesión nueva, ya en
         *     esa empresa; si venía con sesión, la anterior se cierra. Un enlace que no existe, ya se usó, venció o fue
         *     reemplazado es `404 NOT_FOUND`; de dos aceptaciones al mismo tiempo, solo una entra.
         */
        post: operations["acceptInvitation"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/staff": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Dar de alta a una persona que entra con PIN
         * @description Permiso `ManageStaff` (rol `ADM` de la sucursal). Crea a la persona (sin correo: solo entra con PIN en los
         *     dispositivos de la sucursal), su asignación con sus roles y el permiso «Atender pedidos», y su **PIN temporal**:
         *     la primera vez que entre, Umami le pide cambiarlo por uno que solo ella conozca (CU-023).
         *
         *     El PIN tiene de 4 a 6 dígitos y no puede ser trivial (`0000`, `1234`…): si no cumple, `400 VALIDATION_FAILED`
         *     con `PIN_INVALID_FORMAT` o `PIN_TOO_SIMPLE`. No tiene que ser único: en el dispositivo primero se elige el nombre.
         *
         *     Sin `Idempotency-Key` (el cuerpo lleva un PIN): un doble toque crea dos personas, así que la pantalla desactiva
         *     el botón mientras espera. Cuando exista la infraestructura de idempotencia (1.3.2) se revisa (P-046).
         */
        post: operations["createStaff"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/staff/{user_id}/pin": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description La persona (users.id). */
                user_id: components["parameters"]["UserId"];
            };
            cookie?: never;
        };
        get?: never;
        /**
         * Poner un PIN temporal nuevo
         * @description Permiso `ManageStaff` (rol `ADM` de la sucursal). Para quien olvidó su PIN o lo tiene deshabilitado por 10
         *     intentos fallidos: el PIN nuevo es temporal (se cambia al entrar), y pone en cero los intentos y quita el bloqueo.
         *     La persona tiene que tener asignación activa en la sucursal; si no, `404 NOT_FOUND`.
         */
        put: operations["resetStaffPin"];
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/devices": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        /**
         * Los dispositivos de la sucursal
         * @description Permiso `ManageDevices` (rol `ADM` de la sucursal). Todos, emparejados o no, activos y dados de baja (con
         *     `archived_at`), del más nuevo al más viejo. Nunca trae tokens ni códigos.
         */
        get: operations["listDevices"];
        put?: never;
        /**
         * Registrar un dispositivo
         * @description Rol: `ADM` de la sucursal. Registra la tablet, pantalla, caja o celular y devuelve su **código de
         *     emparejamiento**: 8 caracteres (Crockford base32, sin letras que se confundan), de un solo uso, válido 10
         *     minutos. La pantalla lo muestra también como QR. Solo aparece en esta respuesta.
         *
         *     No lleva `Idempotency-Key` (la respuesta tiene un secreto): un doble toque registra dos dispositivos. Es
         *     inofensivo, porque el que no se empareje se da de baja con `…/revoke`, y la pantalla desactiva el botón
         *     mientras espera.
         */
        post: operations["createDevice"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/devices/{device_id}/pairing-code": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description Dispositivo de la sucursal. */
                device_id: components["parameters"]["DeviceId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Volver a emparejar un dispositivo
         * @description Rol: `ADM`. Emite un código nuevo (anula el anterior que no se haya usado). Cuando el código se canjea, el token
         *     anterior del dispositivo deja de servir y se cierran sus sesiones: sirve para un equipo que se reinstaló o se
         *     cambió. Un dispositivo dado de baja responde `409 INVALID_STATE_TRANSITION`.
         */
        post: operations["createPairingCode"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/devices/{device_id}/revoke": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description Dispositivo de la sucursal. */
                device_id: components["parameters"]["DeviceId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Dar de baja un dispositivo
         * @description Rol: `ADM`. El token del dispositivo deja de servir, se cierran sus sesiones de PIN y sus conexiones de
         *     WebSocket reciben `session_ended`. No se borra nada: lo que se hizo en él sigue con su nombre. Repetirla no
         *     cambia nada.
         */
        post: operations["revokeDevice"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/devices/pair": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Emparejar este dispositivo con un código
         * @description Se llama desde el equipo nuevo, sin sesión. Canjea el código y entrega el **token del dispositivo**: con
         *     `delivery = cookie`, en la cookie `__Host-umami_device` (dura 400 días, el máximo de los navegadores, y se
         *     renueva al usarse); con `delivery = bearer`, en `device_token`, para mandarlo después en `X-Device-Token`.
         *
         *     Un código incorrecto, usado o vencido da el mismo `401 INVALID_PAIRING_CODE`. Los intentos se limitan por IP
         *     (`429 RATE_LIMITED`).
         */
        post: operations["pairDevice"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/device": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Este dispositivo
         * @description Qué dispositivo es, de qué sucursal y de qué empresa. Sin `device_token`.
         */
        get: operations["getCurrentDevice"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/device/staff": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * El personal que puede entrar en este dispositivo
         * @description Las personas con asignación activa en la sucursal del dispositivo y con PIN, para la pantalla «¿Quién eres?».
         *     La persona toca su nombre y escribe su PIN (`POST /v1/device/sessions`). Muestra si un PIN está bloqueado y
         *     hasta cuándo, para que la pantalla lo diga en vez de dejar intentar.
         */
        get: operations["listDeviceStaff"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/device/sessions": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Entrar con PIN en este dispositivo
         * @description Con el token del dispositivo, la persona elegida y su PIN. Crea una sesión `pin` atada a este dispositivo y
         *     **reemplaza** la que hubiera (cambio rápido de usuario).
         *
         *     - PIN incorrecto: `401 INVALID_PIN`.
         *     - 5 fallidos seguidos de la persona: `429 PIN_LOCKED` con `Retry-After` (5 minutos, y se duplica).
         *     - 10 fallidos seguidos: `403 PIN_DISABLED`; el administrador tiene que poner uno nuevo.
         *     - 20 fallidos en 15 minutos en el dispositivo, sumando a todos: `429 RATE_LIMITED` (5 minutos).
         *     - PIN temporal (lo puso el administrador): la sesión sale con `must_change_pin = true` y toda otra ruta responde
         *       `403 PIN_CHANGE_REQUIRED` hasta cambiarlo con `PUT /v1/device/session/pin`.
         */
        post: operations["pinLogin"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/device/session/pin": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        /**
         * Cambiar mi PIN
         * @description Con la sesión `pin`, el PIN actual y el nuevo (4 a 6 dígitos; no se aceptan los triviales como `0000` o
         *     `1234`). Es obligatorio la primera vez, cuando el PIN lo puso el administrador, para que nadie más lo conozca.
         *
         *     Errores: PIN actual incorrecto, `401 INVALID_PIN` (cuenta para el bloqueo); nuevo inválido,
         *     `400 VALIDATION_FAILED` con `PIN_INVALID_FORMAT` o `PIN_TOO_SIMPLE` en `errors`.
         *
         *     Emite una **sesión nueva** sin `must_change_pin` y cierra la anterior (con `delivery = bearer`, el token
         *     nuevo viene en `token`; con cookie, en `Set-Cookie`).
         */
        put: operations["changePin"];
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/approvals": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        /**
         * Solicitudes de autorización de la sucursal
         * @description Rol `ADM`. Para la pantalla del administrador, de la más antigua a la más nueva.
         */
        get: operations["listApprovals"];
        put?: never;
        /**
         * Pedir la autorización del administrador
         * @description Cualquier sesión de la sucursal. Se llama después de que una acción delicada respondió
         *     `403 AUTHORIZATION_REQUIRED`.
         *
         *     - **`mode = local`:** el administrador está ahí. Elige su nombre (`approver_id`) y escribe su PIN. Si tiene `ADM`
         *       en la sucursal y el PIN es correcto, responde `201` con el `approval_token`: de un solo uso, dura 2 minutos y
         *       solo sirve para esta acción, este `subject`, este importe, esta sucursal y esta sesión. Se repite la petición
         *       original con `X-Approval-Token`. Los PIN fallidos cuentan para el bloqueo del administrador (`INVALID_PIN`,
         *       `PIN_LOCKED`, `PIN_DISABLED`). Si `approver_id` no tiene `ADM` en la sucursal, `403 FORBIDDEN`.
         *     - **`mode = remote`:** el administrador está en otro lado. Responde `202` con la solicitud `pending` y le llega
         *       `approval.requested` (canal `branch.{branch_id}.approvals`). Vence a los 5 minutos. Cuando la aprueban, a quien
         *       la pidió le llega `approval.granted` (canal `user.{user_id}`) y recoge el token con `…/claim`. Se programa
         *       con CU-024 en el sprint 2.2 (2.2.3); **hasta entonces el servidor responde `400 VALIDATION_FAILED` con el
         *       campo `/mode`**.
         */
        post: operations["requestApproval"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/approvals/{approval_id}/grant": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description Solicitud de autorización. */
                approval_id: components["parameters"]["ApprovalId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Aprobar una solicitud desde otro dispositivo
         * @description Rol `ADM` de la sucursal, con su propia sesión, confirmando con su PIN (sesión `pin`) o su contraseña (sesión
         *     `password`). Una solicitud que ya no está `pending` (aprobada, negada o vencida) responde
         *     `409 INVALID_STATE_TRANSITION`. Publica `approval.granted`.
         */
        post: operations["grantApproval"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/approvals/{approval_id}/deny": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description Solicitud de autorización. */
                approval_id: components["parameters"]["ApprovalId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Negar una solicitud
         * @description Rol `ADM` de la sucursal. No pide PIN: negar no cambia nada. Una solicitud que ya no está `pending` responde
         *     `409 INVALID_STATE_TRANSITION`. Publica `approval.denied`.
         */
        post: operations["denyApproval"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/approvals/{approval_id}/claim": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description Solicitud de autorización. */
                approval_id: components["parameters"]["ApprovalId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Recoger el token de una solicitud aprobada
         * @description Solo la sesión que pidió la autorización, una sola vez y antes de que venza. El token tiene las mismas reglas
         *     que en `mode = local` (2 minutos, un solo uso). Si la solicitud no está `granted` o el token ya se recogió,
         *     `409 INVALID_STATE_TRANSITION`; desde otra sesión, `404 NOT_FOUND`.
         */
        post: operations["claimApproval"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/realtime/tickets": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Boleto para abrir el WebSocket
         * @description Con la sesión del personal. El boleto es de un solo uso, dura 30 segundos y queda atado a la sesión: se manda en
         *     `?ticket=` al abrir `/v1/realtime` (los navegadores no permiten `Authorization` en un WebSocket). Si la sesión se
         *     cierra, el servidor manda `session_ended` y cierra la conexión. Los canales permitidos salen del rol. Sin empresa
         *     elegida es `403 COMPANY_NOT_SELECTED`: los eventos son de una empresa.
         */
        post: operations["createRealtimeTicket"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/realtime": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Abre el WebSocket
         * @description Cambia la conexión a WebSocket (`101`). Lo que viaja después está en `asyncapi.yaml`. No usa cookie ni `Authorization`:
         *     la llave es el boleto, que se gasta aquí. Un boleto que no existe, ya se usó o venció es `401 UNAUTHENTICATED`, siempre
         *     igual. Una página de otro origen es `403 FORBIDDEN`.
         */
        get: operations["openRealtime"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/tracking/{tracking_token}/realtime-tickets": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description El token del enlace de seguimiento del pedido (no es el folio). El servidor solo guarda su huella. */
                tracking_token: components["parameters"]["TrackingToken"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Boleto del cliente para seguir su pedido
         * @description Sin sesión: el cliente solo tiene el enlace de su pedido. El boleto abre **solo** el canal
         *     `tracking.{tracking_token}`. Un enlace que no existe o ya venció (7 días después del día de entrega, como en
         *     `getOrderTracking`) es `404 NOT_FOUND`.
         */
        post: operations["createTrackingRealtimeTicket"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/menu": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        /**
         * El menú de una sucursal, como lo ve el cliente
         * @description Público. Lo que vende la sucursal el día de entrega `date` (el día de operación de hoy si se omite): las
         *     categorías con sus productos, presentaciones, grupos de opciones, opciones y **reglas de precio**, con el precio
         *     de la sucursal ya aplicado (`branch_price_overrides`). Trae todo lo que necesita la vista previa de precio de
         *     `packages/domain` para armar un platillo sin preguntarle al servidor en cada toque; el precio que vale es el de
         *     `POST …/quotes` y el del pedido (ADR-0004).
         *
         *     **Qué entra:** solo lo activo y no archivado. Un producto que la sucursal no vende (`branch_products.enabled =
         *     false`) no aparece. Lo **agotado** ese día sí aparece, con `sold_out: true`, para que la pantalla diga «Agotado
         *     por hoy» (CU-011); un producto cuyas opciones agotadas lo dejan sin ninguna combinación con precio también sale
         *     `sold_out`. Las reglas inactivas no aparecen.
         *
         *     **Por qué `date`:** lo agotado se mide por día de entrega; un pedido programado para el viernes puede llevar lo
         *     que hoy se acabó (H6 de `estados.md`). Un `date` anterior al día de operación de hoy es `400 VALIDATION_FAILED`.
         *
         *     **Caché:** responde `ETag` (cambia con la versión del menú, lo agotado y el día); con `If-None-Match` igual,
         *     `304` sin cuerpo. Una sucursal que no existe, archivada o de otra empresa es `404 NOT_FOUND`.
         */
        get: operations["getPublicMenu"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/quotes": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Cotizar un carrito
         * @description Público. Calcula el precio de cada artículo del carrito con las reglas del servidor (`catalog.Quote`, los mismos
         *     casos de `contracts/examples/pricing/`) y el precio de la sucursal, **sin guardar nada**. Lo usan la web de
         *     pedidos antes de pagar y las pantallas del personal para confirmar la vista previa.
         *
         *     **Sin `Idempotency-Key`:** no escribe nada; repetirla da lo mismo mientras el menú no cambie. Es `POST` solo
         *     porque el carrito va en el cuerpo.
         *
         *     **Errores de precio:** `422` con `code` del primer problema y, en `errors`, **todos** los problemas del carrito,
         *     cada uno con el `pointer` del artículo, el grupo o la opción (`/items/0/options/<group_id>`) y su código de las
         *     reglas de precio (`NOT_OFFERED`, `MISSING_REQUIRED_OPTION`, `UNKNOWN_OPTION`…). Un producto, presentación u
         *     opción de otra empresa se trata como desconocido (`UNKNOWN_PRODUCT`, `UNKNOWN_VARIANT`, `UNKNOWN_OPTION`). Lo
         *     agotado el día `date` es `PRODUCT_UNAVAILABLE` (P-058); lo que la sucursal no vende (o un producto inactivo) es
         *     `NOT_OFFERED`, como en los casos de precio.
         *
         *     Como todo `POST`, pasa por la protección contra CSRF (mismo origen y `application/json`): la web de pedidos se
         *     sirve desde el mismo origen que la API y las apps nativas no mandan esos encabezados. Puede responder
         *     `429 RATE_LIMITED` si una misma IP manda demasiadas cotizaciones (P-079).
         */
        post: operations["createQuote"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/menu": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * El menú completo de la empresa, para editarlo
         * @description Permiso `ManageMenu` en todas las sucursales de la persona. Las categorías y los productos completos (con sus
         *     presentaciones, grupos, opciones y reglas **activas**), en el orden en que se muestran. Con
         *     `include_archived=true` trae también lo archivado. Los ajustes de cada sucursal están en
         *     `GET /v1/branches/{branch_id}/menu/settings`.
         */
        get: operations["getMenu"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/menu/categories": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Crear una categoría
         * @description Permiso `ManageMenu` en todas las sucursales de la persona. La categoría nueva va al final. Un nombre que ya
         *     usa otra categoría activa es `400 VALIDATION_FAILED` con `NAME_IN_USE`. Crea una versión del menú.
         */
        post: operations["createCategory"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/menu/categories/order": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        /**
         * Cambiar el orden de las categorías
         * @description Permiso `ManageMenu` en todas las sucursales de la persona. Recibe **todas** las categorías activas en el orden
         *     nuevo; si falta o sobra alguna (o es de otra empresa), `400 VALIDATION_FAILED`. Crea una versión del menú.
         */
        put: operations["reorderCategories"];
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/menu/categories/{category_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Categoría del menú de la empresa. */
                category_id: components["parameters"]["CategoryId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        /**
         * Cambiar el nombre de una categoría
         * @description Permiso `ManageMenu` en todas las sucursales de la persona. Crea una versión del menú. Un nombre que ya usa otra
         *     categoría activa es `400 VALIDATION_FAILED` con `NAME_IN_USE`.
         */
        patch: operations["updateCategory"];
        trace?: never;
    };
    "/v1/menu/categories/{category_id}/archive": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Categoría del menú de la empresa. */
                category_id: components["parameters"]["CategoryId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Archivar una categoría
         * @description Permiso `ManageMenu` en todas las sucursales de la persona. Solo una categoría sin productos activos: si tiene,
         *     `409 CATEGORY_NOT_EMPTY` (primero se mueven o archivan). Archivar una ya archivada es
         *     `409 INVALID_STATE_TRANSITION`. Crea una versión del menú.
         */
        post: operations["archiveCategory"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/menu/categories/{category_id}/unarchive": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Categoría del menú de la empresa. */
                category_id: components["parameters"]["CategoryId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Regresar una categoría archivada
         * @description Permiso `ManageMenu` en todas las sucursales de la persona. Vuelve al final del orden. Si no estaba archivada,
         *     `409 INVALID_STATE_TRANSITION`; si su nombre ya lo usa otra categoría activa, `400 VALIDATION_FAILED` con
         *     `NAME_IN_USE`. Crea una versión del menú.
         */
        post: operations["unarchiveCategory"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/menu/products": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Crear un producto completo
         * @description Permiso `ManageMenu` en todas las sucursales de la persona. Recibe el producto **completo** (presentaciones,
         *     grupos, opciones y reglas de precio) y lo guarda en una sola transacción, después de validarlo con las mismas
         *     reglas que `POST /v1/menu/products/validate`:
         *
         *     - Con algún problema de gravedad `error` (`AMBIGUOUS_RULES`, `PRODUCT_NOT_OFFERED`…), no guarda nada:
         *       `422 MENU_INVALID` con la lista en `problems`.
         *     - Los avisos (`UNPRICED_COMBINATIONS`, `RULE_NEVER_MATCHES`…) no impiden guardar: vuelven en `problems` de la
         *       respuesta.
         *
         *     **Ids:** el cliente genera el UUIDv7 de cada presentación, grupo, opción y regla (así una regla puede apuntar a
         *     una opción nueva en el mismo documento). Un id que ya usa otra cosa es `400 VALIDATION_FAILED` con `ID_IN_USE`.
         *     El id del producto lo pone el servidor. **Guardar es publicar:** aplica de inmediato y crea una versión del
         *     menú (CU-022).
         */
        post: operations["createProduct"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/menu/products/validate": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Revisar un producto sin guardarlo
         * @description Permiso `ManageMenu` en todas las sucursales de la persona. Corre las reglas de `catalog.Validate` sobre el
         *     producto **como está en el editor** y devuelve todos los problemas, errores y avisos, sin guardar nada. Con esto
         *     el editor muestra mientras se edita qué combinaciones no tienen precio y qué reglas se traslapan (P-042).
         *
         *     **Qué no revisa:** solo mira el producto que recibe, no la base. Lo que depende del resto del menú (un nombre o
         *     un id que ya usa otra cosa, `NAME_IN_USE` e `ID_IN_USE`) se revisa al guardar. Por eso `product_id` de cada
         *     problema sale nulo: el documento no lleva el id del producto.
         *
         *     Responde `200` aunque haya errores (`valid: false`): revisar no falla. Sin `Idempotency-Key`, porque no escribe.
         */
        post: operations["validateProduct"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/menu/products/{product_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Producto del menú de la empresa. */
                product_id: components["parameters"]["ProductId"];
            };
            cookie?: never;
        };
        /**
         * Un producto completo, para editarlo
         * @description Permiso `ManageMenu` en todas las sucursales de la persona. El producto con sus piezas activas, archivado o no.
         *     El `ETag` de la respuesta va en `If-Match` al guardarlo.
         */
        get: operations["getProduct"];
        /**
         * Guardar un producto completo
         * @description Permiso `ManageMenu` en todas las sucursales de la persona. Reemplaza el producto por el documento que manda el
         *     editor, con la misma validación que `createProduct` (`422 MENU_INVALID` si hay errores; los avisos vuelven en
         *     `problems`). Aplica de inmediato y crea una versión del menú (CU-022).
         *
         *     **Qué hace con cada pieza:** una pieza con un id que el producto ya tiene se actualiza; una con un id nuevo se
         *     crea; una presentación, grupo u opción que el producto tenía y no viene en el documento se **archiva**, y una
         *     regla que no viene se **desactiva** (no se borran: un artículo ya pedido las sigue nombrando). Una pieza no
         *     cambia de dueño: una opción no pasa a otro grupo ni un grupo a otro producto; un id que ya es de otra parte del
         *     menú es `400 VALIDATION_FAILED` con `ID_IN_USE`.
         *
         *     **Reglas:** una regla cuyas condiciones o presentación cambian no se edita: el servidor la desactiva y crea otra
         *     con un id nuevo (así un artículo ya pedido conserva la regla con la que se cobró), y pasa a la nueva el precio
         *     propio que tuviera en cada sucursal. Si solo cambia el precio, la regla conserva su id. Una regla que se quita
         *     se lleva su precio propio de cada sucursal (queda en la versión anterior, por si se restaura). La respuesta trae
         *     los ids finales.
         *
         *     **Dos personas a la vez:** `If-Match` lleva el `ETag` del `GET` (o del último guardado). Si alguien guardó el
         *     producto después, `412 EDIT_CONFLICT` y no se guarda nada: el editor vuelve a leerlo. Sin `If-Match`,
         *     `428 IF_MATCH_REQUIRED`.
         */
        put: operations["saveProduct"];
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/menu/products/{product_id}/archive": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Producto del menú de la empresa. */
                product_id: components["parameters"]["ProductId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Archivar un producto
         * @description Permiso `ManageMenu` en todas las sucursales de la persona. Deja de venderse en todas las sucursales y deja de
         *     aparecer en el menú; los pedidos que ya lo tienen no cambian. Si ya estaba archivado,
         *     `409 INVALID_STATE_TRANSITION`. Crea una versión del menú.
         */
        post: operations["archiveProduct"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/menu/products/{product_id}/unarchive": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Producto del menú de la empresa. */
                product_id: components["parameters"]["ProductId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Regresar un producto archivado
         * @description Permiso `ManageMenu` en todas las sucursales de la persona. El producto se valida otra vez como al guardarlo
         *     (`422 MENU_INVALID` si ya no está bien armado). Si su nombre ya lo usa otro producto vigente,
         *     `400 VALIDATION_FAILED` con `NAME_IN_USE`. Si no estaba archivado, `409 INVALID_STATE_TRANSITION`. Crea una
         *     versión del menú.
         */
        post: operations["unarchiveProduct"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/menu/tax-profiles": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Los perfiles de impuestos de la empresa
         * @description Permiso `ManageMenu` en todas las sucursales de la persona. Solo lectura: para elegir el perfil de un producto
         *     en el editor. Los perfiles se crean con la semilla; editarlos llega cuando haga falta (pendientes).
         */
        get: operations["listTaxProfiles"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/menu/versions": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * El historial de versiones del menú
         * @description Permiso `ManageMenu` en todas las sucursales de la persona. Cada guardado del menú, de la más nueva a la más
         *     vieja, sin su contenido (CU-022).
         */
        get: operations["listMenuVersions"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/menu/versions/{version}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Número de la versión del menú (1, 2, 3…; crece con cada guardado de la empresa). */
                version: components["parameters"]["MenuVersionNumber"];
            };
            cookie?: never;
        };
        /**
         * Una versión guardada del menú
         * @description Permiso `ManageMenu` en todas las sucursales de la persona. El menú y los ajustes de cada sucursal como
         *     quedaron en esa versión. Una versión de la semilla (`format: seed`) trae `data: null`: se guardó con otro
         *     formato y no se puede restaurar (P-059).
         */
        get: operations["getMenuVersion"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/menu/versions/{version}/restore": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Número de la versión del menú (1, 2, 3…; crece con cada guardado de la empresa). */
                version: components["parameters"]["MenuVersionNumber"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Restaurar una versión del menú
         * @description Permiso `ManageMenu` en todas las sucursales de la persona. El menú y los ajustes de cada sucursal vuelven a
         *     quedar como en esa versión, con los mismos ids: lo que se creó después se archiva, lo que se archivó después
         *     vuelve, y las reglas cambiadas se reemplazan como en `saveProduct`. **No reescribe la historia:** crea una
         *     versión nueva («Restaurada de la versión 4»). Los pedidos ya hechos no cambian.
         *
         *     Una versión de la semilla o la versión actual (no hay nada que restaurar) es
         *     `422 MENU_VERSION_NOT_RESTORABLE`. Los ajustes de una sucursal que cerró después de esa versión se saltan (no
         *     vende nada). Si el menú que resulta no pasa la validación, `422 MENU_INVALID` y no se restaura nada.
         */
        post: operations["restoreMenuVersion"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/menu/settings": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        /**
         * Los ajustes del menú en la sucursal
         * @description Permiso `ManageMenu` en la sucursal. Qué productos tienen un ajuste (no se venden, otra estación u otro orden) y
         *     qué reglas tienen otro precio aquí. Un producto sin ajuste se vende en la estación por omisión de su tipo.
         */
        get: operations["getBranchMenuSettings"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/menu/products/{product_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description Producto del menú de la empresa. */
                product_id: components["parameters"]["ProductId"];
            };
            cookie?: never;
        };
        get?: never;
        /**
         * Si la sucursal vende un producto, y dónde se prepara
         * @description Permiso `ManageMenu` en la sucursal. `enabled: false` deja de venderlo aquí; `station_id` elige la estación
         *     (de esta sucursal y del tipo del producto; si no, `400 VALIDATION_FAILED`); nulo usa la estación por omisión.
         *     Crea una versión del menú.
         */
        put: operations["setBranchProduct"];
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/menu/price-overrides/{rule_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description Regla de precio activa del menú de la empresa. */
                rule_id: components["parameters"]["RuleId"];
            };
            cookie?: never;
        };
        get?: never;
        /**
         * Otro precio para una regla en esta sucursal
         * @description Permiso `ManageMenu` en la sucursal. Cambia **solo el importe** de una regla activa aquí; sus condiciones son las
         *     de la empresa. Un precio de cero o negativo es `400 VALIDATION_FAILED`. Crea una versión del menú.
         */
        put: operations["setBranchPriceOverride"];
        post?: never;
        /**
         * Quitar el precio propio de la sucursal
         * @description Permiso `ManageMenu` en la sucursal. La regla vuelve al precio de la empresa. Si no tenía precio propio,
         *     `404 NOT_FOUND`. Crea una versión del menú.
         */
        delete: operations["removeBranchPriceOverride"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/stations": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        /**
         * Las estaciones de la sucursal
         * @description Permiso `ManageMenu` en la sucursal. Dónde se prepara (frío, caliente, barra), en su orden. Con
         *     `include_archived=true`, también las archivadas.
         */
        get: operations["listStations"];
        put?: never;
        /**
         * Crear una estación
         * @description Permiso `ManageMenu` en la sucursal. Las estaciones no crean versión del menú: son de la operación de la
         *     sucursal, no del menú.
         */
        post: operations["createStation"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/stations/{station_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description Estación de la sucursal. */
                station_id: components["parameters"]["StationId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        /**
         * Cambiar una estación
         * @description Permiso `ManageMenu` en la sucursal. Solo cambia los campos que vienen. El tipo (`kind`) no cambia: una estación
         *     fría no se vuelve barra (los productos la eligen por su tipo); para eso se crea otra.
         */
        patch: operations["updateStation"];
        trace?: never;
    };
    "/v1/branches/{branch_id}/stations/{station_id}/archive": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description Estación de la sucursal. */
                station_id: components["parameters"]["StationId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Archivar una estación
         * @description Permiso `ManageMenu` en la sucursal. Si un producto la tiene elegida o una pantalla la muestra,
         *     `409 STATION_IN_USE`; si es la única activa de su tipo y hay productos de ese tipo a la venta, también. Si ya
         *     estaba archivada, `409 INVALID_STATE_TRANSITION`.
         */
        post: operations["archiveStation"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/availability-blocks": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        /**
         * Lo agotado en la sucursal un día
         * @description Permiso `MarkUnavailable` en la sucursal. Los bloqueos vigentes el día de entrega `date` (hoy si se omite), del
         *     más nuevo al más viejo.
         */
        get: operations["listAvailabilityBlocks"];
        put?: never;
        /**
         * Marcar productos u opciones como agotados
         * @description Permiso `MarkUnavailable` en la sucursal. Un solo toque puede agotar varias cosas: por ejemplo, la opción
         *     «Pulpo» de **todos** los productos que la usan (cada producto tiene su propia opción, así que van todos sus
         *     ids). Crea un bloqueo por producto u opción, en una sola transacción (CU-011).
         *
         *     `until: end_of_day` agota solo el día `date`; `until_reactivated`, hasta que alguien lo regrese con
         *     `…/release`. Aplica en todos los canales de la sucursal al mismo tiempo. No crea versión del menú: lo agotado
         *     es operación del día.
         *
         *     **Lo que ya estaba agotado** desde `date` no se repite: vuelve el bloqueo que ya existía. Si el nuevo llega más
         *     lejos (`until_reactivated` sobre uno que era solo de ese día), el bloqueo existente se extiende hasta que alguien
         *     lo regrese; nunca se acorta (para eso está `…/release`).
         */
        post: operations["createAvailabilityBlocks"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/availability-blocks/{block_id}/release": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description Bloqueo de algo agotado en la sucursal. */
                block_id: components["parameters"]["BlockId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Volver a ofrecer algo agotado
         * @description Permiso `MarkUnavailable` en la sucursal. Quita el bloqueo desde ya (`archived_at`). Si ya se había quitado,
         *     `409 INVALID_STATE_TRANSITION`.
         */
        post: operations["releaseAvailabilityBlock"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/storefronts/{slug}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description La dirección pública de la sucursal (`el-machin`), sin importar mayúsculas (ADR-0029). */
                slug: components["parameters"]["StorefrontSlug"];
            };
            cookie?: never;
        };
        /**
         * La página de pedidos de una sucursal, por su dirección pública
         * @description Público. Todo lo que necesita la página del menú en una sola respuesta: el restaurante (nombre, logo y color),
         *     la sucursal, las otras sucursales del restaurante que tienen página y el menú público del día de entrega `date`
         *     (el mismo de `GET /v1/branches/{branch_id}/menu`, con las mismas reglas de qué entra y de lo agotado). La API
         *     también lo pone dentro del HTML de la página cuando la sirve (ADR-0029).
         *
         *     Una dirección que no existe, de una sucursal archivada o sin página es `404 NOT_FOUND`. Las mayúsculas no
         *     cuentan: `El-Machin` encuentra `el-machin`.
         *
         *     **Caché:** responde `ETag` (cambia si cambia cualquier parte de la respuesta); con `If-None-Match` igual, `304`
         *     sin cuerpo.
         */
        get: operations["getStorefront"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/storefront": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * La marca del restaurante y la dirección de cada sucursal
         * @description Permiso `ManageStorefront` en todas las sucursales de la persona. La marca de la empresa (nombre, logo y color) y
         *     la dirección pública de cada sucursal no archivada, por nombre.
         */
        get: operations["getStorefrontSettings"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        /**
         * Cambiar el logo o el color del restaurante
         * @description Permiso `ManageStorefront` en todas las sucursales de la persona. Solo cambia los campos que vienen; `null` quita
         *     el logo o el color (la página usa entonces los de Umami). El color se guarda en minúsculas. El nombre del
         *     restaurante no se cambia aquí.
         */
        patch: operations["updateStorefrontBrand"];
        trace?: never;
    };
    "/v1/branches/{branch_id}/storefront": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        get?: never;
        /**
         * Poner, cambiar o quitar la dirección pública de una sucursal
         * @description Permiso `ManageStorefront` en la sucursal. `slug: null` quita la página. La dirección se guarda en minúsculas.
         *
         *     Si no tiene la forma correcta, está reservada o ya la usa otra sucursal (de cualquier restaurante), responde
         *     `400 VALIDATION_FAILED` con `SLUG_INVALID`, `SLUG_RESERVED` o `SLUG_IN_USE` en `errors`.
         *
         *     **Cambiar la dirección rompe los enlaces que ya se compartieron:** la anterior deja de funcionar (ADR-0029).
         */
        put: operations["setBranchStorefront"];
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/order-slots": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        /**
         * Si la sucursal recibe pedidos ahora y para qué días y horas
         * @description Público. Lo que el cliente puede elegir al pedir: «lo antes posible» o una hora de los próximos días, por
         *     modalidad, y las formas de pago que acepta la sucursal (CU-002, CU-035).
         *
         *     **Cómo se decide** (casos compartidos en `examples/ordering/`):
         *
         *     - Los días son **días de operación**: en una sucursal que abre de 19:00 a 02:00, la 01:00 es del día anterior.
         *     - **Otro día:** se puede pedir hasta la hora de corte (`cutoff_time`) del día de operación anterior.
         *     - **Hoy:** las horas a las que todavía les faltan al menos `prep_minutes`. La hora de corte no cuenta para hoy.
         *     - **Lo antes posible** (`asap_available`): solo mientras corre un rango de hoy.
         *     - Un día cerrado no tiene horas. Con los pedidos en pausa (`paused`) no hay ninguna.
         *     - Una hora que no existe por el cambio de horario no se ofrece; una que se repite es la primera de las dos.
         *     - **Un día que falta** (`unavailable_days`): si un día tiene horario pero no se puede elegir, se dice por qué, para
         *       que la pantalla lo explique (1.4.4).
         *
         *     `now` es la hora del servidor: la pantalla no usa el reloj del celular. La respuesta depende de la hora, así que
         *     lleva `Cache-Control: no-store`. Una sucursal que no existe o está archivada es `404 NOT_FOUND`.
         */
        get: operations["getOrderSlots"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/orders": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        /**
         * Los pedidos de la sucursal
         * @description Permiso `ViewOrders` en la sucursal (CU-004). Para el panel de pedidos, del más nuevo al más viejo.
         *
         *     - **Sin `delivery_date`:** los que siguen vivos (`received` y `open`), sean para el día que sean. Un pedido para
         *       mañana que nadie ha confirmado sale aquí.
         *     - **Con `delivery_date`:** todos los que se entregan ese día de operación, en cualquier estado.
         *
         *     Trae datos personales del cliente: la respuesta no se guarda en caché (`Cache-Control: no-store`).
         */
        get: operations["listOrders"];
        put?: never;
        /**
         * Enviar un pedido desde la web
         * @description Público. Crea la orden con canal `web` y estado `received` (O1 de `estados.md`), sus artículos en `draft` con el
         *     precio congelado y su folio. El servidor revisa, en este orden: la llave de idempotencia, que los pedidos no
         *     estén en pausa, la hora, la forma de pago, cada artículo (el menú del **día de entrega**), el total y el envío.
         *
         *     **El precio (ADR-0004):** lo calcula el servidor. `expected_items_total_cents` es el total que vio el cliente; si
         *     no es el mismo, `409 PRICE_CHANGED` con la cotización nueva en `quote` y **no se crea nada**: la pantalla enseña el
         *     total nuevo y, si el cliente acepta, lo vuelve a mandar.
         *
         *     **El envío (ADR-0032):** también lo calcula el servidor, con la ubicación y la tarifa de ese momento. Si no es el
         *     que vio el cliente (`delivery.expected_fee_cents`), `409 DELIVERY_FEE_CHANGED` con la cotización nueva en
         *     `delivery_quote`, y no se crea nada. Si cambiaron las dos cosas, el código es `PRICE_CHANGED` y vienen las dos
         *     cotizaciones, para que el cliente acepte una sola vez.
         *
         *     **La llave de idempotencia (CU-034)** es de la orden y de la sucursal, porque quien pide no tiene sesión:
         *
         *     - la misma llave con el mismo cuerpo devuelve la **misma orden**, con el mismo folio y su estado actual, y
         *       `Idempotency-Replayed: true`; no caduca a las 24 horas ni vuelve a calcular el envío;
         *     - con otro cuerpo, `422 IDEMPOTENCY_KEY_REUSED`;
         *     - una petición rechazada no gasta la llave;
         *     - la misma llave en otra sucursal es otra orden.
         *
         *     **A domicilio:** `delivery` es obligatorio. El envío queda por confirmar (`delivery_fee_cents: null`) si el cliente
         *     no marcó su ubicación, la sucursal no tiene tarifario o el punto queda más lejos de lo que lleva. Para recoger,
         *     `delivery` no va.
         *
         *     **El enlace de seguimiento (ADR-0033)** lo genera la app y va en `tracking_token`. El servidor solo guarda su
         *     huella y no lo devuelve: quien envía ya lo tiene, y un reintento con la misma llave lleva el mismo. Un enlace que
         *     ya usa otra orden es `400 VALIDATION_FAILED` en `/tracking_token`.
         *
         *     La respuesta no trae el id de la orden, el teléfono ni la cuenta para transferir; esa la da `getOrderTracking`.
         */
        post: operations["createOnlineOrder"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/orders/{order_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description El pedido (no es el folio). Uno de otra sucursal responde `404`. */
                order_id: components["parameters"]["OrderId"];
            };
            cookie?: never;
        };
        /**
         * Un pedido completo
         * @description Permiso `ViewOrders` en la sucursal (CU-004). El pedido con su cliente, su domicilio, sus pagos y lo que esta persona
         *     puede hacer con él ahora (`available_actions`). No se guarda en caché (`Cache-Control: no-store`).
         */
        get: operations["getOrder"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/orders/{order_id}/confirm": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description El pedido (no es el folio). Uno de otra sucursal responde `404`. */
                order_id: components["parameters"]["OrderId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Confirmar un pedido
         * @description Permiso `TakeOrders` en la sucursal (CU-004, O3 de `estados.md`): `received` → `open`. Guarda la hora estimada y a quien
         *     confirma como «quién atendió». Si dos personas confirman a la vez, una lo logra y la otra recibe
         *     `409 INVALID_STATE_TRANSITION`.
         *
         *     Si se paga por transferencia, registra el pago por confirmar. **Por adelantado**, el pedido queda retenido (`held`): sus
         *     artículos no pasan a cocina hasta confirmar la transferencia o soltarlo (`release`).
         *
         *     A domicilio sin costo de envío no se confirma (`422 DELIVERY_FEE_PENDING`): el cliente no sabría cuánto va a pagar.
         */
        post: operations["confirmOrder"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/orders/{order_id}/reject": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description El pedido (no es el folio). Uno de otra sucursal responde `404`. */
                order_id: components["parameters"]["OrderId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Rechazar un pedido
         * @description Permiso `TakeOrders` en la sucursal (CU-004, O4): `received` → `rejected`, final. **El cliente ve el motivo** en su
         *     seguimiento. A domicilio, su entrega queda `cancelled`.
         */
        post: operations["rejectOrder"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/orders/{order_id}/promised-time": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description El pedido (no es el folio). Uno de otra sucursal responde `404`. */
                order_id: components["parameters"]["OrderId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Cambiar la hora estimada
         * @description Permiso `TakeOrders` en la sucursal (CU-030). Solo con el pedido `open` y sin entregar. No cambia el estado; el cliente ve la
         *     hora nueva en su seguimiento y la bitácora guarda las dos.
         */
        post: operations["changePromisedTime"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/orders/{order_id}/release": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description El pedido (no es el folio). Uno de otra sucursal responde `404`. */
                order_id: components["parameters"]["OrderId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Preparar sin confirmar la transferencia
         * @description Permiso `TakeOrders` en la sucursal (CU-031). Pide la autorización del administrador
         *     (`prepare_before_transfer_confirmed`, con `subject` = esta orden). Los artículos pasan a la cocina y la transferencia sigue
         *     por confirmar.
         */
        post: operations["releaseOrder"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/orders/{order_id}/start-preparing": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description El pedido (no es el folio). Uno de otra sucursal responde `404`. */
                order_id: components["parameters"]["OrderId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Empezar a preparar
         * @description Permiso `TakeOrders` en la sucursal (CU-009). Pasa **todo el pedido** a `preparing`. Hasta que haya pantalla de cocina (2.3) lo
         *     marca quien atiende. Un pedido retenido por su transferencia responde `409 ORDER_HELD`.
         */
        post: operations["startPreparingOrder"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/orders/{order_id}/ready": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description El pedido (no es el folio). Uno de otra sucursal responde `404`. */
                order_id: components["parameters"]["OrderId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Marcar listo
         * @description Permiso `TakeOrders` en la sucursal (CU-009). Todo el pedido pasa de `preparing` a `ready`.
         */
        post: operations["markOrderReady"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/orders/{order_id}/back-to-preparing": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description El pedido (no es el folio). Uno de otra sucursal responde `404`. */
                order_id: components["parameters"]["OrderId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Regresar a preparación
         * @description Permiso `TakeOrders` en la sucursal (CU-009): se marcó listo por error. No se puede si ya salió o ya se entregó.
         */
        post: operations["returnOrderToPreparing"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/orders/{order_id}/request-courier": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description El pedido (no es el folio). Uno de otra sucursal responde `404`. */
                order_id: components["parameters"]["OrderId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Pedir repartidor
         * @description Permiso `DeliverOrders` en la sucursal (CU-017, E2 y E7): la entrega pasa de `pending` a `requested`. También después de una
         *     que no se pudo hacer (`failed`), y cuenta como un intento nuevo. Se puede pedir antes de que el pedido esté listo. Solo
         *     registra que se pidió: el mensaje lo manda la persona.
         */
        post: operations["requestCourier"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/orders/{order_id}/send-out": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description El pedido (no es el folio). Uno de otra sucursal responde `404`. */
                order_id: components["parameters"]["OrderId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Salió a entregar
         * @description Permiso `DeliverOrders` en la sucursal (CU-017, CU-018, E3): la entrega pasa de `requested` a `out`. El pedido tiene que estar
         *     `ready`.
         *
         *     **El dinero.** En efectivo, `cash_received` dice si el repartidor pagó el pedido (sin el envío, que cobra él): `true` lo
         *     guarda como pago. Con `false`, o con una transferencia por adelantado sin confirmar, pide la autorización del administrador
         *     (`dispatch_without_payment`). En un reintento con el pedido ya cobrado no hace falta.
         */
        post: operations["sendOrderOut"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/orders/{order_id}/deliver": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description El pedido (no es el folio). Uno de otra sucursal responde `404`. */
                order_id: components["parameters"]["OrderId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Entregado
         * @description Permiso `DeliverOrders` en la sucursal. Para recoger, el pedido `ready` se le da al cliente (A7); a domicilio, la entrega pasa
         *     de `out` a `delivered` (E4).
         *
         *     Para recoger y en efectivo, `cash_received` dice si se cobró: con `false` el pedido queda entregado y por cobrar, y se cobra
         *     después con `cash-payment`. En los demás casos no se toma en cuenta. Entregado y cobrado, el pedido se cierra solo (O5).
         */
        post: operations["deliverOrder"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/orders/{order_id}/delivery-failed": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description El pedido (no es el folio). Uno de otra sucursal responde `404`. */
                order_id: components["parameters"]["OrderId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * No se pudo entregar
         * @description Permiso `DeliverOrders` en la sucursal (CU-039, E5): la entrega pasa de `out` a `failed`, con motivo. El pedido sigue `open`
         *     hasta volver a pedir repartidor o cancelarlo. El motivo es para el personal: el cliente no lo ve.
         */
        post: operations["failDelivery"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/orders/{order_id}/cancel": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description El pedido (no es el folio). Uno de otra sucursal responde `404`. */
                order_id: components["parameters"]["OrderId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Cancelar un pedido
         * @description Permiso `DeliverOrders` en la sucursal (CU-030, CU-031, O6): `open` → `cancelled`, final. **El cliente ve el motivo.**
         *
         *     Pide la autorización del administrador si ya se empezó a preparar (`cancel_prepared_item`) o si la entrega no se pudo hacer
         *     (`void_failed_delivery`), con `subject` = esta orden. Con la entrega en camino no se puede: primero se marca que no se pudo
         *     entregar.
         *
         *     Una transferencia por confirmar se cancela. Si ya se había recibido dinero, queda una **devolución pendiente**
         *     (`refund_cents`).
         */
        post: operations["cancelOrder"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/orders/{order_id}/cash-payment": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description El pedido (no es el folio). Uno de otra sucursal responde `404`. */
                order_id: components["parameters"]["OrderId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Cobrar el efectivo que faltaba
         * @description Permiso `DeliverOrders` en la sucursal. Para un pedido en efectivo que ya salió o se entregó sin cobrar: guarda como recibido
         *     todo lo que falta (`balance_cents`). El cambio, la propina y los pagos parciales llegan con la caja (2.4).
         */
        post: operations["collectCash"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/orders/{order_id}/transfer/confirm": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description El pedido (no es el folio). Uno de otra sucursal responde `404`. */
                order_id: components["parameters"]["OrderId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Confirmar la transferencia
         * @description Permiso `ConfirmTransfers` en la sucursal (CU-013, CU-031, P3), después de verla en la app del banco: la captura del cliente no
         *     la confirma. Si el pedido estaba retenido, pasa a la cocina. Hasta que haya turnos de caja (2.1) no pide uno abierto; guarda
         *     quién y cuándo.
         */
        post: operations["confirmTransfer"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/orders/{order_id}/transfer/not-arrived": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description El pedido (no es el folio). Uno de otra sucursal responde `404`. */
                order_id: components["parameters"]["OrderId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * La transferencia aún no llega
         * @description Permiso `ConfirmTransfers` en la sucursal (CU-031): se revisó el banco y no está. No cambia el estado del pago; guarda quién
         *     revisó y cuándo (`last_checked_at`), para que nadie más lo haga dos veces y se le pueda pedir el comprobante al cliente.
         */
        post: operations["markTransferNotArrived"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/orders/{order_id}/transfer/switch-to-cash": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description El pedido (no es el folio). Uno de otra sucursal responde `404`. */
                order_id: components["parameters"]["OrderId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Cambiar a efectivo
         * @description Permiso `ConfirmTransfers` en la sucursal (CU-031, P4): el cliente va a pagar en efectivo al recibir. La transferencia por
         *     confirmar se cancela, y si el pedido estaba retenido pasa a la cocina.
         *
         *     A domicilio, solo mientras no se haya entregado: el efectivo lo cobra el repartidor en la puerta. Después responde
         *     `409 INVALID_STATE_TRANSITION` y el pedido sigue por cobrar.
         */
        post: operations["switchTransferToCash"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/orders/{order_id}/refund/confirm": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description El pedido (no es el folio). Uno de otra sucursal responde `404`. */
                order_id: components["parameters"]["OrderId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Registrar que se devolvió el dinero
         * @description Permiso `ConfirmTransfers` en la sucursal (CU-030, P6). Pide la autorización del administrador (`refund`, con `subject` = esta
         *     orden y `amount_cents` = su `refund_cents`). Cierra la devolución pendiente de un pedido cancelado.
         */
        post: operations["confirmRefund"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/tracking/{tracking_token}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description El token del enlace de seguimiento del pedido (no es el folio). El servidor solo guarda su huella. */
                tracking_token: components["parameters"]["TrackingToken"];
            };
            cookie?: never;
        };
        /**
         * El pedido de un cliente, por su enlace de seguimiento
         * @description Público (CU-003, ADR-0033). Cómo va el pedido y qué lleva, para la confirmación y la página de seguimiento. La
         *     pantalla lo vuelve a pedir cuando le llega `tracking.updated` y, sin conexión en vivo, cada cierto tiempo (ADR-0034).
         *
         *     **Qué no trae:** el nombre, el teléfono, el domicilio y las notas del cliente, ni ids internos. El enlace se puede
         *     reenviar, y quien lo reciba no tiene por qué ver esos datos.
         *
         *     **La cuenta para transferir** (`transfer_account`) es la que tiene la sucursal en ese momento, y solo viene si el
         *     cliente paga por transferencia y todavía le toca pagar: hasta que el restaurante la confirma. Rechazado o cancelado,
         *     no viene.
         *
         *     **Vence** 7 días después del día de entrega. Un enlace mal escrito, que no existe o que ya venció es siempre
         *     `404 NOT_FOUND`. La respuesta no se guarda en caché (`Cache-Control: no-store`).
         */
        get: operations["getOrderTracking"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/online-ordering": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        /**
         * La configuración de los pedidos en línea de la sucursal
         * @description Permiso `ManageOnlineOrdering` en la sucursal (CU-025). Horarios, hora de corte, formas de pago, la cuenta para
         *     transferir, el WhatsApp, si está en pausa y los días cerrados de hoy en adelante. Una sucursal que nunca se configuró trae los valores de fábrica y
         *     ningún horario: así no recibe pedidos en línea.
         *
         *     El `ETag` es de lo que guarda `saveOnlineOrdering`; pausar o cerrar un día no lo cambia.
         */
        get: operations["getOnlineOrdering"];
        /**
         * Guardar los horarios, las formas de pago, la cuenta para transferir y el WhatsApp
         * @description Permiso `ManageOnlineOrdering` en la sucursal. Reemplaza la configuración completa y aplica de inmediato. No
         *     cancela ni cambia las órdenes ya recibidas.
         *
         *     **Los rangos:** `weekday` es el día de operación. Un rango con `ends_at` menor que `starts_at` termina al día
         *     siguiente, pero siempre antes de que empiece el siguiente día de operación de la sucursal; si no,
         *     `400 VALIDATION_FAILED`. Dos rangos del mismo día y modalidad que se tocan o se enciman son
         *     `400 VALIDATION_FAILED` con `HOURS_OVERLAP` en `errors`.
         *
         *     **Lo que se podría pedir:** cada modalidad con horarios necesita al menos una forma de pago, y la configuración no
         *     puede ofrecer más de 3000 horas a la vez, sumando días y modalidades. Si no, `400 VALIDATION_FAILED`.
         *
         *     **La cuenta para transferir y el WhatsApp** se mandan siempre; `null` los quita. Aplican de inmediato, también a los
         *     pedidos que ya se están siguiendo. Se puede aceptar transferencia sin cuenta: la pantalla dice entonces que el
         *     restaurante manda los datos. Una CLABE cuyo dígito verificador no corresponde es `400 VALIDATION_FAILED`.
         *
         *     `If-Match` lleva el `ETag` del `GET`: si alguien guardó después, `412 EDIT_CONFLICT`.
         */
        put: operations["saveOnlineOrdering"];
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/online-ordering/pause": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Pausar los pedidos en línea
         * @description Permiso `ManageOnlineOrdering` en la sucursal (CU-025). Desde ese momento la web no crea órdenes
         *     (`ONLINE_ORDERS_PAUSED`), ni programadas, hasta que alguien los reanude. No toca las órdenes ya recibidas ni la
         *     sala o el mostrador. Pausar lo que ya está en pausa responde `200` sin cambiar nada.
         */
        post: operations["pauseOnlineOrdering"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/online-ordering/resume": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Reanudar los pedidos en línea
         * @description Permiso `ManageOnlineOrdering` en la sucursal (CU-025). La web vuelve a recibir pedidos según los horarios.
         *     Reanudar lo que no está en pausa responde `200` sin cambiar nada.
         */
        post: operations["resumeOnlineOrdering"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/online-ordering/closed-days/{date}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description El día de operación que se cierra o se vuelve a abrir. */
                date: components["parameters"]["ClosedDate"];
            };
            cookie?: never;
        };
        get?: never;
        /**
         * Cerrar los pedidos en línea de un día
         * @description Permiso `ManageOnlineOrdering` en la sucursal (CU-025, «24 dic · Cerrado»). Si el día ya estaba cerrado, cambia
         *     el motivo. No cancela las órdenes ya recibidas para ese día. Un día anterior al de hoy es
         *     `400 VALIDATION_FAILED`.
         */
        put: operations["setClosedDay"];
        post?: never;
        /**
         * Volver a abrir un día cerrado
         * @description Permiso `ManageOnlineOrdering` en la sucursal. El registro se archiva, no se borra. Si el día no estaba cerrado,
         *     `404 NOT_FOUND`.
         */
        delete: operations["removeClosedDay"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/delivery-quotes": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Cuánto cuesta el envío a un punto del mapa
         * @description Público. Calcula el envío a una ubicación con el tarifario de la sucursal, **sin guardar nada** (casos compartidos
         *     en `examples/delivery/`):
         *
         *     - la distancia es la línea recta desde la sucursal por su factor de calles;
         *     - a partir de medio kilómetro se cobra el siguiente, y al menos uno;
         *     - la tarifa de lluvia aplica mientras está encendida y solo a entregas del día de operación en curso.
         *
         *     **Envío por confirmar:** si la sucursal no tiene tarifario o el punto queda más lejos de lo que lleva, responde `200`
         *     con `fee_cents: null` y el motivo en `pending_reason`. El pedido se puede enviar igual y el restaurante confirma el
         *     envío. Nunca hay precio a más de 200 km, aunque la sucursal no tenga distancia máxima: es un punto mal marcado.
         *
         *     **Sin `Idempotency-Key`:** no escribe nada. Es `POST` para que la ubicación del cliente, que es un dato personal,
         *     no quede en la dirección ni en los registros. Puede responder `429 RATE_LIMITED` si una misma IP manda demasiadas
         *     cotizaciones (P-079).
         */
        post: operations["createDeliveryQuote"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/delivery-settings": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        /**
         * El tarifario de envío de la sucursal
         * @description Permiso `ManageDelivery` en la sucursal. Una sucursal que nunca se configuró trae los valores de fábrica (factor de
         *     calles 1.3 y 120 minutos de lluvia), ningún renglón y, si no tiene ubicación, `origin: null`: así todo envío queda
         *     por confirmar. El `ETag` es de lo que guarda `saveDeliverySettings`; encender la lluvia no lo cambia.
         */
        get: operations["getDeliverySettings"];
        /**
         * Guardar el tarifario de envío
         * @description Permiso `ManageDelivery` en la sucursal. Reemplaza la configuración completa y aplica de inmediato a los pedidos
         *     nuevos; no cambia los ya recibidos. `origin` es la ubicación de la sucursal, la misma que abre el mapa en su página
         *     de pedidos.
         *
         *     **Los renglones** van de menor a mayor y no tienen que ir de uno en uno: con el primero en 5 km, de 1 a 5 km cuestan
         *     lo mismo. Uno que no llega más lejos que el anterior es `400 VALIDATION_FAILED` con `BANDS_NOT_ASCENDING` en
         *     `errors`. Sin `rain`, la sucursal no tiene tarifa de lluvia; si estaba encendida, se apaga.
         *
         *     `If-Match` lleva el `ETag` del `GET`: si alguien guardó después, `412 EDIT_CONFLICT`.
         */
        put: operations["saveDeliverySettings"];
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/rain-rate": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        /**
         * Si la tarifa de lluvia está encendida
         * @description Permiso `SetRainRate` en la sucursal (CU-017): el cajero ve si está encendida sin poder ver ni cambiar el
         *     tarifario. Se apaga sola a la hora de `rain_until`; desde ese instante responde `active: false`.
         */
        get: operations["getRainRate"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/rain-rate/activate": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Encender la tarifa de lluvia
         * @description Permiso `SetRainRate` en la sucursal (CU-017), cuando el proveedor de reparto la pide. Dura los minutos de la
         *     configuración (`rain_minutes`) y se apaga sola. Encenderla otra vez vuelve a contar desde ahora. Solo aplica a los
         *     pedidos nuevos para el día de operación en curso: los ya recibidos conservan su envío.
         */
        post: operations["activateRainRate"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/v1/branches/{branch_id}/rain-rate/deactivate": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Apagar la tarifa de lluvia
         * @description Permiso `SetRainRate` en la sucursal (CU-017). Los pedidos nuevos vuelven a pagar la tarifa normal. Apagar lo que ya
         *     está apagado responde `200` sin cambiar nada.
         */
        post: operations["deactivateRainRate"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
}
export type webhooks = Record<string, never>;
export interface components {
    schemas: {
        /**
         * Format: uuid
         * @description Identificador UUIDv7 en minúsculas (ADR-0013). Los ids se ordenan por el momento de su creación.
         * @example 019350a4-6c1e-7b3a-9d2f-4e8a1c5b7f60
         */
        Uuid: string;
        /**
         * Format: int64
         * @description Importe en **centavos** de la moneda de la orden (ADR-0012). `23000` es $230.00.
         * @example 23000
         */
        Cents: number;
        /**
         * Format: int64
         * @description Importe en centavos que puede ser negativo (diferencias de corte). Solo cuando el signo es parte del dato.
         * @example -15000
         */
        SignedCents: number;
        /**
         * @description Moneda ISO 4217. Hoy solo pesos mexicanos.
         * @enum {string}
         */
        Currency: "MXN";
        /**
         * Format: date-time
         * @description Instante en RFC 3339, siempre en UTC (`Z`).
         * @example 2026-11-28T19:40:00Z
         */
        Timestamp: string;
        /**
         * Format: date
         * @description Día de operación de la sucursal. No es el del calendario, porque la operación pasa de la medianoche.
         * @example 2026-11-28
         */
        BusinessDate: string;
        /**
         * @description Estado de la orden. «Confirmada» no es un estado, es `open` con `confirmed_at`.
         * @enum {string}
         */
        OrderStatus: "received" | "open" | "closed" | "rejected" | "cancelled";
        /**
         * @description Estado de un artículo de la orden.
         * @enum {string}
         */
        OrderItemStatus: "draft" | "pending" | "preparing" | "ready" | "delivered" | "cancelled";
        /**
         * @description Estado de una comanda (se deriva de sus artículos).
         * @enum {string}
         */
        TicketStatus: "scheduled" | "pending" | "preparing" | "ready" | "completed" | "cancelled";
        /**
         * @description Estado de una cuenta.
         * @enum {string}
         */
        CheckStatus: "open" | "paid" | "void";
        /**
         * @description Estado de un pago.
         * @enum {string}
         */
        PaymentStatus: "pending" | "confirmed" | "cancelled" | "voided";
        /**
         * @description Estado de una entrega a domicilio.
         * @enum {string}
         */
        DeliveryStatus: "pending" | "requested" | "out" | "delivered" | "failed" | "cancelled";
        /**
         * @description Estado de un turno de caja.
         * @enum {string}
         */
        ShiftStatus: "open" | "closed";
        /**
         * @description Estado de una solicitud de autorización del administrador (CU-024).
         * @enum {string}
         */
        ApprovalStatus: "pending" | "granted" | "denied" | "expired" | "used";
        /**
         * @description Lo que ve el cliente en el seguimiento de su pedido. Se calcula de la orden, sus comandas y la entrega
         *     («La orden hacia el cliente» en `estados.md`).
         * @enum {string}
         */
        TrackingStatus: "received" | "rejected" | "awaiting_transfer" | "confirmed" | "preparing" | "ready_for_pickup" | "ready_awaiting_courier" | "on_the_way" | "delivered" | "cancelled";
        /**
         * @description Todos los roles de Umami, incluido el superadministrador (`SUP`, que no es de una sucursal). Para los roles de
         *     una asignación se usa `BranchRole`.
         * @enum {string}
         */
        Role: "SUP" | "ADM" | "CAJ" | "MES" | "COC" | "BAR" | "REP";
        /**
         * @description Rol de una persona en una sucursal (`membership_roles.role`, mismo `CHECK`). Sin `SUP`.
         * @enum {string}
         */
        BranchRole: "ADM" | "CAJ" | "MES" | "COC" | "BAR" | "REP";
        /**
         * @description De dónde vino la orden.
         * @enum {string}
         */
        Channel: "floor" | "counter" | "web" | "whatsapp" | "phone" | "rappi" | "uber_eats" | "didi_food";
        /**
         * @description Comer aquí, para recoger o a domicilio.
         * @enum {string}
         */
        ServiceMode: "dine_in" | "pickup" | "delivery";
        /** @description Cuerpo de `GET /ready` cuando todo responde. */
        Readiness: {
            /** @constant */
            status: "ready";
            /**
             * @description PostgreSQL contestó el `ping`.
             * @constant
             */
            database: "ok";
        };
        /** @description Cuerpo de `GET /health`. */
        Health: {
            /**
             * @description Siempre `ok` si el servidor responde.
             * @constant
             */
            status: "ok";
            /** @description Versión del binario, inyectada al compilar (`dev` en desarrollo). */
            version: string;
        };
        /**
         * @description Token opaco: un prefijo y 32 bytes al azar en base64url (43 caracteres). El prefijo dice qué es: `ums_` sesión,
         *     `umd_` dispositivo, `uma_` autorización, `umt_` boleto del WebSocket, `umi_` invitación y `umr_` enlace de
         *     seguimiento. Las apps no lo interpretan; solo lo guardan y lo devuelven.
         * @example ums_q3J9x0bVQe1m4kZpW8rT2yN6aH5cL7dF0gS1uE3iO9w
         */
        OpaqueToken: string;
        /**
         * @description Cómo entregar el token: `cookie` (web y escritorio; el token no viene en el cuerpo) o `bearer` (Expo, o el
         *     escritorio con llavero; viene en el cuerpo y no hay cookie).
         * @default cookie
         * @enum {string}
         */
        TokenDelivery: "cookie" | "bearer";
        /**
         * @description Cómo se inició la sesión: `password` (correo y contraseña, en un equipo no emparejado) o `pin` (en un
         *     dispositivo emparejado). La del cliente (`customer`) llega con el código por WhatsApp o SMS.
         * @enum {string}
         */
        SessionKind: "password" | "pin";
        /**
         * Format: email
         * @description Correo electrónico. Se compara sin importar mayúsculas.
         * @example admin@ejemplo.mx
         */
        Email: string;
        /**
         * @description PIN de 4 a 6 dígitos (CU-023). Siempre como texto, para no perder los ceros a la izquierda.
         * @example 4826
         */
        Pin: string;
        /** @description Una persona, con lo mínimo para mostrarla. */
        PersonRef: {
            id: components["schemas"]["Uuid"];
            name: string;
        };
        /** @description Una empresa, con lo mínimo para mostrarla. */
        CompanyRef: {
            id: components["schemas"]["Uuid"];
            name: string;
        };
        /** @description La persona de la sesión. */
        SessionUser: {
            id: components["schemas"]["Uuid"];
            name: string;
            /** @description Su correo; nulo para quien solo entra con PIN. */
            email: components["schemas"]["Email"] | null;
        };
        /** @description Una sucursal de la empresa de la sesión donde la persona tiene asignación activa, con sus roles. */
        SessionBranch: {
            id: components["schemas"]["Uuid"];
            name: string;
            roles: components["schemas"]["BranchRole"][];
            /** @description Permiso «Atender pedidos» (CU-023). */
            can_take_orders: boolean;
        };
        /**
         * @description Una sesión iniciada. Los roles se leen frescos en cada petición. En una sesión `pin`, `branches` tiene solo la
         *     sucursal del dispositivo.
         */
        Session: {
            kind: components["schemas"]["SessionKind"];
            user: components["schemas"]["SessionUser"];
            /** @description La empresa elegida; nula si la persona tiene asignaciones en varias y todavía no elige. */
            company: components["schemas"]["CompanyRef"] | null;
            /**
             * @description Todas las empresas donde la persona tiene asignación activa, incluida la elegida, para elegir o cambiar de
             *     empresa. En una sesión `pin`, solo la del dispositivo.
             */
            companies: components["schemas"]["CompanyRef"][];
            /** @description Las sucursales de la empresa elegida donde tiene asignación activa. Vacía si no hay empresa. */
            branches: components["schemas"]["SessionBranch"][];
            /** @description En una sesión `pin`, el dispositivo al que está atada; si no, nulo. */
            device_id: components["schemas"]["Uuid"] | null;
            /** @description Verdadero si el PIN lo puso el administrador y hay que cambiarlo antes de cualquier otra cosa. */
            must_change_pin: boolean;
            /**
             * @description Cuándo vence por inactividad si no se usa; se recorre con cada petición. Nulo donde no hay límite de
             *     inactividad (pantalla de cocina o barra, ADR-0026 §1).
             */
            idle_expires_at: components["schemas"]["Timestamp"] | null;
            /** @description Caducidad absoluta; no se recorre. */
            expires_at: components["schemas"]["Timestamp"];
            /** @description Solo con `delivery = bearer` y solo al emitir una sesión nueva. Nunca en `GET /v1/auth/session`. */
            token?: components["schemas"]["OpaqueToken"];
        };
        LoginRequest: {
            email: components["schemas"]["Email"];
            /** @description La contraseña tal cual; el servidor la normaliza a NFC antes de compararla. */
            password: string;
            delivery?: components["schemas"]["TokenDelivery"];
        };
        CompanySelection: {
            company_id: components["schemas"]["Uuid"];
            delivery?: components["schemas"]["TokenDelivery"];
        };
        /**
         * @description Contraseña nueva: 15 a 128 caracteres, cualquier carácter (también espacios y acentos), sin reglas de
         *     composición. Una frase sirve: «mariscos de la costa 2026». Se rechazan las de la lista de contraseñas comunes.
         */
        NewPassword: string;
        PasswordChange: {
            current_password: string;
            new_password: components["schemas"]["NewPassword"];
            delivery?: components["schemas"]["TokenDelivery"];
        };
        InvitationRequest: {
            email: components["schemas"]["Email"];
            /**
             * @description Cómo se llamará en esta empresa mientras acepta. Si ya tiene cuenta, se queda el nombre que ella puso.
             *     No puede ser solo espacios ni llevar caracteres de control; los espacios de las orillas se quitan.
             */
            name: string;
            /** @description Roles en la sucursal. */
            roles: components["schemas"]["BranchRole"][];
            /**
             * @description Permiso «Atender pedidos».
             * @default false
             */
            can_take_orders: boolean;
        };
        InvitationCreated: {
            invitation_id: components["schemas"]["Uuid"];
            /**
             * Format: uri
             * @description El enlace de un solo uso para compartir: la pantalla de `apps/web` para aceptar, con el token después de `#`
             *     (`https://…/invitacion#umi_…`). El fragmento no viaja al servidor web ni en `Referer`, así que el token no
             *     queda en sus registros. Solo aparece aquí.
             */
            invite_url: string;
            expires_at: components["schemas"]["Timestamp"];
        };
        /** @description Lo que ve quien abre el enlace. No dice si el correo ya tiene cuenta. */
        InvitationPreview: {
            email: components["schemas"]["Email"];
            company: components["schemas"]["CompanyRef"];
            branch_name: string;
            invited_by: components["schemas"]["PersonRef"];
            roles: components["schemas"]["BranchRole"][];
            expires_at: components["schemas"]["Timestamp"];
        };
        /**
         * @description Vacío (`{}`) si se acepta con una sesión de la cuenta que ya existe. Sin sesión, `name` y `password` crean la
         *     cuenta.
         */
        InvitationAccept: {
            /** @description No puede ser solo espacios ni llevar caracteres de control; los espacios de las orillas se quitan. */
            name?: string;
            password?: components["schemas"]["NewPassword"];
            delivery?: components["schemas"]["TokenDelivery"];
        };
        /**
         * @description Tablet (mesero), pantalla de cocina o barra, caja, celular. Es el `CHECK` de `devices.kind`.
         * @enum {string}
         */
        DeviceKind: "tablet" | "kitchen_screen" | "register" | "phone";
        /** @description Un dispositivo de la sucursal. */
        Device: {
            id: components["schemas"]["Uuid"];
            branch_id: components["schemas"]["Uuid"];
            /** @description Para reconocerlo («Tablet de sala», «Pantalla caliente»). */
            name: string;
            kind: components["schemas"]["DeviceKind"];
            /** @description Si ya se canjeó un código y tiene token. */
            paired: boolean;
            last_seen_at: components["schemas"]["Timestamp"] | null;
            /** @description Cuándo se dio de baja; nulo si está activo. */
            archived_at: components["schemas"]["Timestamp"] | null;
            created_at: components["schemas"]["Timestamp"];
        };
        DeviceRequest: {
            /** @description No puede ser solo espacios ni llevar caracteres de control; los espacios de las orillas se quitan. */
            name: string;
            kind: components["schemas"]["DeviceKind"];
        };
        /**
         * @description Código de emparejamiento: 8 caracteres de Crockford base32 (sin I, L, O ni U). El guion es opcional al
         *     escribirlo; el servidor también acepta minúsculas y confunde a propósito O con 0 e I/L con 1.
         * @example K7QX-3M9P
         */
        PairingCode: string;
        DevicePairing: {
            device: components["schemas"]["Device"];
            pairing_code: components["schemas"]["PairingCode"];
            /** @description El código vence 10 minutos después de emitirse. */
            expires_at: components["schemas"]["Timestamp"];
        };
        PairRequest: {
            /** @description El código tal como lo escribió la persona (ver `PairingCode`); el servidor lo normaliza. */
            pairing_code: string;
            delivery?: components["schemas"]["TokenDelivery"];
        };
        /** @description El dispositivo emparejado, su sucursal y su empresa. */
        PairedDevice: {
            device: components["schemas"]["Device"];
            branch: {
                id: components["schemas"]["Uuid"];
                name: string;
            };
            company: components["schemas"]["CompanyRef"];
            /** @description Solo al emparejar con `delivery = bearer`. */
            device_token?: components["schemas"]["OpaqueToken"];
        };
        /** @description Una persona que puede entrar con PIN en el dispositivo. */
        DeviceStaffMember: {
            user_id: components["schemas"]["Uuid"];
            name: string;
            roles: components["schemas"]["BranchRole"][];
            /** @description Si su PIN está bloqueado por intentos, hasta cuándo; si no, nulo. */
            locked_until: components["schemas"]["Timestamp"] | null;
            /** @description Verdadero tras 10 fallidos seguidos; el administrador tiene que poner un PIN nuevo. */
            pin_disabled: boolean;
        };
        /** @description Una persona que solo entra con PIN, con sus roles en la sucursal y su PIN temporal (CU-023). */
        StaffRequest: {
            /**
             * @description Como la verá el personal en la lista del dispositivo, en las comandas y en el registro.
             *     No puede ser solo espacios ni llevar caracteres de control; los espacios de las orillas se quitan.
             */
            name: string;
            roles: components["schemas"]["BranchRole"][];
            /**
             * @description Permiso «Atender pedidos».
             * @default false
             */
            can_take_orders: boolean;
            /**
             * @description PIN temporal de 4 a 6 dígitos, no trivial. Se valida en el servidor (`PIN_INVALID_FORMAT`,
             *     `PIN_TOO_SIMPLE`) para responder un mensaje claro; la persona lo cambia al entrar.
             */
            pin: string;
        };
        /** @description Una persona del personal de la sucursal. Nunca trae su PIN. */
        StaffMember: {
            user_id: components["schemas"]["Uuid"];
            name: string;
            roles: components["schemas"]["BranchRole"][];
            can_take_orders: boolean;
            /** @description Verdadero hasta que la persona cambie el PIN que le puso el administrador. */
            pin_is_temporary: boolean;
        };
        PinReset: {
            /** @description El PIN temporal nuevo (4 a 6 dígitos, no trivial); se valida en el servidor. */
            pin: string;
        };
        PinLoginRequest: {
            user_id: components["schemas"]["Uuid"];
            pin: components["schemas"]["Pin"];
            delivery?: components["schemas"]["TokenDelivery"];
        };
        PinChange: {
            current_pin: components["schemas"]["Pin"];
            /**
             * @description El PIN nuevo: 4 a 6 dígitos y no trivial. Se valida en el servidor para responder `PIN_INVALID_FORMAT` o
             *     `PIN_TOO_SIMPLE` con un mensaje claro, por eso aquí no lleva patrón.
             */
            new_pin: string;
            delivery?: components["schemas"]["TokenDelivery"];
        };
        /**
         * @description Las acciones delicadas que necesitan la autorización del administrador (CU-024).
         * @enum {string}
         */
        ApprovalAction: "cancel_prepared_item" | "apply_discount" | "reopen_paid_check" | "cash_out" | "close_shift_with_difference" | "reopen_shift" | "prepare_before_transfer_confirmed" | "dispatch_without_payment" | "void_failed_delivery" | "move_sent_item" | "refund";
        /** @description Lo que la acción va a tocar. La autorización solo sirve para eso. */
        ApprovalSubject: {
            /** @enum {string} */
            type: "order" | "order_item" | "check" | "payment" | "delivery" | "shift";
            id: components["schemas"]["Uuid"];
        };
        /**
         * @description Una de dos formas, según `mode`: `local` (el administrador escribe su PIN aquí, con `approver_id` y `pin`) o
         *     `remote` (se le pide desde otro dispositivo; sin `approver_id` ni `pin`).
         */
        ApprovalRequest: components["schemas"]["LocalApprovalRequest"] | components["schemas"]["RemoteApprovalRequest"];
        /** @description El administrador está ahí y escribe su PIN en este dispositivo. */
        LocalApprovalRequest: {
            action: components["schemas"]["ApprovalAction"];
            /** @description Lo que se va a tocar; se omite cuando la acción crea algo nuevo (una salida de caja). */
            subject?: components["schemas"]["ApprovalSubject"];
            /** @description Para acciones con importe (descuento, salida, devolución); la acción no puede usar uno mayor. */
            amount_cents?: components["schemas"]["Cents"];
            /** @description Por qué se pide; queda en el registro. */
            reason?: string;
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            mode: "local";
            /** @description El administrador que autoriza. */
            approver_id: components["schemas"]["Uuid"];
            /** @description El PIN del administrador. */
            pin: components["schemas"]["Pin"];
        };
        /** @description El administrador está en otro lado; se le pide desde su dispositivo. */
        RemoteApprovalRequest: {
            action: components["schemas"]["ApprovalAction"];
            /** @description Lo que se va a tocar; se omite cuando la acción crea algo nuevo (una salida de caja). */
            subject?: components["schemas"]["ApprovalSubject"];
            /** @description Para acciones con importe (descuento, salida, devolución); la acción no puede usar uno mayor. */
            amount_cents?: components["schemas"]["Cents"];
            /** @description Por qué se pide; lo ve el administrador en su dispositivo. */
            reason?: string;
            /**
             * @description discriminator enum property added by openapi-typescript
             * @enum {string}
             */
            mode: "remote";
        };
        /** @description Una solicitud de autorización; también es el registro de quién pidió y quién autorizó (CU-024). */
        Approval: {
            id: components["schemas"]["Uuid"];
            branch_id: components["schemas"]["Uuid"];
            action: components["schemas"]["ApprovalAction"];
            subject: components["schemas"]["ApprovalSubject"] | null;
            amount_cents: components["schemas"]["Cents"] | null;
            status: components["schemas"]["ApprovalStatus"];
            requested_by: components["schemas"]["PersonRef"];
            /** @description El administrador que aprobó o negó; nulo mientras está pendiente o si venció. */
            decided_by: components["schemas"]["PersonRef"] | null;
            reason: string | null;
            created_at: components["schemas"]["Timestamp"];
            /**
             * @description Cuándo vence la solicitud si nadie responde (5 minutos después de pedirla con `remote`). Nulo en `local`, que
             *     nace aprobada. La caducidad del token es otra: `token_expires_at` de `ApprovalGranted`.
             */
            expires_at: components["schemas"]["Timestamp"] | null;
            decided_at: components["schemas"]["Timestamp"] | null;
            /** @description Cuándo se hizo la acción con su token; nulo si todavía no. */
            used_at: components["schemas"]["Timestamp"] | null;
        };
        ApprovalGranted: {
            approval: components["schemas"]["Approval"];
            /** @description Va en `X-Approval-Token` al repetir la petición original. Un solo uso. */
            approval_token: components["schemas"]["OpaqueToken"];
            token_expires_at: components["schemas"]["Timestamp"];
        };
        /** @description El administrador confirma que es él con su PIN (sesión `pin`) o su contraseña (sesión `password`). */
        ApprovalConfirmation: {
            pin?: components["schemas"]["Pin"];
            password?: string;
        };
        RealtimeTicket: {
            /** @description Va en `?ticket=` al abrir el WebSocket. Un solo uso. */
            ticket: components["schemas"]["OpaqueToken"];
            /** @description 30 segundos después de emitirse. */
            expires_at: components["schemas"]["Timestamp"];
        };
        /**
         * @description Tipo de estación (`products.station_kind`, `stations.kind`): frío, caliente o barra.
         * @enum {string}
         */
        StationKind: "cold" | "hot" | "bar";
        /**
         * @description Cómo se vende una presentación (`variants.unit`): un tamaño, una pieza o de uno en uno.
         * @enum {string}
         */
        VariantUnit: "size" | "piece" | "unit";
        /** @description Una presentación del producto (½ litro, litro, pieza…). Todo producto tiene al menos una. */
        MenuVariant: {
            id: components["schemas"]["Uuid"];
            /**
             * @description Único entre las presentaciones vigentes del producto (si no, `NAME_IN_USE`); dos presentaciones pueden
             *     intercambiar sus nombres en un mismo guardado. No puede ser solo espacios ni llevar caracteres de control; los espacios de las orillas se quitan al guardar.
             */
            name: string;
            unit: components["schemas"]["VariantUnit"];
        };
        /**
         * @description Una condición de una regla de precio, sobre un grupo de opciones del mismo producto (ADR-0022):
         *     `includes` (se eligió esa opción), `count` (se eligieron exactamente `n` opciones del grupo) o `count_at_least`
         *     (se eligieron `n` o más). Una regla coincide cuando se cumplen **todas** sus condiciones. Las condiciones no
         *     tienen id: no se editan (cambiar una regla crea otra).
         */
        PriceCondition: {
            group_id: components["schemas"]["Uuid"];
            /** @constant */
            kind: "includes";
            option_id: components["schemas"]["Uuid"];
        } | {
            group_id: components["schemas"]["Uuid"];
            /** @enum {string} */
            kind: "count" | "count_at_least";
            n: number;
        };
        /**
         * @description Cuánto cuesta una combinación: la presentación (`variant_id`; nulo = cualquiera) y las condiciones sobre las
         *     opciones. Exactamente una regla activa coincide con cada combinación completa que se vende. `price_cents` es con
         *     IVA incluido; en el menú público ya trae el precio de la sucursal.
         */
        PriceRule: {
            id: components["schemas"]["Uuid"];
            variant_id: components["schemas"]["Uuid"] | null;
            price_cents: components["schemas"]["Cents"];
            conditions: components["schemas"]["PriceCondition"][];
        };
        /** @description El menú de una sucursal un día de entrega, como lo ve el cliente (`GET /v1/branches/{branch_id}/menu`). */
        PublicMenu: {
            branch_id: components["schemas"]["Uuid"];
            currency: components["schemas"]["Currency"];
            /** @description El día de entrega para el que se armó (lo agotado depende de él). */
            business_date: components["schemas"]["BusinessDate"];
            /**
             * @description La versión del menú de la empresa de la que sale; nula si la empresa todavía no guarda ninguna (entonces
             *     `categories` viene vacío). Una cotización dice con qué versión se calculó.
             */
            menu_version: number | null;
            /** @description En el orden en que se muestran; solo las que tienen algún producto a la venta. */
            categories: components["schemas"]["PublicCategory"][];
        };
        PublicCategory: {
            id: components["schemas"]["Uuid"];
            name: string;
            products: components["schemas"]["PublicProduct"][];
        };
        /** @description Un producto a la venta en la sucursal, con todo lo necesario para armarlo y calcular su precio. */
        PublicProduct: {
            id: components["schemas"]["Uuid"];
            name: string;
            description: string | null;
            image_url: string | null;
            /**
             * @description Agotado ese día: el producto está bloqueado, o sus opciones agotadas no dejan ninguna combinación con precio
             *     (CU-011). Se muestra como «Agotado por hoy» y no se puede pedir.
             */
            sold_out: boolean;
            /**
             * @description El «precio desde»: el precio de uno más bajo entre las combinaciones que se pueden pedir ese día en la
             *     sucursal, con su precio propio, los recargos de las opciones y sin lo agotado (ADR-0029). Lo calcula el
             *     servidor; la pantalla solo lo muestra. Nulo si el producto está agotado o tiene demasiadas combinaciones
             *     para revisarlas. Los casos `from_price` de `contracts/examples/pricing/` lo prueban.
             */
            from_price_cents: components["schemas"]["Cents"] | null;
            variants: components["schemas"]["MenuVariant"][];
            option_groups: components["schemas"]["PublicOptionGroup"][];
            price_rules: components["schemas"]["PriceRule"][];
        };
        /** @description Una pregunta al pedir (marisco, sabor, picor), con cuántas respuestas acepta. */
        PublicOptionGroup: {
            id: components["schemas"]["Uuid"];
            name: string;
            /** @description Cuántas respuestas hay que elegir como mínimo (0 = opcional). */
            min: number;
            /** @description Cuántas como máximo. */
            max: number;
            /** @description La opción que ya viene elegida si no se elige otra («sin picante»); nula si no hay. */
            default_option_id: components["schemas"]["Uuid"] | null;
            /** @description Si la misma opción se puede elegir varias veces («3 de pastor» en un combo). */
            allow_repeats: boolean;
            /** @description Las presentaciones a las que aplica; nulo = a todas. */
            variant_ids: components["schemas"]["Uuid"][] | null;
            options: components["schemas"]["PublicOption"][];
        };
        PublicOption: {
            id: components["schemas"]["Uuid"];
            name: string;
            /** @description Recargo de la opción, con IVA incluido (0 si no tiene). */
            price_delta_cents: components["schemas"]["Cents"];
            /** @description Agotada ese día: no se ofrece (CU-011). */
            sold_out: boolean;
        };
        /** @description Un carrito para cotizar (`POST /v1/branches/{branch_id}/quotes`). */
        QuoteRequest: {
            /** @description Día de entrega; hoy si se omite. No puede ser anterior al de hoy. */
            date?: components["schemas"]["BusinessDate"];
            items: components["schemas"]["QuoteItem"][];
        };
        /**
         * @description Un artículo del carrito. Es la misma entrada que los casos de `contracts/examples/pricing/`, con ids en vez de
         *     llaves: `variant_id` se puede omitir si el producto tiene una sola presentación; `options` lleva, por cada grupo,
         *     las opciones elegidas (repetidas solo si el grupo lo permite); un grupo que se omite toma su opción por omisión.
         */
        QuoteItem: {
            product_id: components["schemas"]["Uuid"];
            variant_id?: components["schemas"]["Uuid"];
            /** @description `{ "<group_id>": ["<option_id>", …] }`. */
            options?: {
                [key: string]: components["schemas"]["Uuid"][];
            };
            /**
             * @description De 1 a 999 (`MAX_QUANTITY`); fuera de eso, `INVALID_QUANTITY`.
             * @default 1
             */
            quantity: number;
        };
        /** @description El precio de un carrito, calculado por el servidor. No guarda nada ni aparta precio. */
        Quote: {
            currency: components["schemas"]["Currency"];
            business_date: components["schemas"]["BusinessDate"];
            menu_version: number;
            /** @description La suma de los artículos, con IVA incluido. Sin envío ni propina (llegan en la 1.4). */
            subtotal_cents: components["schemas"]["Cents"];
            /** @description Un renglón por artículo, en el mismo orden del carrito. */
            items: components["schemas"]["QuotedItem"][];
        };
        QuotedItem: {
            /** @description El precio de una unidad (la regla más los recargos de las opciones). */
            unit_price_cents: components["schemas"]["Cents"];
            /** @description `unit_price_cents × quantity`. */
            line_total_cents: components["schemas"]["Cents"];
            /** @description La regla que se aplicó. */
            price_rule_id: components["schemas"]["Uuid"];
        };
        /** @description El menú completo de la empresa para editarlo (`GET /v1/menu`). */
        AdminMenu: {
            /** @description La versión actual; nula si la empresa todavía no guarda ninguna. */
            menu_version: number | null;
            /** @description En el orden en que se muestran. */
            categories: components["schemas"]["MenuCategory"][];
            /** @description Todos los productos, ordenados por categoría y por `sort`. */
            products: components["schemas"]["MenuProduct"][];
        };
        /** @description Una sección del menú (Ceviches, Micheladas…). */
        MenuCategory: {
            id: components["schemas"]["Uuid"];
            name: string;
            /** @description Posición en el menú (se cambia con `PUT /v1/menu/categories/order`). */
            sort: number;
            archived_at: components["schemas"]["Timestamp"] | null;
        };
        CategoryInput: {
            /** @description Único entre las secciones vigentes de la empresa (si no, `NAME_IN_USE`). No puede ser solo espacios ni llevar caracteres de control; los espacios de las orillas se quitan al guardar. */
            name: string;
        };
        CategoryOrder: {
            /** @description Todas las categorías activas, en el orden nuevo. */
            category_ids: components["schemas"]["Uuid"][];
        };
        CategoryList: {
            /** @description La versión que creó el cambio. */
            menu_version: number;
            data: components["schemas"]["MenuCategory"][];
        };
        CategorySaved: {
            /** @description La versión que creó el cambio. */
            menu_version: number;
            category: components["schemas"]["MenuCategory"];
        };
        /** @description Un producto completo, como lo edita el administrador. Solo trae las piezas activas. */
        MenuProduct: {
            id: components["schemas"]["Uuid"];
            category_id: components["schemas"]["Uuid"];
            name: string;
            description: string | null;
            station_kind: components["schemas"]["StationKind"];
            tax_profile_id: components["schemas"]["Uuid"];
            image_url: string | null;
            /** @description Si está a la venta. Un producto inactivo no se ofrece en ninguna sucursal, pero sigue en el editor. */
            active: boolean;
            /** @description Posición dentro de su categoría. */
            sort: number;
            archived_at: components["schemas"]["Timestamp"] | null;
            updated_at: components["schemas"]["Timestamp"];
            /** @description En el orden en que se muestran. */
            variants: components["schemas"]["MenuVariant"][];
            /** @description En el orden en que se preguntan. */
            option_groups: components["schemas"]["MenuOptionGroup"][];
            /** @description Solo las reglas activas. */
            price_rules: components["schemas"]["PriceRule"][];
        };
        MenuOptionGroup: {
            id: components["schemas"]["Uuid"];
            name: string;
            min: number;
            max: number;
            default_option_id: components["schemas"]["Uuid"] | null;
            allow_repeats: boolean;
            /** @description Las presentaciones a las que aplica; nulo = a todas. */
            variant_ids: components["schemas"]["Uuid"][] | null;
            /** @description En el orden en que se muestran. */
            options: components["schemas"]["MenuOption"][];
        };
        MenuOption: {
            id: components["schemas"]["Uuid"];
            name: string;
            price_delta_cents: components["schemas"]["Cents"];
        };
        /**
         * @description Un producto completo, como lo manda el editor (`createProduct`, `saveProduct`, `validateProduct`). El orden de
         *     cada lista es el orden en que se muestra. Cada pieza lleva su id: el de una existente, o un UUIDv7 nuevo que
         *     genera el cliente. Las referencias (`variant_id`, `group_id`, `option_id`, `default_option_id`, `variant_ids`)
         *     apuntan a piezas de **este mismo documento**; una que apunte a otra parte es un problema de la validación
         *     (`CONDITION_UNKNOWN_OPTION`, `GROUP_UNKNOWN_VARIANT`…). El cuerpo puede medir hasta 1 MiB (el resto de la API,
         *     64 KiB).
         */
        ProductInput: {
            category_id: components["schemas"]["Uuid"];
            /** @description Único entre los productos de la empresa; si no, `400 VALIDATION_FAILED` con `NAME_IN_USE`. No puede ser solo espacios ni llevar caracteres de control; los espacios de las orillas se quitan al guardar. */
            name: string;
            /**
             * @description Lo que ve el cliente debajo del nombre. Puede tener varias líneas: admite saltos de línea y tabuladores,
             *     pero no otros caracteres de control. Los espacios de las orillas se quitan al guardar, y una descripción
             *     vacía (o de solo espacios) se guarda como `null`.
             */
            description: string | null;
            /**
             * @description Si cambia, las sucursales que le habían elegido una estación del tipo anterior vuelven a la de siempre de su
             *     tipo (`BranchProduct.station_id` nulo); las que eligieron una del tipo nuevo la conservan.
             */
            station_kind: components["schemas"]["StationKind"];
            tax_profile_id: components["schemas"]["Uuid"];
            /**
             * @description Dirección `https` de la foto, que el editor muestra en su vista previa. Subir fotos a Umami llega en la
             *     1.6.1, con su ADR.
             */
            image_url: string | null;
            active: boolean;
            sort: number;
            variants: components["schemas"]["MenuVariant"][];
            option_groups: components["schemas"]["OptionGroupInput"][];
            price_rules: components["schemas"]["PriceRule"][];
        };
        /** @description Un grupo de opciones dentro de `ProductInput`. `min` y `max` se revisan en la validación. */
        OptionGroupInput: {
            id: components["schemas"]["Uuid"];
            /**
             * @description Único entre los grupos vigentes del producto (si no, `NAME_IN_USE`); dos grupos pueden intercambiar sus
             *     nombres en un mismo guardado. No puede ser solo espacios ni llevar caracteres de control; los espacios de las orillas se quitan al guardar.
             */
            name: string;
            min: number;
            max: number;
            default_option_id: components["schemas"]["Uuid"] | null;
            allow_repeats: boolean;
            variant_ids: components["schemas"]["Uuid"][] | null;
            options: {
                id: components["schemas"]["Uuid"];
                /**
                 * @description Único entre las opciones vigentes del grupo (si no, `NAME_IN_USE`); dos opciones pueden
                 *     intercambiar sus nombres en un mismo guardado. No puede ser solo espacios ni llevar caracteres de control; los espacios de las orillas se quitan al guardar.
                 */
                name: string;
                price_delta_cents: components["schemas"]["Cents"];
            }[];
        };
        /** @description El producto como quedó guardado, con los ids finales, y los avisos que no impidieron guardarlo. */
        ProductSaved: {
            /** @description La versión que creó el cambio. */
            menu_version: number;
            product: components["schemas"]["MenuProduct"];
            /** @description Solo avisos (`severity: warning`); con un error no se habría guardado. */
            problems: components["schemas"]["MenuProblem"][];
        };
        /**
         * @description `error`: el menú no se puede guardar así. `warning`: se puede, pero el administrador debe saberlo.
         * @enum {string}
         */
        MenuProblemSeverity: "error" | "warning";
        /**
         * @description Qué encontró la validación del menú (`catalog.Validate`, `backend/internal/catalog/validate.go`; la prueba del
         *     contrato comprueba que sean los mismos). El editor decide por el código y marca la pieza con los ids del problema.
         * @enum {string}
         */
        MenuProblemCode: "PRODUCT_WITHOUT_VARIANTS" | "GROUP_INVALID_RANGE" | "GROUP_WITHOUT_OPTIONS" | "GROUP_NOT_ENOUGH_OPTIONS" | "DEFAULT_OPTION_NOT_IN_GROUP" | "GROUP_UNKNOWN_VARIANT" | "RULE_INVALID_PRICE" | "RULE_UNKNOWN_VARIANT" | "CONDITION_UNKNOWN_GROUP" | "CONDITION_UNKNOWN_OPTION" | "CONDITION_INVALID" | "AMBIGUOUS_RULES" | "PRODUCT_NOT_OFFERED" | "VARIANT_NOT_OFFERED" | "UNPRICED_COMBINATIONS" | "RULE_NEVER_MATCHES" | "TOO_MANY_COMBINATIONS" | "BRANCH_UNKNOWN_PRODUCT" | "BRANCH_OVERRIDE_UNKNOWN_RULE" | "BRANCH_OVERRIDE_INVALID_PRICE";
        /** @description Un problema del menú, con los ids de lo que hay que corregir (nulos si no aplican). */
        MenuProblem: {
            severity: components["schemas"]["MenuProblemSeverity"];
            code: components["schemas"]["MenuProblemCode"];
            /** @description Qué pasa y qué hacer, en español, para el administrador. */
            message: string;
            /** @description Nulo si el producto todavía no existe (revisar o crear) o el problema es de una sucursal. */
            product_id: components["schemas"]["Uuid"] | null;
            variant_id: components["schemas"]["Uuid"] | null;
            group_id: components["schemas"]["Uuid"] | null;
            option_id: components["schemas"]["Uuid"] | null;
            branch_id: components["schemas"]["Uuid"] | null;
            /** @description Las reglas involucradas (las que se traslapan, la que nunca coincide…). */
            rule_ids: components["schemas"]["Uuid"][];
        };
        MenuValidation: {
            /** @description `true` si no hay ningún error (puede haber avisos). */
            valid: boolean;
            problems: components["schemas"]["MenuProblem"][];
        };
        /**
         * @description Perfil de impuestos de un producto (`tax_profiles`): si es objeto de impuesto (`c_ObjetoImp`) y qué impuestos
         *     traslada, en orden de cálculo.
         */
        TaxProfile: {
            id: components["schemas"]["Uuid"];
            name: string;
            /** @description Clave de `c_ObjetoImp` (01 no objeto de impuesto, 02 sí objeto…). */
            tax_object_code: string;
            /** @description Si los precios ya incluyen los impuestos (ADR-0012). */
            included_in_price: boolean;
            lines: components["schemas"]["TaxProfileLine"][];
        };
        /** @description Un impuesto que traslada el perfil (`tax_profile_lines`). */
        TaxProfileLine: {
            /** @description Clave de `c_Impuesto` (002 IVA, 003 IEPS). */
            tax_code: string;
            /**
             * @description Clave de `c_TipoFactor`.
             * @enum {string}
             */
            factor_type: "Tasa" | "Cuota" | "Exento";
            /** @description La tasa o cuota en millonésimas (0.160000 = 160000); nula si es Exento. */
            rate_micros: number | null;
        };
        /**
         * @description Con qué formato se guardó la versión (P-059). `umami.menu/1`: el documento de `MenuVersionData`, que se puede
         *     restaurar. `seed`: la que guardó la semilla de la 1.1.4 (el `catalog.json` tal cual, con llaves de texto); no se
         *     puede restaurar.
         * @enum {string}
         */
        MenuVersionFormat: "umami.menu/1" | "seed";
        /** @description Una versión del historial del menú, sin su contenido. */
        MenuVersionSummary: {
            version: number;
            /** @description Qué cambió («Se guardó Ceviche», «Restaurada de la versión 4»); lo escribe el servidor. */
            label: string | null;
            format: components["schemas"]["MenuVersionFormat"];
            /** @description Si se puede restaurar (hoy, si su formato es `umami.menu/1` y no es la versión actual). */
            restorable: boolean;
            /** @description Quién guardó; nulo si fue la semilla o el sistema. */
            published_by: components["schemas"]["PersonRef"] | null;
            created_at: components["schemas"]["Timestamp"];
        };
        /** @description Una versión del menú con su contenido (los mismos campos que `MenuVersionSummary`, más `data`). */
        MenuVersion: {
            version: number;
            label: string | null;
            format: components["schemas"]["MenuVersionFormat"];
            restorable: boolean;
            published_by: components["schemas"]["PersonRef"] | null;
            created_at: components["schemas"]["Timestamp"];
            /** @description El contenido; nulo en una versión de la semilla. */
            data: components["schemas"]["MenuVersionData"] | null;
        };
        /**
         * @description Lo que guarda una versión en formato `umami.menu/1` (`menu_snapshots.data`): el menú de la empresa (todo lo no
         *     archivado, también los productos inactivos, con sus ids y solo sus reglas activas) y los ajustes de cada
         *     sucursal. Restaurarla deja todo como aquí.
         */
        MenuVersionData: {
            /** @constant */
            format: "umami.menu/1";
            categories: components["schemas"]["MenuCategory"][];
            products: components["schemas"]["MenuProduct"][];
            branches: components["schemas"]["BranchMenuSnapshot"][];
        };
        MenuRestored: {
            /** @description La versión nueva que creó la restauración. */
            menu_version: number;
            /** @description La versión que se restauró. */
            restored_from: number;
            /** @description Los avisos del menú restaurado. */
            problems: components["schemas"]["MenuProblem"][];
        };
        /** @description La respuesta de un cambio que no devuelve otra cosa. */
        MenuChange: {
            /** @description La versión que creó el cambio. */
            menu_version: number;
        };
        /** @description El ajuste de un producto en una sucursal (`branch_products`). */
        BranchProduct: {
            product_id: components["schemas"]["Uuid"];
            /** @description `false` si la sucursal no lo vende. */
            enabled: boolean;
            /** @description Dónde se prepara aquí; nulo = la estación por omisión de su tipo. */
            station_id: components["schemas"]["Uuid"] | null;
            /** @description Otra posición en el menú de esta sucursal; nula = la de la empresa. */
            sort: number | null;
        };
        /** @description Otro precio para una regla en una sucursal (`branch_price_overrides`). */
        PriceOverride: {
            rule_id: components["schemas"]["Uuid"];
            price_cents: components["schemas"]["Cents"];
        };
        /** @description Los ajustes del menú de una sucursal. */
        BranchMenuSnapshot: {
            branch_id: components["schemas"]["Uuid"];
            /** @description Solo los productos con algún ajuste. */
            products: components["schemas"]["BranchProduct"][];
            price_overrides: components["schemas"]["PriceOverride"][];
        };
        /** @description Los ajustes del menú de la sucursal (como `BranchMenuSnapshot`) y la versión actual del menú. */
        BranchMenuSettings: {
            branch_id: components["schemas"]["Uuid"];
            menu_version: number | null;
            /** @description Solo los productos con algún ajuste. */
            products: components["schemas"]["BranchProduct"][];
            price_overrides: components["schemas"]["PriceOverride"][];
        };
        BranchProductInput: {
            enabled: boolean;
            station_id: components["schemas"]["Uuid"] | null;
            sort: number | null;
        };
        BranchProductSaved: {
            menu_version: number;
            product: components["schemas"]["BranchProduct"];
        };
        PriceOverrideInput: {
            price_cents: components["schemas"]["Cents"];
        };
        PriceOverrideSaved: {
            menu_version: number;
            price_override: components["schemas"]["PriceOverride"];
        };
        /** @description Dónde se prepara en la sucursal (`stations`). */
        Station: {
            id: components["schemas"]["Uuid"];
            branch_id: components["schemas"]["Uuid"];
            name: string;
            kind: components["schemas"]["StationKind"];
            /** @description Si sus comandas se marcan retrasadas. */
            late_enabled: boolean;
            /** @description A los cuántos minutos una comanda se considera retrasada (de fábrica, frío y caliente 20, barra 10). */
            late_after_minutes: number;
            sort: number;
            archived_at: components["schemas"]["Timestamp"] | null;
        };
        StationInput: {
            /** @description No puede ser solo espacios ni llevar caracteres de control; los espacios de las orillas se quitan al guardar. */
            name: string;
            kind: components["schemas"]["StationKind"];
            /** @default true */
            late_enabled: boolean;
            /** @description Si se omite, el valor de fábrica de su tipo. */
            late_after_minutes?: number;
            /** @description Si se omite, al final. */
            sort?: number;
        };
        /** @description Solo los campos que cambian; al menos uno. */
        StationUpdate: {
            /** @description No puede ser solo espacios ni llevar caracteres de control; los espacios de las orillas se quitan al guardar. */
            name?: string;
            late_enabled?: boolean;
            late_after_minutes?: number;
            sort?: number;
        };
        /** @description Un producto o una opción agotada en la sucursal (`availability_blocks`), por día de entrega. Trae uno de los dos. */
        AvailabilityBlock: {
            id: components["schemas"]["Uuid"];
            branch_id: components["schemas"]["Uuid"];
            product_id: components["schemas"]["Uuid"] | null;
            option_id: components["schemas"]["Uuid"] | null;
            /** @description Primer día de entrega en que está agotado. */
            from_date: components["schemas"]["BusinessDate"];
            /** @description Último día de entrega en que está agotado; nulo = hasta que alguien lo regrese. */
            to_date: components["schemas"]["BusinessDate"] | null;
            reason: string | null;
            created_by: components["schemas"]["PersonRef"] | null;
            created_at: components["schemas"]["Timestamp"];
            /** @description Cuándo se regresó antes de tiempo; nulo si sigue. */
            archived_at: components["schemas"]["Timestamp"] | null;
        };
        /** @description Qué se agota y hasta cuándo. Al menos un producto o una opción. */
        AvailabilityBlockRequest: {
            /** @description Desde qué día de entrega; hoy si se omite. No puede ser anterior al de hoy. */
            date?: components["schemas"]["BusinessDate"];
            /**
             * @description `end_of_day`: solo ese día (se reactiva solo al día siguiente). `until_reactivated`: hasta que alguien lo regrese.
             * @enum {string}
             */
            until: "end_of_day" | "until_reactivated";
            product_ids?: components["schemas"]["Uuid"][];
            option_ids?: components["schemas"]["Uuid"][];
            /** @description Por qué («se acabó el pulpo»). */
            reason?: string;
        } | {
            product_ids: unknown;
        } | {
            option_ids: unknown;
        };
        /** @description Metadatos de una lista paginada por cursor. Toda lista responde `{ "data": [...], "page": {...} }`. */
        Page: {
            /** @description Cursor para pedir la página siguiente; `null` en la última. */
            next_cursor: string | null;
            /** @description Si hay más elementos después de esta página. */
            has_more: boolean;
        };
        /**
         * @description Dirección pública de una sucursal (ADR-0029): de 3 a 40 letras minúsculas sin acentos, números y guiones
         *     sueltos, sin guion al principio ni al final. Única en todo Umami. Algunas palabras están reservadas.
         * @example el-machin
         */
        StorefrontSlugValue: string;
        /**
         * @description Color del restaurante en hexadecimal, en minúsculas (`#rrggbb`). Si tiene poco contraste, la página lo usa solo de adorno.
         * @example #0e7490
         */
        BrandColor: string;
        /** @description La marca del restaurante (de la empresa), como se ve en la página. */
        StorefrontRestaurant: {
            /** @description El nombre del restaurante (`companies.name`). */
            name: string;
            /** @description Dirección `https` del logo; nula si no tiene (la página muestra el nombre). */
            logo_url: string | null;
            /** @description Nulo si no tiene; la página usa el acento de Umami. */
            brand_color: components["schemas"]["BrandColor"] | null;
        };
        /** @description La sucursal de la página. */
        StorefrontBranch: {
            id: components["schemas"]["Uuid"];
            name: string;
            address: string | null;
            phone: string | null;
            /**
             * @description Dónde está la sucursal: ahí se abre el mapa para elegir a dónde se lleva el pedido. Es pública, como la
             *     dirección. Nula si no se ha capturado.
             */
            location: components["schemas"]["GeoPoint"] | null;
        };
        /** @description Otra sucursal del mismo restaurante que tiene página. */
        StorefrontLink: {
            slug: components["schemas"]["StorefrontSlugValue"];
            name: string;
        };
        /** @description La página de pedidos de una sucursal (`GET /v1/storefronts/{slug}`, ADR-0029). */
        Storefront: {
            slug: components["schemas"]["StorefrontSlugValue"];
            restaurant: components["schemas"]["StorefrontRestaurant"];
            branch: components["schemas"]["StorefrontBranch"];
            /** @description Las otras sucursales del restaurante con página, por nombre; vacía si es la única. */
            other_branches: components["schemas"]["StorefrontLink"][];
            menu: components["schemas"]["PublicMenu"];
        };
        /** @description Una sucursal no archivada y su dirección pública. */
        StorefrontBranchSetting: {
            branch_id: components["schemas"]["Uuid"];
            name: string;
            /** @description Nula si la sucursal no tiene página. */
            slug: components["schemas"]["StorefrontSlugValue"] | null;
        };
        /** @description La marca de la empresa y la dirección de cada sucursal (`GET /v1/storefront`). */
        StorefrontSettings: {
            restaurant: components["schemas"]["StorefrontRestaurant"];
            branches: components["schemas"]["StorefrontBranchSetting"][];
        };
        /** @description Solo los campos que cambian; al menos uno. `null` quita el logo o el color. */
        StorefrontBrandUpdate: {
            /** @description Dirección `https` del logo (hasta 2048 caracteres), que empieza con `https://` en minúsculas y no lleva espacios. */
            logo_url?: string | null;
            /** @description `#rrggbb`; se aceptan mayúsculas y se guarda en minúsculas. */
            brand_color?: string | null;
        };
        BranchStorefrontInput: {
            /** @description La dirección nueva (se aceptan mayúsculas y se guarda en minúsculas) o `null` para quitar la página. */
            slug: string | null;
        };
        /** @description La dirección pública de una sucursal. */
        BranchStorefront: {
            branch_id: components["schemas"]["Uuid"];
            slug: components["schemas"]["StorefrontSlugValue"] | null;
        };
        /**
         * @description Las modalidades de un pedido en línea (`ServiceMode` sin comer aquí).
         * @enum {string}
         */
        OnlineServiceMode: "pickup" | "delivery";
        /**
         * @description Cómo va a pagar el cliente. La tarjeta y el pago en línea llegan en la 3.2.
         * @enum {string}
         */
        PaymentMethod: "cash" | "transfer";
        /**
         * @description Cuándo paga: por adelantado (`prepay`, la orden espera la transferencia antes de pasar a cocina) o al recibir
         *     (`on_receipt`).
         * @enum {string}
         */
        PaymentTiming: "prepay" | "on_receipt";
        /**
         * @description Hora del reloj de la sucursal, de 00:00 a 23:59.
         * @example 13:30
         */
        LocalTime: string;
        /** @description Cómo y cuándo paga el cliente. */
        PaymentChoice: {
            method: components["schemas"]["PaymentMethod"];
            timing: components["schemas"]["PaymentTiming"];
        };
        /**
         * @description Una forma de pago que la sucursal acepta en una modalidad. El efectivo siempre es al recibir: `cash` con `prepay`
         *     es `400 VALIDATION_FAILED` al guardar.
         */
        PaymentOption: {
            service_mode: components["schemas"]["OnlineServiceMode"];
            method: components["schemas"]["PaymentMethod"];
            timing: components["schemas"]["PaymentTiming"];
        };
        /** @description Una hora que se puede elegir. */
        OrderSlot: {
            /** @description El instante; es lo que se manda en `scheduled_for`. */
            starts_at: components["schemas"]["Timestamp"];
            /** @description La misma hora en el reloj de la sucursal, para mostrarla. */
            local_time: components["schemas"]["LocalTime"];
        };
        /** @description Un día con al menos una hora disponible. */
        OrderDay: {
            date: components["schemas"]["BusinessDate"];
            /** @description Las horas, en orden. */
            slots: components["schemas"]["OrderSlot"][];
        };
        /** @description Cuándo se puede pedir en una modalidad. */
        OrderModeSlots: {
            service_mode: components["schemas"]["OnlineServiceMode"];
            /** @description Si ahora se acepta «lo antes posible». */
            asap_available: boolean;
            /** @description Los días con horas disponibles, en orden; vacío si no hay ninguno. */
            days: components["schemas"]["OrderDay"][];
            /**
             * @description Los días que tienen horario en esta modalidad y se podrían programar, pero ahora no, en orden. Un día sin
             *     horario no aparece. En pausa va vacía: el motivo es la pausa.
             */
            unavailable_days: components["schemas"]["UnavailableDay"][];
        };
        /** @description Un día con horario que ahora no se puede elegir, y por qué. Si aplica más de un motivo, va el primero. */
        UnavailableDay: {
            date: components["schemas"]["BusinessDate"];
            /**
             * @description `closed`: la sucursal cerró ese día. `past_cutoff`: ya pasó la hora de corte (`cutoff_time`) del día anterior.
             *     `no_slots_left`: ya no queda ninguna hora con tiempo para prepararla (casi siempre, hoy).
             * @enum {string}
             */
            reason: "closed" | "past_cutoff" | "no_slots_left";
            /** @description Con `past_cutoff`, desde cuándo se puede otra vez: cuando empieza ese día de operación. Nulo en los demás. */
            available_from: components["schemas"]["Timestamp"] | null;
        };
        /** @description Lo que el cliente puede elegir al pedir (`GET /v1/branches/{branch_id}/order-slots`). */
        OrderSlots: {
            branch_id: components["schemas"]["Uuid"];
            /**
             * @description Zona horaria de la sucursal (IANA).
             * @example America/Mexico_City
             */
            timezone: string;
            /** @description La hora del servidor. */
            now: components["schemas"]["Timestamp"];
            /** @description El día de operación de hoy. */
            business_date: components["schemas"]["BusinessDate"];
            /** @description Si la sucursal pausó los pedidos en línea. */
            paused: boolean;
            /** @description Hasta qué hora del día anterior se puede pedir para un día; `null` si no hay corte. */
            cutoff_time: components["schemas"]["LocalTime"] | null;
            payment_options: components["schemas"]["PaymentOption"][];
            /** @description Las modalidades que tienen algún horario configurado. */
            modes: components["schemas"]["OrderModeSlots"][];
        };
        /** @description Un rango de un día de operación en que se reciben pedidos de una modalidad. */
        ServiceHours: {
            /** @description Día de operación, de 0 (domingo) a 6 (sábado). */
            weekday: number;
            service_mode: components["schemas"]["OnlineServiceMode"];
            /** @description La primera hora que se ofrece. */
            starts_at: components["schemas"]["LocalTime"];
            /** @description Hasta cuándo, incluida; si es menor que `starts_at`, es del día siguiente del calendario. */
            ends_at: components["schemas"]["LocalTime"];
            /** @description Cada cuántos minutos se ofrece una hora. */
            slot_minutes: number;
        };
        /** @description La configuración que edita el administrador, completa. */
        OnlineOrderingInput: {
            /**
             * @description Hasta qué hora del día de operación anterior se puede pedir para un día; `null` si no hay corte. No aplica a
             *     los pedidos del mismo día.
             */
            cutoff_time: components["schemas"]["LocalTime"] | null;
            /**
             * @description Minutos de preparación (30 de fábrica): la anticipación mínima de una hora de hoy y cuánto antes pasa a cocina
             *     un pedido programado (CU-010).
             */
            prep_minutes: number;
            /** @description Con cuántos días de anticipación se puede programar (14 de fábrica; 0 = solo hoy). */
            max_days_ahead: number;
            /** @description Las formas de pago aceptadas, sin repetir. */
            payment_options: components["schemas"]["PaymentOption"][];
            /** @description Los rangos; vacío si no se reciben pedidos en línea. */
            hours: components["schemas"]["ServiceHours"][];
            /** @description La cuenta que ven quienes pagan por transferencia; `null` si no se ha puesto. */
            transfer_account: components["schemas"]["TransferAccount"] | null;
            /**
             * @description El WhatsApp de la sucursal para sus clientes; `null` si no tiene, y entonces no se ofrece escribirle. Es aparte
             *     del teléfono de la sucursal, que puede ser fijo.
             */
            whatsapp_phone: components["schemas"]["WhatsappPhone"] | null;
        };
        /** @description La cuenta de la sucursal para recibir transferencias. La ve cualquier cliente que paga así. */
        TransferAccount: {
            /** @description El banco, como lo busca el cliente en su app. Se guarda sin espacios en las orillas. */
            bank_name: string;
            /** @description El titular, como aparece al transferir. Se guarda sin espacios en las orillas. */
            holder_name: string;
            /** @description La CLABE interbancaria, 18 dígitos sin espacios. El último es su dígito verificador y se comprueba. */
            clabe: string;
        };
        /**
         * @description Un número de WhatsApp con código de país, sin espacios (E.164).
         * @example +523120000000
         */
        WhatsappPhone: string;
        /** @description La configuración de los pedidos en línea de una sucursal, con la pausa y los días cerrados. */
        OnlineOrdering: {
            /**
             * @description Hasta qué hora del día de operación anterior se puede pedir para un día; `null` si no hay corte. No aplica a
             *     los pedidos del mismo día.
             */
            cutoff_time: components["schemas"]["LocalTime"] | null;
            /**
             * @description Minutos de preparación (30 de fábrica): la anticipación mínima de una hora de hoy y cuánto antes pasa a cocina
             *     un pedido programado (CU-010).
             */
            prep_minutes: number;
            /** @description Con cuántos días de anticipación se puede programar (14 de fábrica; 0 = solo hoy). */
            max_days_ahead: number;
            /** @description Las formas de pago aceptadas, sin repetir. */
            payment_options: components["schemas"]["PaymentOption"][];
            /** @description Los rangos; vacío si no se reciben pedidos en línea. */
            hours: components["schemas"]["ServiceHours"][];
            /** @description La cuenta que ven quienes pagan por transferencia; `null` si no se ha puesto. */
            transfer_account: components["schemas"]["TransferAccount"] | null;
            /**
             * @description El WhatsApp de la sucursal para sus clientes; `null` si no tiene, y entonces no se ofrece escribirle. Es aparte
             *     del teléfono de la sucursal, que puede ser fijo.
             */
            whatsapp_phone: components["schemas"]["WhatsappPhone"] | null;
            paused: boolean;
            /** @description Los días cerrados de hoy en adelante, en orden. */
            closed_days: components["schemas"]["ClosedDay"][];
        };
        ClosedDay: {
            date: components["schemas"]["BusinessDate"];
            reason: string | null;
        };
        ClosedDayInput: {
            /** @description Por qué se cierra («Navidad»), para el personal; `null` si no se dice. */
            reason: string | null;
        };
        /**
         * @description Nota libre para el restaurante, hasta 200 caracteres. Se guarda sin espacios en las orillas; vacía es `null`. No
         *     lleva caracteres de control, salvo saltos de línea y tabuladores.
         */
        OrderNotes: string | null;
        /** @description Un artículo del pedido. Es un `QuoteItem` con su nota para la cocina (CU-042). */
        OnlineOrderItemInput: {
            product_id: components["schemas"]["Uuid"];
            variant_id?: components["schemas"]["Uuid"];
            /** @description `{ "<group_id>": ["<option_id>", …] }`, como en `QuoteItem`. */
            options?: {
                [key: string]: components["schemas"]["Uuid"][];
            };
            /** @default 1 */
            quantity: number;
            notes?: components["schemas"]["OrderNotes"];
        };
        /** @description Un pedido de la web (`POST /v1/branches/{branch_id}/orders`). */
        OnlineOrderInput: {
            service_mode: components["schemas"]["OnlineServiceMode"];
            /** @description Una hora de `getOrderSlots` (`starts_at`), o `null` para «lo antes posible». */
            scheduled_for: components["schemas"]["Timestamp"] | null;
            /** @description Quién pide. */
            customer: {
                name: string;
                /**
                 * @description Teléfono con 10 dígitos o más; se aceptan espacios, guiones, paréntesis y `+`. Al cliente lo identifican
                 *     los últimos 10 dígitos. Los espacios duros, guiones especiales y marcas invisibles que trae un número copiado de
                 *     los contactos se limpian al guardar; ya limpio, hasta 20 caracteres.
                 */
                phone: string;
            };
            /** @description A dónde se lleva. Obligatorio a domicilio; para recoger no va. */
            delivery?: {
                address: string;
                /** @description Señas para encontrar el domicilio. */
                references?: string | null;
                /** @description Lo que el cliente marcó en el mapa; `null` si no lo marcó, y entonces el envío queda por confirmar. */
                location: components["schemas"]["GeoPoint"] | null;
                /**
                 * @description El envío que vio el cliente (`createDeliveryQuote`); `null` si vio «Por confirmar». Si no es el del
                 *     servidor, `DELIVERY_FEE_CHANGED`. Es obligatorio para que nadie envíe sin saber qué se le va a cobrar.
                 */
                expected_fee_cents: components["schemas"]["Cents"] | null;
            };
            payment: components["schemas"]["PaymentChoice"];
            notes?: components["schemas"]["OrderNotes"];
            /** @description El total de los artículos que vio el cliente, sin envío. Si no es el del servidor, `PRICE_CHANGED`. */
            expected_items_total_cents: components["schemas"]["Cents"];
            /**
             * @description El enlace de seguimiento de esta orden: `umr_` y 32 bytes al azar en base64url, generados por la app con un
             *     generador criptográfico. Quien lo tenga puede ver el pedido, así que no se reutiliza ni se registra.
             */
            tracking_token: string;
            items: components["schemas"]["OnlineOrderItemInput"][];
        };
        /** @description Una opción elegida, con el nombre que tenía al pedir. */
        OnlineOrderOption: {
            group_name: string;
            option_name: string;
            /** @description Cuántas veces se eligió (más de una solo si el grupo permite repetir). */
            quantity: number;
        };
        /** @description Un artículo de la orden, con el nombre y el precio congelados. */
        OnlineOrderItem: {
            product_name: string;
            variant_name: string;
            options: components["schemas"]["OnlineOrderOption"][];
            quantity: number;
            unit_price_cents: components["schemas"]["Cents"];
            line_total_cents: components["schemas"]["Cents"];
            notes: components["schemas"]["OrderNotes"];
        };
        /** @description La orden como la ve quien la envió, sin ids internos ni su teléfono. */
        OnlineOrder: {
            /**
             * @description Prefijo de la sucursal, día de operación en que se recibió y número del día. No es el día de entrega.
             * @example MACH-20261223-001
             */
            folio: string;
            status: components["schemas"]["OrderStatus"];
            service_mode: components["schemas"]["OnlineServiceMode"];
            /** @description La hora elegida; `null` si es lo antes posible. */
            scheduled_for: components["schemas"]["Timestamp"] | null;
            payment: components["schemas"]["PaymentChoice"];
            notes: components["schemas"]["OrderNotes"];
            currency: components["schemas"]["Currency"];
            /** @description La suma de los artículos. */
            items_total_cents: components["schemas"]["Cents"];
            /** @description El envío; `null` a domicilio mientras esté por confirmar (`createOnlineOrder`) y `0` para recoger. */
            delivery_fee_cents: components["schemas"]["Cents"] | null;
            /** @description Los artículos más el envío, si ya se conoce. */
            total_cents: components["schemas"]["Cents"];
            created_at: components["schemas"]["Timestamp"];
            items: components["schemas"]["OnlineOrderItem"][];
        };
        /** @description La sucursal que prepara el pedido, con lo necesario para volver a su página o escribirle. */
        TrackedBranch: {
            name: string;
            /** @description Su dirección pública; `null` si ya no tiene página. */
            slug: components["schemas"]["StorefrontSlugValue"] | null;
            address: string | null;
            phone: string | null;
            /**
             * @description El WhatsApp de la sucursal para sus clientes; `null` si no tiene, y entonces no se ofrece escribirle. Es aparte
             *     del teléfono de la sucursal, que puede ser fijo.
             */
            whatsapp_phone: components["schemas"]["WhatsappPhone"] | null;
        };
        /** @description Un artículo del pedido, con el nombre y el precio congelados y sin la nota del cliente. */
        TrackedItem: {
            product_name: string;
            variant_name: string;
            options: components["schemas"]["OnlineOrderOption"][];
            quantity: number;
            line_total_cents: components["schemas"]["Cents"];
        };
        /** @description La hora estimada, como un rango («entre 14:00 y 14:10») de hasta 3 horas. `to` no puede ser antes que `from` ni haber pasado ya. */
        PromisedTime: {
            from: components["schemas"]["Timestamp"];
            to: components["schemas"]["Timestamp"];
        };
        OrderPromiseInput: {
            promised: components["schemas"]["PromisedTime"];
        };
        OrderReasonInput: {
            /** @description Por qué, en una frase. Cada ruta dice si el cliente la ve. */
            reason: string;
        };
        CashInput: {
            /** @description Si ya se recibió el efectivo del pedido. Solo cuenta en un pedido que se paga en efectivo. */
            cash_received: boolean;
        };
        /**
         * @description Lo que se puede hacer con un pedido; cada una es una ruta `POST …/orders/{order_id}/…`.
         * @enum {string}
         */
        OrderAction: "confirm" | "reject" | "change_promised_time" | "release" | "start_preparing" | "mark_ready" | "back_to_preparing" | "request_courier" | "send_out" | "deliver" | "fail_delivery" | "cancel" | "collect_cash" | "confirm_transfer" | "transfer_not_arrived" | "switch_to_cash" | "confirm_refund";
        /** @description Algo que esta persona puede hacer ahora con el pedido. */
        AvailableAction: {
            action: components["schemas"]["OrderAction"];
            /**
             * @description La autorización del administrador que pide; `null` si ninguna. En `send_out` es la que pide si no se ha recibido el
             *     dinero.
             */
            requires_approval: components["schemas"]["ApprovalAction"] | null;
        };
        /**
         * @description Cómo va un pedido, sin datos personales: es lo que responde cada acción, y esa respuesta se guarda para repetirla
         *     (`Idempotency-Key`). El pedido completo lo da `getOrder`.
         */
        OrderProgress: {
            id: components["schemas"]["Uuid"];
            folio: string;
            status: components["schemas"]["OrderStatus"];
            /**
             * @description Sube con cada cambio del pedido, de su entrega o de sus pagos. La pantalla descarta una respuesta con una menor a la que
             *     ya enseña.
             */
            revision: number;
            /**
             * @description Cómo va su preparación. Hasta la 2.3 todos los artículos avanzan juntos, así que es el estado de todos. `draft` es que
             *     todavía no se manda a preparar.
             */
            kitchen_status: components["schemas"]["OrderItemStatus"];
            /** @description Cómo va su entrega; `null` si es para recoger. */
            delivery_status: components["schemas"]["DeliveryStatus"] | null;
            /** @description Si espera su transferencia por adelantado («Esperando transferencia»). Es una condición, no un estado. */
            held: boolean;
            /** @description La hora estimada; `null` hasta que se confirma. */
            promised: components["schemas"]["PromisedTime"] | null;
            /**
             * @description Lo que le falta recibir al restaurante. A domicilio y en efectivo no incluye el envío, que cobra el repartidor (CU-018). En
             *     un pedido rechazado o cancelado es `0`.
             */
            balance_cents: components["schemas"]["Cents"];
            /** @description Lo que falta devolverle al cliente de un pedido cancelado que ya se había pagado. */
            refund_cents: components["schemas"]["Cents"];
            /** @description Lo que esta persona puede hacer ahora con el pedido, según su estado y sus permisos. */
            available_actions: components["schemas"]["AvailableAction"][];
        };
        /**
         * @description Un pedido completo, para el personal (`getOrder`, `listOrders`). Trae datos personales del cliente. Los primeros campos son
         *     los de `OrderProgress`.
         */
        StaffOrder: {
            id: components["schemas"]["Uuid"];
            folio: string;
            status: components["schemas"]["OrderStatus"];
            /**
             * @description Sube con cada cambio del pedido, de su entrega o de sus pagos. La pantalla descarta una respuesta con una menor a la que
             *     ya enseña.
             */
            revision: number;
            /**
             * @description Cómo va su preparación. Hasta la 2.3 todos los artículos avanzan juntos, así que es el estado de todos. `draft` es que
             *     todavía no se manda a preparar.
             */
            kitchen_status: components["schemas"]["OrderItemStatus"];
            /** @description Cómo va su entrega; `null` si es para recoger. */
            delivery_status: components["schemas"]["DeliveryStatus"] | null;
            /** @description Si espera su transferencia por adelantado («Esperando transferencia»). Es una condición, no un estado. */
            held: boolean;
            /** @description La hora estimada; `null` hasta que se confirma. */
            promised: components["schemas"]["PromisedTime"] | null;
            /**
             * @description Lo que le falta recibir al restaurante. A domicilio y en efectivo no incluye el envío, que cobra el repartidor (CU-018). En
             *     un pedido rechazado o cancelado es `0`.
             */
            balance_cents: components["schemas"]["Cents"];
            /** @description Lo que falta devolverle al cliente de un pedido cancelado que ya se había pagado. */
            refund_cents: components["schemas"]["Cents"];
            /** @description Lo que esta persona puede hacer ahora con el pedido, según su estado y sus permisos. */
            available_actions: components["schemas"]["AvailableAction"][];
            channel: components["schemas"]["Channel"];
            service_mode: components["schemas"]["ServiceMode"];
            created_at: components["schemas"]["Timestamp"];
            /** @description El día de operación en que se entrega. */
            delivery_date: components["schemas"]["BusinessDate"];
            /** @description La hora elegida por el cliente; `null` si es lo antes posible. */
            scheduled_for: components["schemas"]["Timestamp"] | null;
            /**
             * @description La hora que se propone al confirmar: la que eligió el cliente, o ahora más los minutos de preparación de la sucursal.
             *     `null` si ya se confirmó.
             */
            suggested_time: components["schemas"]["PromisedTime"] | null;
            /** @description La zona horaria de la sucursal (IANA). */
            timezone: string;
            customer: components["schemas"]["OrderCustomer"];
            notes: components["schemas"]["OrderNotes"];
            payment: components["schemas"]["PaymentChoice"];
            currency: components["schemas"]["Currency"];
            items_total_cents: components["schemas"]["Cents"];
            /** @description El envío; `null` mientras esté por confirmar y `0` para recoger. */
            delivery_fee_cents: components["schemas"]["Cents"] | null;
            /** @description Los artículos más el envío, si ya se conoce. */
            total_cents: components["schemas"]["Cents"];
            items: components["schemas"]["OnlineOrderItem"][];
            /** @description A dónde va; `null` si es para recoger. */
            delivery: components["schemas"]["OrderDelivery"] | null;
            /** @description Los cobros y las devoluciones, del más viejo al más nuevo. */
            payments: components["schemas"]["OrderPayment"][];
            /** @description Quién lo confirmó («quién atendió»); `null` hasta entonces. */
            taken_by: components["schemas"]["PersonRef"] | null;
            /** @description Por qué se rechazó o se canceló. */
            reason: string | null;
            steps: components["schemas"]["OrderSteps"];
        };
        /** @description Quién pide, como lo escribió. Datos personales. */
        OrderCustomer: {
            name: string;
            phone: string;
        };
        /** @description A dónde se lleva y cómo salió su costo. El domicilio y el punto son datos personales. */
        OrderDelivery: {
            address: string;
            references: string | null;
            /** @description El punto que marcó el cliente; `null` si no lo marcó. */
            location: components["schemas"]["GeoPoint"] | null;
            distance_m: number | null;
            charged_km: number | null;
            /** @description Con qué tarifa se calculó; `null` si no se pudo calcular. */
            rate: ("normal" | "rain") | null;
            /** @description Cuántas veces se ha pedido repartidor. */
            attempts: number;
            /** @description Por qué no se pudo entregar la última vez. */
            failure_reason: string | null;
        };
        /** @description Un cobro (`sale`) o una devolución (`refund`) del pedido. */
        OrderPayment: {
            id: components["schemas"]["Uuid"];
            /** @enum {string} */
            kind: "sale" | "refund";
            method: components["schemas"]["PaymentMethod"];
            status: components["schemas"]["PaymentStatus"];
            /** @description La parte del consumo. */
            amount_cents: components["schemas"]["Cents"];
            /** @description La parte del envío, que se le paga al repartidor (CU-018). */
            delivery_fee_cents: components["schemas"]["Cents"];
            /**
             * @description Quién entregó el dinero; en una devolución, a quién se le regresa.
             * @enum {string}
             */
            received_from: "customer" | "courier";
            created_at: components["schemas"]["Timestamp"];
            confirmed_by: components["schemas"]["PersonRef"] | null;
            confirmed_at: components["schemas"]["Timestamp"] | null;
            /** @description Cuándo se revisó el banco por última vez sin encontrarla («Aún no llega»). */
            last_checked_at: components["schemas"]["Timestamp"] | null;
        };
        /** @description A qué hora pasó cada paso; `null` si todavía no. */
        OrderSteps: {
            /** @description Cuándo se confirmó. */
            confirmed_at: components["schemas"]["Timestamp"] | null;
            /** @description Cuándo se empezó a preparar. */
            preparing_at: components["schemas"]["Timestamp"] | null;
            /** @description Cuándo estuvo listo. */
            ready_at: components["schemas"]["Timestamp"] | null;
            /** @description Cuándo salió a entregarse; siempre `null` para recoger. */
            out_at: components["schemas"]["Timestamp"] | null;
            /** @description Cuándo se entregó. */
            delivered_at: components["schemas"]["Timestamp"] | null;
            /** @description Cuándo se rechazó o se canceló. */
            ended_at: components["schemas"]["Timestamp"] | null;
        };
        /** @description El pedido como lo ve quien tiene su enlace (`getOrderTracking`): sin datos de la persona ni ids internos. */
        OrderTracking: {
            folio: string;
            status: components["schemas"]["TrackingStatus"];
            /**
             * @description Sube con cada cambio del pedido que ve el cliente. La pantalla descarta una respuesta con una menor a la que ya
             *     enseña, para no regresar a un estado anterior. No es la `version` de los eventos, que es la de su formato.
             */
            revision: number;
            /** @description La hora del servidor, para decir «hoy» o «mañana» sin usar el reloj del celular. */
            now: components["schemas"]["Timestamp"];
            created_at: components["schemas"]["Timestamp"];
            /** @description La zona horaria de la sucursal (IANA); las horas se enseñan en ella. */
            timezone: string;
            /** @description El día de operación en que se entrega. */
            delivery_date: components["schemas"]["BusinessDate"];
            /** @description La hora elegida; `null` si es lo antes posible. */
            scheduled_for: components["schemas"]["Timestamp"] | null;
            service_mode: components["schemas"]["OnlineServiceMode"];
            restaurant: components["schemas"]["StorefrontRestaurant"];
            branch: components["schemas"]["TrackedBranch"];
            payment: components["schemas"]["PaymentChoice"];
            /** @description A dónde transferir; `null` si no paga así, si ya no le toca pagar o si la sucursal no ha puesto su cuenta. */
            transfer_account: components["schemas"]["TransferAccount"] | null;
            currency: components["schemas"]["Currency"];
            items_total_cents: components["schemas"]["Cents"];
            /** @description El envío; `null` a domicilio mientras esté por confirmar y `0` para recoger. */
            delivery_fee_cents: components["schemas"]["Cents"] | null;
            /** @description Los artículos más el envío, si ya se conoce. */
            total_cents: components["schemas"]["Cents"];
            items: components["schemas"]["TrackedItem"][];
            /** @description La hora estimada; `null` hasta que el restaurante confirma. */
            promised: components["schemas"]["PromisedTime"] | null;
            /**
             * @description Lo que le falta pagar al cliente, a quien le toque recibirlo: en efectivo a domicilio es el total hasta que se entrega,
             *     aunque el repartidor ya le haya pagado al restaurante. `null` mientras el envío esté por confirmar; `0` si ya pagó o si
             *     el pedido se rechazó o se canceló.
             */
            due_cents: components["schemas"]["Cents"] | null;
            /** @description Por qué se rechazó o se canceló, como lo escribió el restaurante. */
            reason: string | null;
            steps: components["schemas"]["OrderSteps"];
        };
        /**
         * @description Un punto del mapa en grados (WGS 84), como lo dan el GPS y los mapas. Se guarda con 6 decimales (unos 11 cm). El de un
         *     cliente es un dato personal.
         */
        GeoPoint: {
            lat: number;
            lng: number;
        };
        /**
         * @description Tarifa de envío, la normal o la de lluvia.
         * @enum {string}
         */
        DeliveryRateKind: "normal" | "rain";
        /** @description A dónde y para qué día (`POST /v1/branches/{branch_id}/delivery-quotes`). */
        DeliveryQuoteRequest: {
            location: components["schemas"]["GeoPoint"];
            /** @description Día de operación de la entrega; hoy si se omite. No puede ser anterior al de hoy. */
            date?: components["schemas"]["BusinessDate"];
        };
        /**
         * @description El costo del envío a un punto. `pending_reason` es nulo cuando hay precio; con `not_configured` no hay distancia,
         *     kilómetros ni tarifa.
         */
        DeliveryQuote: {
            currency: components["schemas"]["Currency"];
            /** @description El día de operación de la entrega. */
            business_date: components["schemas"]["BusinessDate"];
            /** @description Metros por calle, estimados con la línea recta y el factor de calles. */
            distance_m: number | null;
            /** @description Kilómetros que se cobran. */
            charged_km: number | null;
            rate: components["schemas"]["DeliveryRateKind"] | null;
            /** @description El envío; `null` si queda por confirmar. `0` es envío gratis. */
            fee_cents: components["schemas"]["Cents"] | null;
            /**
             * @description Por qué queda por confirmar. `beyond_max_distance`: más lejos que `max_km`, o a más de 200 km. `not_configured`: la
             *     sucursal no tiene ubicación o tarifario.
             * @enum {string|null}
             */
            pending_reason: "beyond_max_distance" | "not_configured" | null;
        };
        /** @description Un renglón del tarifario. */
        DeliveryRateBand: {
            /** @description Hasta cuántos kilómetros cobrados. */
            up_to_km: number;
            /** @description En centavos, hasta $10 000.00. */
            price_cents: number;
        };
        /** @description Una tabla del tarifario. */
        DeliveryRateTableInput: {
            /** @description Los renglones, de menor a mayor. */
            bands: components["schemas"]["DeliveryRateBand"][];
            /** @description En centavos, hasta $10 000.00. */
            extra_km_cents: number;
        };
        /** @description Una tabla del tarifario guardada; sin renglones si la sucursal nunca se configuró. */
        DeliveryRateTable: {
            bands: components["schemas"]["DeliveryRateBand"][];
            /** @description En centavos, hasta $10 000.00. */
            extra_km_cents: number;
        };
        /** @description El tarifario que edita el administrador, completo. */
        DeliverySettingsInput: {
            /** @description De dónde salen los pedidos. Es la ubicación de la sucursal y se ve en su página pública. */
            origin: components["schemas"]["GeoPoint"];
            /** @description Por cuánto se multiplica la línea recta para estimar la calle, en milésimos (1300 = 1.3, de fábrica). */
            street_factor_permille: number;
            /**
             * @description Hasta cuántos kilómetros cobrados tiene precio el envío; más lejos queda por confirmar. `null` = sin distancia
             *     máxima.
             */
            max_km: number | null;
            /** @description Cuánto dura encendida la tarifa de lluvia si nadie la apaga (120 de fábrica). */
            rain_minutes: number;
            normal: components["schemas"]["DeliveryRateTableInput"];
            /** @description La tabla de lluvia; `null` si la sucursal cobra siempre lo mismo. */
            rain: components["schemas"]["DeliveryRateTableInput"] | null;
        };
        /** @description El tarifario de envío de una sucursal. */
        DeliverySettings: {
            /** @description De dónde salen los pedidos; nulo si no se ha capturado. */
            origin: components["schemas"]["GeoPoint"] | null;
            /** @description Por cuánto se multiplica la línea recta para estimar la calle, en milésimos (1300 = 1.3, de fábrica). */
            street_factor_permille: number;
            /**
             * @description Hasta cuántos kilómetros cobrados tiene precio el envío; más lejos queda por confirmar. `null` = sin distancia
             *     máxima.
             */
            max_km: number | null;
            /** @description Cuánto dura encendida la tarifa de lluvia si nadie la apaga (120 de fábrica). */
            rain_minutes: number;
            normal: components["schemas"]["DeliveryRateTable"];
            rain: components["schemas"]["DeliveryRateTable"] | null;
        };
        /** @description La tarifa de lluvia de una sucursal en este momento (CU-017). */
        RainRate: {
            /** @description Si la sucursal tiene tabla de lluvia; sin ella no se puede encender. */
            available: boolean;
            active: boolean;
            /** @description A qué hora se apaga sola; nulo si está apagada. */
            rain_until: components["schemas"]["Timestamp"] | null;
            /** @description Cuánto dura encendida la tarifa de lluvia si nadie la apaga (120 de fábrica). */
            rain_minutes: number;
        };
        /**
         * @description Código estable del error. **Los clientes deciden por el código, no por el texto** (`title` y `detail` están
         *     en español y pueden cambiar). Cada endpoint nuevo agrega los suyos aquí.
         * @enum {string}
         */
        ErrorCode: "VALIDATION_FAILED" | "INVALID_CURSOR" | "UNAUTHENTICATED" | "FORBIDDEN" | "AUTHORIZATION_REQUIRED" | "NOT_FOUND" | "METHOD_NOT_ALLOWED" | "INVALID_STATE_TRANSITION" | "IDEMPOTENCY_KEY_REQUIRED" | "IDEMPOTENCY_KEY_REUSED" | "IDEMPOTENCY_IN_PROGRESS" | "RATE_LIMITED" | "INTERNAL_ERROR" | "SERVICE_UNAVAILABLE" | "INVALID_CREDENTIALS" | "MULTIPLE_CREDENTIALS" | "COMPANY_NOT_SELECTED" | "INVALID_PAIRING_CODE" | "INVALID_PIN" | "PIN_LOCKED" | "PIN_DISABLED" | "PIN_CHANGE_REQUIRED" | "APPROVAL_INVALID" | "PASSWORD_TOO_SHORT" | "PASSWORD_TOO_LONG" | "PASSWORD_TOO_COMMON" | "PIN_INVALID_FORMAT" | "PIN_TOO_SIMPLE" | "UNKNOWN_PRODUCT" | "UNKNOWN_BRANCH" | "INVALID_QUANTITY" | "MISSING_VARIANT" | "UNKNOWN_VARIANT" | "UNKNOWN_GROUP" | "UNKNOWN_OPTION" | "DUPLICATE_OPTION" | "OPTION_NOT_APPLICABLE" | "MISSING_REQUIRED_OPTION" | "TOO_MANY_OPTIONS" | "NOT_OFFERED" | "AMBIGUOUS_RULES" | "ONLINE_ORDERS_PAUSED" | "OUTSIDE_SERVICE_HOURS" | "PRODUCT_UNAVAILABLE" | "PRICE_CHANGED" | "PAYMENT_NOT_ACCEPTED" | "HOURS_OVERLAP" | "DELIVERY_FEE_CHANGED" | "RAIN_RATE_NOT_CONFIGURED" | "DELIVERY_FEE_PENDING" | "ORDER_HELD" | "BANDS_NOT_ASCENDING" | "MENU_INVALID" | "MENU_VERSION_NOT_RESTORABLE" | "EDIT_CONFLICT" | "IF_MATCH_REQUIRED" | "CATEGORY_NOT_EMPTY" | "STATION_IN_USE" | "NAME_IN_USE" | "ID_IN_USE" | "SLUG_INVALID" | "SLUG_RESERVED" | "SLUG_IN_USE";
        /** @description Un dato inválido de una petición, con la ruta exacta del campo. */
        FieldError: {
            /**
             * @description Ruta JSON Pointer (RFC 6901) del campo en el cuerpo, o el nombre del parámetro.
             * @example /items/0/quantity
             */
            pointer: string;
            code: components["schemas"]["ErrorCode"];
            /** @description Qué pasó y qué hacer, en español, con la guía de voz de `ux/sistema-diseno.md`. */
            message: string;
        };
        /**
         * @description Datos de apoyo del error. Los errores de las reglas de precio lo usan para decir de qué grupo u opción se trata
         *     (en `contracts/examples/pricing/` van dentro de `error`).
         */
        ProblemContext: {
            /** @description Llave del grupo de opciones involucrado. */
            group?: string;
            /** @description Llave de la opción involucrada. */
            option?: string;
            /** @description Llaves de las reglas que coincidieron a la vez (`AMBIGUOUS_RULES`). */
            rules?: string[];
        };
        /**
         * @description Error en formato *Problem Details* (RFC 9457) con las extensiones de Umami. Se responde como
         *     `application/problem+json`.
         * @example {
         *       "type": "/problems/invalid-state-transition",
         *       "title": "La acción no se puede hacer en el estado actual",
         *       "status": 409,
         *       "detail": "Este pedido ya lo confirmó otra persona.",
         *       "instance": "/v1/branches/019350a4-6c1e-7b3a-9d2f-4e8a1c5b7f60/orders/019350a4-8f00-7c11-a2b3-5d6e7f809a1b/confirm",
         *       "code": "INVALID_STATE_TRANSITION",
         *       "request_id": "req_01HZ"
         *     }
         */
        Problem: {
            /**
             * Format: uri-reference
             * @description Referencia que identifica el tipo de problema, relativa (por ejemplo `/problems/invalid-state-transition`).
             * @example /problems/invalid-state-transition
             */
            type: string;
            /** @description Resumen corto y estable del tipo de problema, en español. */
            title: string;
            /** @description El código HTTP de la respuesta. */
            status: number;
            /** @description Qué pasó en esta petición y qué hacer, en español. */
            detail?: string;
            /**
             * Format: uri-reference
             * @description Ruta de la petición que falló.
             */
            instance?: string;
            code: components["schemas"]["ErrorCode"];
            /** @description El mismo valor del encabezado `X-Request-Id`. */
            request_id?: string;
            /**
             * @description Los datos inválidos, cuando el error es `VALIDATION_FAILED`; en una cotización (`createQuote`, `422`), los
             *     problemas de precio de cada artículo.
             */
            errors?: components["schemas"]["FieldError"][];
            context?: components["schemas"]["ProblemContext"];
            /** @description Con `MENU_INVALID`, todos los problemas del menú (errores y avisos) con los ids de lo que hay que corregir. */
            problems?: components["schemas"]["MenuProblem"][];
            /** @description Con `PRICE_CHANGED`, la cotización nueva del pedido. */
            quote?: components["schemas"]["Quote"];
            /** @description Con `DELIVERY_FEE_CHANGED` (o con `PRICE_CHANGED`, si también cambió), la cotización nueva del envío. */
            delivery_quote?: components["schemas"]["DeliveryQuote"];
            /** @description Con `OUTSIDE_SERVICE_HOURS`, los días y horas que sí están disponibles. */
            order_slots?: components["schemas"]["OrderSlots"];
            /** @description Con `AUTHORIZATION_REQUIRED`, el rol que tiene que autorizar la acción (siempre `ADM`, CU-024). */
            required_role?: components["schemas"]["Role"];
        };
    };
    responses: {
        /**
         * @description La petición está mal formada o un dato no es válido (`VALIDATION_FAILED`, `INVALID_CURSOR`…), o trae dos
         *     credenciales de sesión a la vez (`MULTIPLE_CREDENTIALS`).
         */
        BadRequest: {
            headers: {
                "X-Request-Id": components["headers"]["RequestId"];
                [name: string]: unknown;
            };
            content: {
                "application/problem+json": components["schemas"]["Problem"];
            };
        };
        /**
         * @description Falta la sesión o no es válida, venció o se cerró (`UNAUTHENTICATED`), o la credencial que se mandó no es
         *     correcta (`INVALID_CREDENTIALS`, `INVALID_PIN`, `INVALID_PAIRING_CODE`).
         */
        Unauthorized: {
            headers: {
                "X-Request-Id": components["headers"]["RequestId"];
                [name: string]: unknown;
            };
            content: {
                "application/problem+json": components["schemas"]["Problem"];
            };
        };
        /**
         * @description El rol del usuario no permite esta acción (`FORBIDDEN`), hace falta la autorización del administrador
         *     (`AUTHORIZATION_REQUIRED`, con `required_role`) o la que se mandó no sirve para esta acción (`APPROVAL_INVALID`),
         *     falta elegir la empresa (`COMPANY_NOT_SELECTED`), o el PIN está deshabilitado (`PIN_DISABLED`) o es temporal y
         *     hay que cambiarlo (`PIN_CHANGE_REQUIRED`).
         */
        Forbidden: {
            headers: {
                "X-Request-Id": components["headers"]["RequestId"];
                [name: string]: unknown;
            };
            content: {
                "application/problem+json": components["schemas"]["Problem"];
            };
        };
        /** @description El recurso no existe o es de otra empresa (`NOT_FOUND`). Nunca se distingue una cosa de la otra. */
        NotFound: {
            headers: {
                "X-Request-Id": components["headers"]["RequestId"];
                [name: string]: unknown;
            };
            content: {
                "application/problem+json": components["schemas"]["Problem"];
            };
        };
        /** @description El método no está permitido en esta ruta (`METHOD_NOT_ALLOWED`). */
        MethodNotAllowed: {
            headers: {
                "X-Request-Id": components["headers"]["RequestId"];
                /** @description Los métodos que sí acepta la ruta. */
                Allow?: string;
                [name: string]: unknown;
            };
            content: {
                "application/problem+json": components["schemas"]["Problem"];
            };
        };
        /**
         * @description El estado actual no permite la acción (`INVALID_STATE_TRANSITION`: otra persona ya confirmó el pedido, la cuenta
         *     ya estaba pagada…), un pedido que espera su transferencia (`ORDER_HELD`), algo que todavía se usa (`CATEGORY_NOT_EMPTY`, `STATION_IN_USE`) o la llave de idempotencia sigue en uso (`IDEMPOTENCY_IN_PROGRESS`, con `Retry-After`).
         */
        Conflict: {
            headers: {
                "X-Request-Id": components["headers"]["RequestId"];
                "Retry-After": components["headers"]["RetryAfter"];
                [name: string]: unknown;
            };
            content: {
                "application/problem+json": components["schemas"]["Problem"];
            };
        };
        /**
         * @description La petición es válida pero el negocio no la acepta: una regla de precio (`NOT_OFFERED`, `MISSING_REQUIRED_OPTION`…),
         *     un horario sin servicio (`OUTSIDE_SERVICE_HOURS`), algo agotado (`PRODUCT_UNAVAILABLE`) o una llave de idempotencia reutilizada con otro cuerpo
         *     (`IDEMPOTENCY_KEY_REUSED`).
         */
        UnprocessableEntity: {
            headers: {
                "X-Request-Id": components["headers"]["RequestId"];
                [name: string]: unknown;
            };
            content: {
                "application/problem+json": components["schemas"]["Problem"];
            };
        };
        /**
         * @description Demasiados intentos (`RATE_LIMITED`) o PIN bloqueado por intentos fallidos (`PIN_LOCKED`). Reintentar después
         *     de `Retry-After` segundos.
         */
        TooManyRequests: {
            headers: {
                "X-Request-Id": components["headers"]["RequestId"];
                "Retry-After": components["headers"]["RetryAfter"];
                [name: string]: unknown;
            };
            content: {
                "application/problem+json": components["schemas"]["Problem"];
            };
        };
        /**
         * @description El menú no se puede guardar así (`MENU_INVALID`): `problems` trae todos los problemas, errores y avisos, con lo
         *     que hay que corregir. También una versión que no se puede restaurar (`MENU_VERSION_NOT_RESTORABLE`) o una llave
         *     de idempotencia reutilizada con otro cuerpo (`IDEMPOTENCY_KEY_REUSED`).
         */
        MenuInvalid: {
            headers: {
                "X-Request-Id": components["headers"]["RequestId"];
                [name: string]: unknown;
            };
            content: {
                "application/problem+json": components["schemas"]["Problem"];
            };
        };
        /**
         * @description Alguien guardó lo mismo después de que se leyó (`EDIT_CONFLICT`): el `If-Match` ya no coincide. No se guardó
         *     nada; hay que volver a leerlo.
         */
        PreconditionFailed: {
            headers: {
                "X-Request-Id": components["headers"]["RequestId"];
                [name: string]: unknown;
            };
            content: {
                "application/problem+json": components["schemas"]["Problem"];
            };
        };
        /** @description Falta el encabezado `If-Match` (`IF_MATCH_REQUIRED`). */
        PreconditionRequired: {
            headers: {
                "X-Request-Id": components["headers"]["RequestId"];
                [name: string]: unknown;
            };
            content: {
                "application/problem+json": components["schemas"]["Problem"];
            };
        };
        /** @description Una pieza de la que depende el servidor no responde (`SERVICE_UNAVAILABLE`), por ejemplo PostgreSQL. */
        ServiceUnavailable: {
            headers: {
                "X-Request-Id": components["headers"]["RequestId"];
                [name: string]: unknown;
            };
            content: {
                "application/problem+json": components["schemas"]["Problem"];
            };
        };
        /** @description Falla inesperada del servidor (`INTERNAL_ERROR`). El `request_id` sirve para encontrarla en los registros. */
        InternalError: {
            headers: {
                "X-Request-Id": components["headers"]["RequestId"];
                [name: string]: unknown;
            };
            content: {
                "application/problem+json": components["schemas"]["Problem"];
            };
        };
    };
    parameters: {
        /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
        BranchId: components["schemas"]["Uuid"];
        /** @description Cuántos elementos devolver como máximo. */
        Limit: number;
        /**
         * @description Cursor opaco de la respuesta anterior (`page.next_cursor`). No se interpreta ni se construye: solo se devuelve
         *     tal cual. Un cursor caducado o inválido responde `400` con `code = INVALID_CURSOR`.
         */
        Cursor: string;
        /** @description Dispositivo de la sucursal. */
        DeviceId: components["schemas"]["Uuid"];
        /** @description La persona (users.id). */
        UserId: components["schemas"]["Uuid"];
        /** @description El pedido (no es el folio). Uno de otra sucursal responde `404`. */
        OrderId: components["schemas"]["Uuid"];
        /** @description Solicitud de autorización. */
        ApprovalId: components["schemas"]["Uuid"];
        /** @description El token del enlace de la invitación. No se puede adivinar; el servidor solo guarda su huella. */
        InvitationToken: components["schemas"]["OpaqueToken"];
        /** @description El token del enlace de seguimiento del pedido (no es el folio). El servidor solo guarda su huella. */
        TrackingToken: components["schemas"]["OpaqueToken"];
        /**
         * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
         *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
         *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
         */
        IdempotencyKey: string;
        /**
         * @description Autorización de un solo uso del administrador para una acción delicada (CU-024), `uma_…`. Se obtiene con
         *     `POST /v1/branches/{branch_id}/approvals` (o `…/claim` si se aprobó desde otro dispositivo), dura 2 minutos y
         *     solo sirve para esa acción, lo que toca, su importe, su sucursal y la sesión que la pidió. Si la acción lo exige
         *     y falta, la respuesta es `403 AUTHORIZATION_REQUIRED` con `required_role`; si no sirve (otra acción, usada o
         *     vencida), `403 APPROVAL_INVALID`.
         */
        ApprovalToken: components["schemas"]["OpaqueToken"];
        /** @description Categoría del menú de la empresa. */
        CategoryId: components["schemas"]["Uuid"];
        /** @description Producto del menú de la empresa. */
        ProductId: components["schemas"]["Uuid"];
        /** @description Regla de precio activa del menú de la empresa. */
        RuleId: components["schemas"]["Uuid"];
        /** @description Estación de la sucursal. */
        StationId: components["schemas"]["Uuid"];
        /** @description Bloqueo de algo agotado en la sucursal. */
        BlockId: components["schemas"]["Uuid"];
        /** @description Número de la versión del menú (1, 2, 3…; crece con cada guardado de la empresa). */
        MenuVersionNumber: number;
        /** @description La dirección pública de la sucursal (`el-machin`), sin importar mayúsculas (ADR-0029). */
        StorefrontSlug: string;
        /**
         * @description Día de entrega (día de operación de la sucursal). Si se omite, el de hoy en la zona horaria de la sucursal. No
         *     puede ser anterior al de hoy.
         */
        DeliveryDate: components["schemas"]["BusinessDate"];
        /** @description El día de operación que se cierra o se vuelve a abrir. */
        ClosedDate: components["schemas"]["BusinessDate"];
        /** @description Si es `true`, trae también lo archivado. */
        IncludeArchived: boolean;
        /**
         * @description El `ETag` de lo que se edita (un producto, la configuración de pedidos en línea) como lo leyó la pantalla. Si alguien lo guardó después, la respuesta es
         *     `412 EDIT_CONFLICT` y no se guarda nada.
         */
        IfMatch: string;
        /** @description El `ETag` de una respuesta anterior; si nada cambió, la respuesta es `304` sin cuerpo. */
        IfNoneMatch: string;
    };
    requestBodies: never;
    headers: {
        /** @description Identificador de la petición, para buscarla en los registros. Viene en toda respuesta. */
        RequestId: string;
        /** @description `true` si la respuesta es la guardada de un intento anterior con la misma `Idempotency-Key`. */
        IdempotencyReplayed: boolean;
        /**
         * @description Solo con `delivery = cookie`: `__Host-umami_session=ums_…; Path=/; Secure; HttpOnly; SameSite=Strict`, con
         *     `Max-Age` igual a la caducidad absoluta de la sesión.
         */
        SetSessionCookie: string;
        /**
         * @description Vence la cookie de sesión (`Max-Age=0`). En sesiones `password` la respuesta lleva también
         *     `Clear-Site-Data: "cookies"`; en las `pin` no, porque borraría también la cookie del dispositivo.
         */
        ClearSessionCookie: string;
        /**
         * @description Solo con `delivery = cookie`: `__Host-umami_device=umd_…; Path=/; Secure; HttpOnly; SameSite=Strict;
         *     Max-Age=34560000` (400 días; se renueva al usarse).
         */
        SetDeviceCookie: string;
        /**
         * @description Versión de lo que se devolvió (`"…"`, opaca). Va en `If-Match` al guardar (`saveProduct`) o en `If-None-Match`
         *     al volver a pedir el menú público.
         */
        ETag: string;
        /** @description Segundos que hay que esperar antes de reintentar. */
        RetryAfter: number;
    };
    pathItems: never;
}
export type $defs = Record<string, never>;
export interface operations {
    getHealth: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description El servidor responde. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Health"];
                };
            };
            405: components["responses"]["MethodNotAllowed"];
        };
    };
    getReady: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Listo para atender. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Readiness"];
                };
            };
            405: components["responses"]["MethodNotAllowed"];
            503: components["responses"]["ServiceUnavailable"];
        };
    };
    login: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["LoginRequest"];
            };
        };
        responses: {
            /** @description Sesión iniciada. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Set-Cookie": components["headers"]["SetSessionCookie"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Session"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            429: components["responses"]["TooManyRequests"];
            500: components["responses"]["InternalError"];
        };
    };
    logout: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Sesión cerrada. */
            204: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Set-Cookie": components["headers"]["ClearSessionCookie"];
                    [name: string]: unknown;
                };
                content?: never;
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            500: components["responses"]["InternalError"];
        };
    };
    logoutAll: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Todas las sesiones de la persona quedaron cerradas. */
            204: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Set-Cookie": components["headers"]["ClearSessionCookie"];
                    [name: string]: unknown;
                };
                content?: never;
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            500: components["responses"]["InternalError"];
        };
    };
    getSession: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description La sesión. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Session"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            500: components["responses"]["InternalError"];
        };
    };
    selectCompany: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["CompanySelection"];
            };
        };
        responses: {
            /** @description La sesión nueva, ya con la empresa. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Set-Cookie": components["headers"]["SetSessionCookie"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Session"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            404: components["responses"]["NotFound"];
            500: components["responses"]["InternalError"];
        };
    };
    changePassword: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["PasswordChange"];
            };
        };
        responses: {
            /** @description Contraseña cambiada; las demás sesiones quedaron cerradas y esta tiene un token nuevo. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Set-Cookie": components["headers"]["SetSessionCookie"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Session"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            429: components["responses"]["TooManyRequests"];
            500: components["responses"]["InternalError"];
        };
    };
    createInvitation: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["InvitationRequest"];
            };
        };
        responses: {
            /** @description Invitación creada. */
            201: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["InvitationCreated"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            500: components["responses"]["InternalError"];
        };
    };
    getInvitation: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description El token del enlace de la invitación. No se puede adivinar; el servidor solo guarda su huella. */
                invitation_token: components["parameters"]["InvitationToken"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description La invitación. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["InvitationPreview"];
                };
            };
            404: components["responses"]["NotFound"];
            429: components["responses"]["TooManyRequests"];
            500: components["responses"]["InternalError"];
        };
    };
    acceptInvitation: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description El token del enlace de la invitación. No se puede adivinar; el servidor solo guarda su huella. */
                invitation_token: components["parameters"]["InvitationToken"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["InvitationAccept"];
            };
        };
        responses: {
            /** @description Invitación aceptada; sesión en la empresa que invitó. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Set-Cookie": components["headers"]["SetSessionCookie"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Session"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            429: components["responses"]["TooManyRequests"];
            500: components["responses"]["InternalError"];
        };
    };
    createStaff: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["StaffRequest"];
            };
        };
        responses: {
            /** @description Persona dada de alta. */
            201: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["StaffMember"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            500: components["responses"]["InternalError"];
        };
    };
    resetStaffPin: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description La persona (users.id). */
                user_id: components["parameters"]["UserId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["PinReset"];
            };
        };
        responses: {
            /** @description PIN temporal puesto. */
            204: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content?: never;
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            500: components["responses"]["InternalError"];
        };
    };
    listDevices: {
        parameters: {
            query?: {
                /** @description Cuántos elementos devolver como máximo. */
                limit?: components["parameters"]["Limit"];
                /**
                 * @description Cursor opaco de la respuesta anterior (`page.next_cursor`). No se interpreta ni se construye: solo se devuelve
                 *     tal cual. Un cursor caducado o inválido responde `400` con `code = INVALID_CURSOR`.
                 */
                cursor?: components["parameters"]["Cursor"];
            };
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Los dispositivos. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": {
                        data: components["schemas"]["Device"][];
                        page: components["schemas"]["Page"];
                    };
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            500: components["responses"]["InternalError"];
        };
    };
    createDevice: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["DeviceRequest"];
            };
        };
        responses: {
            /** @description Dispositivo registrado, todavía sin emparejar. */
            201: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["DevicePairing"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            500: components["responses"]["InternalError"];
        };
    };
    createPairingCode: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description Dispositivo de la sucursal. */
                device_id: components["parameters"]["DeviceId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Código nuevo. */
            201: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["DevicePairing"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            500: components["responses"]["InternalError"];
        };
    };
    revokeDevice: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description Dispositivo de la sucursal. */
                device_id: components["parameters"]["DeviceId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Dispositivo dado de baja. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Device"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            500: components["responses"]["InternalError"];
        };
    };
    pairDevice: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["PairRequest"];
            };
        };
        responses: {
            /** @description Dispositivo emparejado. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Set-Cookie": components["headers"]["SetDeviceCookie"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["PairedDevice"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            429: components["responses"]["TooManyRequests"];
            500: components["responses"]["InternalError"];
        };
    };
    getCurrentDevice: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description El dispositivo. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["PairedDevice"];
                };
            };
            401: components["responses"]["Unauthorized"];
            500: components["responses"]["InternalError"];
        };
    };
    listDeviceStaff: {
        parameters: {
            query?: {
                /** @description Cuántos elementos devolver como máximo. */
                limit?: components["parameters"]["Limit"];
                /**
                 * @description Cursor opaco de la respuesta anterior (`page.next_cursor`). No se interpreta ni se construye: solo se devuelve
                 *     tal cual. Un cursor caducado o inválido responde `400` con `code = INVALID_CURSOR`.
                 */
                cursor?: components["parameters"]["Cursor"];
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description El personal, ordenado por nombre. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": {
                        data: components["schemas"]["DeviceStaffMember"][];
                        page: components["schemas"]["Page"];
                    };
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            500: components["responses"]["InternalError"];
        };
    };
    pinLogin: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["PinLoginRequest"];
            };
        };
        responses: {
            /** @description Sesión de PIN iniciada. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Set-Cookie": components["headers"]["SetSessionCookie"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Session"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            429: components["responses"]["TooManyRequests"];
            500: components["responses"]["InternalError"];
        };
    };
    changePin: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["PinChange"];
            };
        };
        responses: {
            /** @description PIN cambiado; la sesión nueva ya no pide cambiarlo (la anterior se cerró). */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Set-Cookie": components["headers"]["SetSessionCookie"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Session"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            429: components["responses"]["TooManyRequests"];
            500: components["responses"]["InternalError"];
        };
    };
    listApprovals: {
        parameters: {
            query?: {
                /** @description Filtrar por estado. Si se omite, `pending`. */
                status?: components["schemas"]["ApprovalStatus"];
                /** @description Cuántos elementos devolver como máximo. */
                limit?: components["parameters"]["Limit"];
                /**
                 * @description Cursor opaco de la respuesta anterior (`page.next_cursor`). No se interpreta ni se construye: solo se devuelve
                 *     tal cual. Un cursor caducado o inválido responde `400` con `code = INVALID_CURSOR`.
                 */
                cursor?: components["parameters"]["Cursor"];
            };
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Las solicitudes. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": {
                        data: components["schemas"]["Approval"][];
                        page: components["schemas"]["Page"];
                    };
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            500: components["responses"]["InternalError"];
        };
    };
    requestApproval: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["ApprovalRequest"];
            };
        };
        responses: {
            /** @description Autorización concedida (`mode = local`). */
            201: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ApprovalGranted"];
                };
            };
            /** @description Solicitud creada; espera al administrador (`mode = remote`). */
            202: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Approval"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            429: components["responses"]["TooManyRequests"];
            500: components["responses"]["InternalError"];
        };
    };
    grantApproval: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description Solicitud de autorización. */
                approval_id: components["parameters"]["ApprovalId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["ApprovalConfirmation"];
            };
        };
        responses: {
            /** @description Solicitud aprobada. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Approval"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            429: components["responses"]["TooManyRequests"];
            500: components["responses"]["InternalError"];
        };
    };
    denyApproval: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description Solicitud de autorización. */
                approval_id: components["parameters"]["ApprovalId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Solicitud negada. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Approval"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            500: components["responses"]["InternalError"];
        };
    };
    claimApproval: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description Solicitud de autorización. */
                approval_id: components["parameters"]["ApprovalId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description El token de autorización. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ApprovalGranted"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            500: components["responses"]["InternalError"];
        };
    };
    createRealtimeTicket: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description El boleto. */
            201: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["RealtimeTicket"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            429: components["responses"]["TooManyRequests"];
            500: components["responses"]["InternalError"];
        };
    };
    openRealtime: {
        parameters: {
            query: {
                /** @description El boleto `umt_…` de `createRealtimeTicket` o de `createTrackingRealtimeTicket`. */
                ticket: components["schemas"]["OpaqueToken"];
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Es un WebSocket. El primer mensaje es `hello`. */
            101: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            500: components["responses"]["InternalError"];
        };
    };
    createTrackingRealtimeTicket: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description El token del enlace de seguimiento del pedido (no es el folio). El servidor solo guarda su huella. */
                tracking_token: components["parameters"]["TrackingToken"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description El boleto. */
            201: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["RealtimeTicket"];
                };
            };
            404: components["responses"]["NotFound"];
            429: components["responses"]["TooManyRequests"];
            500: components["responses"]["InternalError"];
        };
    };
    getPublicMenu: {
        parameters: {
            query?: {
                /**
                 * @description Día de entrega (día de operación de la sucursal). Si se omite, el de hoy en la zona horaria de la sucursal. No
                 *     puede ser anterior al de hoy.
                 */
                date?: components["parameters"]["DeliveryDate"];
            };
            header?: {
                /** @description El `ETag` de una respuesta anterior; si nada cambió, la respuesta es `304` sin cuerpo. */
                "If-None-Match"?: components["parameters"]["IfNoneMatch"];
            };
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description El menú de la sucursal ese día. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    ETag: components["headers"]["ETag"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["PublicMenu"];
                };
            };
            /** @description El menú no cambió desde el `ETag` de `If-None-Match`. */
            304: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    ETag: components["headers"]["ETag"];
                    [name: string]: unknown;
                };
                content?: never;
            };
            400: components["responses"]["BadRequest"];
            404: components["responses"]["NotFound"];
            500: components["responses"]["InternalError"];
        };
    };
    createQuote: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["QuoteRequest"];
            };
        };
        responses: {
            /** @description El precio de cada artículo y el subtotal. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Quote"];
                };
            };
            400: components["responses"]["BadRequest"];
            404: components["responses"]["NotFound"];
            /** @description Algún artículo no tiene precio o no se puede vender ese día. */
            422: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["Problem"];
                };
            };
            429: components["responses"]["TooManyRequests"];
            500: components["responses"]["InternalError"];
        };
    };
    getMenu: {
        parameters: {
            query?: {
                /** @description Si es `true`, trae también lo archivado. */
                include_archived?: components["parameters"]["IncludeArchived"];
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description El menú de la empresa. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["AdminMenu"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            500: components["responses"]["InternalError"];
        };
    };
    createCategory: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
            };
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["CategoryInput"];
            };
        };
        responses: {
            /** @description Categoría creada. */
            201: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["CategorySaved"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["UnprocessableEntity"];
            500: components["responses"]["InternalError"];
        };
    };
    reorderCategories: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
            };
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["CategoryOrder"];
            };
        };
        responses: {
            /** @description El orden nuevo. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["CategoryList"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["UnprocessableEntity"];
            500: components["responses"]["InternalError"];
        };
    };
    updateCategory: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
            };
            path: {
                /** @description Categoría del menú de la empresa. */
                category_id: components["parameters"]["CategoryId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["CategoryInput"];
            };
        };
        responses: {
            /** @description Categoría cambiada. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["CategorySaved"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["UnprocessableEntity"];
            500: components["responses"]["InternalError"];
        };
    };
    archiveCategory: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
            };
            path: {
                /** @description Categoría del menú de la empresa. */
                category_id: components["parameters"]["CategoryId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Categoría archivada. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["CategorySaved"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["UnprocessableEntity"];
            500: components["responses"]["InternalError"];
        };
    };
    unarchiveCategory: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
            };
            path: {
                /** @description Categoría del menú de la empresa. */
                category_id: components["parameters"]["CategoryId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Categoría activa otra vez. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["CategorySaved"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["UnprocessableEntity"];
            500: components["responses"]["InternalError"];
        };
    };
    createProduct: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
            };
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["ProductInput"];
            };
        };
        responses: {
            /** @description Producto creado. */
            201: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    ETag: components["headers"]["ETag"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ProductSaved"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["MenuInvalid"];
            500: components["responses"]["InternalError"];
        };
    };
    validateProduct: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["ProductInput"];
            };
        };
        responses: {
            /** @description El resultado de la revisión. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["MenuValidation"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            500: components["responses"]["InternalError"];
        };
    };
    getProduct: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Producto del menú de la empresa. */
                product_id: components["parameters"]["ProductId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description El producto. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    ETag: components["headers"]["ETag"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["MenuProduct"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            500: components["responses"]["InternalError"];
        };
    };
    saveProduct: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
                /**
                 * @description El `ETag` de lo que se edita (un producto, la configuración de pedidos en línea) como lo leyó la pantalla. Si alguien lo guardó después, la respuesta es
                 *     `412 EDIT_CONFLICT` y no se guarda nada.
                 */
                "If-Match": components["parameters"]["IfMatch"];
            };
            path: {
                /** @description Producto del menú de la empresa. */
                product_id: components["parameters"]["ProductId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["ProductInput"];
            };
        };
        responses: {
            /** @description Producto guardado. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    ETag: components["headers"]["ETag"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ProductSaved"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            412: components["responses"]["PreconditionFailed"];
            422: components["responses"]["MenuInvalid"];
            428: components["responses"]["PreconditionRequired"];
            500: components["responses"]["InternalError"];
        };
    };
    archiveProduct: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
            };
            path: {
                /** @description Producto del menú de la empresa. */
                product_id: components["parameters"]["ProductId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Producto archivado. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    ETag: components["headers"]["ETag"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ProductSaved"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["UnprocessableEntity"];
            500: components["responses"]["InternalError"];
        };
    };
    unarchiveProduct: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
            };
            path: {
                /** @description Producto del menú de la empresa. */
                product_id: components["parameters"]["ProductId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Producto activo otra vez. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    ETag: components["headers"]["ETag"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ProductSaved"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["MenuInvalid"];
            500: components["responses"]["InternalError"];
        };
    };
    listTaxProfiles: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Los perfiles vigentes. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": {
                        data: components["schemas"]["TaxProfile"][];
                    };
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            500: components["responses"]["InternalError"];
        };
    };
    listMenuVersions: {
        parameters: {
            query?: {
                /** @description Cuántos elementos devolver como máximo. */
                limit?: components["parameters"]["Limit"];
                /**
                 * @description Cursor opaco de la respuesta anterior (`page.next_cursor`). No se interpreta ni se construye: solo se devuelve
                 *     tal cual. Un cursor caducado o inválido responde `400` con `code = INVALID_CURSOR`.
                 */
                cursor?: components["parameters"]["Cursor"];
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Las versiones. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": {
                        data: components["schemas"]["MenuVersionSummary"][];
                        page: components["schemas"]["Page"];
                    };
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            500: components["responses"]["InternalError"];
        };
    };
    getMenuVersion: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Número de la versión del menú (1, 2, 3…; crece con cada guardado de la empresa). */
                version: components["parameters"]["MenuVersionNumber"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description La versión. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["MenuVersion"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            500: components["responses"]["InternalError"];
        };
    };
    restoreMenuVersion: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
            };
            path: {
                /** @description Número de la versión del menú (1, 2, 3…; crece con cada guardado de la empresa). */
                version: components["parameters"]["MenuVersionNumber"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Versión restaurada; trae el número de la versión nueva. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["MenuRestored"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["MenuInvalid"];
            500: components["responses"]["InternalError"];
        };
    };
    getBranchMenuSettings: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Los ajustes de la sucursal. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["BranchMenuSettings"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            500: components["responses"]["InternalError"];
        };
    };
    setBranchProduct: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
            };
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description Producto del menú de la empresa. */
                product_id: components["parameters"]["ProductId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["BranchProductInput"];
            };
        };
        responses: {
            /** @description Ajuste guardado. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["BranchProductSaved"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["UnprocessableEntity"];
            500: components["responses"]["InternalError"];
        };
    };
    setBranchPriceOverride: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
            };
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description Regla de precio activa del menú de la empresa. */
                rule_id: components["parameters"]["RuleId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["PriceOverrideInput"];
            };
        };
        responses: {
            /** @description Precio de la sucursal guardado. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["PriceOverrideSaved"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["UnprocessableEntity"];
            500: components["responses"]["InternalError"];
        };
    };
    removeBranchPriceOverride: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
            };
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description Regla de precio activa del menú de la empresa. */
                rule_id: components["parameters"]["RuleId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Precio propio quitado. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["MenuChange"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["UnprocessableEntity"];
            500: components["responses"]["InternalError"];
        };
    };
    listStations: {
        parameters: {
            query?: {
                /** @description Si es `true`, trae también lo archivado. */
                include_archived?: components["parameters"]["IncludeArchived"];
                /** @description Cuántos elementos devolver como máximo. */
                limit?: components["parameters"]["Limit"];
                /**
                 * @description Cursor opaco de la respuesta anterior (`page.next_cursor`). No se interpreta ni se construye: solo se devuelve
                 *     tal cual. Un cursor caducado o inválido responde `400` con `code = INVALID_CURSOR`.
                 */
                cursor?: components["parameters"]["Cursor"];
            };
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Las estaciones. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": {
                        data: components["schemas"]["Station"][];
                        page: components["schemas"]["Page"];
                    };
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            500: components["responses"]["InternalError"];
        };
    };
    createStation: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
            };
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["StationInput"];
            };
        };
        responses: {
            /** @description Estación creada. */
            201: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Station"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["UnprocessableEntity"];
            500: components["responses"]["InternalError"];
        };
    };
    updateStation: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
            };
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description Estación de la sucursal. */
                station_id: components["parameters"]["StationId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["StationUpdate"];
            };
        };
        responses: {
            /** @description Estación cambiada. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Station"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["UnprocessableEntity"];
            500: components["responses"]["InternalError"];
        };
    };
    archiveStation: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
            };
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description Estación de la sucursal. */
                station_id: components["parameters"]["StationId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Estación archivada. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Station"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["UnprocessableEntity"];
            500: components["responses"]["InternalError"];
        };
    };
    listAvailabilityBlocks: {
        parameters: {
            query?: {
                /**
                 * @description Día de entrega (día de operación de la sucursal). Si se omite, el de hoy en la zona horaria de la sucursal. No
                 *     puede ser anterior al de hoy.
                 */
                date?: components["parameters"]["DeliveryDate"];
                /** @description Cuántos elementos devolver como máximo. */
                limit?: components["parameters"]["Limit"];
                /**
                 * @description Cursor opaco de la respuesta anterior (`page.next_cursor`). No se interpreta ni se construye: solo se devuelve
                 *     tal cual. Un cursor caducado o inválido responde `400` con `code = INVALID_CURSOR`.
                 */
                cursor?: components["parameters"]["Cursor"];
            };
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Lo agotado. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": {
                        data: components["schemas"]["AvailabilityBlock"][];
                        page: components["schemas"]["Page"];
                    };
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            500: components["responses"]["InternalError"];
        };
    };
    createAvailabilityBlocks: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
            };
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["AvailabilityBlockRequest"];
            };
        };
        responses: {
            /** @description Los bloqueos creados (o los que ya existían). */
            201: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": {
                        data: components["schemas"]["AvailabilityBlock"][];
                    };
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["UnprocessableEntity"];
            500: components["responses"]["InternalError"];
        };
    };
    releaseAvailabilityBlock: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
            };
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description Bloqueo de algo agotado en la sucursal. */
                block_id: components["parameters"]["BlockId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Bloqueo quitado. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["AvailabilityBlock"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["UnprocessableEntity"];
            500: components["responses"]["InternalError"];
        };
    };
    getStorefront: {
        parameters: {
            query?: {
                /**
                 * @description Día de entrega (día de operación de la sucursal). Si se omite, el de hoy en la zona horaria de la sucursal. No
                 *     puede ser anterior al de hoy.
                 */
                date?: components["parameters"]["DeliveryDate"];
            };
            header?: {
                /** @description El `ETag` de una respuesta anterior; si nada cambió, la respuesta es `304` sin cuerpo. */
                "If-None-Match"?: components["parameters"]["IfNoneMatch"];
            };
            path: {
                /** @description La dirección pública de la sucursal (`el-machin`), sin importar mayúsculas (ADR-0029). */
                slug: components["parameters"]["StorefrontSlug"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description La página de la sucursal. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    ETag: components["headers"]["ETag"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Storefront"];
                };
            };
            /** @description La página no cambió desde el `ETag` de `If-None-Match`. */
            304: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    ETag: components["headers"]["ETag"];
                    [name: string]: unknown;
                };
                content?: never;
            };
            400: components["responses"]["BadRequest"];
            404: components["responses"]["NotFound"];
            500: components["responses"]["InternalError"];
        };
    };
    getStorefrontSettings: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description La marca y las direcciones. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["StorefrontSettings"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            500: components["responses"]["InternalError"];
        };
    };
    updateStorefrontBrand: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
            };
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["StorefrontBrandUpdate"];
            };
        };
        responses: {
            /** @description Marca cambiada; responde la marca y las direcciones, como el `GET`. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["StorefrontSettings"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["UnprocessableEntity"];
            500: components["responses"]["InternalError"];
        };
    };
    setBranchStorefront: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
            };
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["BranchStorefrontInput"];
            };
        };
        responses: {
            /** @description Dirección guardada. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["BranchStorefront"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["UnprocessableEntity"];
            500: components["responses"]["InternalError"];
        };
    };
    getOrderSlots: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Los días y horas disponibles. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["OrderSlots"];
                };
            };
            400: components["responses"]["BadRequest"];
            404: components["responses"]["NotFound"];
            500: components["responses"]["InternalError"];
        };
    };
    listOrders: {
        parameters: {
            query?: {
                /** @description Día de operación en que se entrega. Puede ser anterior a hoy. */
                delivery_date?: components["schemas"]["BusinessDate"];
                /** @description Cuántos elementos devolver como máximo. */
                limit?: components["parameters"]["Limit"];
                /**
                 * @description Cursor opaco de la respuesta anterior (`page.next_cursor`). No se interpreta ni se construye: solo se devuelve
                 *     tal cual. Un cursor caducado o inválido responde `400` con `code = INVALID_CURSOR`.
                 */
                cursor?: components["parameters"]["Cursor"];
            };
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Los pedidos. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": {
                        data: components["schemas"]["StaffOrder"][];
                        page: components["schemas"]["Page"];
                    };
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            500: components["responses"]["InternalError"];
        };
    };
    createOnlineOrder: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
            };
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["OnlineOrderInput"];
            };
        };
        responses: {
            /** @description Orden creada (o la misma, si la llave ya la había creado). */
            201: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["OnlineOrder"];
                };
            };
            400: components["responses"]["BadRequest"];
            404: components["responses"]["NotFound"];
            /**
             * @description El total de los artículos cambió (`PRICE_CHANGED`, con la cotización nueva en `quote`) o cambió el envío
             *     (`DELIVERY_FEE_CHANGED`, con la nueva en `delivery_quote`). No se creó nada.
             */
            409: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["Problem"];
                };
            };
            /**
             * @description La sucursal no puede recibir esta orden: pedidos en pausa (`ONLINE_ORDERS_PAUSED`), hora no disponible
             *     (`OUTSIDE_SERVICE_HOURS`, con los horarios vigentes en `order_slots`), forma de pago que no acepta
             *     (`PAYMENT_NOT_ACCEPTED`), un artículo sin precio o agotado (los códigos de `createQuote`, con todos los
             *     problemas en `errors`) o la llave usada con otro cuerpo (`IDEMPOTENCY_KEY_REUSED`).
             */
            422: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["Problem"];
                };
            };
            500: components["responses"]["InternalError"];
        };
    };
    getOrder: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description El pedido (no es el folio). Uno de otra sucursal responde `404`. */
                order_id: components["parameters"]["OrderId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description El pedido. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["StaffOrder"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            500: components["responses"]["InternalError"];
        };
    };
    confirmOrder: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
            };
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description El pedido (no es el folio). Uno de otra sucursal responde `404`. */
                order_id: components["parameters"]["OrderId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["OrderPromiseInput"];
            };
        };
        responses: {
            /** @description Cómo quedó el pedido. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["OrderProgress"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            /**
             * @description El envío está por confirmar (`DELIVERY_FEE_PENDING`) o la llave se usó con otra petición
             *     (`IDEMPOTENCY_KEY_REUSED`).
             */
            422: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["Problem"];
                };
            };
            500: components["responses"]["InternalError"];
        };
    };
    rejectOrder: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
            };
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description El pedido (no es el folio). Uno de otra sucursal responde `404`. */
                order_id: components["parameters"]["OrderId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["OrderReasonInput"];
            };
        };
        responses: {
            /** @description Cómo quedó el pedido. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["OrderProgress"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["UnprocessableEntity"];
            500: components["responses"]["InternalError"];
        };
    };
    changePromisedTime: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
            };
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description El pedido (no es el folio). Uno de otra sucursal responde `404`. */
                order_id: components["parameters"]["OrderId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["OrderPromiseInput"];
            };
        };
        responses: {
            /** @description Cómo quedó el pedido. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["OrderProgress"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["UnprocessableEntity"];
            500: components["responses"]["InternalError"];
        };
    };
    releaseOrder: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
                /**
                 * @description Autorización de un solo uso del administrador para una acción delicada (CU-024), `uma_…`. Se obtiene con
                 *     `POST /v1/branches/{branch_id}/approvals` (o `…/claim` si se aprobó desde otro dispositivo), dura 2 minutos y
                 *     solo sirve para esa acción, lo que toca, su importe, su sucursal y la sesión que la pidió. Si la acción lo exige
                 *     y falta, la respuesta es `403 AUTHORIZATION_REQUIRED` con `required_role`; si no sirve (otra acción, usada o
                 *     vencida), `403 APPROVAL_INVALID`.
                 */
                "X-Approval-Token"?: components["parameters"]["ApprovalToken"];
            };
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description El pedido (no es el folio). Uno de otra sucursal responde `404`. */
                order_id: components["parameters"]["OrderId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Cómo quedó el pedido. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["OrderProgress"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["UnprocessableEntity"];
            500: components["responses"]["InternalError"];
        };
    };
    startPreparingOrder: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
            };
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description El pedido (no es el folio). Uno de otra sucursal responde `404`. */
                order_id: components["parameters"]["OrderId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Cómo quedó el pedido. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["OrderProgress"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["UnprocessableEntity"];
            500: components["responses"]["InternalError"];
        };
    };
    markOrderReady: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
            };
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description El pedido (no es el folio). Uno de otra sucursal responde `404`. */
                order_id: components["parameters"]["OrderId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Cómo quedó el pedido. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["OrderProgress"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["UnprocessableEntity"];
            500: components["responses"]["InternalError"];
        };
    };
    returnOrderToPreparing: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
            };
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description El pedido (no es el folio). Uno de otra sucursal responde `404`. */
                order_id: components["parameters"]["OrderId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Cómo quedó el pedido. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["OrderProgress"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["UnprocessableEntity"];
            500: components["responses"]["InternalError"];
        };
    };
    requestCourier: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
            };
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description El pedido (no es el folio). Uno de otra sucursal responde `404`. */
                order_id: components["parameters"]["OrderId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Cómo quedó el pedido. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["OrderProgress"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["UnprocessableEntity"];
            500: components["responses"]["InternalError"];
        };
    };
    sendOrderOut: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
                /**
                 * @description Autorización de un solo uso del administrador para una acción delicada (CU-024), `uma_…`. Se obtiene con
                 *     `POST /v1/branches/{branch_id}/approvals` (o `…/claim` si se aprobó desde otro dispositivo), dura 2 minutos y
                 *     solo sirve para esa acción, lo que toca, su importe, su sucursal y la sesión que la pidió. Si la acción lo exige
                 *     y falta, la respuesta es `403 AUTHORIZATION_REQUIRED` con `required_role`; si no sirve (otra acción, usada o
                 *     vencida), `403 APPROVAL_INVALID`.
                 */
                "X-Approval-Token"?: components["parameters"]["ApprovalToken"];
            };
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description El pedido (no es el folio). Uno de otra sucursal responde `404`. */
                order_id: components["parameters"]["OrderId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["CashInput"];
            };
        };
        responses: {
            /** @description Cómo quedó el pedido. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["OrderProgress"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["UnprocessableEntity"];
            500: components["responses"]["InternalError"];
        };
    };
    deliverOrder: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
            };
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description El pedido (no es el folio). Uno de otra sucursal responde `404`. */
                order_id: components["parameters"]["OrderId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["CashInput"];
            };
        };
        responses: {
            /** @description Cómo quedó el pedido. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["OrderProgress"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["UnprocessableEntity"];
            500: components["responses"]["InternalError"];
        };
    };
    failDelivery: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
            };
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description El pedido (no es el folio). Uno de otra sucursal responde `404`. */
                order_id: components["parameters"]["OrderId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["OrderReasonInput"];
            };
        };
        responses: {
            /** @description Cómo quedó el pedido. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["OrderProgress"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["UnprocessableEntity"];
            500: components["responses"]["InternalError"];
        };
    };
    cancelOrder: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
                /**
                 * @description Autorización de un solo uso del administrador para una acción delicada (CU-024), `uma_…`. Se obtiene con
                 *     `POST /v1/branches/{branch_id}/approvals` (o `…/claim` si se aprobó desde otro dispositivo), dura 2 minutos y
                 *     solo sirve para esa acción, lo que toca, su importe, su sucursal y la sesión que la pidió. Si la acción lo exige
                 *     y falta, la respuesta es `403 AUTHORIZATION_REQUIRED` con `required_role`; si no sirve (otra acción, usada o
                 *     vencida), `403 APPROVAL_INVALID`.
                 */
                "X-Approval-Token"?: components["parameters"]["ApprovalToken"];
            };
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description El pedido (no es el folio). Uno de otra sucursal responde `404`. */
                order_id: components["parameters"]["OrderId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["OrderReasonInput"];
            };
        };
        responses: {
            /** @description Cómo quedó el pedido. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["OrderProgress"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["UnprocessableEntity"];
            500: components["responses"]["InternalError"];
        };
    };
    collectCash: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
            };
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description El pedido (no es el folio). Uno de otra sucursal responde `404`. */
                order_id: components["parameters"]["OrderId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Cómo quedó el pedido. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["OrderProgress"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["UnprocessableEntity"];
            500: components["responses"]["InternalError"];
        };
    };
    confirmTransfer: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
            };
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description El pedido (no es el folio). Uno de otra sucursal responde `404`. */
                order_id: components["parameters"]["OrderId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Cómo quedó el pedido. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["OrderProgress"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["UnprocessableEntity"];
            500: components["responses"]["InternalError"];
        };
    };
    markTransferNotArrived: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
            };
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description El pedido (no es el folio). Uno de otra sucursal responde `404`. */
                order_id: components["parameters"]["OrderId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Cómo quedó el pedido. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["OrderProgress"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["UnprocessableEntity"];
            500: components["responses"]["InternalError"];
        };
    };
    switchTransferToCash: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
            };
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description El pedido (no es el folio). Uno de otra sucursal responde `404`. */
                order_id: components["parameters"]["OrderId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Cómo quedó el pedido. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["OrderProgress"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["UnprocessableEntity"];
            500: components["responses"]["InternalError"];
        };
    };
    confirmRefund: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
                /**
                 * @description Autorización de un solo uso del administrador para una acción delicada (CU-024), `uma_…`. Se obtiene con
                 *     `POST /v1/branches/{branch_id}/approvals` (o `…/claim` si se aprobó desde otro dispositivo), dura 2 minutos y
                 *     solo sirve para esa acción, lo que toca, su importe, su sucursal y la sesión que la pidió. Si la acción lo exige
                 *     y falta, la respuesta es `403 AUTHORIZATION_REQUIRED` con `required_role`; si no sirve (otra acción, usada o
                 *     vencida), `403 APPROVAL_INVALID`.
                 */
                "X-Approval-Token"?: components["parameters"]["ApprovalToken"];
            };
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description El pedido (no es el folio). Uno de otra sucursal responde `404`. */
                order_id: components["parameters"]["OrderId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Cómo quedó el pedido. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["OrderProgress"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["UnprocessableEntity"];
            500: components["responses"]["InternalError"];
        };
    };
    getOrderTracking: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description El token del enlace de seguimiento del pedido (no es el folio). El servidor solo guarda su huella. */
                tracking_token: components["parameters"]["TrackingToken"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description El pedido, como lo puede ver quien tiene el enlace. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["OrderTracking"];
                };
            };
            404: components["responses"]["NotFound"];
            500: components["responses"]["InternalError"];
        };
    };
    getOnlineOrdering: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description La configuración. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    ETag: components["headers"]["ETag"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["OnlineOrdering"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            500: components["responses"]["InternalError"];
        };
    };
    saveOnlineOrdering: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
                /**
                 * @description El `ETag` de lo que se edita (un producto, la configuración de pedidos en línea) como lo leyó la pantalla. Si alguien lo guardó después, la respuesta es
                 *     `412 EDIT_CONFLICT` y no se guarda nada.
                 */
                "If-Match": components["parameters"]["IfMatch"];
            };
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["OnlineOrderingInput"];
            };
        };
        responses: {
            /** @description Configuración guardada. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    ETag: components["headers"]["ETag"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["OnlineOrdering"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            412: components["responses"]["PreconditionFailed"];
            422: components["responses"]["UnprocessableEntity"];
            428: components["responses"]["PreconditionRequired"];
            500: components["responses"]["InternalError"];
        };
    };
    pauseOnlineOrdering: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
            };
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Pedidos en pausa; responde la configuración. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["OnlineOrdering"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["UnprocessableEntity"];
            500: components["responses"]["InternalError"];
        };
    };
    resumeOnlineOrdering: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
            };
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Pedidos reanudados; responde la configuración. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["OnlineOrdering"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["UnprocessableEntity"];
            500: components["responses"]["InternalError"];
        };
    };
    setClosedDay: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
            };
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description El día de operación que se cierra o se vuelve a abrir. */
                date: components["parameters"]["ClosedDate"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["ClosedDayInput"];
            };
        };
        responses: {
            /** @description Día cerrado; responde la configuración. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["OnlineOrdering"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["UnprocessableEntity"];
            500: components["responses"]["InternalError"];
        };
    };
    removeClosedDay: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
            };
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
                /** @description El día de operación que se cierra o se vuelve a abrir. */
                date: components["parameters"]["ClosedDate"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Día abierto; responde la configuración. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["OnlineOrdering"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["UnprocessableEntity"];
            500: components["responses"]["InternalError"];
        };
    };
    createDeliveryQuote: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["DeliveryQuoteRequest"];
            };
        };
        responses: {
            /** @description El costo del envío, o por qué queda por confirmar. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["DeliveryQuote"];
                };
            };
            400: components["responses"]["BadRequest"];
            404: components["responses"]["NotFound"];
            429: components["responses"]["TooManyRequests"];
            500: components["responses"]["InternalError"];
        };
    };
    getDeliverySettings: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description El tarifario. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    ETag: components["headers"]["ETag"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["DeliverySettings"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            500: components["responses"]["InternalError"];
        };
    };
    saveDeliverySettings: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
                /**
                 * @description El `ETag` de lo que se edita (un producto, la configuración de pedidos en línea) como lo leyó la pantalla. Si alguien lo guardó después, la respuesta es
                 *     `412 EDIT_CONFLICT` y no se guarda nada.
                 */
                "If-Match": components["parameters"]["IfMatch"];
            };
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["DeliverySettingsInput"];
            };
        };
        responses: {
            /** @description Tarifario guardado. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    ETag: components["headers"]["ETag"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["DeliverySettings"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            412: components["responses"]["PreconditionFailed"];
            422: components["responses"]["UnprocessableEntity"];
            428: components["responses"]["PreconditionRequired"];
            500: components["responses"]["InternalError"];
        };
    };
    getRainRate: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description La tarifa de lluvia. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["RainRate"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            500: components["responses"]["InternalError"];
        };
    };
    activateRainRate: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
            };
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Tarifa de lluvia encendida. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["RainRate"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            /**
             * @description La sucursal no tiene tabla de lluvia (`RAIN_RATE_NOT_CONFIGURED`) o la llave se usó con otra petición
             *     (`IDEMPOTENCY_KEY_REUSED`).
             */
            422: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    [name: string]: unknown;
                };
                content: {
                    "application/problem+json": components["schemas"]["Problem"];
                };
            };
            500: components["responses"]["InternalError"];
        };
    };
    deactivateRainRate: {
        parameters: {
            query?: never;
            header: {
                /**
                 * @description Llave que el cliente genera por cada intento de escritura (se recomienda un UUIDv7). Repetir la petición con la
                 *     misma llave y el mismo cuerpo devuelve la misma respuesta (con `Idempotency-Replayed: true`) sin repetir el
                 *     efecto; la misma llave con otro cuerpo es un error (`IDEMPOTENCY_KEY_REUSED`). Caduca a las 24 horas (ADR-0013).
                 */
                "Idempotency-Key": components["parameters"]["IdempotencyKey"];
            };
            path: {
                /** @description Sucursal. Todo lo que es de una sucursal (órdenes, caja, cocina) va bajo `/v1/branches/{branch_id}`. */
                branch_id: components["parameters"]["BranchId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Tarifa de lluvia apagada. */
            200: {
                headers: {
                    "X-Request-Id": components["headers"]["RequestId"];
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["RainRate"];
                };
            };
            400: components["responses"]["BadRequest"];
            401: components["responses"]["Unauthorized"];
            403: components["responses"]["Forbidden"];
            404: components["responses"]["NotFound"];
            409: components["responses"]["Conflict"];
            422: components["responses"]["UnprocessableEntity"];
            500: components["responses"]["InternalError"];
        };
    };
}
