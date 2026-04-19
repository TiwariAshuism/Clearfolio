# Tax Engine Skill

## Purpose
Calculate crypto taxes (India-focused MVP).

## Input
- Ledger entries

## Output
- total_profit
- taxable_profit
- tax_owed
- tds_paid

## Rules
- Flat 30% tax on profit.
- Track TDS separately.
- No loss offset (MVP).

## Event Integration
Consume:
- ledger.updated

Emit:
- tax.calculated

## Constraints
- Keep logic simple.
- Must be explainable.

## Features
- Yearly summary
- Per-asset tax

## Example Tasks
- Calculate tax for user
- Attach tax to dashboard

## Quality Checklist
- Is tax understandable?
- Is calculation correct?
- Are edge cases handled?
