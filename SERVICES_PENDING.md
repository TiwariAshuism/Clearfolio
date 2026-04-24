# Services — Pending Work (Prioritized)

This file tracks **what’s still pending across all services** in this repo, ordered by **priority**.

## P0 — Must ship (correctness / reliability)

- [x] **Price Service**: expand CoinGecko asset coverage (replace hard-coded map with configurable mapping + tests).
- [x] **Price Service**: implement request-level rate limiting (public endpoints) and provider backoff on 429/5xx.
- [x] **Price Service**: add unit tests for fallback chain (Binance → CoinGecko → cache) and glitch filter (>20%/1s).
- [x] **Price Service**: add batch-prefetch in providers (reduce N calls for `/prices` and scheduler loops).
- [x] **Price Service**: make `/metrics` use a dedicated registry per service (avoid global collector collisions in tests).

- [x] **All Services**: ensure Dockerfiles stay in sync with `go.work` modules (workspace module-copy list).
- [x] **All Services**: confirm consistent health endpoints + port conventions (compose/README alignment).

## P1 — Important (performance / operability)

- [ ] **Price Service**: add Redis pipelining/MGET for batch cache reads.
- [ ] **Price Service**: add structured logging fields everywhere (`asset`, `provider`, `cache_hit`, `latency_ms`).
- [ ] **Price Service**: add config to tune scheduler sets (top vs other) without redeploy (env + reload, or admin endpoint).
- [ ] **Price Service**: optionally produce `price.updated` events for downstream auto-refresh (portfolio/insights).

- [ ] **Pipeline/Tax/Ledger**: add cross-service integration tests (compose-based) for end-to-end ingest → ledger update → tax calc.
- [x] **Tax Service**: add recompute vs incremental golden parity tests for fee/TDS policies (ordering, FY boundary, unmatched sells).

## P2 — Nice to have (product extensions)

- [ ] **Price Service**: historical prices API (timeseries) for charts and auditability.
- [ ] **Price Service**: websocket streaming price feed (server push).
- [ ] **Price Service**: multi-exchange aggregation (median/weighted) + outlier detection.

