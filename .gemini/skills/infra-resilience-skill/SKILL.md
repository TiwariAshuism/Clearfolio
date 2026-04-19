# Infra Resilience Skill

## Purpose
Implement production-grade resilience, observability, and reliability.

## Scope
- Circuit breaker
- Retry
- Rate limiting
- Observability
- Caching
- Distributed locking

## Features
### Circuit Breaker
- Use gobreaker.
- Prevent cascading failures.

### Retry
- Exponential backoff plus jitter.
- For external calls only.

### Rate Limiting
- Middleware-based.
- Protect APIs.

### Caching
- Redis (cache-aside).
- Invalidate on update.

### Observability
- Structured logging
- Metrics (Prometheus)
- Tracing (OpenTelemetry)

### Locking
- Redis distributed lock

## Constraints
- Do not overuse patterns.
- Apply only where needed.

## Example Tasks
- Add retry to API call
- Implement rate limiter
- Setup Prometheus metrics

## Quality Checklist
- Does system fail gracefully?
- Are retries controlled?
- Is system observable?
