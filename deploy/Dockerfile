# syntax=docker/dockerfile:1

# WhatsApp Concierge v1 - Runtime image (CGO_ENABLED=0 static Go binary)
# Build binary beforehand with golang:1.27.1-trixie:
#   CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o deploy/server ./cmd/server
# Or in CI/release workflow before running `docker build deploy/`.
# Note: ML model (paraphrase-multilingual-MiniLM-L12-v2) lives outside the image
# in the /data/models volume to keep the image small.

FROM debian:13-slim

ARG GHCR_OWNER="unknown"

LABEL org.opencontainers.image.title="whatsapp-concierge" \
      org.opencontainers.image.description="Autonomous WhatsApp Concierge backend + embedded Flutter Web UI" \
      org.opencontainers.image.source="https://github.com/${GHCR_OWNER}/whatsapp-concierge"

ARG DEBIAN_FRONTEND=noninteractive

RUN apt-get update && apt-get install -y --no-install-recommends \
      ca-certificates \
      curl \
      tesseract-ocr \
      tesseract-ocr-spa \
    && rm -rf /var/lib/apt/lists/* \
    && groupadd --gid 10001 appuser \
    && useradd --uid 10001 --gid 10001 --no-create-home --shell /usr/sbin/nologin appuser \
    && mkdir -p /app /data/db /data/models \
    && chown -R 10001:10001 /app /data

WORKDIR /app

# Static CGO_ENABLED=0 Go binary with embedded Flutter Web dist/
COPY --chown=10001:10001 --chmod=0755 server /app/server

ENV SQLITE_PATH=/data/db/concierge.db \
    ML_MODEL_DIR=/data/models \
    APP_PORT=8080 \
    OMP_THREAD_LIMIT=1

EXPOSE 8080

VOLUME ["/data/db", "/data/models"]

USER 10001:10001

HEALTHCHECK --interval=30s --timeout=5s --start-period=15s --retries=3 \
  CMD curl -fsS http://localhost:8080/healthz || exit 1

ENTRYPOINT ["/app/server"]
