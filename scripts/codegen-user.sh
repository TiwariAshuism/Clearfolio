#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
USER_SERVICE_DIR="$ROOT_DIR/services/user-service"
PROTO_DIR="$USER_SERVICE_DIR/api/proto"

BUF_BIN=""
if command -v buf >/dev/null 2>&1; then
  BUF_BIN="$(command -v buf)"
elif [[ -x "$HOME/go/bin/buf" ]]; then
  BUF_BIN="$HOME/go/bin/buf"
fi

echo "Running go generate for user-service (mocks + OpenAPI DTO types from api/openapi)"
(
  cd "$USER_SERVICE_DIR"
  go generate ./...
)

echo "Generating protobuf contracts"
if [[ -n "$BUF_BIN" ]]; then
  (
    cd "$PROTO_DIR"
    "$BUF_BIN" generate
  )
elif command -v docker >/dev/null 2>&1 && docker info >/dev/null 2>&1; then
  docker run --rm \
    -v "$ROOT_DIR:/workspace" \
    -w /workspace/services/user-service/api/proto \
    bufbuild/buf:1.51.0 generate
else
  echo "Warning: buf is not installed and docker daemon is unavailable; skipped protobuf generation"
fi

echo "User-service code generation completed."
