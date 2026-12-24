# Instalación del entorno

Herramientas para trabajar en Umami en macOS, Windows o Linux, con la versión fijada de cada una (ADR-0017).
Versiones verificadas el 2026-11-27 en la sesión 0.1.2. Si instalas en otra computadora, usa **estas** versiones;
se actualizan a propósito una vez por fase.

## Versiones fijadas

| Herramienta | Versión | Para qué | Cómo se fija en el proyecto |
|---|---|---|---|
| Git | 2.56.x | Control de versiones | — |
| Go | **1.27.4** | Backend | `go.mod` / `go.work` (sesión 0.1.3) |
| Node.js | **26.13.1** (LTS) | Apps y paquetes de TypeScript | `.nvmrc` |
| pnpm | **12.23.0** | Workspaces de TypeScript | `packageManager` en `package.json` (sesión 0.1.3) |
| Docker Desktop / Engine | 29.9.x, Compose v5.7.x | PostgreSQL en desarrollo, imágenes | Etiqueta exacta de imagen en `docker-compose.yml` |
| mdBook | 0.5.4 | Documentación | — |
| mdbook-mermaid | **0.17.1** | Diagramas en la documentación (ADR-0021) | `docs/book.toml`; sumas SHA-256 abajo |
| sqlc | **1.31.1** | Genera el código Go de las consultas SQL (ADR-0003) | El CI la fija (`SQLC_VERSION` en `ci.yml`); sumas SHA-256 abajo |
| mkcert | **1.4.4** | Certificado HTTPS de confianza para `apps/web` en desarrollo (`https://localhost:5180`, sesión 1.3.4) | — (lo usa `scripts/servicios/certificado-web.sh`) |
| GitHub CLI (`gh`) | 2.105.x | Repositorio, CI | — |
| VS Code | La más reciente | Editor | `.vscode/extensions.json` |

Más adelante: Wails v3 CLI (sprint 2.5), Expo / EAS CLI, Xcode y Android Studio (sprint 3.5).

### Sobre Corepack

Node.js dejó de incluir Corepack desde la versión 25, así que Node 26 no lo trae. **No lo usamos:** pnpm se instala
con npm y la versión del proyecto se fija en `packageManager`, que pnpm respeta por sí solo (si la versión instalada
es otra, descarga y usa la del proyecto). pnpm 12 es un ejecutable nativo: no necesita Node para correr.

Las versiones nuevas de npm no corren los scripts de instalación de paquetes globales sin permiso y muestran
`npm warn install-scripts … pnpm@12.23.0`. pnpm funciona igual sin ellos (comprobado en la sesión 0.1.2); no hace
falta `--allow-scripts`.

## macOS (Apple Silicon o Intel)

1. **Homebrew**, si no lo tienes: ver [brew.sh](https://brew.sh).
2. **Git, Go, GitHub CLI y mdBook:**
   ```bash
   brew install git go gh mdbook
   ```
   **Homebrew no tiene `mdbook-mermaid`** (`brew install mdbook-mermaid` falla). Instálalo desde su
   [release](https://github.com/badboy/mdbook-mermaid/releases) y comprueba la suma (tabla de abajo). En Intel cambia
   `aarch64-apple-darwin` por `x86_64-apple-darwin`:
   ```bash
   f=mdbook-mermaid-v0.17.1-aarch64-apple-darwin.tar.gz
   curl -fsSLO "https://github.com/badboy/mdbook-mermaid/releases/download/v0.17.1/$f"
   shasum -a 256 "$f"                         # debe coincidir con la tabla de abajo
   mkdir -p ~/.local/bin && tar -xzf "$f" -C ~/.local/bin && rm "$f"
   ```
   Si `~/.local/bin` no está en tu `PATH` (macOS no lo trae), agrégalo una vez y abre una terminal nueva:
   ```bash
   echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zprofile
   ```
   Comprueba con `mdbook-mermaid --version` (`mdbook-mermaid 0.17.1`). Cómo ver la documentación:
   [Ver y escribir la documentación](documentacion.md).
   Si Homebrew ya trae una Go más nueva que la fijada, instala la 1.27.4 desde [go.dev/dl](https://go.dev/dl/).
3. **Node con nvm** (no con Homebrew: nvm lo desaconseja). Instala nvm con el script de su
   [repositorio oficial](https://github.com/nvm-sh/nvm#installing-and-updating) y asegúrate de que `~/.zshrc` tenga:
   ```bash
   export NVM_DIR="$HOME/.nvm"
   [ -s "$NVM_DIR/nvm.sh" ] && \. "$NVM_DIR/nvm.sh"
   ```
   Abre una terminal nueva y, en la carpeta del proyecto:
   ```bash
   nvm install        # lee .nvmrc e instala la 26.13.1
   nvm alias default 26
   ```
4. **pnpm:**
   ```bash
   npm install -g pnpm@12.23.0
   ```
5. **Docker Desktop:** desde [docker.com](https://www.docker.com/products/docker-desktop/) o
   `brew install --cask docker`. Ábrelo una vez para que arranque el servicio.
6. **GitHub:** `gh auth login`.
7. **mkcert** (para `apps/web`, desde la 1.3.4): crea una autoridad local en la que confía tu navegador; `mkcert -install`
   pide tu contraseña una vez para agregarla. Después, el certificado de la app:
   ```bash
   brew install mkcert && mkcert -install
   scripts/servicios/certificado-web.sh
   ```
   Firefox usa su propio almacén de certificados: si lo usas para la app, instala también `brew install nss` antes de
   `mkcert -install`.
8. **VS Code:** abre la paleta de comandos y ejecuta «Shell Command: Install 'code' command in PATH». Al abrir el
   proyecto, acepta instalar las extensiones recomendadas.

## Windows 11

Usa PowerShell. Antes de clonar, configura Git para no convertir los fines de línea (el repo usa LF, `.gitattributes`):

```powershell
winget install Git.Git GoLang.Go CoreyButler.NVMforWindows Docker.DockerDesktop GitHub.cli
git config --global core.autocrlf false
```

Cierra y abre PowerShell, y luego:

```powershell
nvm install 26.13.1
nvm use 26.13.1
npm install -g pnpm@12.23.0
gh auth login
```

- Si `winget` instala una Go distinta de la 1.27.4, usa el instalador de [go.dev/dl](https://go.dev/dl/).
- **mdBook:** descarga `mdbook-v0.5.4-x86_64-pc-windows-msvc.zip` de sus
  [releases](https://github.com/rust-lang/mdBook/releases), descomprime `mdbook.exe` en una carpeta del `PATH`.
- **mdbook-mermaid:** descarga `mdbook-mermaid-v0.17.1-x86_64-pc-windows-msvc.zip` de sus
  [releases](https://github.com/badboy/mdbook-mermaid/releases) y descomprime `mdbook-mermaid.exe` junto a `mdbook.exe`.
- Docker Desktop usa WSL 2; acepta activarlo en la instalación.
- **mkcert** (para `apps/web`): `winget install FiloSottile.mkcert`, `mkcert -install` y
  `powershell -ExecutionPolicy Bypass -File scripts\servicios\certificado-web.ps1`.

## Linux (Ubuntu / Debian)

```bash
sudo apt update && sudo apt install -y git curl
```

- **Go 1.27.4:** el paquete de la distribución suele ser viejo; usa el archivo de [go.dev/dl](https://go.dev/dl/)
  y sigue las instrucciones de esa página (`/usr/local/go` y `PATH`).
- **Node:** nvm como en macOS (agrega las líneas a `~/.bashrc`), luego `nvm install` en la carpeta del proyecto.
- **pnpm:** `npm install -g pnpm@12.23.0`.
- **Docker Engine y Compose:** sigue la guía oficial de [docs.docker.com/engine/install](https://docs.docker.com/engine/install/)
  y agrega tu usuario al grupo `docker`.
- **GitHub CLI:** repositorio oficial de [cli.github.com](https://cli.github.com/); luego `gh auth login`.
- **mdBook:** binario de sus [releases](https://github.com/rust-lang/mdBook/releases) en una carpeta del `PATH`.
- **mdbook-mermaid:** `mdbook-mermaid-v0.17.1-x86_64-unknown-linux-gnu.tar.gz` de sus
  [releases](https://github.com/badboy/mdbook-mermaid/releases), en la misma carpeta que `mdbook`.
- **mkcert** (para `apps/web`): `sudo apt install -y mkcert libnss3-tools`, `mkcert -install` y
  `scripts/servicios/certificado-web.sh`.

### sqlc 1.31.1

Solo hace falta para cambiar consultas o migraciones (después se corre `sqlc generate`; ver
[Levantar y detener servicios](servicios.md#consultas-y-código-generado)). No se instala con `go install`: se usa el binario
oficial, igual que en el CI. En macOS (Apple Silicon; en Intel cambia `darwin_arm64` por `darwin_amd64`):

```bash
f=sqlc_1.31.1_darwin_arm64.tar.gz
curl -fsSLO "https://github.com/sqlc-dev/sqlc/releases/download/v1.31.1/$f"
shasum -a 256 "$f"                         # debe coincidir con la tabla de abajo
mkdir -p ~/.local/bin && tar -xzf "$f" -C ~/.local/bin sqlc && rm "$f"
sqlc version                               # v1.31.1
```

En Windows y Linux, el archivo de la misma página (`windows_amd64.zip`, `linux_amd64.tar.gz`) en una carpeta del `PATH`.

| Archivo | SHA-256 |
|---|---|
| `sqlc_1.31.1_darwin_arm64.tar.gz` | `21602158c99eb1f2bae197a66abfb1941d1e9e50b23125bb193349c6b1acc71e` |
| `sqlc_1.31.1_darwin_amd64.tar.gz` | `c5af76772e3785d21663a62697056b383f07629979b1bd25b93872e73dbd519b` |
| `sqlc_1.31.1_linux_amd64.tar.gz` | `497ae4fcdfa64c5b0c311ffe4c2bd991e43991e82e5367792ed78bc2dca27354` (la usa el CI) |
| `sqlc_1.31.1_windows_amd64.zip` | `352711fa7dcb05dcdfefca0ad71b2c9a74fd090f8d7fc609419de4cbc725429f` |

Las de macOS ARM y Linux coinciden con el resumen (*digest*) que publica GitHub para cada archivo.

### Sumas SHA-256 de `mdbook-mermaid` 0.17.1

| Archivo | SHA-256 |
|---|---|
| `mdbook-mermaid-v0.17.1-aarch64-apple-darwin.tar.gz` | `5be76bfffefd36efe5abf876c52530ba03c16df5f44c94164cc9ca88d16df1e1` |
| `mdbook-mermaid-v0.17.1-x86_64-apple-darwin.tar.gz` | `9b752cc4f26251eaa5d85564345a6f7c8447a922ba6acbfa6ee4f2a17a68ef7e` |
| `mdbook-mermaid-v0.17.1-x86_64-unknown-linux-gnu.tar.gz` | `9afcfa5b8463afe606d48595a7ae338564302903e626ea5b6edb8007d29393a5` (la usa el CI) |
| `mdbook-mermaid-v0.17.1-x86_64-pc-windows-msvc.zip` | `bb1e3d99d06e799d4a95a7e6beb6e8e041ba2c3b1528185e873f3f751e52feb5` |

## Extensiones de VS Code

Están en `.vscode/extensions.json`; VS Code las ofrece al abrir el proyecto.

| Extensión | Para qué |
|---|---|
| `golang.go` | Go: autocompletado, pruebas, `gofmt` al guardar |
| `dbaeumer.vscode-eslint` | Errores de TypeScript y React |
| `bradlc.vscode-tailwindcss` | Autocompletado de las clases de Umami UI |
| `editorconfig.editorconfig` | Respeta `.editorconfig` (LF, sangría) |
| `redhat.vscode-yaml` | OpenAPI, AsyncAPI, workflows y Compose |
| `github.vscode-github-actions` | Ver y revisar el CI |
| `ms-azuretools.vscode-containers` | Contenedores de Docker |
| `ms-ceintl.vscode-language-pack-es` | VS Code en español |

El formateador de TypeScript se decide en la sesión 0.1.3.

## Verificación

Abre una **terminal nueva** (para que cargue nvm) en la carpeta del proyecto y corre cada comando. La salida debe
empezar igual que la columna «Esperado».

| Comando | Esperado |
|---|---|
| `git --version` | `git version 2.56` |
| `go version` | `go version go1.27.4` |
| `node --version` | `v26.13.1` |
| `pnpm --version` | `12.23.0` |
| `docker compose version` | `Docker Compose version v5.7` |
| `docker run --rm hello-world` | `Hello from Docker!` (después borra la imagen: `docker image rm hello-world`) |
| `mdbook --version` | `mdbook v0.5.4` |
| `mdbook-mermaid --version` | `mdbook-mermaid 0.17.1` |
| `gh auth status` | `✓ Logged in to github.com account …` |
| `mdbook build docs` | `HTML book written to …` (luego `rm -rf docs/book`) |

Si `node` no existe en una terminal nueva, falta cargar nvm en tu archivo de shell (paso 3 de macOS o Linux).
Si `docker` dice `Cannot connect to the Docker daemon`, abre Docker Desktop y espera a que arranque.
