# MasPro Prebid Server

Yodo1's fork of [prebid/prebid-server](https://github.com/prebid/prebid-server) (Go, v4).

All Yodo1 custom code lives in the `maspro/` directory. Upstream code is
left untouched to keep merges clean. For upstream's original documentation,
see [docs.prebid.org](https://docs.prebid.org/prebid-server/overview/prebid-server-overview.html).

---

## Repository structure

This repo is a **fork** — most directories are upstream Prebid Server code
that we do not modify. The table below shows what's ours vs what's
upstream:

```
MASPro-v1/
│
│  ── YODO1 (ours) ─────────────────────────────────────────────
│
├── maspro/                          ★ ALL our custom code
│   ├── Dockerfile                   Our production Docker image
│   ├── config/pbs.yaml              Our deployment config (env vars override)
│   ├── adapters/example/            Reference adapter (copy to create real ones)
│   ├── middleware/                   Custom HTTP middleware (future)
│   ├── analytics/                   Custom analytics modules (future)
│   ├── docs/                        Our design docs and decision records
│   └── README.md                    Detailed extension guide
│
├── k8s/                             ★ Our Kubernetes manifests
│   ├── deployment.yaml              Pod spec, probes, resource limits
│   ├── service.yaml                 ClusterIP on ports 8000 + 6060
│   ├── configmap.yaml               Non-secret PBS_* env vars
│   ├── secret.yaml                  Database password
│   ├── hpa.yaml                     Auto-scale 2–10 pods
│   ├── service-monitor.yaml         Prometheus scrape config
│   └── namespace.yaml               "maspro" namespace
│
├── .github/workflows/
│   ├── build.yml                    ★ Our CI/CD (build + push Docker image)
│   ├── upstream-sync.yml            ★ Our scheduled upstream merge
│   ├── validate.yml                 ⬡ Upstream's CI
│   ├── release.yml                  ⬡ Upstream's release pipeline
│   ├── publishonly.yml              ⬡ Upstream's Docker Hub publish
│   └── ... (8 more upstream files)  ⬡ Upstream workflows (ignore these)
│
├── .dockerignore                    ★ Our Docker build exclusions
│
│  ── UPSTREAM (do not modify unless necessary) ────────────────
│
├── main.go                          ⬡ Server entry point
├── go.mod / go.sum                  ⬡ Go module + dependencies
├── Dockerfile                       ⬡ Upstream's Dockerfile (we use maspro/Dockerfile)
├── adapters/                        ⬡ 200+ built-in bidder adapters
├── exchange/                        ⬡ Auction engine
├── openrtb_ext/                     ⬡ OpenRTB extensions + bidder names
├── config/                          ⬡ Configuration structs
├── router/                          ⬡ HTTP routing
├── static/                          ⬡ Bidder info YAML + param schemas
├── endpoints/                       ⬡ HTTP endpoint handlers
└── ... (30+ more upstream dirs)     ⬡ Privacy, metrics, currency, etc.
```

**★ = Ours (Yodo1)** — modify freely, will never conflict with upstream.
**⬡ = Upstream** — do not modify unless adding custom bidders (see below).

### Why this layout?

Following the "extensions in a separate folder" pattern (same approach as
o7/ used by Jure's team). When we sync with upstream, `maspro/` and `k8s/`
are invisible to upstream — zero conflicts. The only files that CAN
conflict are the 2-3 upstream files we touch when adding custom bidders.

### Files we DO touch in upstream (and only these)

When adding a custom bidder adapter, you modify 2 upstream files:

| Upstream file | What you add | Conflict risk |
|---|---|---|
| `openrtb_ext/bidders.go` | 2 lines: bidder constant + slice entry | Low (single-line adds) |
| `exchange/adapter_builders.go` | 2 lines: import + map entry | Low (single-line adds) |

Plus 2 new files in upstream dirs (zero conflict — they're new):

| Upstream directory | New file |
|---|---|
| `static/bidder-info/` | `yourbidder.yaml` |
| `static/bidder-params/` | `yourbidder.json` |

Full step-by-step instructions: [`maspro/README.md`](maspro/README.md)

---

## CI/CD pipeline

```
Push to master
       │
       ├──▶ lint job (GATE — must pass)
       │     • go vet ./...
       │     • go test ./maspro/... (our code only)
       │     • go build (compile check)
       │
       ├──▶ upstream-tests job (informational — does NOT block build)
       │     • go test ./... (full upstream suite)
       │     • continue-on-error: true
       │
       └──▶ build job (runs after lint passes)
             • docker build -f maspro/Dockerfile
             • pushes to ghcr.io/yodo1games/maspro-pbs:latest
```

The Docker build only depends on **our code passing**, not upstream's
tests. Upstream has known flaky race-condition tests that we can't fix.

**Upstream sync** runs automatically on the 1st and 15th of each month:
- Fetches `upstream/master`, attempts merge
- If clean: auto-creates a PR for review
- If conflict: opens a GitHub issue tagging the team

---

## Deployment

### What you need (devops provisions these)

| Service | Purpose |
|---|---|
| **PostgreSQL ≥ 13** | Stored request/imp/response templates |
| **Prebid Cache** | VAST XML caching ([github.com/prebid/prebid-cache](https://github.com/prebid/prebid-cache)) |
| **Prometheus** | Scrapes `/metrics` on port 6060 |

### Step 1 — Fill in your infrastructure details

Edit `k8s/configmap.yaml` — replace all empty `""` values:

```yaml
PBS_EXTERNAL_URL: "https://pbs.yodo1.com"                        # your domain
PBS_STORED_REQUESTS_DATABASE_CONNECTION_HOST: "postgres.internal"  # your Postgres
PBS_STORED_REQUESTS_DATABASE_CONNECTION_DBNAME: "prebid"           # your DB name
PBS_STORED_REQUESTS_DATABASE_CONNECTION_USER: "pbs_rw"             # your DB user
PBS_CACHE_HOST: "prebid-cache.internal"                            # your Prebid Cache
PBS_GDPR_HOST_VENDOR_ID: "123"                                     # your IAB GVL ID
```

Edit `k8s/secret.yaml` — set the real password:

```yaml
stringData:
  PBS_STORED_REQUESTS_DATABASE_CONNECTION_PASSWORD: "your-real-password"
```

### Step 2 — Deploy to Kubernetes

```sh
kubectl apply -f k8s/
```

### Step 3 — Verify

```sh
kubectl -n maspro get pods                          # pods running?
kubectl -n maspro logs -l app.kubernetes.io/name=maspro-pbs   # startup logs
curl https://pbs.yodo1.com/status                   # → "ok"
curl https://pbs.yodo1.com:6060/metrics             # → Prometheus metrics
```

### Step 4 — Point traffic

Publishers configure [Prebid.js](https://docs.prebid.org/dev-docs/get-started-with-prebid-server.html)
or Prebid Mobile SDK to send auction requests to
`https://pbs.yodo1.com/openrtb2/auction`.

---

## Environment variables

Every value in `maspro/config/pbs.yaml` can be overridden by a `PBS_*`
environment variable at runtime.

**Derivation rule:** `yaml.path.to.key` → `PBS_YAML_PATH_TO_KEY`

### Required

| Variable | Purpose |
|---|---|
| `PBS_EXTERNAL_URL` | Public base URL of this server |
| `PBS_STORED_REQUESTS_DATABASE_CONNECTION_HOST` | Postgres host |
| `PBS_STORED_REQUESTS_DATABASE_CONNECTION_DBNAME` | Postgres database name |
| `PBS_STORED_REQUESTS_DATABASE_CONNECTION_USER` | Postgres user |
| `PBS_STORED_REQUESTS_DATABASE_CONNECTION_PASSWORD` | Postgres password |
| `PBS_CACHE_HOST` | Prebid Cache hostname |
| `PBS_GDPR_HOST_VENDOR_ID` | Your IAB TCF GVL ID |

### Optional (sensible defaults in pbs.yaml)

| Variable | Default | Purpose |
|---|---|---|
| `PBS_PORT` | `8000` | Main HTTP port |
| `PBS_ADMIN_PORT` | `6060` | Metrics/admin port |
| `PBS_CACHE_SCHEME` | `http` | Cache URL scheme |
| `PBS_GDPR_DEFAULT_VALUE` | `"0"` | GDPR default when no signal present |
| `PBS_AUCTION_TIMEOUTS_MS_MAX` | `5000` | Max auction timeout |

Full list: see [`maspro/config/pbs.yaml`](maspro/config/pbs.yaml) (every
field has an inline comment showing the env var name).

---

## Stored requests (database schema)

Prebid Server reads stored-request templates from Postgres. **There is no
admin UI** — manage rows via direct SQL, GitOps, or a future admin app.

```sql
CREATE TABLE stored_requests (
    id           VARCHAR(40)  NOT NULL PRIMARY KEY,
    requestData  JSON         NOT NULL,
    last_updated TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE stored_imps (
    id           VARCHAR(40)  NOT NULL PRIMARY KEY,
    impData      JSON         NOT NULL,
    last_updated TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE stored_responses (
    id           VARCHAR(40)  NOT NULL PRIMARY KEY,
    responseData JSON         NOT NULL,
    last_updated TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
```

---

## Common tasks

### Add a custom bidder adapter

See [`maspro/README.md`](maspro/README.md) — 4 steps, 5 new files, 2
upstream files get ~2 lines each.

### Sync with upstream Prebid Server

Automated: runs on the 1st and 15th. Creates a PR or opens an issue.

Manual:

```sh
git fetch upstream
git merge upstream/master
# If conflicts: keep both upstream's new lines AND our custom lines
git push origin master
```

### Upgrade to a new upstream release

```sh
git fetch upstream --tags
git merge v4.1.0   # or whatever the new tag is
go build ./...     # compile check
docker build -f maspro/Dockerfile .   # image check
```

### Build Docker image locally

```sh
docker build -f maspro/Dockerfile -t maspro-pbs:local .
```

### Run locally (for development)

```sh
# Get the static bidder-info directory from the Go module
ln -s "$(go list -m -f '{{.Dir}}' github.com/prebid/prebid-server/v4)/static" ./static 2>/dev/null

# Set minimum env vars
export PBS_EXTERNAL_URL=http://localhost:8000
export PBS_STORED_REQUESTS_DATABASE_CONNECTION_HOST=localhost
export PBS_STORED_REQUESTS_DATABASE_CONNECTION_DBNAME=prebid
export PBS_STORED_REQUESTS_DATABASE_CONNECTION_USER=postgres
export PBS_STORED_REQUESTS_DATABASE_CONNECTION_PASSWORD=postgres
export PBS_CACHE_HOST=localhost:2424
export PBS_GDPR_HOST_VENDOR_ID=0

go run .
```

---

## Runtime endpoints

All endpoints are implemented by upstream Prebid Server.

| Port | Method | Path | Purpose |
|---|---|---|---|
| 8000 | `POST` | `/openrtb2/auction` | Standard auction |
| 8000 | `POST` | `/openrtb2/video` | Long-form video |
| 8000 | `GET` | `/cookie_sync` | User ID sync |
| 8000 | `GET` | `/setuid` | Set bidder UID cookie |
| 8000 | `GET` | `/status` | Health check → `"ok"` |
| 8000 | `GET` | `/info/bidders` | List enabled bidders |
| 6060 | `GET` | `/metrics` | Prometheus scrape target |

---

## Documentation index

| Document | Purpose |
|---|---|
| **[maspro/README.md](maspro/README.md)** | Extension guide: adding adapters, upstream sync, env vars |
| [maspro/docs/prebid-server-fork-vs-wrapper-decision.md](maspro/docs/prebid-server-fork-vs-wrapper-decision.md) | Why we chose fork over thin wrapper |
| [maspro/docs/2026-04-08-prebid-server-design.md](maspro/docs/2026-04-08-prebid-server-design.md) | Original design spec |
| [k8s/README.md](k8s/README.md) | What devops needs to customize in k8s manifests |
| [docs.prebid.org](https://docs.prebid.org/prebid-server/overview/prebid-server-overview.html) | Upstream Prebid Server documentation |
