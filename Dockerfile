# syntax=docker/dockerfile:1
# check=skip=InvalidDefaultArgInFrom
# Version ARGs have NO defaults on purpose (single source: versions.env,
# passed as build args by compose/Taskfile) — a build invoked without them
# fails fast instead of drifting. Build via `task`, not raw `docker build`.
ARG GO_VERSION
ARG ALPINE_VERSION

# ── base ──────────────────────────────────────────────────────────────────────
FROM --platform=$BUILDPLATFORM golang:${GO_VERSION}-alpine${ALPINE_VERSION} AS base
WORKDIR /app
RUN apk add --no-cache git ca-certificates tzdata

# In base so EVERY `go` download inherits it (modules/builder AND goose/air)
ARG GOPROXY=https://proxy.golang.org,direct
ENV GOPROXY=${GOPROXY}

# ── modules: dependency cache layer ──────────────────────────────────────────
FROM base AS modules
COPY go.mod go.sum ./

RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

# ── goose CLI, built from source (goose images are unreachable from this
# network). FROM base, not modules: `go install pkg@version` never reads our
# go.mod, basing it on modules would invalidate the layer on every dep bump. ──
FROM base AS goose-build
ARG GOOSE_VERSION
ARG TARGETOS
ARG TARGETARCH
# Explicit GOOS/GOARCH so buildx cross-builds produce a TARGET-arch binary;
# when cross-compiling `go install` outputs to /go/bin/${GOOS}_${GOARCH}/ —
# the mv normalizes both layouts.
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go install github.com/pressly/goose/v3/cmd/goose@${GOOSE_VERSION} \
    && if [ -x "/go/bin/${TARGETOS}_${TARGETARCH}/goose" ]; then \
        mv "/go/bin/${TARGETOS}_${TARGETARCH}/goose" /go/bin/goose; \
    fi

# ── TARGET migrator: one-shot container, run MANUALLY (task migrate-up-prod).
# Migrations are baked in — never bind-mount over /migrations (a mount would
# silently shadow them; a deploy host may have no checkout at all). ───────────
FROM alpine:${ALPINE_VERSION} AS migrator
RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -u 10001 appuser
COPY --from=goose-build /go/bin/goose /usr/local/bin/goose
COPY migrations /migrations
USER appuser
ENTRYPOINT ["goose", "-dir", "/migrations"]
CMD ["up"]

# ── dev-tools: air + goose + swag. FROM base, same reasoning as goose-build. ──
FROM base AS dev-tools
ARG AIR_VERSION
ARG SWAG_VERSION
# build-base (gcc): `go test -race` needs CGO — do not "optimize" it away
RUN apk add --no-cache build-base
COPY --from=goose-build /go/bin/goose /go/bin/goose
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go install github.com/air-verse/air@${AIR_VERSION} \
    && go install github.com/swaggo/swag/v2/cmd/swag@${SWAG_VERSION}

# Non-root user matching the host UID/GID (Taskfile build args) so files
# created in the bind-mount are natively host-owned. GOCACHE is pinned to keep
# matching the go_compiler_cache volume mount in compose.dev.
ARG APP_UID=1000
ARG APP_GID=1000
ENV HOME=/home/appuser
ENV GOCACHE=/home/appuser/.cache/go-build
# macOS hosts often have primary gid 20 (staff) which already exists in Alpine
# — reuse the existing group by name instead of failing with "gid in use".
RUN set -eu; \
    group_name=$(awk -F: -v gid="${APP_GID}" '$3==gid {print $1; exit}' /etc/group); \
    if [ -z "$group_name" ]; then \
        addgroup -g ${APP_GID} appuser; \
        group_name=appuser; \
    fi; \
    adduser -D -u ${APP_UID} -G "$group_name" -h ${HOME} appuser \
    && mkdir -p /go/pkg/mod ${GOCACHE} \
    && chown -R ${APP_UID}:${APP_GID} /go ${HOME}

# ── TARGET dev: no COPY on purpose — compose.dev bind-mounts the repo over
# /app, anything copied here would only be shadowed. ──────────────────────────
FROM dev-tools AS dev
USER appuser
EXPOSE 8080
CMD ["air", "-c", ".air.toml"]

# ── builder ───────────────────────────────────────────────────────────────────
FROM modules AS builder

ARG TARGETOS
ARG TARGETARCH

COPY . .

# Package path, not ./cmd/kinodom/main.go: the single-file form breaks with
# "undefined: X" once package main gains a second file. Static linking comes
# from CGO_ENABLED=0 alone (-extldflags '-static' was a verified no-op).
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build \
    -trimpath \
    -ldflags="-w -s" \
    -o /bin/app \
    ./cmd/kinodom

# ── TARGET prod: ships the binary only; migrations are applied by the separate
# migrator image as an explicit deploy step. ──────────────────────────────────
FROM alpine:${ALPINE_VERSION} AS prod

RUN apk add --no-cache ca-certificates tzdata \
    && cp /usr/share/zoneinfo/UTC /etc/localtime \
    && echo "UTC" > /etc/timezone \
    && adduser -D -u 10001 appuser
WORKDIR /app

COPY --chown=10001:10001 --from=builder /bin/app ./app

USER appuser

EXPOSE 8080

# /health is served by the main HTTP server (internal/feature/health)
HEALTHCHECK --interval=10s --timeout=5s --start-period=10s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

ENTRYPOINT ["./app"]
