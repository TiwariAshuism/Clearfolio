# Infra Resilience Skill

## Purpose
Implement resilience, observability, and reliable local/production infra for **crypto-app** (Docker Compose, GoFr, Postgres, Redis, Redpanda).

## Local development standard
- **Docker Compose** from **repository root** — Dockerfiles expect `go.work` and sibling modules (`docker compose build` with `context: .`).
- Backing services: **Postgres**, **Redis**, **Redpanda** — use **health checks** and `depends_on` with healthy conditions where applicable.
- Persistent volumes for database data.
- Document env in **`.env.example`**; never commit real secrets.

## GoFr / runtime
- GoFr listens on **`HTTP_PORT`** (not generic `PORT` alone) — align Compose env with framework docs.
- Metrics: default GoFr metrics port **2121** when enabled.
- Prefer **one observability path**: HTTP/OTel + GoFr metrics; avoid duplicating identical Prometheus histograms at both HTTP and per-service-method layers unless you need business-level labels.

## Scope (apply as needed)
- Circuit breaker (e.g. gobreaker) for external HTTP dependencies
- Retry with backoff + jitter for idempotent outbound calls
- **Rate limiting** — e.g. per-IP limits on `/api/v1/auth/*` (see user-service middleware)
- Caching (Redis, cache-aside)
- Distributed locking (Redis) when required

## Rate limiting
- Middleware-based; return **429** with consistent JSON error shape.
- Consider `X-Forwarded-For` when behind a gateway.

## Observability
- **Structured logs**: JSON `slog` for cross-cutting side effects (e.g. failed event publish); correlate with request/trace IDs when available.
- **Metrics**: Prometheus-compatible endpoint when GoFr metrics server is on.
- **Tracing**: OpenTelemetry / GoFr integration where enabled.

## Constraints
- Do not stack the same metric in three layers without justification.
- Apply patterns only where failure modes are real.

## Example tasks
- Add retry to an outbound integration
- Tune Compose health checks and env vars for gateway + user-service
- Add resource limits to Compose services (CPU/memory) for local realism

## Quality checklist
- Does the stack fail gracefully (health vs ready)?
- Are retries bounded?
- Is duplicate instrumentation avoided?
- Are Docker builds documented (root context, `USER_SERVICE_URL` for gateway)?
