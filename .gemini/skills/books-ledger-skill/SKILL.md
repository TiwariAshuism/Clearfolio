# Books Ledger Skill

## Workspace alignment (crypto-app)
- Ledger service should own its Postgres schema; emit **`ledger.updated`** (or versioned topic) via **internal/events**-style publishers; consume **`transaction.processed`** from the pipeline service.
- Use the same scaffold: **Handler → Service → Repository**, OpenAPI + sqlc.

## Purpose
Create a financial ledger system for crypto transactions (Books module).

## Scope
- Ledger entries
- Cash flow tracking
- Financial clarity

## Input
- Normalized transactions

## Output
Ledger entry with fields:
- id
- user_id
- type (buy, sell, fee, deposit)
- asset
- amount
- value_in_inr
- timestamp

## Mapping Rules
- BUY -> debit fiat, credit asset
- SELL -> credit fiat, debit asset
- FEE -> expense
- DEPOSIT -> inflow
- WITHDRAWAL -> outflow

## Event Integration
Consume:
- transaction.processed

Emit:
- ledger.updated

## Features
- Daily ledger view
- Cash flow summary
- Profit breakdown

## Constraints
- No accounting jargon.
- Must be human-readable.

## Example Tasks
- Convert transactions to ledger entries
- Build cash flow calculator

## Quality Checklist
- Is flow clear to user?
- Are entries accurate?
- Is data consistent?
