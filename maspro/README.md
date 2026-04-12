# maspro/ — Yodo1 Extension Directory

All Yodo1 custom code lives in this directory. Upstream Prebid Server files
are left untouched wherever possible so that merging upstream updates is
friction-free.

**Rule of thumb:** if your code is in `maspro/`, it will never conflict
with upstream. If it's in an upstream file, you own that conflict surface.

---

## Table of contents

- [Directory layout](#directory-layout)
- [How to add a custom bidder adapter](#how-to-add-a-custom-bidder-adapter)
- [Upstream files you will touch (and only these)](#upstream-files-you-will-touch)
- [How to sync upstream changes](#how-to-sync-upstream-changes)
- [Building the Docker image](#building-the-docker-image)
- [Environment variables](#environment-variables)
- [Stored requests (Postgres)](#stored-requests-postgres)
- [Operations and admin](#operations-and-admin)

---

## Directory layout

```
maspro/
├── README.md                      ← you are here
├── Dockerfile                     ← our production Dockerfile (builds from repo root)
├── config/
│   └── pbs.yaml                   ← our deployment config (env vars override)
├── adapters/
│   └── example/                   ← REFERENCE adapter — copy this to create a real one
│       ├── example.go             ← implements adapters.Bidder interface
│       ├── params.json            ← JSON Schema for bidder params
│       └── bidder-info.yaml       ← bidder metadata (copy to static/bidder-info/)
├── analytics/                     ← custom analytics modules (future)
└── middleware/                    ← custom HTTP middleware (future)
```

---

## How to add a custom bidder adapter

This is a **5-file, 4-step** process. Steps 1-2 are new files (zero
conflict risk). Steps 3-4 are small additions to upstream files (the only
conflict surface).

### Step 1 — Write the adapter (new files in `maspro/`)

Copy the example adapter and implement your bidder logic:

```sh
cp -r maspro/adapters/example maspro/adapters/yodo1
```

Edit `maspro/adapters/yodo1/yodo1.go`:
- Change `package example` → `package yodo1`
- Implement `MakeRequests()` — build the HTTP request to your demand partner
- Implement `MakeBids()` — parse their response into typed bids
- Implement `Builder()` — construct your adapter from config

Edit `maspro/adapters/yodo1/params.json`:
- Define the JSON Schema for your bidder's custom parameters

### Step 2 — Add bidder metadata (new file in upstream dir)

Copy your `bidder-info.yaml` to the upstream static directory:

```sh
cp maspro/adapters/yodo1/bidder-info.yaml static/bidder-info/yodo1.yaml
```

Also copy your params schema:

```sh
cp maspro/adapters/yodo1/params.json static/bidder-params/yodo1.json
```

These are **new files** — they won't conflict on upstream merge.

### Step 3 — Register the bidder name (small change to upstream file)

**File:** `openrtb_ext/bidders.go`

Add your bidder constant in the `const` block (alphabetical order):

```go
BidderYodo1  BidderName = "yodo1"    // ← add this line
```

Add it to the `coreBidderNames` slice (also alphabetical):

```go
BidderYodo1,    // ← add this line
```

**Conflict risk:** Low. Upstream adds new bidders here too, but each is
a single line. Git auto-merges adjacent single-line additions correctly
~95% of the time. When it doesn't, the fix is trivially obvious.

### Step 4 — Wire the builder (small change to upstream file)

**File:** `exchange/adapter_builders.go`

Add your import:

```go
import (
    // ... existing imports ...
    yodo1 "github.com/prebid/prebid-server/v4/maspro/adapters/yodo1"
)
```

Add your builder to the `newAdapterBuilders()` map:

```go
openrtb_ext.BidderYodo1:  yodo1.Builder,    // ← add this line
```

**Conflict risk:** Same as step 3 — single-line additions merge cleanly.

### Summary of changes

| File | Type | What you add | Conflict risk |
|---|---|---|---|
| `maspro/adapters/yodo1/*.go` | New | Full adapter implementation | None |
| `maspro/adapters/yodo1/params.json` | New | Bidder param schema (reference copy) | None |
| `maspro/adapters/yodo1/bidder-info.yaml` | New | Bidder metadata (reference copy) | None |
| `static/bidder-info/yodo1.yaml` | New | Bidder metadata (runtime copy) | None |
| `static/bidder-params/yodo1.json` | New | Bidder params schema (runtime copy) | None |
| `openrtb_ext/bidders.go` | Modified | +2 lines (constant + slice entry) | Low |
| `exchange/adapter_builders.go` | Modified | +2 lines (import + map entry) | Low |

**5 new files, 2 files with ~2-line additions each.** This is the entire
upstream touch surface for a custom bidder.

---

## Upstream files you will touch

This is the **exhaustive** list of upstream files that Yodo1 extensions
may need to modify. Keep this list as short as possible. Every file here
is a potential merge conflict surface.

| File | Why | How often it changes upstream |
|---|---|---|
| `openrtb_ext/bidders.go` | Register custom bidder name constants | Every time upstream adds a bidder (~monthly) |
| `exchange/adapter_builders.go` | Wire custom bidder Builder functions | Every time upstream adds a bidder (~monthly) |
| `static/bidder-info/<name>.yaml` | New file per custom bidder | N/A (new file) |
| `static/bidder-params/<name>.json` | New file per custom bidder | N/A (new file) |

**Files we do NOT touch:**
- `main.go` — no changes needed; the adapter system auto-discovers registered bidders
- `config/config.go` — bidder config is generated from bidder-info YAML
- `router/router.go` — routes are generated from registered bidders
- `exchange/exchange.go` — auction logic is untouched
- `go.mod` / `go.sum` — only if we add external dependencies

---

## How to sync upstream changes

### Setup (one-time)

```sh
git remote add upstream https://github.com/prebid/prebid-server.git
```

### Bi-weekly sync

```sh
# Fetch latest upstream
git fetch upstream

# Merge upstream master into our branch
git merge upstream/master

# If there are conflicts (typically in bidders.go or adapter_builders.go):
#   - They are almost always single-line additions
#   - Keep BOTH their new bidder lines AND our custom bidder lines
#   - Alphabetical order
git push origin master
```

### What conflicts look like

The most common conflict is in `openrtb_ext/bidders.go` when upstream
adds a new bidder constant near where we added ours. The resolution is
always the same: **keep both lines, maintain alphabetical order.**

```
<<<<<<< HEAD
BidderYodo1              BidderName = "yodo1"
=======
BidderNewUpstreamBidder  BidderName = "newupstreambidder"
>>>>>>> upstream/master
```

Resolve to:

```go
BidderNewUpstreamBidder  BidderName = "newupstreambidder"
BidderYodo1              BidderName = "yodo1"
```

### Automation

This merge can be automated with a GitHub Action that:
1. Runs bi-weekly on a schedule
2. Attempts `git merge upstream/master`
3. If clean: auto-creates a PR
4. If conflict: opens an issue tagging the team

---

## Building the Docker image

Build from the **repository root** using our Dockerfile:

```sh
docker build \
  -f maspro/Dockerfile \
  --build-arg VERSION=$(git describe --tags --always --dirty 2>/dev/null || echo dev) \
  --build-arg COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo unknown) \
  --build-arg BUILD_DATE=$(date -u +%Y-%m-%dT%H:%M:%SZ) \
  -t maspro-pbs:local .
```

Run with minimal env vars:

```sh
docker run --rm -p 8000:8000 -p 6060:6060 \
  -e PBS_EXTERNAL_URL=http://localhost:8000 \
  -e PBS_STORED_REQUESTS_DATABASE_CONNECTION_HOST=host.docker.internal \
  -e PBS_STORED_REQUESTS_DATABASE_CONNECTION_DBNAME=prebid \
  -e PBS_STORED_REQUESTS_DATABASE_CONNECTION_USER=postgres \
  -e PBS_STORED_REQUESTS_DATABASE_CONNECTION_PASSWORD=postgres \
  -e PBS_CACHE_HOST=host.docker.internal:2424 \
  -e PBS_GDPR_HOST_VENDOR_ID=0 \
  maspro-pbs:local
```

### Image properties for devops

- **Base:** `debian:bookworm-slim` (required for cgo/libatomic1)
- **User:** `prebid` (UID 1001, GID 2001)
- **Ports:** `8000` (main HTTP), `6060` (admin/metrics)
- **Health probe:** `GET /status` on port 8000 → returns `ok`
- **Config:** `/app/pbs.yaml` — override any value with `PBS_*` env vars

### k8s probes (recommended)

```yaml
readinessProbe:
  httpGet:
    path: /status
    port: 8000
  initialDelaySeconds: 5
  periodSeconds: 5
  failureThreshold: 3
livenessProbe:
  httpGet:
    path: /status
    port: 8000
  initialDelaySeconds: 30
  periodSeconds: 15
  failureThreshold: 3
```

---

## Environment variables

Every value in `maspro/config/pbs.yaml` can be overridden by a `PBS_*`
env var. Derivation: prefix `PBS_`, uppercase, replace `.` with `_`.

### Required in production

| Variable | Example | Purpose |
|---|---|---|
| `PBS_EXTERNAL_URL` | `https://pbs.yodo1.com` | Public base URL |
| `PBS_STORED_REQUESTS_DATABASE_CONNECTION_HOST` | `postgres.internal` | Postgres host |
| `PBS_STORED_REQUESTS_DATABASE_CONNECTION_DBNAME` | `prebid` | Postgres database |
| `PBS_STORED_REQUESTS_DATABASE_CONNECTION_USER` | `pbs_rw` | Postgres user |
| `PBS_STORED_REQUESTS_DATABASE_CONNECTION_PASSWORD` | (secret) | Postgres password |
| `PBS_CACHE_HOST` | `prebid-cache.internal` | Prebid Cache host |
| `PBS_GDPR_HOST_VENDOR_ID` | `123` | IAB TCF GVL ID |

### Commonly tuned

| Variable | Default | Purpose |
|---|---|---|
| `PBS_HOST` | `0.0.0.0` | Bind address |
| `PBS_PORT` | `8000` | Main HTTP port |
| `PBS_ADMIN_PORT` | `6060` | Admin/metrics port |
| `PBS_CACHE_SCHEME` | `http` | Cache URL scheme |
| `PBS_GDPR_DEFAULT_VALUE` | `"0"` | GDPR default |
| `PBS_AUCTION_TIMEOUTS_MS_DEFAULT` | `1000` | Auction timeout |
| `PBS_AUCTION_TIMEOUTS_MS_MAX` | `5000` | Max auction timeout |
| `PBS_METRICS_PROMETHEUS_NAMESPACE` | `maspro` | Prometheus namespace |

### Bidder credentials

Each bidder: `PBS_ADAPTERS_<BIDDER>_ENDPOINT` (and other adapter-specific
keys). See `static/bidder-info/<bidder>.yaml` for each bidder's schema.

---

## Stored requests (Postgres)

Prebid Server reads stored-request templates from Postgres. Schema:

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

Migrations live in devops's Postgres tooling, not this repo. Rows are
managed via direct SQL, GitOps, or a future admin app.

---

## Operations and admin

**There is no admin UI.** Prebid Server is headless. See
[`MasPro/docs/prebid-server-fork-vs-wrapper-decision.md`](../../MasPro/docs/prebid-server-fork-vs-wrapper-decision.md)
for the full operational model.

Three surfaces exist:

1. **Traffic** — publishers point Prebid.js / Prebid Mobile at
   `POST /openrtb2/auction`
2. **Stored requests** — managed externally in Postgres
3. **Observability** — Prometheus scrapes `/metrics` on port 6060
