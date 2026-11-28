# ADR-0014: Ramas, CI y versiones

- **Estado:** Aceptado — sesión 0.1.1
- **Fecha:** 2026-11-27

## Contexto

Lo trabaja una sola persona con Claude Code; el flujo debe ser simple, igual al de cargo-3d.

## Decisión

- `develop`: todo el trabajo diario, commits directos. `main`: solo versiones, avance rápido desde `develop` y
  etiqueta `vX.Y.Z` (SemVer). Sin ramas de trabajo ni pull requests.
- `.github/workflows/ci.yml` en cada push: Go (`gofmt`, `go vet`, `go test -race`), TypeScript (lint, pruebas y
  build con Turborepo), contratos (validación) y documentación (`mdbook build`).
- `.github/workflows/release.yml` con la etiqueta: imagen Docker del backend y artefactos de las apps.
- Mensajes de commit: `área: descripción en presente`, en español.
- **El repositorio `bayalad7/umami` es público** (decidido en la sesión 0.1.1): Actions sin límite de minutos y
  GitHub Pages disponible. Por eso:
  - nada sensible entra nunca: secretos, `.env`, certificados CSD, llaves del PAC o de plataformas, datos de clientes,
    ventas reales (ya cubierto por `.gitignore` y las reglas de `CLAUDE.md`);
  - se activan en GitHub *secret scanning* y *push protection* para bloquear un secreto antes de que suba;
  - los secretos del CI y del despliegue viven en los *secrets* del repositorio, nunca en los workflows;
  - los workflows no corren con permisos de escritura en eventos de forks (`pull_request`, no `pull_request_target`).
- Si más adelante se vuelve privado, el plan Free da 2 000 minutos al mes en Linux (Umami usaría unos 400 a 800) y
  500 MB de paquetes; se revisa con un ADR nuevo.

## Notas de la sesión 0.1.4 (2026-11-27)

- **Acciones:** las oficiales (`actions/*`, `docker/*`) se usan por etiqueta de versión mayor; las de terceros se
  fijan por **SHA completo** con la versión en un comentario (hoy solo `pnpm/action-setup`), porque una etiqueta se
  puede mover y en un repositorio público eso es una puerta de entrada. Al actualizar una acción de terceros se revisa
  su cambio y se cambia el SHA a propósito.
- **Detección de cambios** en shell dentro de `ci.yml` (sin acciones de terceros): cada job corre solo si su parte
  cambió; un cambio al propio CI, una rama nueva o una ejecución manual revisan todo. El job `ci-ok` da un solo
  resultado.
- **Dependabot: solo alertas**, sin *security updates*. Las actualizaciones de seguridad abren pull requests y este
  proyecto no usa pull requests; las alertas se revisan en cada `/cerrar-sprint` y el arreglo es un commit normal en
  `develop`. Activadas el 2026-11-27 (P-019).
- La primera imagen publicada en `ghcr.io` puede quedar como paquete privado aunque el repositorio sea público; se
  revisa su visibilidad al publicar `v0.1.0`.

## Alternativas consideradas

| Opción | A favor | En contra |
|---|---|---|
| **develop + main (elegida)** | Simple; `main` siempre es lo publicado | Sin revisión de otra persona (la hace `/revisar`) |
| GitFlow completo | Estándar en equipos | Ramas de más para una persona |
| Solo `main` | Lo más simple | Lo publicado y lo diario se mezclan |

## Consecuencias

- **Positivas:** historial limpio; publicar es un comando.
- **Negativas:** si entra más gente, hay que pasar a pull requests (nuevo ADR).
- **Revertir:** activar protección de ramas y pull requests en GitHub.
