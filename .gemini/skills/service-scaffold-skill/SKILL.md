# Service Scaffold Skill

## Purpose
Generate a production-ready Go microservice scaffold aligned with **this workspace** (`crypto-app`): GoFr for HTTP, contract-first APIs, sqlc-friendly repositories, and optional Kafka/Redpanda events.

## Input
- Service name (for example: `ledger-service`)
- Domain purpose

## Output
- Folder layout under `services/<name>/`
- `cmd/main.go` → `internal/app` composition root
- Config (viper/env), Dockerfile (build from **repo root** with `go.work`)
- OpenAPI spec + generated DTOs, sqlc query layout, optional protobuf events

## Stack (workspace standard)
- **HTTP**: [GoFr](https://gofr.dev) — routing, health, metrics port (default **2121**), tracing hooks.
- **Contract**: `api/openapi/<service>.yaml` is the source of truth; run **oapi-codegen** (`models` only) → `api/dto/types_gen.go` (see `make codegen-openapi`).
- **SQL**: **sqlc** — `sqlc.yaml`, `internal/repository/sqlc/schema.sql` + `query/*.sql`, generated or hand-aligned code under `internal/repository/<name>sql/` (see user-service).
- **DB**: PostgreSQL via `shared/db.NewPostgresPool` (pgx pool).
- **Events** (optional): Protobuf in `api/proto/`, `buf generate`, publish via Kafka-compatible broker (Redpanda); use `internal/events` with a **`UserEventNotifier`-style interface** and **noop** for tests/offline.

## Folder structure (required)
- `cmd/main.go`
- `internal/app` — wire config, DB, JWT, notifiers, GoFr routes, **HTTP middleware** (request ID, rate limits, JWT for protected routes)
- `internal/handler` — bind OpenAPI DTOs, map domain errors to `gofr.dev/pkg/gofr/http` types
- `internal/service` — business logic only; depends on repository + domain interfaces (not Kafka types directly if avoidable)
- `internal/repository` — persistence; delegate to sqlc `Queries`
- `internal/model` — domain structs
- `internal/config` — env via viper
- `internal/middleware` — HTTP (net/http) middleware + optional **service decorator** (logging only; avoid duplicating Prometheus if GoFr/HTTP already observes)
- `internal/events` — publisher interfaces, proto mapping, best-effort logging (`log/slog`)
- `api/dto` — generated + thin aliases if needed
- `api/openapi` — YAML + `go:generate` for models
- Shared migrations live under `shared/db/migrations/` or service-local sqlc schema kept in sync

## Layering (mandatory)
- **Handler → Service → Repository** (clean architecture). No business rules in handlers or repositories.
- **Do not** require a separate go-kit **Endpoint + Transport** stack unless the service truly needs it; GoFr handlers are the transport. Avoid two HTTP stacks for one service.

## Cross-cutting
- **Logging**: go-kit `log` for simple method tracing on the **service** decorator is OK; use **`log/slog`** for structured side effects (e.g. event publish failures).
- **Metrics**: Prefer **one** layer for request metrics (GoFr/HTTP/OTel). Do not stack identical Prometheus counters on both HTTP and every service method without a reason.
- **Security**: JWT with optional **`JWT_AUDIENCE`**; rate-limit sensitive routes (e.g. `/api/v1/auth/`).

## JSON / errors
- Request/response shapes come from **OpenAPI-generated** types where possible (`openapi_types.Email`, etc.).
- Map domain errors to GoFr HTTP errors (`ErrorEntityAlreadyExist`, custom 401 types with `StatusCode()` + optional `LogLevel()`).

## Must include
- Health via GoFr defaults; metrics when enabled
- `README` / `Makefile` note: **`go test ./...` at repo root fails with `go.work`** — use `make test` or explicit module paths

## Constraints
- Small functions; interfaces for repositories and external notifiers
- **Dependency injection** in `internal/app`
- **Context** on all I/O
- Build Docker images with **repository root** context (see `docker-compose.yaml`)

## Example tasks
- Scaffold `inventory-service` matching `user-service` layout
- Add OpenAPI + sqlc skeleton without duplicate transport layer

## Quality checklist
- Single contract story (OpenAPI YAML ↔ generated DTOs)?
- Repository uses sqlc queries, not scattered SQL strings?
- Events behind an interface + noop?
- `make test` / `make codegen-openapi` documented?
