---
name: cambiar-contrato
description: Cambia primero el contrato (contracts/openapi.yaml, contracts/asyncapi.yaml o contracts/examples/) según la regla 9, y se detiene antes de tocar el código hasta que Benjamín apruebe.
argument-hint: "[descripción del cambio]"
disable-model-invocation: true
---

# Cambio de contrato: $ARGUMENTS

Responde siempre en español. Aplica la regla 9 de `CLAUDE.md`: **el contrato cambia primero, el código después**.
En esta skill solo se cambian archivos de `contracts/`.

## Estado de los contratos

!`ls -1 contracts contracts/examples 2>/dev/null || true`
!`git status --short contracts 2>/dev/null || true`

## Qué hacer

1. Si la descripción está vacía, pregunta qué cambio se necesita y detente.
2. Decide qué contrato cambia: **REST** (`openapi.yaml`), **eventos en tiempo real** (`asyncapi.yaml`), **casos
   compartidos** (`examples/`, p. ej. `pricing/`). Pueden ser varios.
3. **Propón el cambio sin escribirlo:**
   - el fragmento nuevo o modificado, siguiendo las convenciones de `contracts/README.md` (errores RFC 9457,
     paginación, `Idempotency-Key`, centavos, UUIDv7, nombres según el glosario);
   - un ejemplo de petición y respuesta (o de evento);
   - permisos por rol que pide cada ruta o canal;
   - si **rompe compatibilidad** o no, y la versión nueva según SemVer (en 0.x, un cambio que rompe sube la menor);
   - la lista de lugares que habrá que cambiar después: Go (`internal/httpapi`, dominio, `internal/realtime`),
     `packages/api-client` (regenerar), `packages/domain`, apps afectadas, casos de prueba.
4. Espera la aprobación de Benjamín.
5. Cuando apruebe: escribe el cambio, actualiza los ejemplos, sube la versión del contrato, valida con `pnpm --filter @umami/contracts lint` y `test` y,
   si existen paquetes generados, regenéralos con su script de pnpm.
6. **Detente antes de cambiar código.** Resume qué cambió y la lista del paso 3, y pregunta si seguimos con la
   implementación en esta sesión o en otra.
