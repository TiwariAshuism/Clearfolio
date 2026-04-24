## Pending Tasks (Single Source of Truth)

This file consolidates all “pending work” from:
- `BACKEND_LEFTOVERS.md`
- `MVP_PENDING_TASKS.md`
- `PHASE_2_3_TASKS.md`
- `SERVICES_PENDING.md`

If you add/close tasks, do it here going forward.

---

## P0 — Must ship (correctness / reliability)

### **Tax product policy + docs**
- [x] **Resolve fee policy mismatch and lock it**:
  - Locked policy (MVP, 115BBH gain computation):
    - **BUY fees** are **included** in cost basis (added to acquisition cost)
    - **SELL fees** are **deducted** in profit computation (proceeds - cost - sell_fee)
  - Code + tests aligned (`ledgerTradeToEntry` + FIFO engine fee handling)
- [x] Confirm whether MVP TDS is:
  - estimated only
  - or reconciled from imported actual deductions
  - **Status**: reconciled via actual TDS import + Schedule VDA reconciliation columns (covered in E2E)
- [x] Document supported event types vs deferred event types:
  - Supported for MVP (end-to-end):
    - `BUY`, `SELL`
    - `SPEND` (taxable disposal)
    - `SWAP` (taxable disposal on OUTFLOW leg + replacement lot on INFLOW leg)
    - reward-type income events: `AIRDROP`, `STAKE_REWARD`, `MINING_REWARD`
    - internal transfers / non-taxable movement (holdings continuity; non-115BBH)
  - Supported in a limited/non-final policy sense:
    - gifts: treated as **non-taxable** holdings movement; gift-specific recipient-side income policy is deferred
  - Explicitly deferred:
    - NFTs (NFT-specific inventory + tax semantics)
    - DeFi positions (LP, lending, bridging semantics)

### **Cross-service integration tests (compose-based)**
- [x] Add one end-to-end happy path:
  - pipeline ingest
  - ledger entries created
  - tax output created
- [x] Add one duplicate/idempotency path
- [x] Add one reward-income path:
  - income event stored
  - inventory lot created
- [x] Add one transfer/non-taxable path
- [x] Add one Books summary assertion from resulting ledger data

### **Schedule VDA export hardening**
- [x] Include richer fields where available:
  - source / exchange
  - sell tx id
  - buy tx id
  - quantity
  - proceeds
  - cost
  - gain
  - TDS

### **Event coverage needed for MVP**
- [x] Finish `SPEND` tax treatment end-to-end (covered in E2E)
- [x] Finish `SWAP` tax treatment end-to-end (covered in E2E)
- [x] Decide whether gifts are:
  - MVP (non-taxable holdings continuity only; recipient-side income/tax policy deferred)
- [x] Decide whether NFTs are:
  - explicitly deferred (NFT-specific handling not in MVP)

---

## P1 — Important (performance / operability)

### **Price service**
- [x] Add Redis pipelining/MGET for batch cache reads
- [x] Add structured logging fields everywhere (`asset`, `provider`, `cache_hit`, `latency_ms`)
- [x] Add config to tune scheduler sets (top vs other) without redeploy (env + reload, or admin endpoint)
- [x] Optionally produce `price.updated` events for downstream auto-refresh (portfolio/insights)

### **Books + Tax traceability**
- [ ] Surface source/exchange fields in more tax outputs
- [x] Surface order/trade ids where already available
- [ ] Reuse raw-record storage for audit/replay visibility

### **Transfer handling**
- [ ] Add better wallet/exchange movement fixtures
- [ ] Preserve lot source in transfer flows consistently

---

## P2 — Nice to have (product extensions)

### **Price service**
- [ ] Historical prices API (timeseries) for charts and auditability
- [ ] Websocket streaming price feed (server push)
- [ ] Multi-exchange aggregation (median/weighted) + outlier detection

---

## Backend gaps / mismatches audit (from rule docs)

These are implementation gaps called out in `BACKEND_LEFTOVERS.md` and kept here
so planning doesn’t split across multiple files.

### **TDS policy completeness**
- [x] Add configurable TDS policy (by FY / effective date):
  - thresholded vs no-threshold mode (`TDS_MODE`)
  - buyer category handling (`TDS_BUYER_CATEGORY`)
  - thresholds configurable (`TDS_THRESHOLD_SPECIFIED_PAISE`, `TDS_THRESHOLD_OTHER_PAISE`)
- [x] Decide whether to estimate vs reconcile actual deducted TDS
- [x] Add model + import/storage for “TDS actually deducted”

### **Schedule VDA / ITR export (policy + schema lock)**
- [ ] Define/lock stable export schema (JSON + CSV)
- [x] Decide whether to surface loss rows as “reported but not offset” (configurable via `SCHEDULE_VDA_INCLUDE_LOSS_ROWS`)

### **Fee / gas / commission handling**
- [x] Make SELL-fee deduction configurable (`DEDUCT_SELL_FEE`) while defaulting to MVP policy (deduct sell fees)

### **Transfers / deposits / withdrawals reconciliation**
- [ ] Implement non-taxable internal transfer handling without creating false BUY/SELL
- [ ] Track lot source (exchange/wallet/account) if needed for accurate matching

### **Canonical money/quantity typing**
- [ ] Ensure pipeline canonical payload stays decimal-string + paise based end-to-end (no float64 drift)

### **Compliance / recordkeeping fields**
- [ ] Extend schemas/metadata to carry: `counterparty`, `txn_hash`, `chain_id`, `exchange`, `order_id`, `trade_id`, wallet address, etc.
- [ ] Add immutable raw record storage for imports (CSV/API) for audit replay

