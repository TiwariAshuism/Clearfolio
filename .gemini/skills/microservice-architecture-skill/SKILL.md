# Microservice Architecture Skill

## Purpose
Design and evolve microservices in the **crypto-app** Go workspace: clear boundaries, contract-first APIs, and async events without shared databases.

## Scope
- Service boundaries
- Folder layout per service
- Sync vs async communication
- API and event contracts

## Input
- Feature or domain (for example: ledger, tax, pipeline)

## Output
1. Service breakdown and ownership
2. Suggested folder structure (see **service-scaffold** skill)
3. Data flow (sync REST, async Kafka/Redpanda)
4. **OpenAPI** document as the HTTP contract
5. **Protobuf** (or agreed schema) for async events and topic names

## Rules
- Each service is **independently deployable** (own module under `services/<name>/`, listed in root `go.work`).
- **No shared database** between services (each owns its schema; migrations per service or `shared/db` only for shared kernel tables with clear ownership).
- Prefer **event-driven** integration (Kafka API; Redpanda locally).
- **REST** for synchronous user/API flows; gateway can proxy (`api-gateway` + `USER_SERVICE_URL`).
- Strict boundaries: no reaching into another service’s DB.

## Architecture principles
- **Clean / hexagonal**: Handler → Service → Repository; ports (interfaces) for DB and messaging.
- **Contract-first HTTP**: `api/openapi/*.yaml` → generated DTOs; handlers stay thin.
- **Optional API gateway** in front of services for a single public URL; upstream URLs via env.

## Service layout (reference: `user-service`)
- `internal/service` — domain logic
- `internal/repository` — sqlc-backed persistence
- `internal/handler` — GoFr handlers
- `internal/events` — protobuf mapping + publisher; **notifier interface** for tests
- **Not required**: `internal/endpoint` + `internal/transport/http` **unless** you intentionally add a second HTTP stack (avoid duplication with GoFr)

## API and contract rules
- OpenAPI defines request/response models; regenerate `types_gen.go` after YAML changes.
- Version paths or media types when breaking changes are unavoidable.
- Async: topic names versioned (e.g. `user.registered.v1`).

## Middleware
- **HTTP**: authentication, rate limits, request IDs (correlation).
- **Service**: optional logging decorator; avoid redundant Prometheus if HTTP layer already emits metrics.

## Communication
- **Sync**: REST behind gateway or direct service port (`HTTP_PORT` for GoFr).
- **Async**: Kafka-compatible topics; protobuf payloads.

## Constraints
- Avoid over-engineering; one HTTP framework per service.
- Keep services small and focused.

## Example tasks
- Split a monolith into services
- Define `ledger-service` boundaries and events
- Map topics between pipeline → ledger → tax → insights

## Quality checklist
- Can this service run alone with its DB and broker?
- Is **data ownership** explicit?
- Is there **one** source of truth for HTTP shapes (OpenAPI)?
