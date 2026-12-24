# CU-023 · Dar de alta al personal con su rol

- **Rol:** Administrador · **Canal / modalidad:** — · **Sprint:** 1.2 · **Estado:** Validado con El Machín; personal con PIN implementado en la API en la 1.2.3 y, en la tablet de `apps/web` (entrar con PIN y cambiar el temporal) y las invitaciones por correo (CU-040), en la 1.3.4

## Situación

Con Umami, las cuatro personas que hoy atienden tienen **roles fijos** (caja, cocina, mesero…), y Benjamín es el
administrador.

## Pasos

1. Abre «Personal» y toca «Agregar persona».
2. Escribe su nombre, elige su rol en la sucursal y le asigna un PIN **temporal** de 4 a 6 dígitos.
3. Toca «Guardar persona». Ya puede entrar en cualquier dispositivo registrado de la sucursal: toca su nombre, escribe
   el PIN temporal y Umami le pide cambiarlo por uno que solo ella conozca.

## Reglas

- Además del rol, se le puede dar el permiso «Atender pedidos» (capturar y confirmar pedidos de WhatsApp, teléfono y
  web), que en El Machín tienen los cuatro.
- Una persona puede tener más de un rol si hace falta, pero cada acción queda con su nombre.
- El PIN sirve para entrar rápido en dispositivos de la sucursal; desde un equipo que no es de la sucursal, el
  administrador entra con correo y contraseña (ADR-0026).
- El PIN no tiene que ser único: primero se elige el nombre. No se aceptan PIN triviales (`0000`, `1234`).
- 5 PIN equivocados seguidos lo bloquean unos minutos; 10 lo deshabilitan hasta que el administrador ponga uno temporal
  nuevo.
- Dar de baja a alguien no borra lo que hizo: solo le quita la entrada.

## Resultado esperado (lo que la prueba comprueba)

- Cada ruta de la API permite solo los roles que le corresponden.
