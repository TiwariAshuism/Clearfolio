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
- [ ] Confirm and document fee treatment under 115BBH
- [ ] Confirm whether MVP TDS is:
  - estimated only
  - or reconciled from imported actual deductions
- [ ] Document supported event types vs deferred event types

### **Cross-service integration tests (compose-based)**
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

### **Schedule VDA export hardening**
- [ ] Include richer fields where available:
  - source / exchange
  - sell tx id
  - buy tx id
  - quantity
  - proceeds
  - cost
  - gain
  - TDS

### **Books MVP summaries**
- [ ] Add realized income / profit summary in Books
- [ ] Add transfer-aware logic so internal transfers do not inflate expense/income
- [ ] Add stable dashboard-oriented summary response shape
- [ ] Add filter support if needed for:
  - category
  - asset
  - source
  - date range

### **Event coverage needed for MVP**
- [ ] Finish `SPEND` tax treatment end-to-end
- [ ] Finish `SWAP` tax treatment end-to-end
- [ ] Decide whether gifts are:
  - MVP
  - or explicitly deferred
- [ ] Decide whether NFTs are:
  - MVP
  - or explicitly deferred

---

## P1 — Important (performance / operability)

### **Price service**
- [ ] Add Redis pipelining/MGET for batch cache reads
- [ ] Add structured logging fields everywhere (`asset`, `provider`, `cache_hit`, `latency_ms`)
- [ ] Add config to tune scheduler sets (top vs other) without redeploy (env + reload, or admin endpoint)
- [ ] Optionally produce `price.updated` events for downstream auto-refresh (portfolio/insights)

### **Books + Tax traceability**
- [ ] Surface source/exchange fields in more tax outputs
- [ ] Surface order/trade ids where already available
- [ ] Reuse raw-record storage for audit/replay visibility

### **Transfer handling**
- [ ] Add better wallet/exchange movement fixtures
- [ ] Preserve lot source in transfer flows consistently
- [ ] Ensure Books and tax do not treat internal movement as user profit/loss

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

### **Fee / gas / commission handling**
- [ ] Decide the product rule and apply consistently everywhere:
  - Option A: ignore fees for 115BBH gain computation
  - Option B: include buy fees in cost basis; do not deduct sell fees
- [ ] Ensure chosen fee rule is implemented consistently in:
  - FIFO engine profit formula
  - recompute path
  - incremental ingestion path
  - stored columns still keep fee fields for audit/reporting

### **TDS policy completeness**
- [ ] Add configurable TDS policy (by FY / effective date):
  - thresholded vs no-threshold mode
  - buyer category handling if modeled
- [ ] Decide whether to estimate vs reconcile actual deducted TDS
- [ ] Add model + import/storage for “TDS actually deducted” (if in scope)

### **Expand taxable event taxonomy**
- [ ] Expand canonical event model beyond spot trades:
  - `SWAP`, `SPEND`, `GIFT_SENT`, `GIFT_RECEIVED`, etc.
- [ ] Decide mapping of each type to ledger entries (inventory-affecting vs income events)
- [ ] Add storage + APIs for “income events” (non-115BBH bucket)

### **Schedule VDA / ITR export (policy + schema lock)**
- [ ] Define/lock stable export schema (JSON + CSV)
- [ ] Decide whether to surface loss rows as “reported but not offset”

### **Reporting basis alignment**
- [ ] Standardize to Financial Year semantics across reporting; keep calendar-year optional only

### **Transfers / deposits / withdrawals reconciliation**
- [ ] Implement non-taxable internal transfer handling without creating false BUY/SELL
- [ ] Track lot source (exchange/wallet/account) if needed for accurate matching

### **Canonical money/quantity typing**
- [ ] Ensure pipeline canonical payload stays decimal-string + paise based end-to-end (no float64 drift)

### **Compliance / recordkeeping fields**
- [ ] Extend schemas/metadata to carry: `counterparty`, `txn_hash`, `chain_id`, `exchange`, `order_id`, `trade_id`, wallet address, etc.
- [ ] Add immutable raw record storage for imports (CSV/API) for audit replay

