# Prebid Server: Fork vs Thin Wrapper — Decision Brief

**Date:** 2026-04-10
**Project:** MasPro
**Status:** Awaiting decision

---

## Context

We are deploying the official open-source [Prebid Server (Go)](https://github.com/prebid/prebid-server)
for server-side header bidding. The core decision is **how** we consume
the upstream project:

- **Option A — Thin wrapper (current):** Our repo (`MasPro`) imports
  upstream as a Go module dependency. We own config, Dockerfile, and
  deployment. Upstream code is untouched.
- **Option B — Full fork:** We copy the entire upstream repo into our
  own GitHub repository and maintain it independently, merging upstream
  changes periodically.

---

## Upstream Activity (as of 2026-04)

| Metric | Value |
|---|---|
| Commits per month | 10+ |
| Open issues | 200+ |
| Active areas | new bidder adapters, bug fixes, privacy/GDPR, auction logic |
| Latest release | v4.0.0 (March 2026) |
| License | Apache 2.0 (fork-friendly) |

The project is **actively evolving**, not stabilizing. New adapters and
bug fixes land regularly.

---

## The Merge Burden of a Fork

If we fork, we must periodically merge upstream changes into our copy.
The difficulty depends on **what we modify**:

| What we change in the fork | Merge difficulty | Fork needed? |
|---|---|---|
| Config files (pbs.yaml, env wiring) | None — config is ours | No — wrapper handles this |
| Custom bidder adapters (new files we add) | Near-zero — additive, no conflict | No — upstream's adapter interface supports this |
| Core auction logic (exchange, bid selection, floors) | **High** — upstream changes the same code monthly | Yes, but painful |
| Privacy/GDPR enforcement patches | **High** — actively developed upstream | Yes, but very painful |
| Custom middleware / routing | Medium | Maybe |
| Custom analytics / logging | Low — analytics is pluggable | No |

**Estimated ongoing cost of a fork:** 1–2 engineer-days per month for
upstream sync, conflict resolution, and regression testing — assuming
our changes are modest. More if we touch core files.

---

## Recommendation: Stay with the Thin Wrapper

The thin wrapper we already built covers the majority of real-world
deployment needs without the ongoing maintenance burden of a fork:

**What the wrapper already supports (no fork needed):**

- Pin any upstream version and upgrade on our schedule
- Ship our own config, Dockerfile, env-var wiring, deployment scaffolding
- Add custom bidder adapters (upstream is designed for this)
- Add custom analytics adapters
- Add custom middleware wrapping the HTTP router
- Get every upstream bug fix and new adapter for free via version bump

**The only reasons a fork would be justified:**

- We need to **patch core auction logic** (how bids are selected, floor
  enforcement, timeout behavior)
- We need to **change privacy/GDPR enforcement** in ways upstream doesn't
  support via configuration
- We need to **modify an existing built-in bidder adapter** rather than
  adding our own alongside it
- Regulatory/compliance requires auditing and locking every line of
  source code

**If none of those apply today, a fork is unnecessary cost.** Forking is
easy — un-forking is the hard part. If a concrete need arises later, we
can fork at that point.

---

## Risk Summary

| | Thin Wrapper (recommended) | Full Fork |
|---|---|---|
| Setup effort | Done (already built) | 1–2 days |
| Monthly maintenance | Near-zero (version bump) | 1–2 engineer-days |
| Custom bidder adapters | Supported | Supported |
| Custom config / Dockerfile | Supported | Supported |
| Patch core auction logic | Not possible | Possible |
| Upstream bug fixes | Free (version bump) | Manual merge |
| Upstream new adapters | Free (version bump) | Manual merge |
| Merge conflict risk | None | High (core files change monthly) |
| Risk of falling behind upstream | Low | High |

---

## How to Ask Your Technical Contact About This

If you need to discuss this with someone more familiar with Prebid Server
(a friend, consultant, or the Prebid community), here is the question
framed technically:

> **The question to ask:**
>
> "We're deploying Prebid Server (Go) v4 for server-side header bidding.
> Right now we have a **thin Go wrapper** that imports
> `github.com/prebid/prebid-server/v4` as a module dependency — we own
> the config (pbs.yaml), Dockerfile, and deployment, but upstream code
> is untouched.
>
> Our alternative is to **fork the repo** and maintain our own copy.
>
> **What we need to understand is:**
>
> 1. For our use case (deploying PBS with our own bidder configs, stored
>    requests in Postgres, Prebid Cache, and Prometheus monitoring), is
>    there any real-world scenario where the thin-wrapper approach breaks
>    down and a fork becomes necessary?
>
> 2. If we later need to add a **custom bidder adapter** (proprietary
>    demand source), can we do that cleanly from a wrapper, or does the
>    adapter registration mechanism require us to be inside the upstream
>    source tree?
>
> 3. Are there known pain points with maintaining a Prebid Server fork
>    long-term — e.g., breaking changes between minor versions, config
>    schema changes, or adapter interface changes that make merging
>    difficult?
>
> 4. What do other companies running PBS in production typically do —
>    fork, or deploy the upstream image/binary with custom config?"

This framing gives your contact enough context to give a concrete
recommendation without needing to explain your whole infrastructure.

---

## Next Steps

- [ ] Share this document with manager for review
- [ ] If needed, ask the technical question above to a Prebid-experienced contact
- [ ] **If decision = stay with wrapper:** we are done — devops proceeds with k8s + CI/CD on current MasPro repo
- [ ] **If decision = fork:** create GitHub fork at `Yodo1Games/prebid-server`, and we restructure from there
