# CU-023 · Dar de alta al personal con su rol

- **Rol:** Administrador · **Canal / modalidad:** — · **Sprint:** 1.2 · **Estado:** Validado con El Machín

## Situación

Con Umami, las cuatro personas que hoy atienden tienen **roles fijos** (caja, cocina, mesero…), y Benjamín es el
administrador.

## Pasos

1. Abre «Personal» y toca «Agregar persona».
2. Escribe su nombre, elige su rol en la sucursal y le asigna un PIN de 4 a 6 dígitos.
3. Toca «Guardar persona». Ya puede entrar en cualquier dispositivo registrado de la sucursal con su PIN.

## Reglas

- Además del rol, se le puede dar el permiso «Atender pedidos» (capturar y confirmar pedidos de WhatsApp, teléfono y
  web), que en El Machín tienen los cuatro.
- Una persona puede tener más de un rol si hace falta, pero cada acción queda con su nombre.
- El PIN sirve para entrar rápido en dispositivos de la sucursal; el administrador entra con contraseña.
- Dar de baja a alguien no borra lo que hizo: solo le quita la entrada.

## Resultado esperado (lo que la prueba comprueba)

- Cada ruta de la API permite solo los roles que le corresponden.
