#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

MODULES=(
  "api-gateway"
  "shared"
)

echo "Running user-service code generation (mocks + OpenAPI + protobuf)"
bash "$ROOT_DIR/scripts/codegen-user.sh"

for module in "${MODULES[@]}"; do
  if [[ -f "$module/go.mod" ]]; then
    echo "Running go generate in $module"
    (
      cd "$module"
      go generate ./...
    )
  fi
done

echo "Code generation completed."
