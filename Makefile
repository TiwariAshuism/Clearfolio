# Makefile for Crypto App

# Repo root (works when make is invoked from another directory)
REPO_ROOT := $(dir $(abspath $(lastword $(MAKEFILE_LIST))))

# Variables
DOCKER_COMPOSE = docker-compose
GO = go
SERVICES_DIR = services
USER_SERVICE = github.com/ashutoshkumar/crypto-app/services/user-service
API_GATEWAY = github.com/ashutoshkumar/crypto-app/api-gateway

ifeq ($(OS),Windows_NT)
PYTHON ?= python
else
PYTHON ?= python3
endif

# Postgres inside compose (defaults match docker-compose.yaml). Override:
#   make seed-db DB_USER=postgres DB_NAME=mydb
DB_USER ?= user
DB_NAME ?= crypto_db

.PHONY: all
all: build

# Infrastructure commands
.PHONY: up
up:
	cd "$(REPO_ROOT)" && $(DOCKER_COMPOSE) up -d

.PHONY: down
down:
	cd "$(REPO_ROOT)" && $(DOCKER_COMPOSE) down

.PHONY: restart
restart: down up

.PHONY: logs
logs:
	cd "$(REPO_ROOT)" && $(DOCKER_COMPOSE) logs -f

.PHONY: infra-setup
infra-setup:
	bash scripts/setup.sh

.PHONY: migrate
migrate:
ifeq ($(OS),Windows_NT)
	cd "$(REPO_ROOT)" && powershell -NoProfile -ExecutionPolicy Bypass -File scripts/migrate.ps1
else
	cd "$(REPO_ROOT)" && bash scripts/migrate.sh
endif

# docker-compose build → up -d → SQL migrations (Postgres must be up)
.PHONY: stack
stack:
	cd "$(REPO_ROOT)" && $(DOCKER_COMPOSE) build
	cd "$(REPO_ROOT)" && $(DOCKER_COMPOSE) up -d
	$(MAKE) migrate

.PHONY: generate-data
ifeq ($(OS),Windows_NT)
generate-data:
	powershell -NoProfile -ExecutionPolicy Bypass -Command "& { Set-Location '$(REPO_ROOT)'; & '$(PYTHON)' 'scripts/generate_test_data.py'; New-Item -ItemType Directory -Force -Path 'services/ledger-service/testdata' | Out-Null; Copy-Item -Force 'test_trades_1000.json' 'services/ledger-service/testdata/' }"
else
generate-data:
	cd "$(REPO_ROOT)" && $(PYTHON) scripts/generate_test_data.py && mkdir -p services/ledger-service/testdata && cp -f test_trades_1000.json services/ledger-service/testdata/
endif

.PHONY: seed-db
seed-db:
	@echo "Seeding database from $(REPO_ROOT)seed_data.sql ..."
	cd "$(REPO_ROOT)" && $(DOCKER_COMPOSE) exec -T postgres psql -U $(DB_USER) -d $(DB_NAME) -f - < seed_data.sql

# Regenerate SQL + JSON from scripts/generate_test_data.py, then load seed_data.sql into Postgres
.PHONY: generate-seed-everything seed-all
generate-seed-everything: generate-data seed-db
seed-all: generate-seed-everything

.PHONY: test-generated-data
test-generated-data: generate-data
	cd "$(REPO_ROOT)/services/tax-service" && $(GO) test ./...
	cd "$(REPO_ROOT)/services/ledger-service" && $(GO) test ./...
	cd "$(REPO_ROOT)/services/portfolio-service" && $(GO) test ./...

.PHONY: codegen
codegen:
	bash scripts/codegen.sh

.PHONY: codegen-user
codegen-user:
	bash scripts/codegen-user.sh

.PHONY: codegen-openapi
codegen-openapi:
	cd services/user-service/api/openapi && $(GO) generate

.PHONY: codegen-proto
codegen-proto:
	bash scripts/codegen-user.sh

# Build commands
.PHONY: build
build:
	cd "$(REPO_ROOT)" && $(DOCKER_COMPOSE) build

.PHONY: build-local
build-local:
	cd services/user-service && $(GO) build -o ../../bin/user-service cmd/main.go
	cd api-gateway && $(GO) build -o ../bin/api-gateway cmd/main.go

# Test commands
.PHONY: test
test:
	$(GO) test ./api-gateway/... \
		./services/user-service/... \
		./services/ledger-service/... \
		./services/tax-service/... \
		./services/portfolio-service/... \
		./services/pipeline-service/... \
		./services/insights-service/... \
		./services/notification-service/... \
		./services/price-service/... \
		./shared/...

.PHONY: test-user
test-user:
	cd services/user-service && $(GO) test ./...

.PHONY: test-integration
test-integration:
	cd services/user-service && USER_SERVICE_INTEGRATION_DB_URL=$${USER_SERVICE_INTEGRATION_DB_URL} $(GO) test -tags=integration ./internal/repository/...

.PHONY: test-e2e
test-e2e:
	cd tests/e2e && $(GO) test -v user_lifecycle_test.go

# Maintenance commands
.PHONY: tidy
tidy:
	cd shared && $(GO) mod tidy
	cd services/user-service && $(GO) mod tidy
	cd api-gateway && $(GO) mod tidy

.PHONY: fmt
fmt:
	cd shared && $(GO) fmt ./...
	cd services/user-service && $(GO) fmt ./...
	cd api-gateway && $(GO) fmt ./...

.PHONY: clean
clean:
	rm -rf bin/
	cd "$(REPO_ROOT)" && $(DOCKER_COMPOSE) down -v

# Help command
.PHONY: help
help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@echo "  up            Start infrastructure in background"
	@echo "  down          Stop infrastructure"
	@echo "  restart       Restart infrastructure"
	@echo "  logs          Follow infrastructure logs"
	@echo "  infra-setup   Create .env and start postgres/redis/redpanda"
	@echo "  migrate       Apply SQL migrations inside postgres (compose running)"
	@echo "  stack         compose build, compose up -d, then migrate"
	@echo "  generate-data Run scripts/generate_test_data.py → seed_data.sql + test_trades_1000.json (and ledger testdata copy)"
	@echo "  seed-db       Load repo-root seed_data.sql (DB_USER=$(DB_USER) DB_NAME=$(DB_NAME); override on cmd line)"
	@echo "  generate-seed-everything  Regenerate seed SQL/JSON (Go bcrypt via cmd/genhash) then load into Postgres"
	@echo "  seed-all      Alias for generate-seed-everything"
	@echo "  test-generated-data  Regenerate data then run tax-, ledger-, portfolio-service tests that use it"
	@echo "  codegen       Run go generate across project modules"
	@echo "  codegen-user  Run mocks + OpenAPI + protobuf generation for user-service"
	@echo "  codegen-openapi  Regenerate api/dto/types_gen.go from user-service.yaml"
	@echo "  codegen-proto    Generate protobuf event contracts for user-service"
	@echo "  build         Build docker containers"
	@echo "  build-local   Build binaries locally in bin/"
	@echo "  test          Run all tests (use module paths; plain go test ./... at repo root fails with go.work)"
	@echo "  test-user     Run tests specifically for user-service"
	@echo "  test-integration  Repository integration tests (-tags=integration, needs USER_SERVICE_INTEGRATION_DB_URL)"
	@echo "  test-e2e      Start core services and run an end-to-end pipeline -> ledger -> tax -> books check"
	@echo "  tidy          Clean up go modules"
	@echo "  fmt           Format all code"
	@echo "  clean         Remove binaries and docker volumes"
