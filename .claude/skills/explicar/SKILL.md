---
name: explicar
description: Explica a Benjamín un archivo, una función, un error del compilador o un concepto de Go, TypeScript, React o del negocio, con el código real del proyecto.
argument-hint: "[archivo, función, error pegado o concepto]"
disable-model-invocation: true
---

# Explicar: $ARGUMENTS

Responde siempre en español. **No modifiques archivos en esta skill.**

## Qué hacer

1. Si no hay nada que explicar, pregunta qué quiere entender y detente.
2. Identifica qué pidió:
   - **Un archivo o función:** léelo completo y explícalo de arriba abajo: para qué existe, qué recibe, qué devuelve,
     cómo se conecta con el resto y por qué está hecho así (cita el ADR o el caso de uso si existe).
   - **Un error:** primero qué significa el mensaje palabra por palabra, después por qué ocurre en este código y al
     final cómo se arregla. Muestra la línea, pero no la cambies.
   - **Un concepto técnico:** explícalo con un ejemplo del código real del proyecto y di en qué archivo verlo.
   - **Un concepto del negocio** (factura global, corte Z, comanda): explícalo con la operación de El Machín y
     enlaza el glosario y el caso de uso.
3. Go se explica en términos de Go, sin comparar con otros lenguajes. Lo que digas tiene que ser cierto: si hay duda,
   compruébalo con un programa en el directorio temporal antes de afirmarlo.
4. Si el concepto ya tiene capítulo en `docs/src/aprendizaje/`, enlázalo. Si no y es importante, propón agregarlo.
5. Termina con una pregunta corta para comprobar que se entendió (sin dar la respuesta).
