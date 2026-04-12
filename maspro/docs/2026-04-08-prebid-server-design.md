# MasPro Prebid Server — Design Spec

**Date:** 2026-04-08
**Status:** Approved
**Owner:** MasPro team

## Summary

Deploy the official open-source Prebid Server (Go) as a thin, version-pinned
wrapper. The wrapper exists so we can:

1. Pin the upstream version via `go.mod`.
2. Ship a default `pbs.yaml` config with env-var overrides wired through
   upstream's existing Viper setup.
3. Provide a place to register custom bidders or middleware later without
   forking the upstream repo.

All auction logic, bidder adapters, GDPR handling, metrics, and HTTP routing
are implemented by upstream `github.com/prebid/prebid-server/v4`. This
project owns nothing business-logical.

## Non-Goals

- **No admin UI.** Prebid Server is headless. Stored-request rows in the
  database are managed externally (direct SQL / GitOps / a future internal
  admin app). This is called out in the README so product/devops aren't
  surprised.
- **No custom bidder adapters in v1.** The repo is structured so adding
  them later is additive (drop files into `bidders/<name>/`, register in
  `main.go`), but we ship with upstream's built-in bidders only.
- **No Kubernetes manifests, Helm charts, or CI/CD.** Devops owns those.
- **No database migrations.** The stored-requests schema lives wherever
  devops runs Postgres.
- **No business-logic code.** We don't fork upstream.

## Architecture

```
┌────────────────────┐        ┌─────────────────────┐
│  Prebid.js /       │──auction request──▶          │
│  Prebid Mobile SDK │                    │           │
└────────────────────┘        │  maspro-pbs       │──▶ Postgres (stored reqs)
                              │  (thin Go wrapper │
┌────────────────────┐        │   around upstream │──▶ Prebid Cache (VAST)
│  Prometheus        │◀── /metrics ────────│   prebid-server   │
│  (scrape)          │        │   v4)             │──▶ Bidder endpoints
└────────────────────┘        └─────────────────────┘
                                        ▲
                                        │ PBS_* env vars override pbs.yaml
                                        │
                              ┌─────────────────────┐
                              │  k8s ConfigMap /    │
                              │  Secret (devops)    │
                              └─────────────────────┘
```

### Units of code

- **`main.go`** (~90 LOC) — mirrors upstream `main.go` verbatim so we
  inherit future changes by version bump. Adds one behavior: extra viper
  config search path (`./config`) for local-dev convenience.
- **`config/pbs.yaml`** — default config. Secrets are empty strings; devops
  fills them via `PBS_*` env vars.
- **`Dockerfile`** — multi-stage. Builder compiles a static binary and
  extracts upstream's `static/bidder-info/` data directory out of the Go
  module cache. Runtime is `gcr.io/distroless/static-debian12:nonroot`.
- **`README.md`** — operator-facing doc: requirements, env var reference,
  stored-request ops notes.

## External dependencies

All provided by devops at deploy time:

| Service | Purpose | Supplied via |
|---|---|---|
| Postgres | Stored requests/imps template storage | `PBS_STORED_REQUESTS_DATABASE_CONNECTION_*` |
| Prebid Cache | VAST/creative caching (separate HTTP service) | `PBS_CACHE_HOST`, `PBS_CACHE_SCHEME` |
| Prometheus | Metrics scraping (`/metrics` on admin port) | Prometheus scrape config (devops) |

## Configuration strategy

Upstream's `config.SetupViper()` already wires:

- Env var prefix: `PBS_`
- Key replacer: `.` → `_`
- Config search path: `.`, `/etc/config`

Our `loadConfig` adds one more path (`./config`) so `go run .` from the
repo root finds `config/pbs.yaml` during local dev. In the container, the
config lives at `/app/pbs.yaml` (WORKDIR = `/app`) so the default `.`
search path finds it without us needing to override anything.

**Env var naming is derived mechanically from the YAML path**, e.g.
`stored_requests.database.connection.host` →
`PBS_STORED_REQUESTS_DATABASE_CONNECTION_HOST`. The README documents the
required ones exhaustively.

## Bidder data directory

Upstream `main.go` reads bidder metadata (one YAML file per bidder — ~200
files describing supported media types, endpoint templates, user-sync
URLs) from `./static/bidder-info/`. This data ships with the upstream
repo but **is not part of our source tree**. The Dockerfile extracts it
from the Go module cache at build time:

```sh
cp -a "$(go list -m -f '{{.Dir}}' github.com/prebid/prebid-server/v4)/static/." /out/static/
```

This keeps our repo small and ensures the data always matches the pinned
upstream version.

## Runtime endpoints

Exposed by upstream, not by us:

| Port | Endpoint | Purpose |
|---|---|---|
| 8000 | `POST /openrtb2/auction` | Standard auction |
| 8000 | `POST /openrtb2/video` | Long-form video |
| 8000 | `GET /cookie_sync`, `GET /setuid` | User sync |
| 8000 | `GET /status` | Health check (k8s liveness/readiness) |
| 8000 | `GET /info/bidders` | Debug: list enabled bidders |
| 6060 | `GET /metrics` | Prometheus scrape |

## Operations & Admin (no built-in UI)

Prebid Server has no admin panel, no login, no dashboard. Three operational
surfaces exist, all external to this project:

1. **Traffic** — publishers integrate Prebid.js / Prebid Mobile pointing
   at `POST /openrtb2/auction`. Without that, the server is idle.
2. **Stored requests** — `stored_requests`, `stored_imps`,
   `stored_responses` tables in Postgres. Managed by direct SQL, GitOps,
   or a future internal admin app. Not in scope for this project.
3. **Observability** — Prometheus scrapes `/metrics`. Logs go to stdout.
   Grafana dashboards and alerting are devops's responsibility.

## Out of scope (devops)

- Kubernetes manifests / Helm chart
- GitHub Actions CI/CD
- Postgres provisioning + schema migration
- Prebid Cache service deployment
- TLS termination / ingress
- Secrets management

## Testing strategy

The wrapper is ~90 LOC and has nothing unit-testable — it's a
pass-through. Verification is:

1. `go mod tidy` + `go build ./...` — ensures upstream API still matches.
2. `docker build .` — ensures the image builds end-to-end.

Upstream has its own comprehensive test suite. Any behavioral tests belong
upstream.
