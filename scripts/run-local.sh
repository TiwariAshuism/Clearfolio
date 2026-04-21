#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

if [[ -f ".env" ]]; then
  # shellcheck disable=SC1091
  set -a
  source ".env"
  set +a
fi

command -v go >/dev/null 2>&1 || {
  echo "go is required (not found in PATH)" >&2
  exit 1
}

command -v psql >/dev/null 2>&1 || {
  echo "psql is required for local migrations (not found in PATH)." >&2
  echo "Install Postgres client tools (e.g. via Homebrew: brew install libpq)." >&2
  exit 1
}

DB_HOST="${DB_HOST:-localhost}"
DB_PORT="${DB_PORT:-5432}"
DB_USER="${DB_USER:-user}"
DB_PASSWORD="${DB_PASSWORD:-password}"
DB_NAME="${DB_NAME:-crypto_db}"

export PGPASSWORD="$DB_PASSWORD"

echo "Applying migrations to ${DB_USER}@${DB_HOST}:${DB_PORT}/${DB_NAME} (local psql)"
shopt -s nullglob
MIGRATIONS=(shared/db/migrations/*.sql)
shopt -u nullglob

if [[ ${#MIGRATIONS[@]} -eq 0 ]]; then
  echo "No migration files found in shared/db/migrations"
else
  for migration in "${MIGRATIONS[@]}"; do
    echo "  - $migration"
    psql \
      -h "$DB_HOST" \
      -p "$DB_PORT" \
      -U "$DB_USER" \
      -d "$DB_NAME" \
      -v ON_ERROR_STOP=1 \
      -f "$migration" >/dev/null
  done
  echo "Migrations applied."
fi

echo "Starting services locally (Ctrl+C to stop all)..."

pids=()
cleanup() {
  echo
  echo "Stopping services..."
  for pid in "${pids[@]:-}"; do
    kill "$pid" >/dev/null 2>&1 || true
  done
  wait >/dev/null 2>&1 || true
}
trap cleanup INT TERM EXIT

# user-service
(
  export HTTP_PORT="${USER_HTTP_PORT:-8081}"
  export METRICS_PORT="${USER_METRICS_PORT:-2121}"
  go run ./services/user-service/cmd/main.go
) &
pids+=("$!")

# ledger-service
(
  export HTTP_PORT="${LEDGER_HTTP_PORT:-8082}"
  go run ./services/ledger-service/cmd/main.go
) &
pids+=("$!")

# pipeline-service (also starts upload server on UPLOAD_PORT)
(
  export HTTP_PORT="${PIPELINE_HTTP_PORT:-8083}"
  export UPLOAD_PORT="${PIPELINE_UPLOAD_PORT:-8084}"
  go run ./services/pipeline-service/cmd/main.go
) &
pids+=("$!")

# api-gateway
(
  export HTTP_PORT="${GATEWAY_HTTP_PORT:-8080}"
  # api-gateway reads USER_SERVICE_URL from env; default from .env.example is fine.
  go run ./api-gateway/cmd/main.go
) &
pids+=("$!")

echo "user-service   : http://localhost:${USER_HTTP_PORT:-8081}"
echo "ledger-service : http://localhost:${LEDGER_HTTP_PORT:-8082}"
echo "pipeline       : http://localhost:${PIPELINE_HTTP_PORT:-8083}"
echo "pipeline upload: http://localhost:${PIPELINE_UPLOAD_PORT:-8084}"
echo "api-gateway    : http://localhost:${GATEWAY_HTTP_PORT:-8080}"

wait

