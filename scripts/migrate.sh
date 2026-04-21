#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

if command -v docker-compose >/dev/null 2>&1; then
  COMPOSE_CMD="docker-compose"
else
  COMPOSE_CMD="docker compose"
fi

DB_USER="${DB_USER:-user}"
DB_NAME="${DB_NAME:-crypto_db}"

shopt -s nullglob
MIGRATIONS=(shared/db/migrations/*.sql)
shopt -u nullglob

if [[ ${#MIGRATIONS[@]} -eq 0 ]]; then
  echo "No migration files found in shared/db/migrations"
  exit 0
fi

for migration in "${MIGRATIONS[@]}"; do
  echo "Applying migration: $migration"
  $COMPOSE_CMD -f docker-compose.yaml exec -T postgres \
    psql -U "$DB_USER" -d "$DB_NAME" -v ON_ERROR_STOP=1 -f - < "$migration"
done

echo "Migrations applied successfully."
