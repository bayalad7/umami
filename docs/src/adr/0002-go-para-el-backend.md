# ADR-0002: Go para el backend, como monolito modular

- **Estado:** Aceptado — sesión 0.1.1
- **Fecha:** 2026-11-27

## Contexto

El backend de un restaurante necesita: API para muchas apps, tiempo real (comandas a cocina en menos de un
segundo), trabajos en segundo plano (timbrar CFDI, recibir pedidos de plataformas, descontar inventario), webhooks
de terceros, y en el futuro **correr dentro del restaurante sin internet** (ADR-0008, sprint 3.6).

El intento anterior usó Laravel 12 con la lógica en stored procedures de MariaDB. Funcionó para arrancar, pero
necesitaba PHP-FPM, Redis, Reverb y Horizon como procesos separados, y no se puede empaquetar dentro de una app
de escritorio. Benjamín ya está aprendiendo Go con cargo-3d.

## Decisión

Backend en **Go**, como **monolito modular**: un solo binario con la API REST, el servidor WebSocket y los
trabajadores de la cola; cada dominio (`catalog`, `ordering`, `kitchen`, `billing`…) es un paquete en
`backend/internal/` con fronteras claras. Rutas con `net/http` de la librería estándar.

## Alternativas consideradas

| Opción | A favor | En contra |
|---|---|---|
| **Go (elegida)** | Un binario estático que corre igual en el VPS y dentro de la app de escritorio (modo sin conexión); concurrencia para WebSocket; poco consumo de memoria; mismo lenguaje que cargo-3d | Más código propio que un framework con todo incluido; los tipos se comparten con TS por el contrato, no directo |
| Laravel (anterior) | Todo incluido (auth, colas, WebSocket); Benjamín ya lo conoce | Varios procesos (FPM, Reverb, Horizon, Redis); no se puede embeber en escritorio; lógica en SP difícil de probar |
| TypeScript (NestJS o Hono + Drizzle) | Un solo lenguaje en todo el proyecto; tipos compartidos sin generar | Node no se empaqueta tan fácil para correr local; dos ecosistemas de Node que mantener (servidor y apps) con más dependencias |
| Elixir / Phoenix | Tiempo real excelente | Lenguaje nuevo, ecosistema pequeño en México, sin camino al escritorio |

## Consecuencias

- **Positivas:** despliegue simple (una imagen Docker pequeña), el mismo código puede correr como «hub» local en
  el restaurante, rendimiento de sobra para muchas sucursales en un VPS modesto.
- **Negativas:** hay que escribir a mano lo que un framework trae (validación, middleware); se compensa con
  generación desde el contrato y pocas librerías bien elegidas (cada una con ADR).
- **Revertir:** el contrato OpenAPI hace que las apps no dependan del lenguaje del backend.
