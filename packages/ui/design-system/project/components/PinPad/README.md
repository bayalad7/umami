Teclado del PIN para las tablets y pantallas de la sucursal: un punto por lugar, los números del 0 al 9, borrar y enviar.

## Qué pasa quien lo usa

- `label` (obligatorio): qué PIN se escribe («PIN de Lupe», «PIN nuevo»). Nombra al teclado para el lector de pantalla.
- `value` y `onChange`: los números escritos, como texto (los ceros a la izquierda cuentan). La pantalla guarda el valor y decide cuándo borrarlo.
- `onSubmit` y `submitLabel`: la acción de enviar, con verbo + objeto («Entrar», «Cambiar PIN»).
- `minLength` y `maxLength`: por omisión, de 4 a 6 números.
- `errorMessage`, `isPending` e `isDisabled`.

## Reglas

- Nunca muestra los números: en una tablet compartida cualquiera que pase vería el PIN. El lector de pantalla dice «3 de 6 números».
- Teclas de 64 px de alto, más que los 48 px mínimos del personal.
- Enviar se habilita con el mínimo de números; al llegar al máximo, las teclas de números se deshabilitan.
- Con el foco dentro del teclado se puede escribir con un teclado físico (números y retroceso).
