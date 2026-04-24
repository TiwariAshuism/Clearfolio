# Schedule VDA Export Schema (v1)

This document defines the **stable, versioned** Schedule VDA export schema
produced by `tax-service`.

## Endpoints

- JSON: `GET /api/v1/tax/reports/schedule-vda?fy=<FY>`
- CSV:  `GET /api/v1/tax/reports/schedule-vda?fy=<FY>&format=csv`

Where `FY` is the financial year start year (e.g. `2026` means Apr 1 2026 to
Mar 31 2027, UTC).

## JSON (v1)

Top-level response:

- `schema_version`: `"v1"`
- `format`: `"json"`
- `fy`: integer
- `from`: `"YYYY-MM-DD"`
- `to`: `"YYYY-MM-DD"`
- `currency`: `"INR_PAISE"`
- `items`: array of rows

Each item row contains:

- `date_of_acquisition` (string, `"YYYY-MM-DD"`)
- `date_of_transfer` (string, `"YYYY-MM-DD"`)
- `asset` (string)
- `qty` (string decimal)
- `proceeds_inr_paise` (int64)
- `cost_inr_paise` (int64)
- `fee_inr_paise` (int64)
- `gain_inr_paise` (int64)
- `tax_inr_paise` (int64)
- `tds_inr_paise` (int64)
- `actual_tds_inr_paise` (int64 | null)
- `tds_delta_inr_paise` (int64 | null)
- `sell_tx_id` (string)
- `buy_tx_id` (string)
- `sell_source` (string)
- `buy_source` (string)
- `sell_counterparty` (string)
- `buy_counterparty` (string)
- `sell_group_id` (string)
- `buy_group_id` (string)
- `sell_order_id` (string)
- `buy_order_id` (string)
- `sell_trade_id` (string)
- `buy_trade_id` (string)
- `sell_transaction_type` (string)
- `buy_transaction_type` (string)

Notes:
- When `actual_tds_inr_paise` is present, `tds_delta_inr_paise` is computed as
  `actual_tds_inr_paise - tds_inr_paise`.

## CSV (v1)

The CSV schema is locked by a stable **header order**. The header columns are:

1. `date_of_acquisition`
2. `date_of_transfer`
3. `asset`
4. `qty`
5. `proceeds_inr_paise`
6. `cost_inr_paise`
7. `fee_inr_paise`
8. `gain_inr_paise`
9. `tax_inr_paise`
10. `tds_inr_paise`
11. `actual_tds_inr_paise`
12. `tds_delta_inr_paise`
13. `sell_tx_id`
14. `buy_tx_id`
15. `sell_source`
16. `buy_source`
17. `sell_counterparty`
18. `buy_counterparty`
19. `sell_group_id`
20. `buy_group_id`
21. `sell_order_id`
22. `buy_order_id`
23. `sell_trade_id`
24. `buy_trade_id`
25. `sell_transaction_type`
26. `buy_transaction_type`

