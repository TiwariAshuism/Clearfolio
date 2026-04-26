# Makefile for Crypto App

# Variables
DOCKER_COMPOSE = docker-compose
GO = go
SERVICES_DIR = services
USER_SERVICE = github.com/ashutoshkumar/crypto-app/services/user-service
API_GATEWAY = github.com/ashutoshkumar/crypto-app/api-gateway

.PHONY: all
all: build

# Infrastructure commands
.PHONY: up
up:
	$(DOCKER_COMPOSE) up -d

.PHONY: down
down:
	$(DOCKER_COMPOSE) down

.PHONY: restart
restart: down up

.PHONY: logs
logs:
	$(DOCKER_COMPOSE) logs -f

.PHONY: infra-setup
infra-setup:
	bash scripts/setup.sh

.PHONY: migrate
migrate:
ifeq ($(OS),Windows_NT)
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/migrate.ps1
else
	bash scripts/migrate.sh
endif

.PHONY: generate-data
generate-data:
	python3 scripts/generate_test_data.py
	cp test_trades_1000.json services/ledger-service/testdata/

.PHONY: seed-db
seed-db:
	@echo "Seeding database with generated test data..."
	$(DOCKER_COMPOSE) exec -T postgres psql -U $${DB_USER:-user} -d $${DB_NAME:-crypto_db} -f - < seed_data.sql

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
	$(DOCKER_COMPOSE) build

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
	$(DOCKER_COMPOSE) down -v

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
	@echo "  migrate       Apply SQL migrations inside postgres"
	@echo "  generate-data Run the Python script to generate 1000 user trade dataset"
	@echo "  seed-db       Populate the database with the generated test data"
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
