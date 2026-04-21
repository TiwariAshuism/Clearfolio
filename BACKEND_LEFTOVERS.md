# Backend leftovers (from `RULE 2.md` + `TAX_RULE.md`) — what’s implemented vs missing

This file audits the current backend implementation against your two rule docs
and lists **everything left to implement** (or adjust) in one place.

## What you already have (working now)

- **Microservices wired in `docker-compose.yaml`**: `user-service`, `ledger-service`,
  `pipeline-service`, `portfolio-service`, `price-service`, `tax-service`,
  `insights-service`, `notification-service`, plus `postgres`, `redis`, `redpanda`.
- **Tax computation core (spot BUY/SELL only)**:
  - FIFO matching engine in `services/tax-service/calculator/fifo.go`.
  - Persisted state tables and idempotent inbox/outbox (`shared/db/migrations/008_tax_service.sql`,
    `009_tax_service_hardening.sql`).
  - `tax-service` endpoints:
    - `POST /internal/tax/recompute` (full deterministic recompute from ledger)
    - `GET /api/v1/tax/summary/yearly`
    - `GET /api/v1/tax/summary/monthly`
    - `GET /api/v1/tax/what-if`
    - `GET /api/v1/tax/realized`
    - `GET /api/v1/tax/unmatched`
  - **MVP rule engine** in `services/tax-service/internal/rules/india_vda.go`:
    - 30% tax on **positive** realized profit only (loss ignored)
    - 1% TDS on sell proceeds
- **Ledger → Tax ingestion path**:
  - `ledger-service` emits events (topic `ledger.updated.v1`).
  - `tax-service` consumes and applies incremental FIFO (`services/tax-service/internal/consumer/ledger_updated_consumer.go`).

## Gaps / mismatches vs your rule docs (needs implementation)

### 1) Fee / gas / commission handling is not aligned to `TAX_RULE.md`

Your docs state (strictly) **only cost of acquisition is deductible** and
explicitly say fees/gas/commissions are **NOT deductible**.

Current behavior:
- FIFO profit is computed as:
  - `profit = proceeds - cost - fee` (fee reduces taxable profit)
  - BUY-side fee is added to cost basis (increases deductible “cost”)
  - This is implemented in:
    - `services/tax-service/calculator/fifo.go` (profit formula)
    - `services/tax-service/internal/consumer/ledger_updated_consumer.go`
      (BUY: `valuePaise += feePaise`)
    - `services/tax-service/internal/handler/tax_handler.go`
      (BUY: `valuePaise += feePaise`)

Leftover decision + work:
- **Decide the product rule** (pick one and apply consistently everywhere):
  - **Option A (match `TAX_RULE.md`)**: ignore fees for 115BBH gain computation
    (do not subtract sell fee; do not add buy fee to cost).
  - **Option B (more “accounting realistic”)**: treat direct acquisition costs
    as part of cost basis (buy fees) and treat sell fees as not deductible.
- Implement the chosen rule consistently in:
  - `calculator/fifo.go` (profit formula)
  - both ingestion paths (`consumer` incremental + handler recompute)
  - stored columns (`fee_paise`) should still be stored for reporting/audit even
    if excluded from taxable computation.

### 2) TDS (Section 194S / “new act” changes) is simplified

Your docs mention:
- Thresholds: ₹10k / ₹50k depending on category.
- Potential “new act / renumbered section” commentary and (in `TAX_RULE.md`)
  a claim that from April 2026 the threshold may be removed (every trade attracts TDS).

Current behavior:
- `services/tax-service/internal/rules/india_vda.go` computes:
  - **TDS = 1% of sell proceeds always** (no threshold logic, no buyer category logic)

Leftover implementation:
- Add a **configurable TDS policy** (by FY / effective date):
  - Support “thresholded TDS” vs “no-threshold TDS” modes.
  - Support buyer category (specified person vs others) *if you model buyer*.
- If your system is “tax calculator for a trader” (not an exchange):
  - Decide whether you’re **estimating** TDS (what should have been deducted)
    or **reconciling** TDS actually deducted (from Form 26AS/AIS imports).
  - Add data model + import for “TDS actually deducted” per sell.

### 3) Missing taxable event coverage beyond simple spot BUY/SELL

Your rule docs include (or imply) support for:
- **Crypto-to-crypto swap** (taxable as transfer)
- **Spending crypto** (taxable as transfer)
- **Gifts** (sender deemed transfer; recipient taxed u/s 56 if applicable)
- **Airdrops / staking / mining rewards** (receipt taxed at slab; later sale taxed under 115BBH)
- **NFT sales** (same VDA transfer tax)
- DeFi edge cases (LP tokens, bridging, etc.) — your `RULE 2.md` discusses these as
  “should handle,” even if MVP can defer.

Current backend “event vocabulary”:
- `pipeline-service` normalized transaction types are limited to:
  `BUY | SELL | DEPOSIT | WITHDRAWAL | TRANSFER`
  (`services/pipeline-service/internal/model/transaction.go`)
- `tax-service` effectively uses only BUY and SELL; fee entries are mostly ignored
  in incremental mode.

Leftover implementation:
- Expand your canonical event model beyond spot trades:
  - Add types like: `SWAP`, `SPEND`, `GIFT_SENT`, `GIFT_RECEIVED`,
    `AIRDROP`, `STAKE_REWARD`, `MINING_REWARD`, `NFT_BUY`, `NFT_SELL`, etc.
- Decide how each maps to ledger entries:
  - Some are **inventory-affecting** (create lots / consume lots).
  - Some are **income events** (receipt taxed at slab) and need a separate table.
- Add storage + APIs for “income events” (non-115BBH) so reports can show:
  - VDA transfer gains (30% bucket)
  - Other income from rewards/airdrops (slab-rate bucket)

### 4) Schedule VDA / ITR export is not implemented

Your docs explicitly require:
- transaction-level reporting fields (acquisition date, transfer date, cost,
  proceeds, gain/loss) aligned to **Schedule VDA**.

Current behavior:
- You store realized matches (sell↔buy) and can list them (`/tax/realized`), but:
  - no “Schedule VDA export” endpoint
  - no CSV/Excel utility output format generation
  - no aggregation per asset “scrip-wise” output

Leftover implementation:
- Add an endpoint like:
  - `GET /api/v1/tax/reports/schedule-vda?fy=2025` returning CSV or JSON suitable
    for your UI/export.
- Define a stable schema:
  - `date_of_acquisition`, `date_of_transfer`, `asset`, `qty`, `proceeds_inr`,
    `cost_inr`, `gain_inr`, `tds_inr`, `exchange/source`, `sell_tx_id`, `buy_tx_id`.
- Include loss rows as “reported but not offset” if you want to mirror your docs.

### 5) Year basis / FY vs AY / reporting period alignment

Current tax APIs use:
- `EXTRACT(YEAR FROM sell_occurred_at) = $year` (calendar year)
- response includes `"sell_year_basis": true`

Your docs mix:
- Financial year (Apr–Mar) and assessment year semantics, plus some “calendar year”
  disclosures in one place.

Leftover implementation:
- Standardize to **Financial Year** for Indian reporting:
  - Implement FY boundaries (Apr 1 to Mar 31) across summary/report endpoints.
  - Keep calendar-year queries optional, but make FY the default.

### 6) Transfers / deposits / withdrawals are not tax-meaningful yet

Your pipeline and ledger already model `TRANSFER`, `DEPOSIT`, `WITHDRAWAL`,
but tax currently:
- ignores them in recompute (only reads `ledger_entries` of type INFLOW/OUTFLOW
  for non-INR assets)
- incremental consumer ignores standalone `FEE`

Leftover implementation:
- Implement **non-taxable internal transfer handling** so they don’t create
  false sells/buys but still reconcile holdings across wallets/exchanges.
- Track “source of lots” (exchange/wallet/account) if you want accurate matching
  when users move assets between places.

### 7) Precision/typing issues in pipeline normalization (float64)

`pipeline-service/internal/model/transaction.go` uses `float64` for:
- `Amount`, `Price`, `ValueInINR`, `Fee`, `FeeValueInINR`

Leftover implementation:
- Replace float usage in the canonical pipeline payload with:
  - **decimal string** (preferred) or
  - integer “minor units” (paise) + rational quantity strings
- This avoids rounding drift and makes FIFO deterministic across services.

### 8) Compliance/recordkeeping features mentioned in `RULE 2.md` are not modeled

Your `RULE 2.md` discusses:
- audit trails, retention, KYC/AML, exchange reporting (285BAA), etc.

Current state:
- You have idempotent ingestion tables (good), but you don’t yet persist
  “compliance-centric” fields such as counterparty, PAN, exchange trade id,
  chain id, tx hash, etc., in tax outputs.

Leftover implementation:
- Extend ledger/pipeline schemas to carry:
  - `counterparty`, `txn_hash`, `chain_id`, `exchange`, `order_id/trade_id`,
    `wallet_address`, etc.
- Add “immutable raw record” storage for imports (CSV/API) for audit replay.

## Concrete implementation checklist (recommended order)

1. **Lock down fee policy** (match your rule docs) and update FIFO/profit math.
2. **Standardize money/qty types** across pipeline → ledger → tax (no float64).
3. **Add FY-based reporting** endpoints and keep calendar-year as optional.
4. **Implement Schedule VDA export** (CSV/JSON) using `realized_gains`.
5. **Implement event taxonomy beyond BUY/SELL** (start with SWAP + SPEND).
6. **Add “income events” tables + APIs** for airdrop/staking/mining receipts.
7. **Implement configurable TDS logic** (threshold/no-threshold + reconcile actual TDS).
8. **Add transfer/deposit/withdrawal reconciliation** (non-taxable movement).
9. **Add richer audit fields** to ledger/tax outputs for traceability.

