## Pending Tasks (Single Source of Truth)

## P2 — Nice to have (product extensions)

### **Price service**
- [ ] Historical prices API (timeseries) for charts and auditability
- [ ] Websocket streaming price feed (server push)
- [ ] Multi-exchange aggregation (median/weighted) + outlier detection

---

## Backend gaps / mismatches audit (from rule docs)

These are implementation gaps called out in `BACKEND_LEFTOVERS.md` and kept here
so planning doesn’t split across multiple files.

### **Schedule VDA / ITR export (policy + schema lock)**
- [ ] Define/lock stable export schema (JSON + CSV)

### **Transfers / deposits / withdrawals reconciliation**
- [ ] Implement non-taxable internal transfer handling without creating false BUY/SELL
- [ ] Track lot source (exchange/wallet/account) if needed for accurate matching

### **Canonical money/quantity typing**
- [ ] Ensure pipeline canonical payload stays decimal-string + paise based end-to-end (no float64 drift)

### **Compliance / recordkeeping fields**
- [ ] Extend schemas/metadata to carry: `counterparty`, `txn_hash`, `chain_id`, `exchange`, `order_id`, `trade_id`, wallet address, etc.
- [ ] Add immutable raw record storage for imports (CSV/API) for audit replay

