# k6 load tests (API Gateway)

These tests exercise a **representative dashboard workload** through the API
Gateway (`api-gateway`) so you can validate burst stability and latency.

## Prereqs

- Docker stack running: `docker compose up -d`
- k6 installed (locally), or run via Docker.

## Run (local k6)

```bash
k6 run scripts/load/k6/smoke.js
```

## Run (Docker)

PowerShell-friendly (mount scripts, no stdin streaming):

```powershell
docker run --rm -i `
  -v "$($PWD.Path)\scripts\load\k6:/scripts" `
  -e GATEWAY_URL="http://host.docker.internal:8080" `
  grafana/k6 run /scripts/smoke.js
```

## Configure

Environment variables:

- `GATEWAY_URL` (default `http://localhost:8080`)
- `EMAIL` / `PASSWORD` (default `loadtest@example.com` / `password123`)
- `VUS` (default `10`)
- `DURATION` (default `30s`)

Example:

```bash
GATEWAY_URL=http://localhost:8080 VUS=50 DURATION=2m k6 run scripts/load/k6/smoke.js
```

## Dashboard multi-user test (bursts + per-endpoint metrics)

This simulates many distinct users repeatedly calling:
- `/api/v1/books/summary`
- `/api/v1/tax/summary/yearly`
- `/api/v1/tax/summary/monthly`
- `/api/v1/portfolio`

Run:

```powershell
docker run --rm -i `
  -v "$($PWD.Path)\scripts\load\k6:/scripts" `
  -e GATEWAY_URL="http://host.docker.internal:8080" `
  -e USERS="100" `
  -e WARMUP_VUS="20" `
  -e VUS="50" `
  -e SPIKE_VUS="100" `
  -e DURATION="1m" `
  grafana/k6 run /scripts/dashboard_multiuser.js
```

Max-stress (no pacing):

```powershell
docker run --rm -i `
  -v "$($PWD.Path)\scripts\load\k6:/scripts" `
  -e GATEWAY_URL="http://host.docker.internal:8080" `
  -e USERS="100" -e WARMUP_VUS="20" -e VUS="50" -e SPIKE_VUS="100" -e DURATION="1m" `
  -e MAX_STRESS="true" `
  grafana/k6 run /scripts/dashboard_multiuser.js
```

## Max-stress on Docker network (recommended for Windows)

On Windows, `host.docker.internal` + `NO_CONNECTION_REUSE=true` can cause
**connection-level failures** (reported by k6 as `status=0`) due to NAT /
ephemeral port pressure. Running k6 on the same Docker network avoids that.

```powershell
docker run --rm -i `
  --network crypto-app_crypto-network `
  -v "$($PWD.Path)\scripts\load\k6:/scripts" `
  -e GATEWAY_URL="http://api-gateway:8080" `
  -e USERS="100" -e WARMUP_VUS="20" -e VUS="50" -e SPIKE_VUS="100" -e DURATION="1m" `
  -e MAX_STRESS="true" -e NO_CONNECTION_REUSE="true" `
  grafana/k6 run /scripts/dashboard_multiuser.js
```

