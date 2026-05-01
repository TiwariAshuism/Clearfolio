/** Portfolio-service GET /api/v1/portfolio payload after apiJson unwraps `{ data }`. */
export type PortfolioSummaryPayload = {
  total_value_inr: number;
  total_invested_inr: number;
  total_pnl_inr: number;
  assets: PortfolioAssetPayload[];
  as_of: string;
};

export type PortfolioAssetPayload = {
  asset: string;
  quantity: number;
  avg_price_inr: number;
  current_price_inr: number;
  value_inr: number;
  unrealized_pnl_inr: number;
  unrealized_pnl_pct: number;
};
