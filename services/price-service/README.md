# Price Service

Single source of truth for crypto asset prices, served in **INR** with:

- **Multi-provider fallback**: Binance → CoinGecko → last cache
- **Cache-first reads**: always return cached value fast (Redis)
- **Background refresh**: cache updates happen asynchronously
- **Scheduler**: keeps Redis hot for top assets
- **Sanity checks**: drops suspicious >20% moves inside 1s window
- **Metrics**: Prometheus text format at `GET /metrics`

## API

### Get a single asset price

`GET /price/{asset}`

Example: `GET /price/BTC`

Response:

```json
{
  "asset": "BTC",
  "price": 5200000,
  "currency": "INR",
  "timestamp": "2026-04-21T12:34:56.123Z",
  "source": "binance"
}
```

### Batch prices

`GET /prices?assets=BTC,ETH,SOL`

Response:

```json
{
  "assets": [
    { "asset": "BTC", "price": 5200000, "currency": "INR", "timestamp": "...", "source": "binance" },
    { "asset": "ETH", "price": 180000, "currency": "INR", "timestamp": "...", "source": "coingecko" }
  ],
  "count": 2
}
```

## Configuration

Environment variables (defaults shown):

- `HTTP_PORT=8089`
- `REDIS_HOST=localhost`, `REDIS_PORT=6379`, `REDIS_DB=0`
- `PRICE_TTL=10s`
- `TOP_ASSETS=BTC,ETH,SOL,BNB,XRP`
- `TOP_REFRESH_INTERVAL=5s`
- `OTHER_ASSETS=`
- `OTHER_REFRESH_INTERVAL=30s`
- `BINANCE_BASE_URL=https://api.binance.com`
- `COINGECKO_BASE_URL=https://api.coingecko.com/api/v3`
- `COINGECKO_API_KEY=` (optional)
- `GLITCH_MAX_PCT=0.20`
- `GLITCH_WINDOW=1s`

## Local dev (docker compose)

From repo root:

```bash
docker compose up --build redis price-service
```

Then:

- `GET http://localhost:8089/price/BTC`
- `GET http://localhost:8089/metrics`

