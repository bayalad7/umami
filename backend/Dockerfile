# Imagen del backend de Umami en dos etapas (ADR-0015).
#
# Etapa 1 — "build": imagen con Go completo para compilar.
# Etapa 2 — "runtime": solo el binario, sin Go, sin shell y sin gestor de paquetes.
# Resultado: una imagen de pocos megabytes con muy poca superficie de ataque.

# ---------- Etapa 1: compilar ----------
# Versión exacta de Go (ADR-0017) para que la compilación sea reproducible.
# --platform=$BUILDPLATFORM: el compilador corre en la arquitectura de quien construye (amd64 en
# GitHub, arm64 en una Mac con Apple Silicon) y Go compila de forma cruzada hacia TARGETARCH.
FROM --platform=$BUILDPLATFORM golang:1.27.4 AS build

# Docker llena estas dos solo: sistema y arquitectura de la imagen final (linux/amd64, linux/arm64).
ARG TARGETOS
ARG TARGETARCH
# Versión que devuelve GET /health. El CI pasa la etiqueta (v0.1.0); en local queda "dev".
ARG VERSION=dev

WORKDIR /src

# Primero solo go.mod y go.sum: Docker guarda en caché la descarga de dependencias y no la repite
# si solo cambió el código. El comodín de go.sum* no falla mientras go.sum no exista (todavía no
# hay dependencias); en cuanto exista, se copia solo.
COPY go.mod go.sum* ./
RUN go mod download

# Ahora todo el código del backend.
COPY . .

# Binario estático:
#   CGO_ENABLED=0      → sin dependencias de C; corre en una imagen sin librerías.
#   GOWORK=off         → dentro del contenedor solo existe este módulo, no el go.work de la raíz.
#   -trimpath          → quita las rutas de tu computadora del binario.
#   -ldflags "-s -w"   → quita información de depuración (binario más chico).
#   -X main.version=…  → escribe la versión en la variable version de cmd/api/main.go.
RUN CGO_ENABLED=0 GOWORK=off GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/api ./cmd/api

# ---------- Etapa 2: ejecutar ----------
# distroless/static: imagen mínima de Google, sin shell. La variante nonroot usa un usuario
# sin privilegios.
FROM gcr.io/distroless/static-debian13:nonroot AS runtime

COPY --from=build /out/api /api

# Dentro del contenedor la API escucha en todas las interfaces (0.0.0.0) para que Docker pueda
# enviarle el tráfico; qué se publica hacia afuera lo decide docker-compose.yml (solo 127.0.0.1 en
# desarrollo). Fuera de Docker, con go run, HOST vale 127.0.0.1 (ver internal/platform/config).
ENV HOST=0.0.0.0
ENV PORT=8090
EXPOSE 8090

USER nonroot:nonroot

ENTRYPOINT ["/api"]
