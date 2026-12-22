# syntax=docker/dockerfile:1

FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS build
ARG TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOARCH=$TARGETARCH go build -trimpath -ldflags "-s -w" -o /out/ssh-portfolio ./cmd/server

FROM alpine:3.22
RUN apk add --no-cache ca-certificates \
    && addgroup -S app && adduser -S -G app -u 10001 app \
    && mkdir -p /app/data /app/keys && chown app:app /app/keys

WORKDIR /app
COPY --from=build /out/ssh-portfolio ./
COPY data/profile.json ./data/

USER app
ENV SSH_PORT=22 SSH_HOST_KEY=/app/keys/host_key
EXPOSE 22

# The host key is created here on first start. Keep the volume: visitors get
# a security warning when the key changes.
VOLUME /app/keys

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s \
    CMD wget -T 5 -qO- http://127.0.0.1:8081/healthz || exit 1

ENTRYPOINT ["/app/ssh-portfolio"]
