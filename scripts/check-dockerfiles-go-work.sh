#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

GO_WORK="${ROOT_DIR}/go.work"

if [[ ! -f "${GO_WORK}" ]]; then
  echo "go.work not found at ${GO_WORK}" >&2
  exit 1
fi

modules=()
in_use_block=0
while IFS= read -r line; do
  line="${line#"${line%%[![:space:]]*}"}"
  if [[ "${line}" == "use (" ]]; then
    in_use_block=1
    continue
  fi
  if [[ "${in_use_block}" -eq 1 && "${line}" == ")" ]]; then
    in_use_block=0
    continue
  fi
  if [[ "${in_use_block}" -eq 1 && "${line}" == ./* ]]; then
    modules+=("${line#./}")
  fi
done < "${GO_WORK}"

dockerfiles=(
  "${ROOT_DIR}/api-gateway/Dockerfile"
  "${ROOT_DIR}/services/user-service/Dockerfile"
  "${ROOT_DIR}/services/ledger-service/Dockerfile"
  "${ROOT_DIR}/services/pipeline-service/Dockerfile"
  "${ROOT_DIR}/services/tax-service/Dockerfile"
  "${ROOT_DIR}/services/insights-service/Dockerfile"
  "${ROOT_DIR}/services/notification-service/Dockerfile"
  "${ROOT_DIR}/services/portfolio-service/Dockerfile"
  "${ROOT_DIR}/services/price-service/Dockerfile"
)

missing=0

for df in "${dockerfiles[@]}"; do
  [[ -f "${df}" ]] || continue
  echo "Checking $(basename "$(dirname "${df}")")/Dockerfile"

  for m in "${modules[@]}"; do
    # shared is copied in all dockerfiles already as shared/go.mod+go.sum
    if [[ "${m}" == "shared" ]]; then
      continue
    fi

    mod_line="COPY ${m}/go.mod"
    if ! grep -q "${mod_line}" "${df}"; then
      echo "  MISSING: ${mod_line} (from go.work)"
      missing=1
    fi
  done
done

if [[ "${missing}" -ne 0 ]]; then
  echo
  echo "One or more Dockerfiles are missing module COPY lines required by go.work." >&2
  echo "Fix: add the missing 'COPY <module>/go.mod ...' lines in the Dockerfile module-cache section." >&2
  exit 2
fi

echo "OK: Dockerfiles include go.work modules."

