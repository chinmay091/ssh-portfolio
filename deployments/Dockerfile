# syntax=docker/dockerfile:1
#
# Multi-stage build for the SSH portfolio server.
# The final image is small, runs as a non-root user and needs
# NET_BIND_SERVICE (or --cap-add) to bind port 22.

FROM golang:1.25-alpine AS build
WORKDIR /src

# Dependency layer (cached unless go.mod/go.sum change).
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags "-s -w" \
    -o /out/ssh-portfolio ./cmd/server
# NOTE: the host key (data/host_key) is excluded from the build context
# via .dockerignore and is never baked into image layers.

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S app && adduser -S -G app -u 10001 app

WORKDIR /app
COPY --from=build /out/ssh-portfolio /app/ssh-portfolio
# Only the public fallback data is copied — the private host key is
# excluded from the build context (.dockerignore) and is created at
# runtime (or mounted from the host's ./data in docker-compose).
RUN mkdir -p /app/data
COPY --chown=app:app data/profile.json /app/data/profile.json

USER app

# SSH listener; the health endpoint (127.0.0.1:8081) is loopback-only
# and intentionally not exposed.
EXPOSE 22

# The app generates a persistent Ed25519 host key at $SSH_HOST_KEY
# (data/host_key) on first start and reuses it afterwards.
ENTRYPOINT ["/app/ssh-portfolio"]
