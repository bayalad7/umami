---
name: revisar
description: Revisión de código como ingeniero senior de los cambios de develop que aún no se suben, más los que no tienen commit. Entrega hallazgos priorizados sin modificar archivos.
argument-hint: "[enfoque opcional, ej. seguridad, dinero o pruebas]"
model: opus
effort: high
disable-model-invocation: true
---

# Revisión de código

Responde siempre en español. Actúa como un ingeniero senior que revisa los cambios antes de subirlos a `develop`.
**No modifiques archivos en esta skill.**

## Cambios a revisar

- Rama: !`git branch --show-current 2>/dev/null || true`
- Commits sin subir:
!`git log --oneline origin/develop..HEAD 2>/dev/null || true`
- Archivos cambiados en esos commits:
!`git diff --stat origin/develop...HEAD 2>/dev/null || true`
- Cambios sin commit:
!`git status --short 2>/dev/null || true`

Enfoque pedido por Benjamín (puede venir vacío): $ARGUMENTS

## Qué revisar

Lee el diff completo (`git diff origin/develop...HEAD` y `git diff`) y los archivos necesarios para entenderlo:

1. **Correctitud:** lógica, casos límite (ceros, listas vacías, límites exactos), errores sin revisar, `panic`.
2. **Dinero e impuestos:** centavos `int64`, nunca `float`; redondeos según ADR-0012; la suma de las partes igual al
   total; el precio solo se calcula en el servidor y la vista previa usa los casos de `contracts/examples/pricing/`.
3. **Separación por empresa:** toda consulta con `company_id`/`branch_id`, transacción con `SET LOCAL`, prueba de
   separación presente (ADR-0011).
4. **Estados:** transiciones según `conceptos/estados.md`; permisos; evento publicado en la misma transacción.
5. **Idempotencia y red mala:** escrituras con `Idempotency-Key`, webhooks procesados una sola vez, reintentos seguros.
6. **Contrato primero:** si cambió la API o los eventos, `contracts/` cambió también y coincide con el código.
7. **Fronteras:** los dominios no importan HTTP ni el `store` de otro dominio; las apps solo usan `packages/api-client`;
   las pantallas no tienen colores ni tamaños a mano (reglas de diseño).
8. **Pruebas:** cubren el comportamiento nuevo y los bordes; nombres que describen el comportamiento.
9. **Documentación:** comentarios de lo exportado, nivel de comentario según «Estado», ADR si hubo decisión.
10. **Seguridad:** entradas sin validar, secretos o datos fiscales en código o logs, datos personales de clientes en
    fixtures, límites de tamaño y tiempo, permisos por rol.
11. **Concurrencia** (si hay goroutines): estado compartido sin protección, goroutines que no terminan, `context` ignorado.
12. **Simplicidad:** código más complejo de lo necesario para que Benjamín lo mantenga.

## Formato de la respuesta

Hallazgos ordenados de más grave a menos grave. Para cada uno: **Gravedad** (Bloqueante / Importante / Menor),
**Dónde** (archivo y línea), **Qué pasa** (con un ejemplo concreto de cuándo falla) y **Cómo arreglarlo**.

Si una categoría no tiene problemas, no la menciones. Di claramente si no hay bloqueantes. Termina preguntando
cuáles hallazgos quiere Benjamín que se corrijan.
