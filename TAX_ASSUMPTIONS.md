# Tax Assumptions

This document locks the current MVP tax behavior for the repo.

It should be updated whenever the product rule changes.

## Scope

The current tax implementation is focused on Indian VDA tax support for the MVP.

Supported today:

- BUY / SELL spot-style inventory matching
- Financial-year based summaries
- Schedule VDA style reporting
- reward-type income events:
  - `AIRDROP`
  - `STAKE_REWARD`
  - `MINING_REWARD`

Partially supported / in-progress:

- `SPEND`
- `SWAP`
- gifts
- transfer-aware holdings movement

Not yet fully supported:

- gifts
- NFT-specific handling
- DeFi edge cases like LP positions or bridging semantics

## Locked Product Rules

### 1. Financial Year Basis

Default reporting basis is **Indian Financial Year**:

- FY 2025 means `2025-04-01` through `2026-03-31`

Calendar-year access may still exist as an optional compatibility mode, but FY is the default product behavior.

### 2. Fee Policy

For the current MVP, **fees are not deducted from taxable gains under 115BBH**.

That means:

- sell-side fee does **not** reduce taxable gain
- buy-side fee does **not** increase deductible acquisition cost for tax computation
- fees are still stored for:
  - audit
  - reporting
  - Books / expense visibility

This rule is intentionally strict so the tax engine matches the current product interpretation of your rule docs.

### 3. TDS Policy

The service currently supports configurable TDS estimation modes:

- `thresholded`
- `no_threshold`

It also supports buyer category:

- `specified`
- `other`

Current MVP interpretation:

- TDS is **estimated**, not reconciled against actual deducted TDS imports
- actual TDS import / AIS / 26AS reconciliation is not yet implemented

### 4. Reward-Type Income Events

These are treated in two ways:

- they are stored as **income events** at receipt-time FMV
- they also create inventory lots so later sale basis can be tracked

Supported reward types:

- `AIRDROP`
- `STAKE_REWARD`
- `MINING_REWARD`

### 5. Disposal and Gift Event Semantics

The current MVP tax-service behavior treats additional ledger transaction types as follows:

- `SPEND`
  - treated as a taxable disposal
  - FIFO cost basis is matched the same way as a sell
  - fees remain visible for audit/reporting but do not reduce 115BBH gain

- `SWAP`
  - recompute supports swap disposal/acquisition when ledger metadata preserves `transaction_type = SWAP`
  - the `OUTFLOW` leg is treated as the taxable disposal leg
  - the `INFLOW` leg becomes the replacement inventory lot at its recorded INR value
  - incremental handling still requires direction (`entry_type`) from upstream payloads

- `GIFT`
  - outgoing gift movement is treated as a non-taxable disposal for MVP holdings continuity
  - incoming gift movement is treated as a non-taxable inventory lot using the recorded INR value
  - gift-specific recipient-side income/tax policy is not yet implemented

### 6. Books vs Tax

Books is not the tax engine.

- Ledger is the source of truth
- Books is a user-facing financial clarity layer
- tax profit and tax liability are produced by tax-service
- Books may expose realized cash summaries, fee spend, and income-style views, but those should not be treated as authoritative tax output

## Current API Intent

- Use tax-service for:
  - tax summaries
  - Schedule VDA export
  - income event reporting
  - what-if tax calculations

- Use ledger-service / Books APIs for:
  - cash flow visibility
  - fee visibility
  - transfer-aware money movement summaries
  - drilldowns for product UX

## Deferred Decisions

The following still need explicit product decisions before being treated as complete:

- whether NFTs are in MVP
- whether actual TDS reconciliation is in MVP
- whether ledger-updated incremental payloads should include `entry_type` for full `SWAP` / gift replay fidelity
