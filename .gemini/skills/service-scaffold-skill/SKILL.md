# Service Scaffold Skill

## Purpose
Generate a complete, production-ready Go microservice scaffold.

## Input
- Service name (for example: ledger-service)
- Domain purpose

## Output
- Full folder structure
- Boilerplate code
- Config files
- Dockerfile
- Makefile

## Requirements
- Go (modular)
- Gin or net/http
- PostgreSQL-ready
- Redis-ready
- Kafka-ready structure
- Observability hooks

## Folder Structure
Must follow:
- /cmd
- /internal
- /handler
- /service
- /repository
- /model
- /middleware
- /cache
- /events
- /config
- /observability
- /pkg
- /api
- /configs

## Code Requirements
- Interfaces for repository
- Dependency injection in app/
- Context usage everywhere
- Graceful shutdown support

## Must Include
- Health check endpoint
- Metrics endpoint (/metrics)
- Basic CRUD example
- Standardized error handling

## Constraints
- No god files
- Small, readable functions
- Comments should explain why decisions are made

## Example Tasks
- Scaffold ledger-service
- Setup user-service boilerplate

## Quality Checklist
- Does it run with go run cmd/main.go?
- Is structure clean?
- Are dependencies injected?
