# Insights Engine Skill

## Workspace alignment (crypto-app)
- Implement as an independent `services/*` module when built out; subscribe to Kafka/Redpanda topics (`tax.calculated`, `ledger.updated`) using protobuf contracts under `api/proto/` where applicable.
- Follow **microservice-architecture** boundaries (no cross-DB access).

## Purpose
Generate actionable insights to drive engagement.

## Input
- Transactions
- Ledger
- Tax data

## Output
Insight object:
- type
- message
- severity

## Rules
- Must be actionable.
- No generic messages.
- Prioritize relevance.

## Example Insights
- Overtrading detected
- High tax exposure
- Loss harvesting opportunity

## Event Integration
Consume:
- tax.calculated
- ledger.updated

Emit:
- insight.generated

## Constraints
- Avoid spam.
- Limit frequency.

## Example Tasks
- Generate daily insights
- Trigger alerts

## Quality Checklist
- Is it useful?
- Does it drive action?
- Is it personalized?
