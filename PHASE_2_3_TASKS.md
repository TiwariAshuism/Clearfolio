# Phase 2 and Phase 3 Implementation Tasks

This file tracks the current status of the roadmap work for:

- **Phase 2**: backend correctness and trust
- **Phase 3**: Books as a real product layer derived from ledger

Use this as the status board.
Use `MVP_PENDING_TASKS.md` as the detailed remaining-work execution file.

## Current Snapshot

### Already Implemented

- [x] Tax reporting defaults to **Financial Year** with optional basis selection.
- [x] Tax assumptions are documented in `TAX_ASSUMPTIONS.md`.
- [x] Schedule VDA JSON endpoint exists in tax-service.
- [x] Schedule VDA CSV export exists in tax-service.
- [x] Tax-service supports configurable TDS mode and buyer category config.
- [x] Income events endpoint exists for `AIRDROP`, `STAKE_REWARD`, and `MINING_REWARD`.
- [x] Reward income events are rebuilt during recompute and also create inventory lots.
- [x] Pipeline normalized payloads use decimal strings and INR paise instead of float-based canonical fields.
- [x] Books MVP exists inside ledger-service as a ledger-derived read layer.
- [x] Books summary endpoint exists.
- [x] Books entries drilldown endpoint exists.
- [x] Books supports day/week/month period buckets.
- [x] Books exposes first-class `income` and `transfer` categories.
- [x] Books exposes a realized summary block for buy spend, sell proceeds, reward income, fee spend, and net realized cash.
- [x] Books is exposed through the API gateway.
- [x] Books API contract docs exist in `BOOKS_API_CONTRACT.md`.

### Still Pending

- [x] Fee/TDS policy parity now has explicit recompute vs incremental golden tests (fee-by-group, ordering, FY boundary, unmatched proceeds).
- [x] Schedule VDA has fixture-based contract coverage and a final audit-field pass.
- [ ] Cross-service end-to-end integration tests are still missing.
- [ ] Tax event coverage is still incomplete for `SWAP`, `SPEND`, and gifts.
- [ ] Transfer/deposit/withdrawal behavior still needs deeper reconciliation and fixtures.
- [ ] Books realized income/profit semantics still need final product polish.
- [ ] Books transfer clarity is still incomplete.
- [ ] MVP still lacks a clean frontend / unified product surface beyond service APIs.

## Phase 2 — Backend Correctness and Trust

### Objective

Make tax, ledger, and pipeline behavior correct enough that users can trust portfolio and tax outputs for real usage.

### Exit Criteria

- Tax math follows one documented product policy consistently.
- Reporting uses Indian financial-year semantics by default.
- Schedule VDA style export is available for product and filing workflows.
- Pipeline -> ledger -> tax works through automated end-to-end tests.
- Core quantity/money fields do not depend on lossy float-based canonical contracts.
- Non-BUY/SELL taxable events have MVP coverage.

### P0 Tasks

- [~] **Lock the fee policy for VDA gains**
  - Status:
    the current product rule is documented in `TAX_ASSUMPTIONS.md`, and FIFO profit math excludes fees in matching.
  - Remaining:
    - [x] verify recompute and incremental paths both match the documented rule
    - [x] add explicit tests that describe the chosen rule (see `services/tax-service/internal/parity/recompute_incremental_parity_integration_test.go`)

- [x] **Standardize tax reporting to Financial Year**
  - Implemented in tax-service summary/report handlers.
  - Remaining polish:
    - tighten API naming around `year` vs `fy`
    - [x] add more explicit FY boundary tests (recompute vs incremental parity coverage)

- [~] **Implement Schedule VDA export**
  - Current:
    JSON and CSV endpoints exist at tax-service with richer metadata fields.
  - Completed:
    - fixture-based DB-backed contract coverage added for audit fields (order_id, trade_id, transaction_type)
    - pipeline → ledger ingest now persists order/trade ids into `ledger_entries.metadata` when present
    - handler output behavior remains covered for CSV mode and JSON envelope

- [ ] **Add cross-service integration tests**
  - Current:
    repo-root harness scaffolding has started with `scripts/test-e2e.ps1`, `make test-e2e`, and health endpoints in pipeline/ledger services.
  - Remaining:
    - pipeline ingest -> ledger update -> tax output
    - duplicate/idempotency case
    - reward-income case
    - transfer/non-taxable case
    - Books summary assertions from resulting ledger data
    - make repeatable from repo root

### P1 Tasks

- [x] **Remove precision risk from pipeline transaction model**
  - Implemented:
    - parser and normalizer now preserve decimal strings
    - canonical payload remains decimal-string + paise based
    - deterministic hashing now uses canonical decimal normalization
  - Remaining polish:
    - audit any lingering non-canonical float usage in config/rate conversion helpers

- [x] **Implement configurable TDS policy**
  - Implemented:
    - thresholded vs no-threshold mode
    - buyer category config
  - Remaining:
    - decide whether MVP estimates TDS only or also reconciles actual deducted TDS
    - add import/storage for actual TDS only if required for MVP

- [~] **Expand taxable event taxonomy**
  - Implemented:
    - `AIRDROP`
    - `STAKE_REWARD`
    - `MINING_REWARD`
    - `SPEND` ingest shape exists
    - `SWAP` ingest shape exists
  - Remaining:
    - finish end-to-end tax treatment for `SWAP`
    - finish end-to-end tax treatment for `SPEND`
    - add gifts
    - decide whether NFTs are in MVP or deferred

- [~] **Improve transfer/deposit/withdrawal treatment**
  - Implemented:
    - basic non-taxable handling exists
    - transfer/source concepts exist in ledger and tax
  - Remaining:
    - stronger reconciliation behavior
    - fixtures for wallet-to-wallet / exchange-to-wallet flows
    - Books-friendly handling so transfers do not distort summaries

### P2 Tasks

- [~] **Add richer tax/audit fields to exports and storage**
  - Implemented:
    - Schedule VDA export now includes richer source/counterparty/group metadata
    - ledger metadata preserves original transaction type for recompute recovery
  - Remaining:
    - source/exchange labels in more tax-facing outputs
    - order/trade ids in reports wherever they already exist upstream
    - chain/wallet hashes only if needed for MVP

- [x] **Document tax assumptions**
  - Implemented in `TAX_ASSUMPTIONS.md`.
  - Remaining polish:
    - keep the doc aligned as event coverage expands
    - call out any deferred edge cases more explicitly if MVP scope changes

## Phase 3 — Books Product Layer

### Objective

Build a lightweight financial accounting layer derived strictly from ledger so users can understand money movement, expenses, cash flow, and income without turning the app into full accounting software.

### Exit Criteria

- Books data is derived from ledger only.
- Users can view categorized financial flows, not just trades.
- Fees, cash movement, and realized income/profit are exposed through simple APIs.
- Books language remains product-friendly and avoids CA-style complexity.

### Product Rules

- Books must never become a separate source of truth.
- Ledger remains the source of truth.
- Books is a derived read model plus product-friendly APIs.
- Focus on clarity:
  - cash in/out
  - fees spent
  - realized income/profit
  - asset movement

### P0 Tasks

- [x] **Define the Books domain model**
  - Current MVP approach:
    Books lives inside ledger-service as a ledger-derived API layer.
  - Current categories:
    - asset
    - cash
    - expense
    - income
    - transfer
  - Remaining:
    - document mapping rules explicitly

- [x] **Build Books derivation pipeline from ledger**
  - Current:
    on-demand ledger-derived summaries and drilldowns exist.
  - Remaining:
    - decide whether MVP needs materialized summaries or if on-demand derivation is enough

- [~] **Implement core Books summaries**
  - Implemented:
    - summary endpoint
    - inflow/outflow/net totals
    - fee visibility through expense category
    - period buckets
    - realized summary block
    - `income` and `transfer` category output
  - Remaining:
    - cleaner asset movement summary
    - transfer-aware summaries

- [x] **Add period-based summaries**
  - Implemented:
    - daily
    - weekly
    - monthly buckets in Books summary

### P1 Tasks

- [x] **Add category-level drilldown APIs**
  - Implemented:
    drilldown endpoint with metadata fields and category filtering.
  - Remaining:
    - asset/source/date filter expansion if needed by UI

- [~] **Model fee and cash-flow narratives for insights**
  - Implemented:
    Books outputs now expose enough structure for fee and cash-flow insights.
  - Remaining:
    - explicit insights-service integration
    - narrative-ready summary endpoints if needed

- [~] **Handle transfer clarity in Books**
  - Implemented:
    - transfer category exists in Books output
    - transfer/source metadata is available for downstream interpretation
  - Remaining:
    - separate internal movement from user-visible expense/income in all summary views
    - avoid overstating flow metrics on wallet reshuffles
    - add fixtures that prove expected transfer behavior

### P2 Tasks

- [x] **Add a Books API contract doc**
  - Implemented in `BOOKS_API_CONTRACT.md`.
  - Remaining polish:
    - keep examples aligned with any response-shape changes
    - add UI usage notes as dashboard contracts stabilize

- [~] **Prepare Books for UI consumption**
  - Implemented:
    - API gateway exposure
    - summary-first responses
    - richer categories and realized summary output
  - Remaining:
    - lock stable dashboard-focused response contracts
    - add any missing summary cards needed by frontend

## Suggested Implementation Order From Here

1. Finish cross-service integration tests
2. Tighten transfer/deposit/withdrawal reconciliation and fixtures
3. Complete `SWAP` / `SPEND` / gifts tax treatment
4. Finish Schedule VDA contract fixtures and audit-field polish
5. Finalize Books transfer clarity and dashboard-facing summary semantics
6. Keep tax/books docs aligned with the final API behavior

## Definition of Done

A Phase 2/3 slice is done only when:

- code is implemented
- tests cover expected behavior
- API contracts are documented
- assumptions are explicit
- recompute/replay behavior is safe
- outputs are understandable to product and frontend teams
