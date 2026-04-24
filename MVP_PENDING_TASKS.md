# MVP Pending Tasks

This file is the detailed execution backlog for reaching the MVP from the current repo state.

It is intentionally narrower than `PHASE_2_3_TASKS.md`.
Everything here should either unblock shipping, improve trust, or make the product usable end-to-end.

## MVP Goal

Ship a trustworthy backend-driven MVP where a user can:

- ingest transactions
- build a ledger
- see portfolio and Books summaries
- compute Indian crypto tax with reasonable trust
- inspect drilldowns and export filing-oriented data

## What Already Exists

- User, pipeline, ledger, tax, portfolio, price, insights, and notification services
- Financial-year tax summaries
- Schedule VDA JSON endpoint
- Income event handling for reward-type inflows
- Books summary and drilldown endpoints
- API gateway exposure for Books and ledger
- Decimal-string based pipeline normalization

## P0 — Must Finish For MVP

### 1. Lock Tax Product Policy

- [x] Write `TAX_ASSUMPTIONS.md`
- [ ] Confirm and document fee treatment under 115BBH
- [ ] Confirm whether MVP TDS is:
  - estimated only
  - or reconciled from imported actual deductions
- [ ] Document supported event types vs deferred event types

Implementation coverage:
- [x] Add recompute vs incremental parity tests for fee/TDS policies (fee-by-group, ordering, FY boundary, unmatched proceeds).

Definition of done:
- product and code behavior match
- docs point to actual implemented endpoints/behavior

### 2. Add Cross-Service Integration Tests

- [ ] Add one end-to-end happy path:
  - pipeline ingest
  - ledger entries created
  - tax output created
- [ ] Add one duplicate/idempotency path
- [ ] Add one reward-income path:
  - income event stored
  - inventory lot created
- [ ] Add one transfer/non-taxable path
- [ ] Add one Books summary assertion from resulting ledger data

Definition of done:
- one repeatable test command from repo root
- failures tell us exactly which service boundary broke

### 3. Finish Schedule VDA For Real Export Use

- [x] Add CSV output mode
- [ ] Include richer fields where available:
  - source / exchange
  - sell tx id
  - buy tx id
  - quantity
  - proceeds
  - cost
  - gain
  - TDS
- [x] Add fixture-based tests for output shape

Definition of done:
- frontend or operations can use the output directly for export/download

### 4. Complete Books MVP Summaries

- [ ] Add realized income / profit summary in Books
- [ ] Add transfer-aware logic so internal transfers do not inflate expense/income
- [ ] Add stable dashboard-oriented summary response shape
- [ ] Add filter support if needed for:
  - category
  - asset
  - source
  - date range

Definition of done:
- Books can support dashboard cards without more backend redesign

### 5. Complete Event Coverage Needed For MVP

- [ ] Finish `SPEND` tax treatment end-to-end
- [ ] Finish `SWAP` tax treatment end-to-end
- [ ] Decide whether gifts are:
  - MVP
  - or explicitly deferred
- [ ] Decide whether NFTs are:
  - MVP
  - or explicitly deferred

Definition of done:
- no “half-supported” user-facing event types remain undocumented

## P1 — Strongly Recommended Before MVP Ship

### 6. Books Contract and Product Docs

- [ ] Write `BOOKS_API_CONTRACT.md`
- [ ] Document Books category mapping from ledger
- [ ] Add example requests/responses
- [ ] Clarify what Books means in product language

### 7. Improve Tax and Audit Traceability

- [ ] Surface source/exchange fields in more tax outputs
- [ ] Surface order/trade ids where already available
- [ ] Reuse raw-record storage for audit/replay visibility

### 8. Tighten Transfer Handling

- [ ] Add better wallet/exchange movement fixtures
- [ ] Preserve lot source in transfer flows consistently
- [ ] Ensure Books and tax do not treat internal movement as user profit/loss

## P2 — Nice To Have If Time Allows

### 9. Gateway/Product Surface Polish

- [ ] Proxy more core product endpoints through API gateway
- [ ] Add lightweight endpoint grouping or docs for frontend use

### 10. Insights Readiness

- [ ] Expose Books summary fields that insights-service can consume directly
- [ ] Add one or two concrete derived signals:
  - fee spend increased
  - cash outflow increased

## Recommended Build Order

1. Tax assumptions doc
2. Cross-service integration tests
3. Schedule VDA CSV and richer export fields
4. Books realized income/profit + transfer clarity
5. `SPEND` / `SWAP` completion
6. Books API contract doc
7. Audit traceability polish

## Suggested File Targets

### Tax

- `services/tax-service/internal/handler/tax_handler.go`
- `services/tax-service/internal/repository/postgres_tax_repository.go`
- `services/tax-service/internal/consumer/*`

### Books / Ledger

- `services/ledger-service/internal/handler/ledger_handler.go`
- `services/ledger-service/internal/repository/postgres_ledger_repository.go`

### Pipeline / Integration

- `services/pipeline-service/internal/*`
- repo-root test harness / compose-backed integration setup

### Gateway / Product Surface

- `api-gateway/internal/app/app.go`

## MVP Ship Checklist

- [ ] Ingest path works
- [ ] Ledger truth path works
- [ ] Portfolio service is usable
- [ ] Tax output is trustworthy for supported event types
- [ ] Books summaries are usable for dashboard cards
- [ ] Export path exists for Schedule VDA
- [ ] Gateway exposes the main product APIs
- [ ] Documentation explains supported vs unsupported behavior
