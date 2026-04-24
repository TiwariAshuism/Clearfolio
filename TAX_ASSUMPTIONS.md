# Tax Assumptions

This document locks the current MVP tax behavior for the repo.

It should be updated whenever the product rule changes.

## Scope

The current tax implementation is focused on Indian VDA tax support for the MVP.

Supported today:

- BUY / SELL spot-style inventory matching
- `SPEND` (taxable disposal; treated like SELL for FIFO)
- `SWAP` (taxable disposal on OUTFLOW leg + replacement lot on INFLOW leg)
- Financial-year based summaries
- Schedule VDA style reporting
- reward-type income events:
  - `AIRDROP`
  - `STAKE_REWARD`
  - `MINING_REWARD`

Supported with limited / non-final policy:

- gifts (non-taxable holdings continuity only; gift-specific recipient-side income policy is deferred)
- transfer-aware holdings movement (non-taxable holdings continuity; tax semantics depend on upstream classification)

Explicitly deferred (not MVP):

- NFT-specific handling
- DeFi edge cases like LP positions or bridging semantics

## Locked Product Rules

### 1. Financial Year Basis

Default reporting basis is **Indian Financial Year**:

- FY 2025 means `2025-04-01` through `2026-03-31`

Calendar-year access may still exist as an optional compatibility mode, but FY is the default product behavior.

### 2. Fee Policy

For the current MVP, **fees are applied to 115BBH gain computation** using the
industry-standard interpretation of “cost of acquisition”.

That means:

- **buy-side fees** are **included in cost basis** (added to acquisition cost)
- **sell-side fees** are **deducted from sale proceeds**
- fees are still stored separately for:
  - audit
  - reporting
  - Books / expense visibility

Note: Fee treatment is based on common industry practice around interpreting
“cost of acquisition” under Section 115BBH. Users should consult a qualified
tax professional for filing advice.

### 3. TDS Policy

The service currently supports configurable TDS estimation modes:

- `thresholded`
- `no_threshold`

It also supports buyer category:

- `specified`
- `other`

Current MVP interpretation:

- TDS is **estimated by policy** during gain computation
- the system also supports **importing actual deducted TDS** per sell entry id
  and surfaces reconciliation fields in Schedule VDA exports:
  - `actual_tds_inr_paise`
  - `tds_delta_inr_paise`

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
  - fees reduce proceeds / increase cost basis (same fee policy as BUY/SELL)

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

- whether ledger-updated incremental payloads should include `entry_type` for full `SWAP` / gift replay fidelity
