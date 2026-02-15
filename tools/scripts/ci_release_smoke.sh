#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"

echo "Running CI release smoke checks..."

required_files=(
  "docs/RELEASE_SMOKE_CHECKLIST.md"
  "docs/BACKUP_RESTORE_RUNBOOK.md"
  "docs/BACKUP_RESTORE_DRILL_RECORD.md"
  "docs/DEPLOYMENT_ROLLBACK_RUNBOOK.md"
  "docs/ALERTING_BASELINE.md"
  "ops/prometheus/kobotc-alert-rules.yml"
)

for file in "${required_files[@]}"; do
  if [[ ! -f "${ROOT_DIR}/${file}" ]]; then
    echo "Missing required release file: ${file}"
    exit 1
  fi
done

if ! grep -q "## CI Automated Gates" "${ROOT_DIR}/docs/RELEASE_SMOKE_CHECKLIST.md"; then
  echo "Release checklist is missing 'CI Automated Gates' section"
  exit 1
fi

echo "Release smoke checks passed."
