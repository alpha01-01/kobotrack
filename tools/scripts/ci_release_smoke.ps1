$ErrorActionPreference = "Stop"

$root = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)

Write-Host "Running release smoke checks (PowerShell)..."

$requiredFiles = @(
  "docs/RELEASE_SMOKE_CHECKLIST.md",
  "docs/BACKUP_RESTORE_RUNBOOK.md",
  "docs/BACKUP_RESTORE_DRILL_RECORD.md",
  "docs/DEPLOYMENT_ROLLBACK_RUNBOOK.md",
  "docs/ALERTING_BASELINE.md",
  "ops/prometheus/kobotc-alert-rules.yml"
)

foreach ($file in $requiredFiles) {
  $full = Join-Path $root $file
  if (-not (Test-Path $full)) {
    Write-Error "Missing required release file: $file"
  }
}

$checklist = Get-Content (Join-Path $root "docs/RELEASE_SMOKE_CHECKLIST.md") -Raw
if ($checklist -notmatch "## CI Automated Gates") {
  Write-Error "Release checklist is missing 'CI Automated Gates' section"
}

Write-Host "Release smoke checks passed."

