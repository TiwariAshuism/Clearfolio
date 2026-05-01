/** Price-service payloads after apiJson unwraps `{ data }`. */

export type PriceQuotePayload = {
  asset: string;
  price: number;
  currency: string;
  timestamp: string;
  source?: string;
};

export type PricesBatchPayload = {
  assets: PriceQuotePayload[];
  count: number;
};

export type HistoricalPricesPayload = {
  asset: string;
  from: string;
  to: string;
  interval: string;
  currency: string;
  count: number;
  items: {
    timestamp: string;
    price: number;
    currency: string;
    source: string;
  }[];
};

export type PriceReloadPayload = {
  status: string;
  top_assets?: string;
  top_refresh_interval?: string;
  other_assets?: string;
  other_refresh_interval?: string;
};
