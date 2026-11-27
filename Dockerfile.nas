# syntax=docker/dockerfile:1
# NAS variant of the upstream Dockerfile: no ffmpeg stage (voice-note conversion for sending only; read-only does not need it).

# ---------------------------------------------------------------------------
# Stage 2: build the Go binary
#
# CGO is disabled: the pure-Go SQLite driver (modernc.org/sqlite) needs no C
# toolchain, which is what lets the runtime stage stay minimal.
FROM golang:1.26-alpine AS go-build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
COPY internal/ internal/
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/whatsapp-mcp ./cmd/whatsapp-mcp

# ---------------------------------------------------------------------------
# Stage 3: runtime
FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata \
 && adduser -D -H -u 10001 app
COPY --from=go-build /out/whatsapp-mcp /usr/local/bin/whatsapp-mcp

# Session and message data live here; mount a volume to persist them.
RUN mkdir -p /data && chown app:app /data
VOLUME ["/data"]

USER app
ENV STORE_DIR=/data \
    MCP_HTTP_ADDR=127.0.0.1:8765 \
    ALLOW_WRITES=false

# The MCP endpoint and health probe are bound to loopback inside the
# container, so the port must be published to the host explicitly.
EXPOSE 8765

# /healthz reports 503 until WhatsApp is connected, so the container is only
# healthy once the session is actually usable.
HEALTHCHECK --interval=30s --timeout=5s --start-period=20s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8765/healthz >/dev/null 2>&1 || exit 1

ENTRYPOINT ["/usr/local/bin/whatsapp-mcp"]
