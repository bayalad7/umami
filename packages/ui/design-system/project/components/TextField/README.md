Campo de texto: etiqueta arriba, ayuda o error abajo, e ícono opcional a la izquierda.

## Qué pasa quien lo usa

- `label` (obligatorio): qué se escribe («Teléfono»). El marcador (`placeholder`) es solo un ejemplo; nunca sustituye a la etiqueta.
- `description`: ayuda debajo («10 dígitos»). Se oculta mientras hay un error.
- `errorMessage`: el error, en español y diciendo qué hacer. Marca el campo como inválido; el lector de pantalla lo lee con la etiqueta.
- `icon`: decorativo, para reconocer el campo de un vistazo.
- `size`: `staff` (48 px, por omisión) o `customer` (44 px).
- Lo demás es del campo de React Aria: `value`, `defaultValue`, `onChange`, `type`, `name`, `isRequired`, `autoComplete`…

## Reglas

- El error lleva ícono y texto, nunca solo el borde rojo.
- El anillo de foco rodea todo el recuadro en cuanto el campo recibe el foco.
