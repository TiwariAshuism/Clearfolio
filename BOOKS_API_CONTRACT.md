# Books API Contract

This document describes the current MVP Books API behavior.

Books is a ledger-derived read layer.
It is not a separate source of truth.

## Source of Truth

- Ledger remains the source of truth
- Books responses are derived from `ledger_entries`
- Books is meant for clarity and product UX, not formal accounting

## Endpoints

### `GET /api/v1/books/summary`

Returns ledger-derived Books summaries.

Supported query params:

- `from`
- `to`
- `bucket=day|week|month`

Response intent:

- category totals
- period buckets
- dashboard cards
- realized cash-style summary with explicit semantics

Current top-level fields:

- `currency`
- `derived_from`
- `summary_version`
- `bucket`
- `from`
- `to`
- `categories`
- `periods`
- `cards`
- `realized`
- `policies`

### `GET /api/v1/books/entries`

Returns drilldown rows behind Books summaries.

Supported query params:

- `from`
- `to`
- `category`

Current category filters:

- `asset`
- `cash`
- `expense`
- `income`
- `transfer`

Response intent:

- product drilldowns
- timeline backing for dashboard cards
- source/counterparty/metadata visibility

## Category Mapping

### `cash`

Used for INR-denominated entries that represent money moving in or out.

### `expense`

Used for fee entries.

### `asset`

Used for normal non-INR inventory movement that is not a reward-income or internal transfer bucket.

### `income`

Used for reward-style inflows currently identified by transaction metadata:

- `AIRDROP`
- `STAKE_REWARD`
- `MINING_REWARD`
- future `GIFT_RECEIVED` if product confirms it

### `transfer`

Used for internal movement identified by transaction metadata:

- `TRANSFER`

This bucket takes precedence over normal INR cash classification.
That means an INR-denominated internal transfer still remains a `transfer`, not `cash`.

The goal is to avoid overstating expenses, income, or user cashflow when assets are only moved between wallets/exchanges.

## Realized Summary

Books summary currently exposes a lightweight realized cash view.
Its `kind` is currently always `cash_proxy`.

Current realized fields:

- `kind`
- `buy_spend_in_inr`
- `sell_proceeds_in_inr`
- `spend_proceeds_in_inr`
- `reward_income_in_inr`
- `fee_spend_in_inr`
- `net_realized_cash_in_inr`

Important:

- this is **not** the tax engine
- this is **not** authoritative realized profit
- this is intended for dashboard cash/proceeds context
- use tax-service for authoritative tax profit / tax outputs

Interpretation:

- `buy_spend_in_inr` means investment cash deployed into buys
- `sell_proceeds_in_inr` means INR cash realized from sells
- `spend_proceeds_in_inr` means INR value realized through asset spend events
- `reward_income_in_inr` means reward-style income visibility for Books
- `net_realized_cash_in_inr` is a Books cash proxy, not tax P&L

## Dashboard Cards

Books summary now exposes a stable `cards` block for frontend/dashboard use:

- `cash_in_in_inr`
- `cash_out_in_inr`
- `fees_paid_in_inr`
- `reward_income_in_inr`
- `internal_transfers_in_inr`
- `internal_transfers_out_in_inr`
- `net_cash_in_inr`
- `net_realized_cash_in_inr`

Card semantics:

- cash cards come only from the `cash` bucket
- transfer cards come only from the `transfer` bucket
- internal transfers are intentionally excluded from cash, income, and expense dashboard cards
- this keeps wallet reshuffles from looking like user earnings or spending

## Policies

Books summary now exposes a `policies` block so clients do not need to infer product semantics:

- `transfer_treatment`
- `realized_treatment`

Current semantics:

- `transfer_treatment=internal_transfers_are_bucketed_separately_and_excluded_from_cash_income_expense_cards`
- `realized_treatment=books_realized_is_a_cash_proxy_not_tax_profit`

## Drilldown Fields

Books entries currently expose:

- `reference_id`
- `group_id`
- `description`
- `story_category`
- `source`
- `counterparty`
- `metadata`
- `transaction_type`

These fields exist to support:

- dashboard drilldowns
- user explanation
- audit-style navigation

## UI Guidance

Books should be presented as:

- cash movement
- fee spend
- reward income
- transfers
- asset movement

Avoid presenting Books as CA-style accounting.

Preferred product language:

- "cash in"
- "cash out"
- "fees paid"
- "reward income"
- "internal transfer"

Avoid:

- debit / credit jargon
- journal wording
- balance-sheet-heavy language
