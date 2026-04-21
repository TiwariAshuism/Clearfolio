# Pipeline Service

Pipeline is the **trusted data factory** of the system:

external trades / csv uploads → **normalized transaction contract** → `transaction.processed.v1`

## Endpoints

### JSON ingestion (small CSV)

- `POST /internal/pipeline/csv/trades` (HTTP port, default `8083`)

Body:

```json
{
  "user_id": "u1",
  "csv": "symbol,side,price,qty,fee,fee_asset,fee_value_in_inr,order_id,trade_id,timestamp\nBTCUSDT,BUY,30000,0.1,0.0005,BTC,1000,ord_1,fill_1,2026-01-01T10:00:00Z\n"
}
```

### Streaming upload (large CSV)

This runs on the **upload server port** (default `8084`) using `net/http` for true streaming multipart uploads.

- `POST http://localhost:8084/internal/pipeline/csv/upload?user_id=u1`
- multipart field: `file`

Example:

```bash
curl -F "file=@trades.csv" "http://localhost:8084/internal/pipeline/csv/upload?user_id=u1"
```

### Binance trade ingestion

- `POST /internal/pipeline/binance/trade` (HTTP port, default `8083`)

Body (minimal):

```json
{
  "user_id": "u1",
  "trade": {
    "symbol": "BTCUSDT",
    "side": "BUY",
    "price": "30000",
    "qty": "0.1",
    "commission": "0.0005",
    "commissionAsset": "BTC",
    "order_id": "ord_1",
    "trade_id": "fill_1",
    "time": 1767261600000
  },
  "fee_value_in_inr": 1000
}
```

## Fee INR conversion (crypto fees)

When fees are charged in crypto (e.g. BTC/BNB), pipeline needs a way to compute INR value.

Supported options:

- **Provide `fee_value_in_inr`** in the request (recommended for now).
- **Configure rates** using `ASSET_INR_RATES_JSON`, e.g.:

```bash
export ASSET_INR_RATES_JSON='{"BTC":6500000,"BNB":50000}'
```

## Failure events

Pipeline stores failures in `pipeline_failures` and emits `pipeline.failed.v1` (via outbox) when it detects:

- reference id conflicts
- dedup/outbox errors
- normalization failures (where wired)

