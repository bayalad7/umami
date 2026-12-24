# CU-040 · Invitar a una persona con correo

- **Rol:** Administrador (invita) y la persona invitada (acepta) · **Canal / modalidad:** — · **Sprint:** 1.3 (sesión
  1.3.4) · **Estado:** Implementado en la 1.3.4: la API y la pantalla para aceptar (`/invitacion` de `apps/web`); la
  pantalla para invitar llega con la administración del personal (P-082)

## Situación

Quien trabaja con correo y contraseña (otra administradora, un gerente, el contador que revisa los cortes) no se da de
alta como el personal que solo usa PIN (CU-023): su cuenta es suya y le puede servir en otras empresas. El
administrador la **invita** a su sucursal con los roles que tendrá ahí, y la persona acepta desde un enlace. Mientras
Umami no mande correos (P-063), el administrador copia el enlace y se lo manda por WhatsApp.

## Pasos

1. El administrador abre «Personal», toca «Invitar con correo», escribe el correo y el nombre de la persona, elige sus
   roles en la sucursal (y, si aplica, «Atender pedidos») y toca «Crear invitación».
2. Umami muestra el enlace de la invitación y hasta cuándo sirve (7 días). El administrador lo copia y se lo manda.
3. La persona abre el enlace: ve qué empresa y qué sucursal la invitan, quién y con qué roles. Umami no dice si su
   correo ya tiene cuenta; la pantalla ofrece las dos salidas.
   - **«Crear mi contraseña»** (no tiene cuenta): escribe su nombre y una contraseña de 15 caracteres o más.
   - **«Ya tengo cuenta»**: entra con su correo y su contraseña de siempre y toca «Aceptar invitación».
4. Umami la asigna a la sucursal con los roles de la invitación y la deja dentro, ya en esa empresa.

## Reglas

- La respuesta al invitar es **la misma** exista o no una cuenta con ese correo: crear una invitación no revela si la
  persona ya usa Umami en otro negocio (ADR-0026 §4).
- El enlace es de **un solo uso** y dura **7 días**. Si el administrador vuelve a invitar al mismo correo en la misma
  sucursal, el enlace anterior deja de servir: solo vale el último.
- Un enlace que no existe, ya se usó, venció o fue reemplazado se ve igual: «Esta invitación ya no sirve».
- La asignación se crea **solo al aceptar**. Si la persona ya había trabajado en esa sucursal y se le dio de baja, se
  reactiva su misma asignación y sus roles quedan exactamente los de la invitación.
- «Ya tengo cuenta» solo acepta con la cuenta del **correo de la invitación**: si entró con otra, Umami lo dice y no
  acepta. Una sesión de PIN no acepta invitaciones.
- «Crear mi contraseña» con un correo que ya tiene cuenta responde lo mismo que un inicio de sesión fallido: hay que
  entrar con la contraseña de siempre.
- Al aceptar se emite una sesión nueva (token nuevo, ADR-0026 §1); si la persona venía con sesión, la anterior se cierra.
- Solo invita quien tiene el permiso «Invitar» (rol `ADM`) en esa sucursal. El personal que solo entra con PIN no se
  invita: se da de alta con CU-023.
- **Límite conocido** (ADR-0026 §4): mientras el enlace pase por las manos del administrador, él podría abrirlo e
  intentar «Crear mi contraseña» y así saber si el correo ya tiene cuenta. Se resuelve con el envío de correo (P-063),
  antes de vender Umami a otros negocios.

## Resultado esperado (lo que la prueba comprueba)

- Invitar responde `201` con el enlace (`umi_…`, solo su huella queda en la base) y nunca dice si el correo existe.
- Ver la invitación muestra empresa, sucursal, quién invitó y los roles; `404` si se usó, venció o fue reemplazada.
- Crear la cuenta desde la invitación deja a la persona con contraseña, asignación y roles, y con sesión en esa empresa.
- Aceptar con la sesión del correo correcto agrega la empresa a las de la persona; con otro correo, `403`.
- El mismo enlace no se puede usar dos veces, ni aunque lleguen dos aceptaciones al mismo tiempo.
- Una invitación de una empresa no se ve ni se usa desde otra (separación por empresa).
