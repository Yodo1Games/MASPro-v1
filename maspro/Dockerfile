# =============================================================================
# MasPro Prebid Server — production Dockerfile
# =============================================================================
# Build context: repository root.
#   docker build -f maspro/Dockerfile -t maspro-pbs .
#
# Upstream's root Dockerfile is left untouched for merge cleanliness.
# This file lives in maspro/ (our extension directory).
#
# Notes:
#   - CGO_ENABLED=1 is required because the 51Degrees device-detection module
#     uses cgo. Upstream enforces this.
#   - The builder uses the same Go version as upstream's go.mod (1.23).
#   - Runtime base is Debian slim (not distroless) because cgo needs libc.
# =============================================================================

ARG GO_VERSION=1.23
ARG DEBIAN_VERSION=bookworm

# -----------------------------------------------------------------------------
# Stage 1 — builder
# -----------------------------------------------------------------------------
FROM golang:${GO_VERSION}-${DEBIAN_VERSION} AS builder

RUN apt-get update && \
    apt-get install -y --no-install-recommends git gcc build-essential ca-certificates && \
    apt-get clean && rm -rf /var/lib/apt/lists/*

WORKDIR /src

# Dependencies first for layer caching.
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod \
    go mod download

# Full source copy (including maspro/).
COPY . .

# Build with version metadata.
ARG VERSION=dev
ARG COMMIT=unknown
ARG BUILD_DATE=unknown
RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod \
    CGO_ENABLED=1 GOOS=linux \
    go build \
      -trimpath \
      -ldflags="-s -w \
        -X github.com/prebid/prebid-server/v4/version.Ver=${VERSION} \
        -X github.com/prebid/prebid-server/v4/version.Rev=${COMMIT}" \
      -o /out/prebid-server \
      .

# -----------------------------------------------------------------------------
# Stage 2 — runtime
# -----------------------------------------------------------------------------
FROM debian:${DEBIAN_VERSION}-slim AS runtime

# OCI labels.
ARG VERSION=dev
ARG COMMIT=unknown
ARG BUILD_DATE=unknown
LABEL org.opencontainers.image.title="maspro-pbs" \
      org.opencontainers.image.description="MasPro Prebid Server — Yodo1 fork of prebid/prebid-server v4" \
      org.opencontainers.image.source="https://github.com/Yodo1Games/MASPro-v1" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.revision="${COMMIT}" \
      org.opencontainers.image.created="${BUILD_DATE}" \
      org.opencontainers.image.licenses="Apache-2.0"

# Runtime dependencies: ca-certificates for HTTPS, libatomic1 for 51Degrees.
RUN apt-get update && \
    apt-get install -y --no-install-recommends ca-certificates mtr libatomic1 && \
    apt-get clean && rm -rf /var/lib/apt/lists/* && \
    addgroup --system --gid 2001 prebidgroup && \
    adduser --system --uid 1001 --ingroup prebidgroup prebid

WORKDIR /app

# Binary.
COPY --from=builder /out/prebid-server /app/prebid-server
RUN chmod a+xr /app/prebid-server

# Upstream static data (bidder info, params schemas, sample stored requests).
COPY static/ /app/static/
COPY stored_requests/data/ /app/stored_requests/data/
RUN chmod -R a+r /app/static/ /app/stored_requests/data/

# Our deployment config. PBS searches "." for pbs.yaml, so /app/pbs.yaml works.
COPY maspro/config/pbs.yaml /app/pbs.yaml

# Non-root user.
USER prebid

# 8000 — main HTTP (auction, cookie sync, status, info)
# 6060 — admin / Prometheus /metrics
EXPOSE 8000 6060

ENTRYPOINT ["/app/prebid-server"]
CMD ["-v", "1", "-logtostderr"]
