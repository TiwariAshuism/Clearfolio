# Crypto App

Go workspace (`go.work`) with `api-gateway`, `services/user-service`, and `shared`.

## Prerequisites

- Go 1.25+
- Docker / Docker Compose (optional; for local Postgres, Redis, Redpanda, and container builds)

## Tests

From the **repository root**, plain `go test ./...` does **not** work with `go.work`. Use module paths or Make:

```bash
make test
# or
go test ./api-gateway/... ./services/user-service/... ./shared/...
```

### User-service integration tests (Postgres)

Apply migrations, start Postgres, then:

```bash
export USER_SERVICE_INTEGRATION_DB_URL='postgres://user:password@localhost:5432/crypto_db?sslmode=disable'
make test-integration
```

## Customer web (Next.js)

The **`web/`** app is the end-user UI (portfolio, tax, inbox, connections). Run it on **port 3001** (`npm run dev` inside `web/`). Configure `NEXT_PUBLIC_API_BASE_URL` like the admin app. See `web/README.md`.

## Docker builds

Compose and Dockerfiles expect the **repository root** as build context (see `docker-compose.yaml`). From the repo root:

```bash
docker compose build
docker compose up -d
```

## Code generation

| Target | Purpose |
|--------|---------|
| `make codegen-openapi` | Regenerates `services/user-service/api/dto/types_gen.go` from `api/openapi/user-service.yaml` |
| `make codegen-user` | User-service `go generate` (mocks, OpenAPI, protobuf per `scripts/codegen-user.sh`) |
| `sqlc generate` | Run from `services/user-service` when `sqlc` is installed; updates `internal/repository/usersql` from `internal/repository/sqlc/query/*.sql` |

Copy `.env.example` to `.env` for local overrides (never commit secrets).
