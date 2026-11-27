# ADR-0015: Docker en desarrollo y producción; VPS con Caddy

- **Estado:** Propuesto
- **Fecha:** 2026-11-27

## Contexto

Benjamín ya opera un VPS (Hostinger) donde corre el-machin. Un restaurante no puede quedarse sin sistema por un
despliegue mal hecho, y los datos (ventas, CFDI) se deben respaldar y poder restaurar.

## Decisión

- **Desarrollo:** `docker-compose.yml` con PostgreSQL (puerto local); el backend corre con `go run` o con perfil `api`.
- **Producción:** Docker Compose en el VPS: imagen del backend (binario estático, imagen *distroless*), PostgreSQL con
  volumen y **Caddy** como proxy con HTTPS automático; las apps web como archivos estáticos servidos por Caddy.
- Respaldos diarios cifrados fuera del VPS y **restauración de prueba mensual**.

## Alternativas consideradas

| Opción | A favor | En contra |
|---|---|---|
| **Compose en VPS + Caddy (elegida)** | Barato, simple, ya hay VPS | Operarlo uno mismo |
| Kubernetes | Escala mucho | Exagerado para la etapa |
| Plataforma administrada (Fly.io, Render, Railway) + PostgreSQL administrado | Menos operación | Costo en dólares que crece; latencia según región |

## Consecuencias

- **Positivas:** costo bajo y predecible; mismo `compose` en local y producción.
- **Negativas:** respaldos y actualizaciones de seguridad son responsabilidad propia (sesión 1.6.2).
- **Revertir:** la imagen Docker corre en cualquier plataforma administrada.
