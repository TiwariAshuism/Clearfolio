# Data Pipeline Skill

## Workspace alignment (crypto-app)
- New services should follow **service-scaffold** (GoFr, OpenAPI DTOs, sqlc, `internal/events` + protobuf + Kafka/Redpanda topic naming like `transaction.processed.v1` when you add versioning).
- Consume/produce contracts via **async events**; do not couple to another service’s database.

## Purpose
Build ingestion and normalization pipelines for crypto transaction data.

## Scope
- Exchange integration
- Transaction normalization
- Classification engine

## Input
- Raw transaction data (API or CSV)

## Output
Normalized transaction with fields:
- id
- user_id
- type
- asset
- quantity
- price
- fee
- timestamp

## Rules
- One raw record maps to one normalized transaction.
- Separate fee entries.
- Detect self-transfers.
- Ensure idempotency.

## Pipeline Flow
Fetch -> Parse -> Normalize -> Classify -> Emit Event

## Event Output
Emit:
- topic: transaction.processed

## Constraints
- Accuracy over speed.
- No duplicate processing.

## Integration
Works with:
- pipeline-service
- ledger-service

## Example Tasks
- Normalize Binance trades
- Process CSV uploads

## Quality Checklist
- Are duplicates handled?
- Are edge cases covered?
- Is output consistent?
