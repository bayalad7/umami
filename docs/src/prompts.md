# Biblioteca de prompts por sesión

Este documento tiene **el prompt de cada sesión de trabajo**, en el orden del [Plan de trabajo](plan.md). Cada
sprint se divide en sesiones cortas con una sola meta.

## Cómo usar este documento

Todo se trabaja directo en `develop`. Hay dos formas de usar cada sesión:

1. **Con la skill `/sesion` (recomendado):** escribe `/sesion 0.1.2` y Claude busca aquí la sesión, la lee completa
   y la ejecuta empezando por un plan.
2. **Copiando el prompt:** copia el bloque «Prompt» y pégalo en Claude Code.

```
git switch develop && git pull
claude
/model <modelo de la sesión>
/iniciar-sesion
/sesion <número>          ← revisas y apruebas el plan antes de que escriba código
... trabajo ...
/revisar                  ← opcional
/cerrar-sesion
git add -A && git commit  (con el mensaje que te propone) && git push
```

## Formato de cada sesión

Cada sesión tiene un número `fase.sprint.sesión` (por ejemplo `0.1.2`) y estos campos:

- **Modelo:** el modelo y el esfuerzo sugeridos (`/model` y `/effort`).
- **Necesitas:** lo que debe existir antes de empezar.
- **Prompt:** el texto que se le da a Claude Code.
- **Terminada cuando:** cómo sabes que la sesión cumplió su meta.

> **Regla para editar este documento:** el encabezado de cada sesión debe empezar con `### ` seguido del número y un
> espacio (`### 0.1.2 — ...`). La skill `/sesion` busca exactamente ese formato.

Las sesiones de las fases 2 y 3 están escritas con menos detalle a propósito: al cerrar el sprint anterior se
revisan y se completan con lo aprendido (`/cerrar-sprint` lo recuerda).

---

# Fase 0 — Cimientos

## Sprint 0.1 — Stack, entorno y monorepo

### 0.1.1 — Revisión y aceptación del stack

- **Modelo:** `opus` / `high`
- **Necesitas:** haber leído `CLAUDE.md`, `docs/src/analisis/` y los ADR 0001 a 0017.

**Prompt:**

```
Sprint 0.1, sesión 1: revisión del stack. No escribas código.

Lee los ADR 0001 a 0017 (todos en estado Propuesto), docs/src/analisis/ y
docs/src/conceptos/arquitectura.md. Para cada ADR:
1. Resúmelo en dos líneas y dime qué lo haría una mala decisión para un
   restaurante en México operado por una sola persona que desarrolla.
2. Verifica en las fuentes oficiales que cada tecnología siga vigente y
   tenga versión estable hoy (Go, PostgreSQL, River, sqlc, pgx, React,
   Vite, TanStack, Tailwind v4, React Aria Components, Wails v3, Expo).
   Cita la fuente y la versión. Si Wails v3 no tiene versión estable,
   dilo y propón qué hacer (mantener, esperar al sprint 2.5 o Tauri 2).
3. Señala contradicciones entre ADR o con CLAUDE.md.

Después hazme las preguntas que necesites, todas juntas. Con mis
respuestas: cambia a Aceptado los que apruebe, corrige o reemplaza los que
no (con /nuevo-adr si hace falta) y actualiza la tabla Stack de CLAUDE.md.
```

- **Terminada cuando:** cada ADR está en **Aceptado** o reemplazado, y la tabla «Stack» de `CLAUDE.md` coincide.
  Cierra P-001.

### 0.1.2 — Instalación del entorno

- **Modelo:** `sonnet` / `medium`
- **Necesitas:** 0.1.1 terminada.

**Prompt:**

```
Sprint 0.1, sesión 2: entorno de desarrollo.

Revisa qué tengo instalado (go, node, pnpm, docker, mdbook, gh, git) y
guíame para instalar lo que falta en macOS, con la última versión estable
de cada uno según ADR-0017 (Node LTS con nvm; pnpm con npm, sin Corepack:
Node 25+ ya no lo incluye). No instales nada sin decirme el comando primero.

Escribe docs/src/desarrollo/entorno/instalacion.md con: herramientas por
sistema (macOS, Windows y Linux), versión fijada de cada una, extensiones
de VS Code recomendadas (.vscode/extensions.json) y una sección
«Verificación» con los comandos y la salida esperada.
```

- **Terminada cuando:** todos los comandos de «Verificación» responden como dice el documento.

### 0.1.3 — Repositorio y esqueleto del monorepo

- **Modelo:** `sonnet` / `medium`
- **Necesitas:** 0.1.2 terminada. El repositorio `bayalad7/umami` con `main` y `develop` ya existe (P-002).

**Prompt:**

```
Sprint 0.1, sesión 3: esqueleto del monorepo (ADR-0001).

1. Confirma que estamos en develop, al día con origin, y que main y
   develop existen en GitHub.
2. Crea el esqueleto:
   - backend/go.mod (módulo github.com/bayalad7/umami/backend), go.work,
     backend/cmd/api/main.go con GET /health que responde JSON
     {"status":"ok","version":...}, en internal/httpapi, con su prueba de
     tabla. Solo librería estándar. Comentado casi línea por línea.
   - backend/internal/platform/config: lectura de variables de entorno
     con valores por omisión documentados y su prueba.
   - package.json raíz (packageManager: pnpm@12.23.0, engines node 26),
     pnpm-workspace.yaml (apps/*, packages/*), turbo.json con lint, test
     y build; elige con ADR el formateador de TypeScript (Prettier o Biome).
   - docker-compose.yml con PostgreSQL 19 (127.0.0.1:5434, volumen con
     nombre, sin contraseña en desarrollo según ADR-0015) y perfil "api"
     con la imagen del backend.
   - backend/Dockerfile multi-etapa con imagen final distroless no root.
   - .env.example comentado; scripts/servicios/levantar y detener (.sh
     y .command para macOS; .ps1 para Windows); .vscode/tasks.json.
   - Carpetas apps/{web,pedidos,desktop,mobile} y
     packages/{ui,api-client,domain} con .gitkeep.
3. Actualiza la sección Comandos y Estructura de CLAUDE.md.

Sigue las reglas de Docker de CLAUDE.md al probar la imagen.
Primero propón el plan.
```

- **Terminada cuando:** `go test ./backend/...` pasa, `docker compose up -d db` levanta PostgreSQL,
  `curl localhost:8090/health` responde (8090 para no chocar con cargo-3d) y no quedaron recursos de Docker de prueba.

### 0.1.4 — Integración continua

- **Modelo:** `sonnet` / `medium`
- **Necesitas:** 0.1.3 terminada y subida a GitHub.

**Prompt:**

```
Sprint 0.1, sesión 4: CI y publicación (ADR-0014).

Crea .github/workflows/ci.yml que corra en cada push a develop y main:
- Go: gofmt -l (vacío), go vet, go test -race, build de la imagen Docker.
- TypeScript: pnpm install --frozen-lockfile y turbo lint test build
  (que no falle mientras no haya paquetes).
- Contratos: validación de contracts/*.yaml cuando existan (dejar el paso
  listo y condicionado a que existan los archivos).
- Documentación: mdbook build docs.
Usa caché de Go y de pnpm, y filtros de rutas para no correr todo siempre.

Crea .github/workflows/release.yml que con una etiqueta vX.Y.Z publique la
imagen del backend en GitHub Container Registry.

Explica cada paso en comentarios. Repositorio público (ADR-0014):
permissions mínimos en cada workflow (contents: read), pull_request y
nunca pull_request_target, sin secretos en los archivos. Primero propón
el plan.
```

- **Terminada cuando:** el CI está en verde en GitHub con el push de la sesión.

### 0.1.5 — Cierre del sprint 0.1

- **Modelo:** `sonnet` / `low`
- **Necesitas:** 0.1.1 a 0.1.4 terminadas.

**Prompt:**

```
/cerrar-sprint 0.1
```

- **Terminada cuando:** el sprint está marcado en el plan y el Estado apunta a 0.2.1.

## Sprint 0.2 — Marca y sistema de diseño

### 0.2.1 — Brief de marca y referentes

- **Modelo:** `opus` / `high`
- **Necesitas:** `docs/src/ux/marca.md`. P-003 (búsqueda de la marca en el IMPI) puede seguir abierto: si ya hay
  resultado, se anota en `ux/marca.md` §Riesgos en esta sesión.

**Prompt:**

```
Sprint 0.2, sesión 1: brief de marca.

Lee docs/src/ux/marca.md. Investiga (con /buscador si hace falta) cómo se
presentan los sistemas de restaurante más usados en México y fuera
(Soft Restaurant, Parrot, Poster, Toast, Square for Restaurants, Lightspeed,
Loyverse) y qué hacen bien y mal en: marca, pantallas de cocina, caja y
web de pedidos. Una tabla, con fuentes.

Después entrevístame (preguntas todas juntas) sobre: cómo quiero que se
sienta Umami, qué no quiero, colores que me gustan o no, qué tan visible
debe ser Umami en la web de pedidos de un restaurante.

Con mis respuestas, actualiza docs/src/ux/marca.md: personalidad,
públicos, rutas creativas (3) con su idea, su riesgo y dónde brilla, y el
resultado de la revisión de marca (P-003).
```

- **Terminada cuando:** `ux/marca.md` tiene tres rutas creativas aprobadas para dibujar.

### 0.2.2 — Propuestas de logo

- **Modelo:** `opus` / `high`
- **Necesitas:** 0.2.1 terminada y **P-003 resuelto** (resultado de la búsqueda en el IMPI anotado en
  `ux/marca.md`). Si hay conflicto con la marca, se decide el nombre antes de dibujar.

**Prompt:**

```
Sprint 0.2, sesión 2: propuestas de logo.

Para cada una de las 3 rutas de docs/src/ux/marca.md dibuja en SVG a mano
(trazos y formas, sin texto que dependa de una fuente instalada: el
logotipo va convertido a trazos):
- isotipo, logotipo horizontal, versión en claro y oscuro, favicon a 16 y
  32 px y el ícono de app (cuadrado con margen de seguridad).
- cada ruta con su paleta tentativa (ux/marca.md §Rutas creativas).
Guárdalos en docs/src/ux/marca/propuestas/<ruta>/ (temporal: se borran al elegir).

Arma una página de comparación (docs/src/ux/marca/propuestas/index.html)
que muestre las tres rutas lado a lado en: ticket térmico en blanco y
negro, pantalla de cocina oscura, web de pedidos en celular, ícono en la
pantalla de inicio y favicon, junto a los colores de estado de operación.
Publícala como artifact para que la vea.

Explícame qué funciona y qué no de cada una y recomiéndame la mejor opción
con sus razones. La decisión es mía: espera a que elija.
```

Cuando elija: *«Refina la ruta X con estos cambios: …; pasa los SVG finales a packages/ui/src/brand/, escribe la
sección Logo de ux/sistema-diseno.md (usos, tamaños mínimos, lo que no se hace) y actualiza el artifact con el logo
oficial».*

Al actualizarlo, el artifact deja de ser la comparación y se vuelve la **página oficial de marca y sistema de
diseño** (`docs/src/ux/sistema/index.html`, publicada en la misma URL del artifact). Al elegir, se **borran todas las
propuestas** del proyecto y solo queda el logo oficial; el registro de la decisión va a `ux/marca.md`. La URL del artifact se anota en
`ux/sistema-diseno.md` §Página oficial para que las sesiones siguientes lo actualicen en vez de crear otro.

- **Terminada cuando:** hay un logo elegido con todas sus versiones en `packages/ui/src/brand/` y el artifact muestra
  el logo oficial.

### 0.2.3 — Color, tipografía y tokens

- **Modelo:** `opus` / `medium`
- **Necesitas:** 0.2.2 terminada.

**Prompt:**

```
Sprint 0.2, sesión 3: tokens de diseño (ADR-0010).

Propón y justifica:
1. Paleta por función (superficies, tinta, acento, bordes) en claro y
   oscuro, en OKLCH, derivada del logo elegido: parte de la paleta
   tentativa de su ruta (ux/marca.md §Rutas creativas) y antes cierra
   P-022 para comprobar que se distingue de la categoría.
2. Tokens de estado de operación: pendiente, en preparación, listo,
   entregado, cancelado, retrasado; y de sistema: éxito, aviso, error,
   información. Ninguno depende solo del color.
3. Un tema de alto contraste para cocina.
4. Tipografía: una para interfaz con cifras tabulares (verifica licencia y
   que tenga buen soporte de español), escala de tamaños, pesos.
5. Espacios, radios, sombras, tamaños táctiles (48 px personal, 44 px
   clientes), anchos de layout.
Revisa el contraste de cada pareja texto/fondo (mínimo 4.5:1) con un
script y muéstrame la tabla.

Con mi aprobación, crea packages/ui/src/styles/tokens.css (fuente única,
light-dark()), la sección correspondiente de docs/src/ux/sistema-diseno.md
y el ADR si hubo una decisión importante. Actualiza el artifact oficial de
marca y sistema de diseño (URL en ux/sistema-diseno.md §Página oficial)
con la paleta, los estados, la tipografía y la tabla de contraste. La
página oficial deja de tener colores escritos a mano: usa los valores de
tokens.css.
```

- **Terminada cuando:** `tokens.css` existe, el contraste pasa en claro, oscuro y alto contraste y el artifact oficial
  muestra los tokens.

### 0.2.4 — Paquete `@umami/ui` base

- **Modelo:** `sonnet` / `medium`
- **Necesitas:** 0.2.3 terminada; Node y pnpm instalados. Es el **primer paquete de TypeScript**: el primero que da
  tareas reales a Turbo y al CI.

**Prompt:**

```
Sprint 0.2, sesión 4: packages/ui (@umami/ui).

- package.json, tsconfig estricto, Tailwind CSS v4 con @theme que lee
  tokens.css y desactiva las paletas por omisión.
- Exporta los tokens también como objeto de TypeScript (para Expo), con
  el valor en hexadecimal de cada tema: React Native no entiende OKLCH ni
  light-dark() (ADR-0019).
- Componentes de presentación sobre React Aria Components: Button
  (primario, secundario, peligro, fantasma; tamaños; cargando), IconButton,
  StatusBadge (estados de operación con texto + ícono), Money (formato
  $1 250.00 con cifras tabulares), Logo (cambia de tema solo), Icon (Lucide
  con vocabulario appIcons).
- Vista previa en HTML (preview/) con todos los componentes en claro,
  oscuro y alto contraste. Súmalos al Design System oficial «Umami UI»
  (URL en ux/sistema-diseno.md §Página oficial): por cada componente su
  README.md y preview.html, más el bundle, según el formato del tipo
  Design System (léelo en el artifact antes de escribir).
- TSDoc en todo lo exportado. ESLint (configuración plana, reglas de React
  y TypeScript estricto) y prettier-plugin-tailwindcss según ADR-0018;
  pruebas de los componentes con Vitest + Testing Library.
- Primer paquete de TypeScript del monorepo: fija las versiones exactas
  de React, Tailwind, Vitest, ESLint y sus plugins en el ADR-0017; quita
  packages/ui/.gitkeep; comenta casi cada línea explicando los conceptos
  de TypeScript y React la primera vez que aparecen (mismo nivel que Go,
  ver «Estado» de CLAUDE.md).
- Agrega `node packages/ui/scripts/contrast.mjs` a las tareas del paquete
  y al CI: si un color rompe el contraste, el CI falla.
- Pasa al repo el generador del Design System oficial: un script que
  escribe tokens.json (y el README cuando cambie) a partir de tokens.css,
  y que falla si el Design System y tokens.css no coinciden; así no
  depende de archivos temporales (P-026).
Primero propón el plan.
```

- **Terminada cuando:** `pnpm --filter @umami/ui lint test build` pasa, la vista previa se ve en los tres temas y el
  job de TypeScript del CI corre lint, pruebas y build reales (no «0 tareas») y sale en verde.

### 0.2.5 — Patrones por rol y voz

- **Modelo:** `opus` / `medium`
- **Necesitas:** 0.2.4 terminada.

**Prompt:**

```
Sprint 0.2, sesión 5: patrones de pantalla por rol.

Con docs/src/conceptos/operacion.md y los tokens, boceta (HTML estático
con @umami/ui, sin lógica; en docs/src/ux/bocetos/, nunca en
packages/ui) las pantallas clave:
cliente: menú, platillo con opciones, carrito, checkout, seguimiento;
mesero: mapa de mesas, orden; cocina: tablero de comandas; caja: cobro y
mostrador; administración: editor de producto.
Indica en cada una: tamaño de pantalla objetivo, qué se ve a un metro,
acción primaria única.

Escribe docs/src/ux/pantallas.md (con capturas o enlaces a los bocetos) y
la guía de voz y textos en ux/sistema-diseno.md (tono, botones verbo +
objeto, formatos de dinero, hora y teléfono, mensajes de error).
Publica los bocetos como artifact para revisarlos. Al aprobarlos, suma los
patrones por rol y la guía de voz al Design System oficial «Umami UI»
(secciones del README o archivos .md propios), que queda completo.
```

- **Terminada cuando:** Benjamín aprueba los bocetos y la guía de voz, y el Design System oficial tiene logo, tokens,
  componentes, patrones y voz.

### 0.2.6 — Cierre del sprint 0.2

- **Modelo:** `sonnet` / `low`
- **Necesitas:** 0.2.1 a 0.2.5 terminadas.

**Prompt:**

```
/cerrar-sprint 0.2
```

- **Terminada cuando:** el sprint está marcado y el Estado apunta a 0.3.1.

## Sprint 0.3 — Operación, dominio y contratos

### 0.3.1 — Operación real de El Machín

- **Modelo:** `opus` / `high`
- **Necesitas:** el menú actual, el tarifario y tiempo para la entrevista.

**Prompt:**

```
Sprint 0.3, sesión 1: operación real y casos de uso (regla 6 de CLAUDE.md).

Lee docs/src/conceptos/operacion.md, glosario.md y docs/src/analisis/.
Entrevístame por bloques (espera mis respuestas antes de pasar al
siguiente): 1) cómo llega hoy cada pedido y quién lo atiende, 2) sala y
mostrador, 3) cocina y barra (estaciones, qué se prepara dónde, tiempos),
4) caja (turnos, formas de pago, propinas, cortes), 5) reparto (propio y
proveedor, efectivo vs transferencia), 6) plataformas, 7) facturación,
8) lo que más falla hoy.

Usa los bocetos de docs/src/ux/pantallas.md como apoyo: en cada bloque
muéstrame la pantalla del rol (captura de docs/src/ux/bocetos/) para que
diga qué sobra, qué falta o qué se hace distinto hoy.

Con mis respuestas: actualiza operacion.md y escribe los casos de uso en
docs/src/casos/<categoría>/cu-NNN-*.md con el formato de casos/README.md
(al menos los flujos felices de cada rol y los 10 casos de error más
importantes). Redacta los mensajes y botones de cada caso con la guía de
voz (ux/sistema-diseno.md §Voz y textos). Agrega cada caso al índice y a
SUMMARY.md. Sin datos personales de clientes.
```

- **Terminada cuando:** cada rol tiene sus casos en estado «Validado con El Machín».

### 0.3.2 — Máquinas de estado

- **Modelo:** `opus` / `high`
- **Necesitas:** 0.3.1 terminada.

**Prompt:**

```
Sprint 0.3, sesión 2: máquinas de estado.

A partir de los casos de uso, define los estados, transiciones permitidas,
quién puede hacer cada transición y qué evento se publica para: orden,
artículo de la orden, comanda, cuenta, pago, pedido en línea (aceptación),
entrega y turno. Incluye cancelaciones, reaperturas y qué pasa con un
artículo ya enviado a cocina.

Escribe docs/src/conceptos/estados.md con un diagrama por entidad (mermaid
o texto) y una tabla de transiciones. Cada transición cita los CU-NNN que
la justifican. Señala los casos de uso que contradicen una transición.

Cubre también P-023: las situaciones 1 a 7 de ux/referentes.md §Casos
borde (tiempo por comanda, agregados a una comanda abierta, cancelado
distinto de retrasado, tiempos del servicio, umbrales de fábrica, pago
dividido cancelado).

Decide si «retrasado» es un estado o una condición de tiempo (una
comanda puede estar «en preparación» y además retrasada). Si es una
condición, propón cómo ajustar StatusBadge de @umami/ui (hoy lo trata
como uno de seis estados) y los bocetos de cocina y mesas.
```

- **Terminada cuando:** cada caso de uso se puede recorrer con las máquinas de estado sin huecos.

### 0.3.3 — Modelo de datos v1

- **Modelo:** `opus` / `high`
- **Necesitas:** 0.3.2 terminada.

**Prompt:**

```
Sprint 0.3, sesión 3: modelo de datos v1. No escribas SQL todavía.

Lee docs/src/analisis/ (los dos), los ADR 0011, 0012 y 0013, estados.md y
el menú de El Machín: menu-default.json en la raíz del repo público
bayalad7/el-machin (gh api repos/bayalad7/el-machin/contents/menu-default.json;
el menú es público y se puede usar como semilla).

Diseña el modelo lógico por dominio (identity, catalog, ordering, kitchen,
billing, delivery, customers, inventory, invoicing, channels): entidades,
campos con tipo, llaves, únicos, relaciones, qué lleva company_id y
branch_id. Atención especial a:
- variantes, grupos de opciones y reglas de precio que representen todo
  el menú de El Machín (incluida la regla Mixto y «solo se ofrece lo que
  tiene precio») sin campos especiales para mariscos;
- impuestos por producto y desglose al cobrar;
- artículos con id propio (corrige la PK del esquema anterior);
- auditoría.
Escribe docs/src/conceptos/modelo-de-datos.md con diagrama ER y una
sección «Cómo se representa el menú de El Machín» con 5 ejemplos reales.
Escribe los casos de precio en contracts/examples/pricing/*.json
(entrada: producto + variante + opciones; salida: precio en centavos) con
al menos 15 casos tomados del menú real, incluidos los bordes.
```

- **Terminada cuando:** todo el menú de El Machín cabe en el modelo y los casos de precio están escritos.

### 0.3.4 — Contratos base

- **Modelo:** `opus` / `medium`
- **Necesitas:** 0.3.3 terminada.

**Prompt:**

```
Sprint 0.3, sesión 4: contratos base (ADR-0005).

Crea contracts/openapi.yaml (OpenAPI 3.1) con las convenciones que van a
repetir todos los endpoints: versión /v1, autenticación, errores Problem
Details (RFC 9457) con códigos propios, paginación por cursor, filtros,
Idempotency-Key, formatos de dinero (centavos), fechas, ids UUIDv7, y el
endpoint GET /health real.

Crea contracts/asyncapi.yaml (AsyncAPI 3) con los canales por sucursal y
rol de conceptos/arquitectura.md, el sobre común de evento (id, tipo,
secuencia, sucursal, fecha, datos) y los eventos de estados.md.

Escribe contracts/README.md con las convenciones y elige (con ADR) cómo
validar los contratos en el CI y cómo generar packages/api-client.
Toda herramienta nueva va con versión exacta y respeta la espera de pnpm
para versiones recién publicadas (sin excepciones; ADR-0020); regístrala
en el ADR-0017. Activa el paso de contratos del CI e incluye en él
`node contracts/examples/pricing/verify.mjs` (P-043: sin dependencias y sin
`--menu`, porque el menú original no vive en el repositorio).
```

- **Terminada cuando:** los dos contratos validan en el CI y las convenciones están documentadas.

### 0.3.5 — Cierre de la fase 0

- **Modelo:** `opus` / `high`
- **Necesitas:** 0.3.1 a 0.3.4 terminadas.

**Prompt:**

```
/cerrar-sprint 0.3
```

Después: *«Revisa el criterio de terminado de la fase 0 punto por punto con evidencia, y revisa y completa con lo
aprendido las sesiones de la fase 1 en prompts.md.»*

- **Terminada cuando:** la fase 0 está terminada según su criterio y el Estado apunta a 1.1.1.

---

# Fase 1 — Pedidos en línea

## Sprint 1.1 — Base de datos, multiempresa y catálogo

### 1.1.1 — Migraciones, sqlc y separación por empresa

- **Modelo:** `opusplan` / `high`
- **Necesitas:** fase 0 terminada.

**Prompt:**

```
Sprint 1.1, sesión 1: store y multiempresa (ADR-0003 y 0011).

1. Compara herramientas de migraciones para Go con PostgreSQL (goose,
   golang-migrate, tern, Atlas) y escribe el ADR con /nuevo-adr.
2. Crea backend/internal/store con migrations/, queries/, sqlcgen/ y
   sqlc.yaml. Conexión con pgxpool desde la configuración.
3. Primera migración: companies y branches (con moneda, zona horaria
   y día de operación), según conceptos/modelo-de-datos.md, y la
   función/política de Row Level Security con SET LOCAL app.company_id
   dentro de una transacción. Llaves foráneas compuestas con company_id
   (ADR-0023): UNIQUE (company_id, id) en cada tabla padre. La moneda
   de branches apunta a la tabla currencies (catálogo c_Moneda del SAT,
   sin prefijo sat_; ADR-0023 §13), con su semilla.
   Cada tabla y columna con COMMENT ON en español (ADR-0023 §12) y una
   prueba que falle si alguna no lo tiene.
4. Un helper para ejecutar trabajo «como empresa X» que nunca permita
   olvidarse del SET LOCAL.
5. Roles según ADR-0011: umami_owner (dueño de las tablas, solo
   migraciones) y umami_app (sin BYPASSRLS, no dueño), con ENABLE y FORCE
   ROW LEVEL SECURITY; sin empresa declarada no se devuelve ninguna fila.
6. Pruebas contra PostgreSQL real (contenedor de prueba, reglas de Docker):
   una empresa no puede leer ni escribir filas de otra, ni sin empresa,
   ni apuntar a una fila de otra empresa con una llave foránea.
Incluye P-014 y P-010; decide P-044 (precios por horario y combos con
productos reales) antes de escribir las tablas del catálogo.
Explica pgx, transacciones y context en el capítulo correspondiente de
docs/src/aprendizaje/go/ (créalo si no existe y enlázalo en SUMMARY.md).
Primero propón el plan.
```

- **Terminada cuando:** las pruebas de separación pasan y no quedó Docker de prueba.

### 1.1.2 — Usuarios, roles y dispositivos

- **Modelo:** `opus` / `high`
- **Necesitas:** 1.1.1 terminada.

**Prompt:**

```
Sprint 1.1, sesión 2: identity.

Migraciones y consultas para users (identidad global, sin company_id ni
RLS: ADR-0023), memberships (usuario + sucursal, con el permiso «Atender
pedidos»), membership_roles y devices. Paquete backend/internal/identity
con los tipos y reglas: un usuario puede tener roles distintos en
sucursales distintas y trabajar en más de una empresa; un usuario sin
asignación activa no ve nada de esa empresa. Contraseñas todavía no
(sesión 1.2). Pruebas de tabla y de separación por empresa (memberships sí
tiene RLS). Agrega created_by → users a companies y branches (la 1.1.1 lo
dejó fuera porque users no existía). Las pruebas de esquema de la 1.1.1
(comentarios, RLS forzado, llaves compuestas) tienen que seguir pasando;
users va en la lista de tablas globales con su motivo.
Sigue modelo-de-datos.md; si algo no cuadra, corrige el documento.
```

- **Terminada cuando:** las pruebas pasan y el documento de modelo coincide con las migraciones.

### 1.1.3 — Catálogo y cálculo de precio

- **Modelo:** `opus` / `high`
- **Necesitas:** 1.1.2 terminada; `contracts/examples/pricing/`.

**Prompt:**

```
Sprint 1.1, sesión 3: catalog.

Migraciones y consultas para el catálogo de modelo-de-datos.md: el menú
es de la EMPRESA (categories, products, variants, option_groups con
allow_repeats, options, option_group_variants, price_rules,
price_rule_conditions, tax_profiles, menu_snapshots) y la sucursal solo
lo ajusta (branch_products, branch_price_overrides, stations,
availability_blocks por día de entrega). Paquete backend/internal/catalog
con:
- validación del menú (un grupo obligatorio sin opciones activas, una
  combinación sin precio, etc., con errores claros);
- Quote(branch, product, variant, selections, quantity) → precio en
  centavos o error con los códigos de ErrorCode (contracts/openapi.yaml),
  que pase TODOS los casos de contracts/examples/pricing/ de los dos
  negocios (incluidos los ajustes por sucursal, las opciones repetidas y
  el desglose de IVA) en una prueba que lea los JSON; la calculadora de
  referencia price-calculator.mjs es la especificación;
- «solo se ofrece lo que tiene precio»: lista de opciones disponibles
  dada una selección parcial.
Pruebas de tabla con nombres que describan la regla
(TestMixedSeafoodUsesMixtoPrice). Explica interfaces y pruebas de tabla en
la guía de Go.
Incluye device_stations (device_id → devices, station_id → stations),
que la 1.1.2 dejó para cuando existiera stations.
```

- **Terminada cuando:** todos los casos de precio pasan y la validación del menú tiene pruebas.

### 1.1.4 — Semilla: menú de El Machín

- **Modelo:** `sonnet` / `medium`
- **Necesitas:** 1.1.3 terminada.

**Prompt:**

```
Sprint 1.1, sesión 4: importar el menú de El Machín.

Escribe backend/cmd/seed (o un subcomando) que cargue
contracts/examples/pricing/el-machin/catalog.json (ya convertido y
verificado contra el menú original en la 0.3.3) en las tablas del
catálogo, con sus tres estaciones. NO copies menu-default.json al
repositorio: trae nombres y un teléfono del personal (CLAUDE.md, «Datos
reales»). Prueba: después de cargar, Quote() da lo mismo que los casos de
el-machin/ y el menú pasa la validación; la comparación contra el menú
original sigue siendo `verify.mjs --menu`. Lo que no se pueda cargar se
reporta, no se inventa. Sirve también para cargar el catálogo de
ejemplo de la taquería en una empresa de prueba.
```

- **Terminada cuando:** el menú cargado reproduce todos los casos de precio de El Machín.

### 1.1.5 — Cierre del sprint 1.1

- **Modelo:** `opus` / `high`
- **Necesitas:** 1.1.1 a 1.1.4 terminadas.

**Prompt:**

```
/cerrar-sprint 1.1
```

- **Terminada cuando:** el sprint está marcado y el Estado apunta a 1.2.1.

## Sprint 1.2 — Autenticación y permisos

### 1.2.1 — Diseño de la autenticación

- **Modelo:** `opus` / `high`
- **Necesitas:** sprint 1.1 cerrado.

**Prompt:**

```
Sprint 1.2, sesión 1: diseño de autenticación. No escribas código.

Propón con /nuevo-adr cómo se autentican:
1. Administradores y cajeros: correo + contraseña (argon2id), sesión.
2. Personal en dispositivos de la sucursal: dispositivo registrado + PIN
   corto, con bloqueo por intentos y cambio rápido de usuario.
3. Clientes: sin cuenta para pedir (teléfono como identidad) y, después,
   código por WhatsApp o SMS para ver su historial.
4. Apps: cookie HttpOnly + SameSite para web y escritorio; token para
   Expo. Expiración, renovación, cierre de sesión en todos lados.
5. CSRF, límites de intentos, registro de accesos.
Compara al menos dos alternativas por punto (sesiones en base contra
tokens firmados; librería contra código propio) y revisa las
recomendaciones vigentes de OWASP. Actualiza el contrato con
/cambiar-contrato cuando apruebe.
Resuelve también, con lo que dejó el sprint 1.1:
- P-056: users tiene RLS por asignación, así que el inicio de sesión
  busca a la persona por correo ANTES de saber su empresa (función
  controlada o rol aparte); invitar a alguien que ya existe en otra
  empresa; que el correo único no revele que alguien existe en otra
  empresa; si user_credentials lleva RLS; cómo se cambia el correo y
  quién archiva a una persona en todo Umami.
- P-047: el endpoint de autorización del administrador
  (X-Approval-Token, CU-024) y el boleto de conexión del WebSocket.
- Emparejar un dispositivo: devices.token_hash ya existe (00003).
```

- **Terminada cuando:** el ADR está aceptado y el contrato tiene las rutas de autenticación.

### 1.2.2 — Inicio de sesión y sesiones

- **Modelo:** `opusplan` / `high`
- **Necesitas:** 1.2.1 terminada.

**Prompt:**

```
Sprint 1.2, sesión 2: implementa la parte de contraseña del ADR-0026
(§1 a §3, §7 a §10) y las rutas /v1/auth/* del contrato 0.2.0.

Antes, conecta la API a PostgreSQL (P-050: cmd/api abre el pool con
DATABASE_URL y /health dice si la base responde) y alinea los errores de
internal/httpapi con contracts/README.md (P-046: problem+json,
X-Request-Id, Idempotency-Key con la excepción de las rutas de
autenticación; decide cómo comprueba Go el contrato).

- golang.org/x/crypto v0.59.0 (argon2) en go.mod; ADR-0017 y stack.md.
- Migración: esquema auth con sus funciones SECURITY DEFINER,
  user_credentials, sessions, login_attempts y auth_events, con RLS
  forzado y política solo para umami_owner (modelo-de-datos.md
  §Autenticación). La prueba de esquema vigila que umami_app no tenga
  permisos sobre ellas.
- argon2id en formato PHC con semáforo; mide cuánto tarda en tu Mac y
  anótalo (en el VPS se mide en la 1.6.1).
- Middleware: sesión por cookie o Bearer, empresa elegida, roles leídos
  en cada petición, http.CrossOriginProtection, límite por IP; pone
  usuario, empresa y sesión en el context y abre la transacción con
  store.InCompany.
- login, logout, logout-all, session, session/company y password.
- cmd/admin para que el superadministrador restablezca una contraseña.

Pruebas: mismo error y tiempo parecido para correo desconocido y
contraseña mala, usuario sin asignación, varias empresas, sesión vencida
por inactividad y absoluta, sesión cerrada, sesión de otra empresa,
límite por correo y por IP, atributos de la cookie, CSRF en toda ruta
que cambia algo, también login (cross-site rechazado, mismo origen y sin
encabezados aceptados), cookie y Bearer juntos rechazados
(MULTIPLE_CREDENTIALS) y token nuevo al cambiar de empresa o de
contraseña (también con delivery = bearer). Explica el middleware en el capítulo
05 de la guía de Go (context ya está en el 01).
```

- **Terminada cuando:** las pruebas pasan y `/revisar seguridad` no deja hallazgos bloqueantes.

### 1.2.3 — Permisos y dispositivos con PIN

- **Modelo:** `opus` / `high`
- **Necesitas:** 1.2.2 terminada.

**Prompt:**

```
Sprint 1.2, sesión 3: permisos por rol, dispositivos con PIN y
autorizaciones (ADR-0026 §4, §5 y §11; contrato 0.2.0).

- Tabla de permisos por rol en un solo lugar (Go) y documentada en
  conceptos/permisos.md; cada ruta declara el permiso que pide. Parte de
  identity.Access (1.1.2), que ya resuelve los roles por sucursal y el
  permiso «Atender pedidos»: la tabla de permisos se construye encima.
- Dispositivos: registrar, código de emparejamiento, emparejar
  (devices.token_hash), volver a emparejar y dar de baja; /v1/device y
  /v1/device/staff.
- PIN: staff_pins, PIN temporal que se cambia al entrar, PIN triviales,
  bloqueo por persona (5 / 10) y por dispositivo (20 en 15 min).
- Autorizaciones en modo local (approvals, X-Approval-Token de un solo
  uso atado a acción, subject, importe, sucursal y sesión). El modo
  remote (grant, deny, claim y sus eventos) se programa con CU-024 en el
  sprint 2.2.
- Prueba que recorra todas las rutas del contrato y falle si alguna no
  declara permiso.
- Datos ficticios (P-070, CLAUDE.md «Datos ficticios»): reorganiza
  cmd/sampledata en un escenario por área sobre el mismo mundo (con
  --only) y agrega la escena de dispositivos, PIN y autorizaciones por
  la API; actualiza la tabla «Escenas» de datos-ficticios.md.
```

- **Terminada cuando:** ninguna ruta queda sin permiso declarado.

### 1.2.4 — Cierre del sprint 1.2

- **Modelo:** `opus` / `high`
- **Necesitas:** 1.2.1 a 1.2.3 terminadas.

**Prompt:**

```
/cerrar-sprint 1.2
```

- **Terminada cuando:** el sprint está marcado y el Estado apunta a 1.3.1.

## Sprint 1.3 — API del catálogo y administración del menú

### 1.3.1 — Contrato del catálogo

- **Modelo:** `opus` / `medium`
- **Necesitas:** sprint 1.2 cerrado.

**Prompt:**

```
/cambiar-contrato endpoints de catálogo: menú público de una sucursal
(solo lo disponible, con lo necesario para armar platillos y la vista
previa de precio), cotización de un carrito (POST /v1/branches/{id}/quotes)
y administración (CRUD de categorías, productos, variantes, grupos,
opciones, reglas de precio, estaciones; publicar una versión del menú;
historial y restaurar; agotar y reactivar). Cada operación nueva entra
en routeTable con lo que pide (el menú y la cotización, públicas; la
administración, un permiso nuevo para el menú declarado en identity y en
conceptos/permisos.md); check-routes.mjs lo revisa.
```

- **Terminada cuando:** el contrato está aprobado y validado.

### 1.3.2 — Endpoints del catálogo

- **Modelo:** `opusplan` / `medium`
- **Necesitas:** 1.3.1 terminada.

**Prompt:**

```
Sprint 1.3, sesión 2: implementa en internal/httpapi los endpoints de
catálogo del contrato, usando internal/catalog. Validación de entrada,
permisos, idempotencia en escrituras (P-046: la tabla de llaves y el
middleware de Idempotency-Key se construyen aquí, con la primera ruta que
escribe; ADR-0013), versiones del menú con respaldo
automático al publicar (como el-machin). Prueba que cada respuesta cumpla
el esquema del contrato (respuestas reales en contracts/fixtures/
responses/). El menú público debe responder en menos de 100 ms con el
menú de El Machín: mídelo con una prueba o un benchmark de Go. Agrega la
escena «catalogo» a cmd/sampledata: el menú público de El Machín cargado
y editado por la API en la empresa ficticia, con su prueba y su fila en
datos-ficticios.md.
Contrato 0.6.0 (sesión 1.3.1): son 29 rutas (menú público, cotización, administración
del menú, ajustes de la sucursal, estaciones y agotados); quitan su `Since`
de routeTable al implementarse. Falta el middleware de `AllBranches`
(ManageMenu en TODAS las sucursales de la persona; actualizar el diagrama de
permisos.md) y el `ETag`/`If-Match` de saveProduct (412 EDIT_CONFLICT).
Guardar es publicar: cada cambio crea una versión con `format` (P-059:
candado o reintento ante dos guardados a la vez; la semilla escribe además
una versión `umami.menu/1`). Migración con P-075 (COMMENT ON SCHEMA public).
Respuestas de fixtures/responses/ para cada ruta nueva.
```

- **Terminada cuando:** las pruebas de contrato pasan.

### 1.3.3 — Cliente generado y `packages/domain`

- **Modelo:** `sonnet` / `medium`
- **Necesitas:** 1.3.2 terminada.

**Prompt:**

```
Sprint 1.3, sesión 3: packages/api-client generado desde
contracts/openapi.yaml con la herramienta del ADR de 0.3.4 (script pnpm
generate, que el CI compruebe que está al día) y packages/domain con:
dinero (formato es-MX, centavos), vista previa de precio que pase los
mismos casos de contracts/examples/pricing/ que Go, y opciones disponibles.
Vitest. TSDoc en todo.
Antes de crear los paquetes, P-029: packages/config con la configuración
compartida de TypeScript y ESLint.
```

- **Terminada cuando:** Go y TypeScript pasan la misma lista de casos de precio.

### 1.3.4 — `apps/web`: base y entrada

- **Modelo:** `sonnet` / `medium`
- **Necesitas:** 1.3.3 terminada; `@umami/ui` lista.

**Prompt:**

```
Sprint 1.3, sesión 4: apps/web con Vite, React, TanStack Router y Query,
@umami/ui y @umami/api-client. Rutas con guardas por rol y carga bajo
demanda; layout responsivo (celular, tablet, escritorio); inicio de
sesión, selección de sucursal, cerrar sesión. PWA instalable. Pruebas de
las guardas. Nada de colores ni tamaños a mano.
Invitaciones por correo (ADR-0026 §4; pasaron de la 1.2.3): las tres
rutas del contrato en Go (ya están en routeTable con su permiso) y la
pantalla para aceptarlas; misma respuesta exista o no la cuenta.
Emparejar la tablet y entrar con PIN (la API existe desde la 1.2.3):
pantalla del código de emparejamiento, lista del personal, PIN y el
cambio obligatorio del PIN temporal (PIN_CHANGE_REQUIRED). Las cookies
__Host- exigen HTTPS también en desarrollo: Vite con HTTPS (si pide una
dependencia nueva, lleva ADR).
Antes de usar los componentes, P-028 (pasar a @umami/ui las piezas de
apps/bocetos/src/kit.tsx) y P-037 («retrasado» es una condición, no un estado).
```

- **Terminada cuando:** se entra con un administrador y las rutas respetan los roles.

### 1.3.5 — Editor de menú

- **Modelo:** `sonnet` / `medium`
- **Necesitas:** 1.3.4 terminada.

**Prompt:**

```
Sprint 1.3, sesión 5: editor de menú en apps/web para el administrador:
categorías y orden, productos con foto, variantes, grupos de opciones,
reglas de precio en una tabla tipo matriz (como la pestaña Precios de
el-machin, con «crear filas faltantes»), estaciones, disponibilidad,
vista previa del platillo como lo verá el cliente, publicar, historial y
restaurar. Toda acción que cambia algo pide confirmación.
Mostrar los problemas de validación del menú (P-042): las combinaciones sin
precio y las reglas que se traslapan salen de POST /v1/menu/products/validate;
cada pieza se marca con los ids del problema. Decidir si «copiar grupo de otro
producto» entra en la fase 1. Fotos: P-076 (el contrato solo guarda image_url).
```

- **Terminada cuando:** Benjamín cambia un precio, publica y la API lo devuelve.

### 1.3.6 — Cierre del sprint 1.3

- **Modelo:** `sonnet` / `low`
- **Necesitas:** 1.3.1 a 1.3.5 terminadas.

**Prompt:**

```
/cerrar-sprint 1.3
```

- **Terminada cuando:** el sprint está marcado y el Estado apunta a 1.4.1.

## Sprint 1.4 — Web de pedidos para clientes

### 1.4.1 — Estructura y menú

- **Modelo:** `sonnet` / `medium`
- **Necesitas:** sprint 1.3 cerrado y la respuesta de Benjamín sobre el corte de las 21 h (P-031).

**Prompt:**

```
Sprint 1.4, sesión 1: apps/pedidos (ADR-0007). Primero lo que le falta
al servidor (P-089): la dirección pública (slug), el logo y el color del
restaurante, que hoy no existen. Decide si van en la empresa o en la
sucursal y quién los cambia; /cambiar-contrato, migración, semilla y
escena de datos ficticios. El menú público se pide por esa dirección y
trae el nombre, el logo y el color.

Después, PWA ligera con @umami/ui, @umami/api-client y @umami/domain.
Página de menú de una sucursal por su dirección, prerenderizada, con
categorías, fotos y precios desde; etiquetas para compartir por WhatsApp
(título, imagen). Presupuesto: que cargue usable en menos de 2 s en 4G
lenta; mídelo con Lighthouse y anótalo en la bitácora. Tema con el color
y logo del restaurante sobre la base de Umami UI. Escribe los casos de
uso de la web de pedidos citando las situaciones 8 a 10 de
ux/referentes.md §Casos borde (marca blanca, P-024). Pruébalo con El
Machín y con otro catálogo de contracts/examples/pricing/.
```

- **Terminada cuando:** el menú de El Machín se ve en el celular y pasa el presupuesto de carga.

### 1.4.2 — Armar un platillo

- **Modelo:** `opus` / `medium`
- **Necesitas:** 1.4.1 terminada.

**Prompt:**

```
Sprint 1.4, sesión 2: hoja de platillo en apps/pedidos: variante, grupos
de opciones con mínimo y máximo, solo opciones disponibles para la
selección actual, precio en vivo con packages/domain, notas, cantidad.
Accesible con lector de pantalla y usable con una mano. Los grupos que
permiten repetir una opción (allow_repeats) usan un selector con
contador en @umami/ui, que también usa la vista previa del cliente del
editor (CustomerPreview en apps/web; P-088). Pruebas de los flujos de El
Machín (aguachile con sabor y picor obligatorios, ceviche mixto,
michelada, producto simple) y del combo taquero del catálogo taqueria.
```

- **Terminada cuando:** cada tipo de producto de El Machín se arma correctamente.

### 1.4.3 — Orden en línea: servidor

- **Modelo:** `opus` / `medium`
- **Necesitas:** 1.4.2 terminada.

**Prompt:**

```
Sprint 1.4, sesión 3: el servidor de la orden en línea, antes de la
pantalla (P-090). Lo que modelo-de-datos.md tiene diseñado y la base
todavía no: días y horas de pedidos en línea (service_hours), cierres
(closed_days), configuración de la sucursal (branch_settings: hora de
corte y minutos de preparación de los programados) y las tablas de la
orden con sus líneas y opciones. /cambiar-contrato primero: los horarios
de la sucursal (lectura pública y edición del administrador) y crear la
orden en línea con Idempotency-Key, cotizada en el servidor (si el precio
cambió, responde con el nuevo y no la crea). Casos de uso CU-002, CU-025
y CU-035; estados según estados.md. Prueba de separación por empresa en
cada consulta nueva y escena de datos ficticios del flujo. Cada línea
lleva la nota del cliente para la cocina (hasta 200 caracteres, como la
hoja del platillo de la 1.4.2; P-098).
```

- **Terminada cuando:** una orden en línea se crea por la API dentro del horario de la sucursal, fuera de él se
  rechaza, y repetir la petición con la misma llave no la duplica.

### 1.4.4 — Carrito y checkout

- **Modelo:** `sonnet` / `medium`
- **Necesitas:** 1.4.3 terminada.

**Prompt:**

```
Sprint 1.4, sesión 4: carrito (editar, quitar, extras sugeridos por
sección como en el-machin) y checkout en apps/pedidos con el contrato de
la 1.4.3: recoger o domicilio, lo antes posible u hora programada según
los horarios de la sucursal, nombre y teléfono, forma de pago (efectivo
o transferencia por ahora), notas. Cotiza en el servidor antes de
confirmar y avisa si el precio cambió. La llave de idempotencia se
repite en cada reintento hasta tener una respuesta definitiva, con el
patrón de apps/web/src/menu/useWrite.ts (ADR-0028). Carrito guardado en
el dispositivo. Los horarios salen de GET …/order-slots (ADR-0030), nunca
del reloj del celular; explica bien por qué después de la hora de corte
no se puede pedir para mañana. A domicilio, el envío dice «por
confirmar» hasta la 1.4.5.
```

- **Terminada cuando:** se crea una orden en línea desde el celular y repetir el envío no la duplica.

### 1.4.5 — Zonas y tarifas de envío

- **Modelo:** `opus` / `medium`
- **Necesitas:** 1.4.4 terminada.

**Prompt:**

```
Sprint 1.4, sesión 5: envío a domicilio.

1. /buscador: opciones de mapa y cálculo de distancia por calle en México
   (OpenStreetMap con MapLibre/Leaflet y OSRM o Valhalla propios, Google
   Maps Platform, Mapbox), con costo mensual estimado para 1 000 pedidos.
   ADR con la elección.
2. Modelo y API de tarifas por sucursal como el tarifario de el-machin:
   tablas normal y lluvia (hasta_km → precio), redondeo a partir de 0.5 km,
   km extra después de la última fila, línea recta por factor de calles,
   radio máximo, «fuera del tarifario» para confirmar a mano. Tarifa de
   lluvia: la encienden o apagan el cajero o el administrador y se apaga
   sola al pasar el tiempo de la sucursal (rain_until; CU-017). Propón el
   valor de fábrica.
3. Casos de prueba con la tabla real de el-machin (Tiger Delivery).
4. En apps/pedidos: elegir ubicación en mapa o con el GPS, domicilios
   recientes del dispositivo, costo del envío antes de confirmar.
```

- **Terminada cuando:** los casos del tarifario pasan y el cliente ve el costo correcto.

### 1.4.6 — Confirmación y seguimiento

- **Modelo:** `sonnet` / `medium`
- **Necesitas:** 1.4.5 terminada.

**Prompt:**

```
Sprint 1.4, sesión 6: pantalla de confirmación con folio, resumen y botón
para mandar el pedido por WhatsApp al restaurante (como hoy, con el folio
en el mensaje). La 1.4.4 ya dejó una versión corta con el folio
(ReceivedSheet) y el envío pendiente que se repite a mano (ADR-0031):
aquí se completa y se reintenta solo al volver la señal. Datos para
transferir (P-109): la sucursal configura su cuenta (banco, titular y
CLABE; contrato, migración y permiso ManageOnlineOrdering) y la
confirmación los enseña a quien paga por transferencia. El enlace de
seguimiento (umr_…, ADR-0026) no se creó en
la 1.4.3: agrégalo a la orden; como solo se guarda su huella, decide cómo
lo recibe un reintento con la misma llave (ADR-0030). Página de
seguimiento por enlace privado con el estado en
vivo (polling por ahora; tiempo real en 1.5). Si no hay conexión al
confirmar, se guarda y se reintenta con la misma llave de idempotencia.
```

- **Terminada cuando:** un pedido completo de prueba llega con folio y se puede seguir.

### 1.4.7 — Cierre del sprint 1.4

- **Modelo:** `sonnet` / `low`
- **Necesitas:** 1.4.1 a 1.4.6 terminadas.

**Prompt:**

```
/cerrar-sprint 1.4
```

- **Terminada cuando:** el sprint está marcado y el Estado apunta a 1.5.1.

## Sprint 1.5 — Recepción de pedidos en tiempo real

### 1.5.1 — WebSocket y eventos

- **Modelo:** `opusplan` / `high`
- **Necesitas:** sprint 1.4 cerrado.

**Prompt:**

```
Sprint 1.5, sesión 1: internal/realtime (ADR-0006).

Servidor WebSocket autenticado con los boletos del ADR-0026 §12
(POST /v1/realtime/tickets y el del seguimiento; session_ended al
cerrarse la sesión); suscripción solo a los canales que el rol
permite; sobre de evento de contracts/asyncapi.yaml con secuencia por
canal; reparto entre instancias con LISTEN/NOTIFY (se manda el id, no el
objeto); reconexión pidiendo eventos desde la última secuencia; latidos y
cierre limpio. Pruebas con -race, incluida una de 200 clientes.
Cliente en packages/api-client con reconexión y reenvío. Explica
goroutines, canales y select en la guía de Go con este código.
La orden en línea de la 1.4.3 todavía no escribe su evento: agrega
order.received en la transacción que la crea (store.CreateOnlineOrder,
regla 2 de estados.md). El evento tracking.updated lleva la revisión del
pedido, igual que GET /v1/tracking (P-115), y la página de seguimiento
deja de preguntar cada 15 segundos cuando está conectada (ADR-0033).
```

- **Terminada cuando:** `go test -race` pasa y un cliente desconectado recupera los eventos perdidos.

### 1.5.2 — Estados del pedido en línea

- **Modelo:** `opus` / `high`
- **Necesitas:** 1.5.1 terminada.

**Prompt:**

```
Sprint 1.5, sesión 2: implementa en internal/ordering la máquina de
estados del pedido en línea de conceptos/estados.md (recibido, aceptado
con tiempo estimado, rechazado con motivo, en preparación, listo, en
camino, entregado, cancelado). Cada transición: permiso, auditoría,
evento en la misma transacción (store.InCompanyEmitting, ADR-0034; el
tipo nuevo va en events.Types y su canal en eventRoutes de
internal/realtime). Pruebas de tabla de todas las transiciones
permitidas y prohibidas. Contrato primero.
Lo que ve el cliente (P-114, ADR-0033): toda transición sube
orders.version; el seguimiento agrega la hora estimada, lo que falta
pagar, el motivo de un rechazo o cancelación y la hora de cada paso, y
el servidor manda los estados de cocina y entrega.
Transferencias (CU-031, P2 a P4 de estados.md): registrar y confirmar la
de un pedido por adelantado, «aún no llega», y soltarlo sin confirmar con
la autorización del administrador. Sin esto el cliente se queda viendo
«esperando tu transferencia». Solo la parte de payments que pide un
pedido de la web; la caja llega en la 2.4.
```

- **Terminada cuando:** todas las transiciones tienen prueba y evento.

### 1.5.3 — Panel de pedidos

- **Modelo:** `sonnet` / `medium`
- **Necesitas:** 1.5.2 terminada.

**Prompt:**

```
Sprint 1.5, sesión 3: panel de pedidos en apps/web para cajero y
administrador: columnas por estado, aviso sonoro y visual de pedido nuevo
que no se apaga hasta aceptarlo, aceptar con tiempo estimado, rechazar con
motivo, detalle, avanzar estado, imprimir comanda desde el navegador,
filtros por día. Funciona en tablet. Usa openRealtime de
packages/api-client con el canal branch.{id}.orders (ADR-0034); el
seguimiento del cliente ya lo usa desde la 1.5.1.
La API ya está (1.5.2, ADR-0035): la lista y el detalle, y una ruta por
acción. Pinta los botones con available_actions y no repitas las reglas.
Si una acción pide autorización, repite la misma petición, con la misma
llave, cuando el administrador ponga su PIN. Un pedido con el envío por
confirmar no se puede confirmar hasta la 1.5.5: dilo en su tarjeta. Junto
al campo del motivo avisa que el cliente lo va a leer tal cual; y en el
de «No se pudo entregar», que es para el personal. En los dos pide no
escribir nombres, teléfonos ni domicilios: quedan en la bitácora, que no
se puede borrar (P-007).
Avisos con reloj (condiciones de estados.md), contrato primero: «Sin
atender» a los 5 y 10 minutos (CU-027) y «Retrasado» al pasar la hora
estimada (CU-030, CU-036). Decide si los publica el servidor
(order.unattended, order.late) o los calcula el panel.
Mensajes de WhatsApp preparados que el personal manda con un toque: al
cliente (confirmado, listo, en camino, se tarda, rechazado, «aún no
llega» tu transferencia, no se pudo entregar; CU-003, CU-030, CU-031,
CU-039) y al repartidor (CU-017: domicilio con mapa, teléfono y quién
cobra qué). Marca «Avisar al cliente» al cambiar la hora (CU-030).
La sesión de PIN se cierra a los 15 minutos sin uso y con ella la
conexión. Decisión de Benjamín (P-035): con el panel de pedidos abierto
no se cierra por falta de uso, como en cocina. Contrato y ADR-0026
primero.
En la fase 1 la cocina se entera por la comanda impresa desde el
navegador. Los programados están en «Programados de hoy» y el panel avisa
para imprimirlos a la hora de preparar: la de entrega menos los minutos
de preparación de la sucursal (CU-010).
Marcar agotado y volver a ofrecer desde el mismo panel (CU-011):
MarkUnavailable también lo da «Atender pedidos» (can_take_orders).
«Confirmar transferencia», «Aún no llega» y «Marcar devuelto» (CU-031):
solo administrador y cajero.
Eventos del menú (P-077), contrato primero: menu.changed y
availability.changed, para que el panel y la web de pedidos se
actualicen sin recargar. Decide cómo se conecta un cliente que solo ve
el menú (no tiene sesión ni enlace) y a qué canal van los cambios de
toda la empresa; domain_events necesita aceptar esas entidades.
```

- **Terminada cuando:** un pedido creado en `apps/pedidos` aparece en el panel en menos de 1 s.

### 1.5.4 — Clientes y domicilios

- **Modelo:** `sonnet` / `medium`
- **Necesitas:** 1.5.3 terminada.

**Prompt:**

```
Sprint 1.5, sesión 4: customers. Cliente identificado por teléfono
(últimos 10 dígitos), varios domicilios con la regla de el-machin (nuevo
si el texto normalizado cambia y está a más de 60 m de uno guardado).
Registrar el cliente nunca bloquea guardar la orden. Catálogo en
apps/web con búsqueda e historial. Aviso de privacidad enlazado en
apps/pedidos (texto en P-007).
```

- **Terminada cuando:** las reglas de duplicados tienen pruebas y el catálogo funciona.

### 1.5.5 — Captura de pedidos y corrección del envío

- **Modelo:** `sonnet` / `medium`
- **Necesitas:** 1.5.4 terminada.

**Prompt:**

```
Sprint 1.5, sesión 5: pantalla de captura de pedidos de WhatsApp y
teléfono (CU-005) en el panel de apps/web, para quien tiene «Atender
pedidos»: buscar al cliente por teléfono, con sus domicilios (1.5.4), y
los mismos platillos, opciones y precios que la web.
Corregir o confirmar el envío (CU-033, P-111): quien atiende ve el punto,
los kilómetros y la tarifa; mueve el marcador o escribe el costo, y
queda el valor anterior, el nuevo, el motivo y quién lo cambió. El
cliente ve el total nuevo en su seguimiento. Contrato primero; la 1.4.5
solo calcula el envío al crear la orden (ADR-0032).
```

- **Terminada cuando:** un pedido de WhatsApp capturado llega al panel como uno de la web, y un envío por confirmar recibe su costo.

### 1.5.6 — Ajustes de los pedidos en línea

- **Modelo:** `sonnet` / `medium`
- **Necesitas:** 1.5.5 terminada.

**Prompt:**

```
Sprint 1.5, sesión 6: las pantallas de administración que faltan en
apps/web. La API ya existe; ninguna pide contrato nuevo.
Pedidos en línea (P-102, CU-025): horarios, hora de corte, minutos de
preparación, formas de pago, días cerrados, cuenta para transferir y
WhatsApp de la sucursal (ADR-0033), y «Pausar pedidos en línea» a un
toque. Envío (CU-017, ADR-0032): tarifario, tarifa de lluvia y ubicación
de la sucursal; encender la lluvia también lo hace el cajero.
Página de pedidos (P-091, ADR-0029): logo, color con el aviso de
contraste y dirección de cada sucursal, con vista previa del encabezado.
Choques entre dos personas (412) como en el editor del menú (ADR-0028).
```

- **Terminada cuando:** una sucursal nueva queda lista para recibir pedidos sin usar la semilla ni la API a mano.

### 1.5.7 — Reportes básicos

- **Modelo:** `sonnet` / `low`
- **Necesitas:** 1.5.6 terminada.

**Prompt:**

```
Sprint 1.5, sesión 7: reporte del día y por rango: número de pedidos,
venta, ticket promedio, por modalidad, por producto, envíos cobrados;
descarga CSV (como el-machin). Consultas con su prueba de separación por
empresa.
```

- **Terminada cuando:** los números del reporte coinciden con una suma manual de prueba.

### 1.5.8 — Cierre del sprint 1.5

- **Modelo:** `opus` / `high`
- **Necesitas:** 1.5.1 a 1.5.7 terminadas.

**Prompt:**

```
/cerrar-sprint 1.5
```

- **Terminada cuando:** el sprint está marcado y el Estado apunta a 1.6.1.

## Sprint 1.6 — Despliegue y piloto

### 1.6.1 — Producción

- **Modelo:** `sonnet` / `high`
- **Necesitas:** sprint 1.5 cerrado; acceso al VPS y dominio (P-006).

**Prompt:**

```
Sprint 1.6, sesión 1: producción (ADR-0015). docker-compose.prod.yml con
API, PostgreSQL y Caddy (HTTPS automático, apps/web y apps/pedidos como
estáticos, cabeceras de seguridad, compresión). Variables y secretos
fuera del repo. Migraciones al arrancar con bloqueo (cmd/migrate ya usa
el candado de goose). Contraseñas de umami_owner y umami_app con ALTER
ROLE desde el gestor de secretos (roles.sql no las pone; ADR-0011). Mide
argon2id en el VPS (ADR-0026 §2: muy por debajo de un segundo) y que la
API y apps/web salgan del mismo origen (cookie __Host-). La IP del cliente
detrás de Caddy: leer X-Forwarded-For solo del proxy de confianza para el
límite por IP y el registro de accesos, X-Request-Id solo del proxy, IPv6
por /64 y tope de entradas en el limitador (P-067). Los registros de Caddy no
guardan los enlaces secretos que van en la dirección: /seguimiento/…,
/v1/tracking/… y /v1/invitations/… (P-117). Guía paso a paso en
docs/src/desarrollo/despliegue.md con verificación. Revisa el VPS:
recursos, firewall, actualizaciones automáticas de seguridad, acceso SSH
solo con llave. No ejecutes nada en el servidor: dame los comandos.
```

- **Terminada cuando:** Umami responde en el dominio con HTTPS y la guía se siguió completa.

### 1.6.2 — Respaldos y restauración

- **Modelo:** `sonnet` / `high`
- **Necesitas:** 1.6.1 terminada.

**Prompt:**

```
Sprint 1.6, sesión 2: respaldos diarios cifrados de PostgreSQL fuera del
VPS (compara 2 opciones de almacenamiento con costo), retención, alerta
si un respaldo falla, y un procedimiento de restauración probado en una
base aparte. Documenta en desarrollo/despliegue.md y agenda la prueba
mensual en pendientes.
```

- **Terminada cuando:** Benjamín restauró un respaldo y anotó el tiempo que tomó.

### 1.6.3 — Migración desde el-machin

- **Modelo:** `sonnet` / `medium`
- **Necesitas:** 1.6.2 terminada; copia de `datos/` de el-machin en `docs/datos/el-machin/`.

**Prompt:**

```
Sprint 1.6, sesión 3: migra a producción desde docs/datos/el-machin/
(fuera de git): menú vigente, tarifario, operadores (como personal) y
clientes con domicilios. Script idempotente, con reporte de lo que no se
pudo migrar. Plan de cambio: fecha, aviso a clientes frecuentes, enlace
nuevo en WhatsApp y redirección desde la dirección de la app anterior.
Nada de datos personales en el repo ni en la bitácora.
```

- **Terminada cuando:** los datos están en producción y el plan de cambio está aprobado.

### 1.6.4 — Piloto

- **Modelo:** `sonnet` / `low`
- **Necesitas:** 1.6.3 terminada; Umami en producción.

**Prompt:**

```
Sprint 1.6, sesión 4 (una por semana del piloto): registro semanal en
docs/src/casos/piloto-fase-1.md: pedidos, incidencias, quejas, avisos de
precio, tiempos. Cada incidencia se vuelve pendiente o caso de uso nuevo.
Dime qué arreglar antes de la siguiente semana.
```

- **Terminada cuando:** hay dos semanas registradas sin volver a la app anterior.

### 1.6.5 — Cierre de la fase 1 y v0.1.0

- **Modelo:** `opus` / `high`
- **Necesitas:** 1.6.1 a 1.6.4 terminadas.

**Prompt:**

```
/cerrar-sprint 1.6
```

Después: *«Revisa el criterio de terminado de la fase 1, guíame para publicar v0.1.0 (ramas-y-commits.md), comprueba que
el paquete ghcr.io/bayalad7/umami/api quedó con la visibilidad que queremos (ADR-0014) y revisa y completa las
sesiones de la fase 2 en prompts.md.»*

- **Terminada cuando:** la fase 1 está terminada y la etiqueta `v0.1.0` existe.

---

# Fase 2 — Punto de venta en el restaurante

## Sprint 2.1 — Turnos y caja

### 2.1.1 — Diseño de turnos y cortes

- **Modelo:** `opus` / `high`
- **Necesitas:** fase 1 terminada.

**Prompt:**

```
Sprint 2.1, sesión 1: revisa los casos de caja (docs/src/casos/caja/) y
estados.md, y propón el modelo de turnos: apertura con fondo, varias cajas
por sucursal, entradas y retiros con motivo, corte X (parcial) y Z
(final), efectivo esperado contra contado por denominación, diferencias.
Contrato primero. Casos de prueba con números reales de un día típico.
```

- **Terminada cuando:** el diseño y el contrato están aprobados.

### 2.1.2 — Implementación de turnos

- **Modelo:** `opusplan` / `high`
- **Necesitas:** 2.1.1 terminada.

**Prompt:**

```
Sprint 2.1, sesión 2: internal/billing (turnos y movimientos de caja) y
pantallas de caja en apps/web: abrir turno, registrar retiros, ver el
estado de la caja. Auditoría. Pruebas de tabla y de separación.
```

- **Terminada cuando:** se abre un turno, se registran movimientos y las pruebas pasan.

### 2.1.3 — Cortes X y Z

- **Modelo:** `opus` / `high`
- **Necesitas:** 2.1.2 terminada.

**Prompt:**

```
Sprint 2.1, sesión 3: cortes X y Z con conteo por denominación, reporte
del corte (por forma de pago, propinas, cancelaciones, descuentos) y su
impresión desde el navegador. Un turno con corte Z no acepta movimientos.
Casos de prueba que cuadren al centavo.
```

- **Terminada cuando:** el corte de los casos de prueba cuadra al centavo.

## Sprint 2.2 — Sala y mostrador

### 2.2.1 — Zonas, mesas y órdenes

- **Modelo:** `opusplan` / `medium`
- **Necesitas:** sprint 2.1 cerrado.

**Prompt:**

```
Sprint 2.2, sesión 1: contrato y backend de zonas, mesas, órdenes de mesa
y de mostrador, cuentas, artículos (con opciones y precio congelado),
unir y cambiar mesas, comensales. Usa catalog.Quote para cada artículo.
Eventos según asyncapi. Pruebas de los casos de sala y mostrador.
```

- **Terminada cuando:** los casos de sala y mostrador pasan como pruebas.

### 2.2.2 — Pantalla del mesero

- **Modelo:** `sonnet` / `medium`
- **Necesitas:** 2.2.1 terminada.

**Prompt:**

```
Sprint 2.2, sesión 2: apps/web para mesero en celular y tablet: plano de
mesas con estado en vivo, abrir orden, capturar artículos rápido
(búsqueda, favoritos, opciones), notas, enviar a cocina por tiempos, ver
lo que está listo. Que funcione con señal intermitente (reintentos con
idempotencia y estado visible de «sin enviar»).
```

- **Terminada cuando:** una orden de mesa completa se captura en menos de lo que tarda hoy en papel.

### 2.2.3 — Mostrador y cancelaciones

- **Modelo:** `sonnet` / `medium`
- **Necesitas:** 2.2.2 terminada.

**Prompt:**

```
Sprint 2.2, sesión 3: pantalla de mostrador para cajero (orden sin mesa,
nombre o número de turno, cobro antes o después) y cancelación de
artículos ya enviados con motivo y autorización por PIN de un
administrador, con evento a cocina. Incluye la autorización desde otro
dispositivo (ADR-0026 §11: approvals en modo remote, grant, deny, claim,
canal branch.{branch_id}.approvals y sus eventos; ya están en el
contrato 0.2.0). Las solicitudes pendientes vencen con un reloj sencillo
dentro del servidor que publica approval.expired (AU5 de estados.md;
River llega hasta la 2.6.2). El token se gasta dentro de la transacción
de la cancelación con store.ConsumeApproval, como en las acciones de un
pedido (ADR-0035). Hasta aquí un pedido solo se cancela completo.
```

- **Terminada cuando:** los casos de mostrador y cancelación pasan.

## Sprint 2.3 — Comandas y pantallas de cocina y barra

### 2.3.1 — Ruteo a estaciones

- **Modelo:** `opusplan` / `medium`
- **Necesitas:** sprint 2.2 cerrado.

**Prompt:**

```
Sprint 2.3, sesión 1: internal/kitchen: al enviar artículos se crean
comandas por estación según el producto; estados de comanda y artículo;
tiempos; recuperar una comanda marcada como lista por error. Eventos por
estación: el canal de cocina lleva la estación en su dirección y
addressesOf (internal/realtime/channels.go) todavía no la pone. Pruebas.
```

- **Terminada cuando:** cada artículo llega solo a su estación.

### 2.3.2 — Pantalla de cocina y barra

- **Modelo:** `sonnet` / `medium`
- **Necesitas:** 2.3.1 terminada.

**Prompt:**

```
Sprint 2.3, sesión 2: pantalla de cocina/barra en apps/web (tema de alto
contraste): tarjetas por comanda con tiempo transcurrido y colores de
retraso configurables, opciones y notas resaltadas, tocar para avanzar,
pantalla completa, sonido de comanda nueva, agotar un producto.
Se lee a un metro de distancia.
```

- **Terminada cuando:** el cocinero de El Machín la usa en una prueba de hora pico simulada.

### 2.3.3 — Avisos de listo

- **Modelo:** `sonnet` / `medium`
- **Necesitas:** 2.3.2 terminada.

**Prompt:**

```
Sprint 2.3, sesión 3: aviso al mesero (y a caja en mostrador o pedidos en
línea) cuando un artículo o comanda está listo; marcar entregado. Agotar
desde cocina oculta el producto en todos los canales al instante.
```

- **Terminada cuando:** el ciclo sala → cocina → sala funciona en tiempo real.

## Sprint 2.4 — Cobro

### 2.4.1 — Cuentas, descuentos y propinas

- **Modelo:** `opus` / `high`
- **Necesitas:** sprint 2.3 cerrado.

**Prompt:**

```
Sprint 2.4, sesión 1: dividir cuenta por artículo y en partes iguales,
mover artículos entre cuentas, descuentos por artículo y por cuenta con
autorización, propina sugerida y libre, desglose de IVA con la regla de
ADR-0012. Casos de prueba con redondeos difíciles (dividir $1 000 entre 3).
```

- **Terminada cuando:** los casos de redondeo pasan y la suma de cuentas es igual al total.

### 2.4.2 — Pagos

- **Modelo:** `opus` / `high`
- **Necesitas:** 2.4.1 terminada.

**Prompt:**

```
Sprint 2.4, sesión 2: varios pagos por cuenta (efectivo con cambio,
tarjeta registrada a mano, transferencia), formas de pago del SAT,
propina por pago, cierre de cuenta y de orden, reabrir con autorización.
Cobrar un pedido en línea de otra forma que la elegida (P-122): eligió
efectivo y transfiere, o ya se le entregó a domicilio y paga en efectivo
lo que no transfirió (debe el consumo y el envío, y lo da el cliente, no
el repartidor).
Pantalla de cobro en apps/web con montos grandes y teclado numérico.
```

- **Terminada cuando:** cobrar una cuenta con dos formas de pago y propina cuadra en el corte.

### 2.4.3 — Ticket

- **Modelo:** `sonnet` / `medium`
- **Necesitas:** 2.4.2 terminada.

**Prompt:**

```
Sprint 2.4, sesión 3: ticket de cuenta y de pago (formato para 58 y 80 mm)
con código para facturar (QR y texto) que se usará en el sprint 3.1,
reimpresión con marca de copia. Impresión desde el navegador por ahora.
```

- **Terminada cuando:** el ticket se imprime bien en la impresora de El Machín desde el navegador.

## Sprint 2.5 — Escritorio e impresión

### 2.5.1 — Impresión

- **Modelo:** `opus` / `medium`
- **Necesitas:** sprint 2.4 cerrado; modelo de las impresoras de El Machín (P-008).

**Prompt:**

```
Sprint 2.5, sesión 1: /buscador sobre impresión ESC/POS desde Go (red y
USB) y cajón de dinero; ADR con la estrategia: impresión desde el
escritorio, desde un agente en la red local, o desde el servidor a
impresoras en red; qué pasa si la impresora no responde.
```

- **Terminada cuando:** el ADR está aceptado.

### 2.5.2 — `apps/desktop` con Wails

- **Modelo:** `sonnet` / `medium`
- **Necesitas:** 2.5.1 terminada.

**Prompt:**

```
Sprint 2.5, sesión 2: verifica la versión estable de Wails v3 (ADR-0008;
si no la hay, plantea el cambio). apps/desktop que carga apps/web,
detección del escritorio desde la web (packages/domain), modo quiosco
para cocina, inicio con el sistema, configuración de la sucursal y del
dispositivo.
```

- **Terminada cuando:** la caja y la cocina corren dentro de la app de escritorio.

### 2.5.3 — Comandas, tickets y cajón

- **Modelo:** `sonnet` / `medium`
- **Necesitas:** 2.5.2 terminada.

**Prompt:**

```
Sprint 2.5, sesión 3: impresión ESC/POS de comandas por estación (una
impresora por estación), tickets y cortes; apertura de cajón al cobrar en
efectivo; cola de impresión con reintentos y aviso visible si falla.
```

- **Terminada cuando:** una comanda se imprime en la estación correcta sin diálogos.

### 2.5.4 — Instalador y actualizaciones

- **Modelo:** `sonnet` / `medium`
- **Necesitas:** 2.5.3 terminada.

**Prompt:**

```
Sprint 2.5, sesión 4: instaladores firmados para Windows y macOS,
actualización automática, release.yml publica los instaladores con la
etiqueta. Guía de instalación para el restaurante.
```

- **Terminada cuando:** la caja de El Machín se instala y se actualiza sola.

## Sprint 2.6 — Inventario y recetas

### 2.6.1 — Insumos y recetas

- **Modelo:** `opusplan` / `medium`
- **Necesitas:** sprint 2.5 cerrado.

**Prompt:**

```
Sprint 2.6, sesión 1: internal/inventory: insumos, unidades y
conversiones, proveedores, recetas por producto, variante y opción (un
ceviche de camarón en litro gasta otra cantidad que uno mixto en medio).
Contrato primero. Pantallas de administración.
```

- **Terminada cuando:** las recetas del menú principal de El Machín están capturadas.

### 2.6.2 — Movimientos y alertas

- **Modelo:** `opusplan` / `medium`
- **Necesitas:** 2.6.1 terminada.

**Prompt:**

```
Sprint 2.6, sesión 2: descuento automático al vender (trabajo en River en
la misma transacción del cobro), compras, mermas, conteo físico con
diferencias, alertas de existencia baja. Pruebas de los trabajos.
```

- **Terminada cuando:** vender un platillo descuenta sus insumos y el conteo físico muestra diferencias.

## Sprint 2.7 — Reportes y piloto en sala

### 2.7.1 — Reportes

- **Modelo:** `sonnet` / `medium`
- **Necesitas:** sprint 2.6 cerrado.

**Prompt:**

```
Sprint 2.7, sesión 1: reportes de ventas por día, hora, platillo, mesero,
canal, modalidad y forma de pago; tiempos de cocina; cancelaciones y
descuentos; costo teórico de recetas. Exportar CSV. Con /dataviz para
las gráficas.
```

- **Terminada cuando:** Benjamín responde con los reportes las preguntas que hoy hace a mano.

### 2.7.2 — Piloto en sala

- **Modelo:** `sonnet` / `low`
- **Necesitas:** 2.7.1 terminada.

**Prompt:**

```
Sprint 2.7, sesión 2 (una por semana): capacitación por rol (guía corta
por rol en docs/src/operacion/) y registro semanal del piloto en
docs/src/casos/piloto-fase-2.md, como en 1.6.4.
```

- **Terminada cuando:** hay cuatro semanas registradas de operación completa.

### 2.7.3 — Cierre de la fase 2 y v0.2.0

- **Modelo:** `opus` / `high`
- **Necesitas:** 2.7.1 y 2.7.2 terminadas.

**Prompt:**

```
/cerrar-sprint 2.7
```

Después: *«Revisa el criterio de terminado de la fase 2, guíame para publicar v0.2.0 y escribe a detalle las
sesiones de la fase 3.»*

- **Terminada cuando:** la fase 2 está terminada y la etiqueta `v0.2.0` existe.

---

# Fase 3 — Integraciones, facturación y móvil

> Cada sprint empieza con investigación y ADR porque depende de terceros cuyos requisitos cambian. Las sesiones se
> detallan en la sesión 2.7.3.

### 3.1.1 — Investigación y ADR del PAC

- **Modelo:** `opus` / `high`
- **Necesitas:** fase 2 terminada; constancia fiscal y CSD de la empresa (P-005).

**Prompt:**

```
/buscador CFDI 4.0 para restaurantes: requisitos vigentes, factura global
(periodicidad, InformacionGlobal), plazos para que el cliente se facture,
cancelación, catálogos que aplican, y comparación de PAC con API (al
menos Facturama, SW Sapien y Finkok): precio por timbre, API, sandbox,
SDK o REST, soporte. Después escribe el ADR con la elección.
```

- **Terminada cuando:** el ADR del PAC está aceptado.

### 3.1.2 — Facturación

- **Modelo:** `opus` / `high`
- **Necesitas:** 3.1.1 terminada.

**Prompt:**

```
Sprint 3.1: internal/invoicing: datos fiscales y certificados (cifrados),
CFDI por cuenta pagada, portal de autofacturación en apps/pedidos con el
código del ticket, factura global por periodo, cancelación, reintentos con
River, almacenamiento de XML y PDF. Pruebas contra el sandbox del PAC.
```

- **Terminada cuando:** se timbra, se descarga y se cancela una factura en el sandbox, y la factura global sale sola.

### 3.2.1 — Pagos en línea y terminales

- **Modelo:** `opus` / `high`
- **Necesitas:** 3.1 terminado.

**Prompt:**

```
/buscador pasarelas y terminales en México (Mercado Pago, Clip, Stripe,
Conekta, Openpay): comisiones vigentes, pago en línea, terminal integrada
por API, webhooks, depósitos. ADR. Después: pago en línea en apps/pedidos
y registro de pagos con terminal en caja, con conciliación de webhooks
idempotentes.
```

- **Terminada cuando:** un pedido en línea se paga en sandbox y el pago queda conciliado.

### 3.3.1 — Plataformas de reparto

- **Modelo:** `opusplan` / `high`
- **Necesitas:** 3.2 terminado; cuentas de El Machín en las plataformas (P-004).

**Prompt:**

```
/buscador integración con Rappi, Uber Eats y DiDi Food en México: API
para restaurantes vigente y requisitos para obtener acceso, contra
agregadores (Deliverect, Otter, Pedidos Integrados u otros activos en
México): costo, cobertura y tiempos. ADR. Después:
internal/channels con una interfaz por plataforma (recibir pedido,
aceptar o rechazar, estados, menú, agotados), webhooks idempotentes y
pruebas con pedidos de ejemplo.
```

- **Terminada cuando:** pedidos de una plataforma entran solos a cocina en el ambiente de pruebas.

### 3.4.1 — Reparto propio

- **Modelo:** `opusplan` / `medium`
- **Necesitas:** 3.3 terminado.

**Prompt:**

```
Sprint 3.4: internal/delivery: asignación de repartidor (propio o
proveedor con el mensaje de plantilla de el-machin), vista del
repartidor en apps/web (celular), quién cobra qué según forma de pago,
seguimiento para el cliente, liquidación del repartidor en el corte.
```

- **Terminada cuando:** una entrega completa se sigue y se liquida en el corte.

### 3.5.1 — App móvil del cliente

- **Modelo:** `opusplan` / `medium`
- **Necesitas:** 3.4 terminado; cuentas de desarrollador (P-004).

**Prompt:**

```
Sprint 3.5: apps/mobile con Expo (ADR-0009): menú, armar platillo,
carrito y checkout reutilizando @umami/api-client y @umami/domain y los
tokens de @umami/ui; volver a pedir; notificaciones del estado; domicilios
guardados; publicación interna en TestFlight y Play (pruebas cerradas).
```

- **Terminada cuando:** la app está en pruebas cerradas en las dos tiendas.

### 3.6.1 — Modo sin conexión

- **Modelo:** `opus` / `xhigh`, o `fable` si se estanca
- **Necesitas:** 3.5 terminado.

**Prompt:**

```
Sprint 3.6: diseño (ADR) del hub local dentro de apps/desktop: qué
datos se replican, qué operaciones se permiten sin internet (órdenes,
comandas, cobro en efectivo, impresión), cómo se resuelven conflictos al
volver (ADR-0013: ids y idempotencia), qué NO se permite sin conexión
(timbrar, pagos con tarjeta en línea, plataformas). Prototipo y prueba de
corte de internet de 30 minutos.
```

- **Terminada cuando:** la prueba de 30 minutos sin internet pasa sin perder nada.

### 3.7.1 — Operación y seguridad

- **Modelo:** `opus` / `max` en la revisión
- **Necesitas:** 3.6 terminado.

**Prompt:**

```
Sprint 3.7: monitoreo de errores y métricas (ADR), ambientes de prueba y
producción separados, /revisar seguridad sobre todo el repositorio
(autenticación, separación por empresa, secretos, webhooks, CFDI), plan
de recuperación probado. Después /cerrar-sprint 3.7 y publicación de v1.0.0.
```

- **Terminada cuando:** la revisión de seguridad no deja hallazgos bloqueantes y `v1.0.0` existe.
