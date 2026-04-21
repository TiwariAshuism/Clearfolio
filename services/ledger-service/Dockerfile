# Build from repository root:
#   docker build -f services/ledger-service/Dockerfile .
# syntax=docker/dockerfile:1.7
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Copy only module files first to maximize Docker cache hits.
COPY go.work go.work.sum ./
COPY shared/go.mod shared/go.sum ./shared/
COPY api-gateway/go.mod api-gateway/go.sum ./api-gateway/
COPY services/user-service/go.mod services/user-service/go.sum ./services/user-service/
COPY services/ledger-service/go.mod services/ledger-service/go.sum ./services/ledger-service/
COPY services/pipeline-service/go.mod services/pipeline-service/go.sum ./services/pipeline-service/
COPY services/tax-service/go.mod services/tax-service/go.sum ./services/tax-service/
COPY services/insights-service/go.mod ./services/insights-service/go.mod
COPY services/notification-service/go.mod ./services/notification-service/go.mod
COPY services/portfolio-service/go.mod ./services/portfolio-service/go.mod
COPY services/price-service/go.mod ./services/price-service/go.mod

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    cd services/ledger-service && go mod download

# Now copy the rest of the source.
COPY shared ./shared
COPY services/ledger-service ./services/ledger-service
COPY api-gateway ./api-gateway
COPY services/user-service ./services/user-service
COPY services/pipeline-service ./services/pipeline-service
COPY services/tax-service ./services/tax-service
COPY services/insights-service ./services/insights-service
COPY services/notification-service ./services/notification-service
COPY services/portfolio-service ./services/portfolio-service
COPY services/portfolio-service ./services/portfolio-service

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    cd services/ledger-service && CGO_ENABLED=0 go build -o /ledger-service ./cmd/main.go

FROM alpine:latest

WORKDIR /

COPY --from=builder /ledger-service /ledger-service

EXPOSE 8082

ENTRYPOINT ["/ledger-service"]

