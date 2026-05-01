/** Ledger GET /api/v1/books/summary after apiJson unwraps `{ data }`. */
export type BooksSummaryTotalsPayload = {
  inflows_in_inr: number;
  outflows_in_inr: number;
  net_in_inr: number;
  count: number;
};

export type BooksSummaryCardsPayload = {
  cash_in_in_inr: number;
  cash_out_in_inr: number;
  fees_paid_in_inr: number;
  reward_income_in_inr: number;
  internal_transfers_in_inr: number;
  internal_transfers_out_in_inr: number;
  net_cash_in_inr: number;
  net_realized_cash_in_inr: number;
  realized_profit_in_inr: number;
};

export type BooksSummaryResponsePayload = {
  currency: string;
  derived_from: string;
  summary_version: string;
  bucket: string;
  from?: string;
  to?: string;
  categories: Record<string, BooksSummaryTotalsPayload>;
  cards: BooksSummaryCardsPayload;
};

/** Ledger GET /api/v1/books/entries after apiJson unwraps `{ data }`. */
export type BooksEntryLinePayload = {
  id: string;
  category: string;
  direction: string;
  asset: string;
  amount: number;
  value_in_inr?: number;
  reference_id: string;
  group_id: string;
  occurred_at: string;
  created_at: string;
  description?: string;
  story_category?: string;
  source?: string;
  counterparty?: string;
  transaction_type?: string;
};

export type BooksEntriesResponsePayload = {
  derived_from: string;
  items: BooksEntryLinePayload[];
  count: number;
  category?: string;
  asset?: string;
  source?: string;
  from?: string;
  to?: string;
};

/** Ledger GET /api/v1/ledger/cashflow after apiJson unwraps `{ data }`. */
export type LedgerCashflowPayload = {
  inflow_in_inr: number;
  outflow_in_inr: number;
  fee_in_inr: number;
  net_in_inr: number;
};

/** Ledger GET /api/v1/ledger/daily?day=YYYY-MM-DD after apiJson unwraps `{ data }`. */
export type LedgerDailySummaryPayload = LedgerCashflowPayload & {
  day: string;
};
