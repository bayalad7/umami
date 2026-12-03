# 2 dic 2026 · Permisos, dispositivos con PIN y autorizaciones

**Sesión:** 1.2.3 · **Área:** api, dominio, bd, contratos, docs

## Qué se hizo

La sesión se trabajó en tres tramos con pausa (decisión de Benjamín), con un commit por tramo.

- **Tramo A, permisos (contrato 0.4.0):** `identity.Permission` con cinco permisos (`ManageStaff`, `ManageDevices`,
  `RequestApproval`, `DecideApprovals`, `Invite`) y `Access.Can`; `store.LoadAccess`; `routeTable` en
  `httpapi/routes.go` con las 29 operaciones del contrato y lo que pide cada una (pública, sesión, dispositivo o
  permiso). El router registra las rutas solo desde esa tabla, que se exporta a `contracts/fixtures/routes.json` y
  revisa `check-routes.mjs`. Concepto nuevo `conceptos/permisos.md`. Tres rutas nuevas en el contrato: alta del
  personal con PIN, PIN temporal nuevo y lista de dispositivos.
- **Tramo B, dispositivos y PIN (contrato 0.5.0):** migración `00008` (`staff_pins` sin acceso de la API al hash,
  `device_pairing_codes`, ventana de fallidos y pausa en `devices`, `sessions.device_id` y `must_change_pin`, funciones
  nuevas de `auth`); `DeviceService` (emparejar, entrar con PIN, bloqueos 5 → 5 min que se duplican, deshabilitar a los
  10, pausa del dispositivo con 20 fallidos en 15 min, cambiar el PIN, alta del personal); 11 rutas con
  `requireDevice` real y `403 PIN_CHANGE_REQUIRED`. Cambiar el PIN responde la sesión nueva (`200`).
- **Tramo C, autorizaciones:** migración `00009` (`approvals`, RLS por empresa); `ApprovalService` con el modo local
  (token `uma_` de 2 minutos, de un solo uso, atado a acción, objetivo, importe tope, sucursal y sesión) y `Consume`;
  `POST` y `GET …/approvals`. El modo remoto responde `400` en `/mode` hasta la 2.2.3.
- **Datos ficticios (P-070):** `cmd/sampledata` por escenas (`auth`, `devices`) con `--only`; la escena `devices`
  recorre por la API la tablet, el personal con PIN, el PIN temporal, la autorización y la baja de la tablet.
- **Revisión (`/revisar` de los tres tramos):** 4 hallazgos importantes y 5 menores, corregidos todos salvo el de la
  transacción del token (P-074). Migración `00010`: `auth.set_pin` revisa la asignación y
  `auth.revoke_user_pin_sessions` cierra las sesiones de PIN de una persona.
- **Documentación:** ADR-0026 («Cómo quedó en la sesión 1.2.3»), modelo de datos, permisos, datos ficticios, CU-023 y
  CU-024, `contracts/README.md`, capítulo 06 de la guía de Go y el prompt de la 2.2.3.

## Decisiones

- **Las invitaciones pasan a la 1.3.4** (P-073): sin envío de correo aportaban poco y la sesión ya era grande.
- **Una sesión de PIN solo actúa en la sucursal de su dispositivo** (404 en otra), aunque la persona trabaje en ambas.
- **Resetear un PIN pide `ManageStaff` en todas las sucursales de la persona:** el PIN es de la empresa; sin la regla,
  el gerente de una sucursal podía entrar como la dueña en otra.
- **El PIN no lleva límite por IP:** todas las tablets comparten la IP del restaurante; lo protegen los límites por
  persona y por dispositivo.
- **Los PIN equivocados en una autorización bloquean pero no deshabilitan** el PIN del administrador (quien escribe es
  otra persona); pasados 10 se queda en el bloqueo máximo de 80 minutos.
- **El vencimiento de una autorización se calcula al leer** (AU5 y AU7), sin un proceso que cambie la columna.
- **Se encontró un error de la 1.2.2 en los datos ficticios:** todas las personas compartían el mismo `http.Client`
  (y sus cookies); ahora cada una tiene el suyo.

## Verificación

- `gofmt -l backend` vacío, `go vet ./backend/...`, `sqlc diff` limpio y `scripts/servicios/probar-go.sh` en verde contra
  `umami-db-1`; ninguna base `umami_test_…` quedó en el contenedor.
- `pnpm --filter @umami/contracts lint` y `test`: 29 respuestas reales cumplen el contrato; las 29 operaciones declaran
  qué piden (21 implementadas). `pnpm format:check` y `mdbook build docs` sin errores.
- `scripts/servicios/datos-ficticios.sh` cargó las dos escenas en la base `umami` sin ningún `⚠`. No se creó nada nuevo
  en Docker.

## Pendientes

P-074 (agendado en la 2.2.3); P-073 (agendado en la 1.3.4); P-070 (cerrado).
