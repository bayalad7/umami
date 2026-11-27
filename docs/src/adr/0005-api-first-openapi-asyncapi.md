# ADR-0005: API-first con OpenAPI 3.1 y AsyncAPI 3

- **Estado:** Aceptado — sesión 0.1.1
- **Fecha:** 2026-11-27

## Contexto

Cuatro apps consumen la misma API, más integraciones externas. En el-machin la regla de precio estaba escrita dos
veces (JavaScript y PHP) y había que mantenerlas iguales a mano. Necesitamos que backend y pantallas no se
desincronicen nunca.

## Decisión

El contrato es la fuente de verdad: `contracts/openapi.yaml` (REST) y `contracts/asyncapi.yaml` (eventos en tiempo
real). De ahí se generan los tipos y el cliente de TypeScript (`packages/api-client`). Errores con el formato
estándar *Problem Details* (RFC 9457). Casos compartidos en `contracts/examples/` (por ejemplo `pricing/`) que
deben pasar tanto el backend como `packages/domain`. **El contrato cambia antes que el código.**

## Alternativas consideradas

| Opción | A favor | En contra |
|---|---|---|
| **OpenAPI + AsyncAPI (elegida)** | Estándar, independiente del lenguaje, sirve para documentar la API pública | Escribir YAML a mano |
| Código primero (generar OpenAPI desde Go) | Menos archivos | El contrato cambia sin que nadie lo decida |
| gRPC / Connect | Tipos fuertes | Más complejo para navegador y webhooks de terceros |
| GraphQL | Consultas flexibles | Caché y permisos más difíciles; demasiado para este caso |

## Consecuencias

- **Positivas:** un cambio de API rompe la compilación de cada app afectada; documentación de API gratis.
- **Negativas:** disciplina (skill `/cambiar-contrato`).
- **Revertir:** el código ya existe; solo se dejaría de generar desde el contrato.
