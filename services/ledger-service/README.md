# Ledger Service

This service will own the **ledger domain** (accounts, balances, journal
entries/transactions) and expose HTTP APIs + publish events.

It should follow the same conventions as `services/user-service`:

- Go module per service under `services/<service-name>`
- Use `shared/` for common DB/config/JWT helpers
- Prefer `go generate`-driven codegen (OpenAPI models, mocks, protobuf, etc.)

## What you need to implement

### Scope (suggested)

- **Ledger accounts**
  - Create/list/get accounts (per user)
  - Optional: multi-currency support (e.g., `BTC`, `ETH`, `USD`)
- **Transactions / journal entries**
  - Append-only entries (no updates; use reversals if needed)
  - Idempotency key support to prevent duplicates
- **Balances**
  - Compute balance from entries (or maintain a materialized balance table with
    strict transactional updates)
- **Events**
  - Publish domain events (e.g., `LedgerEntryCreated`) to Kafka/Redpanda
  - Optional: consume events from other services if needed

### Project layout (recommended)

Mirror `user-service` so tooling stays consistent:

```text
services/ledger-service/
  cmd/main.go
  internal/
    app/                 # wiring: config, db, middleware, routes
    config/              # env parsing + defaults
    handler/             # HTTP handlers
    middleware/          # request id, auth, rate limits (reuse patterns)
    model/               # domain models
    repository/          # interfaces + postgres implementation
    service/             # business logic
    events/              # publisher/consumer + notifier abstraction
    gen/                 # generated code (protobuf, etc.) if you choose
  api/
    openapi/
      ledger-service.yaml
      oapi-codegen-models.yaml
      generate.go
    proto/
      buf.yaml
      buf.gen.yaml
      ledger/v1/*.proto
  sqlc.yaml
  internal/repository/sqlc/
    schema.sql
    query/*.sql
```

## Local development

### Start infrastructure (Postgres/Redis/Redpanda)

From repo root:

```bash
make infra-setup
make migrate
```

### Run the service locally

Once you add the module + code, you can run it from repo root:

```bash
go run ./services/ledger-service/cmd/main.go
```

Or from the module directory:

```bash
cd services/ledger-service
go run ./cmd/main.go
```

## Code generation (how to use it)

This repo already uses **three** kinds of generation patterns in
`services/user-service`. Reuse the same approach in ledger.

### 1) OpenAPI → Go DTO types (`oapi-codegen`)

How it works in `user-service`:

- Spec lives in `services/user-service/api/openapi/user-service.yaml`
- `services/user-service/api/openapi/generate.go` contains a `go:generate`
  directive running `oapi-codegen`
- Generated Go types land in `services/user-service/api/dto/types_gen.go`

Do the same for ledger:

- Put your spec at `services/ledger-service/api/openapi/ledger-service.yaml`
- Create `services/ledger-service/api/openapi/generate.go` with:

```go
//go:generate go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.4.1 -config oapi-codegen-models.yaml ledger-service.yaml
package openapi
```

Then run:

```bash
cd services/ledger-service/api/openapi
go generate
```

If you want a root-level target later, add a Makefile target similar to
`codegen-openapi` (which currently regenerates only user-service OpenAPI types).

### 2) Protobuf → Go types (`buf generate`)

How it works in `user-service`:

- Protos live in `services/user-service/api/proto/...`
- `scripts/codegen-user.sh` runs `buf generate` there (or uses Docker fallback)

Do the same for ledger:

- Add protos under `services/ledger-service/api/proto/ledger/v1/*.proto`
- Add `buf.yaml` + `buf.gen.yaml` in `services/ledger-service/api/proto/`
  (you can copy user-service’s structure and change output paths)
- Generate:

```bash
cd services/ledger-service/api/proto
buf generate
```

If `buf` is not installed, you can use the same Docker fallback pattern used in
`scripts/codegen-user.sh`:

```bash
docker run --rm \
  -v "$(pwd -P)/../../..:/workspace" \
  -w /workspace/services/ledger-service/api/proto \
  bufbuild/buf:1.51.0 generate
```

### 3) SQL → Go queries (`sqlc`)

How it works in `user-service`:

- `services/user-service/sqlc.yaml` points to
  `internal/repository/sqlc/schema.sql` + query files
- `sqlc generate` outputs to `internal/repository/usersql`

Do the same for ledger:

- Create `services/ledger-service/sqlc.yaml`
- Put DDL in `services/ledger-service/internal/repository/sqlc/schema.sql`
- Put queries in `services/ledger-service/internal/repository/sqlc/query/*.sql`
- Run:

```bash
cd services/ledger-service
sqlc generate
```

## Wiring ledger into repo-wide codegen (optional, but recommended)

Right now:

- `make codegen` runs `scripts/codegen.sh`
- `scripts/codegen.sh` always runs `scripts/codegen-user.sh`, then `go generate`
  for `api-gateway` + `shared`

To include ledger in the same flow, add:

- `scripts/codegen-ledger.sh` (same structure as `scripts/codegen-user.sh`)
- Update `scripts/codegen.sh` to call it
- Add Makefile targets:
  - `make codegen-ledger`
  - `make codegen-openapi-ledger` (if desired)
  - `make codegen-proto-ledger` (if desired)

## Integration notes (how ledger should interact with the system)

- **DB migrations**: prefer shared migrations under `shared/db/migrations/` if
  the database is shared. Otherwise, add service-scoped migrations and update
  `scripts/migrate.sh` accordingly.
- **Auth**: reuse the JWT middleware pattern from `user-service` (`shared/utils`
  has JWT helpers).
- **Events**: `user-service` already has a Kafka/Redpanda publisher abstraction
  under `internal/events`. You can reuse the same design for ledger events.

