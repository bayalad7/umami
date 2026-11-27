# Changelog

Todos los cambios importantes del proyecto se anotan aquí. Formato basado en
[Keep a Changelog](https://keepachangelog.com/es-ES/1.1.0/); versiones con [SemVer](https://semver.org/lang/es/).

## [Sin publicar]

### Cambiado

- pnpm se instala con npm, sin Corepack (Node 25+ ya no lo incluye); versiones exactas en el ADR-0017.
- Los 17 ADR del stack pasaron a **Aceptado** con correcciones: PostgreSQL 19, RLS forzado con rol de aplicación sin
  privilegios, `coder/websocket`, River con versión fijada, Wails v3 estable, `uuid.NewV7()` de Go 1.27, base de
  desarrollo sin contraseña solo en local y repositorio público con protecciones.

### Agregado

- Guía de instalación del entorno con versiones fijadas (Go 1.27.4, Node 26.13.1, pnpm 12.23.0, Docker, mdBook),
  pasos para macOS, Windows y Linux y comandos de verificación.
- `.nvmrc` y extensiones recomendadas de VS Code (`.vscode/extensions.json`).

- Tabla de versiones verificadas el 2026-11-27 en el ADR-0017.

- Documentación base del proyecto: `CLAUDE.md`, plan de trabajo por fases, biblioteca de prompts por sesión,
  registro de pendientes y bitácora.
- ADR 0001 a 0017 con el stack propuesto (Go, PostgreSQL, OpenAPI/AsyncAPI, React, Wails v3, Expo, Umami UI).
- Análisis de los proyectos anteriores (`el-machin` y `umami` en Laravel).
- Conceptos: visión general, arquitectura, operación por rol, glosario y brief de marca.
- Skills de Claude Code (`/iniciar-sesion`, `/sesion`, `/revisar`, `/cerrar-sesion`, `/cerrar-sprint`,
  `/explicar`, `/nuevo-adr`, `/cambiar-contrato`, `/buscador`) y agente `investigador-restaurantero`.
