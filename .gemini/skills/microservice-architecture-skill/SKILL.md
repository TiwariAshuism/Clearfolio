# Microservice Architecture Skill

## Purpose
Design production-grade microservices using Go with clean architecture and domain-driven boundaries.

## Scope
- Service boundaries
- Folder structure
- Inter-service communication
- Event-driven design

## Input
- Feature or domain (for example: ledger, tax, pipeline)

## Output
1. Service breakdown
2. Folder structure
3. Data flow (sync and async)
4. API contracts
5. Event contracts

## Rules
- Each service must be independently deployable.
- No shared database between services (future-ready).
- Prefer event-driven communication (Kafka).
- Use REST only when necessary.
- Maintain strict boundaries.

## Architecture Principles
- Clean Architecture (Handler -> Service -> Repository)
- Hexagonal approach
- Dependency inversion via interfaces

## Service Design Rules
Each service must include:
- handler/
- service/
- repository/
- model/
- events/
- middleware/
- observability/

## Communication
- Sync: REST (initial)
- Async: Kafka (preferred)

## Constraints
- Avoid over-engineering.
- Keep services small and focused.

## Example Tasks
- Split monolith into services
- Design ledger-service boundaries
- Define Kafka topics

## Quality Checklist
- Can this service run independently?
- Are dependencies minimal?
- Is data ownership clear?
