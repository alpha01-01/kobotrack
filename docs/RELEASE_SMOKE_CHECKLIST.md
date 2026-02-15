# Release Smoke Checklist

Use this checklist for each production release candidate.

## CI Automated Gates

- [x] Backend unit/integration tests pass (`go test ./...` in `kobotrack`)
- [x] Frontend production build passes (`npm run build` in `kobotrack-frontend`)
- [x] Release runbooks exist:
  - `docs/BACKUP_RESTORE_RUNBOOK.md`
  - `docs/DEPLOYMENT_ROLLBACK_RUNBOOK.md`
  - `docs/ALERTING_BASELINE.md`

## Manual Pre-Release Smoke

- [ ] Apply latest DB migration in staging
- [ ] Login as `system_admin`, `admin`, `accountant`, and `viewer`
- [ ] Create school (system admin), create user (admin/system_admin), verify role restrictions
- [ ] Import or webhook one payment and verify it appears in reconciliation
- [ ] Allocate payment and confirm reports reflect the allocation
- [ ] Download parent statement PDF
- [ ] Confirm `/health` and `/metrics` return success

## Manual Post-Deploy Smoke

- [ ] Verify auth success/failure metrics are flowing
- [ ] Verify webhook success/duplicate/failure metrics are flowing
- [ ] Trigger rollback criteria review (5xx spike/auth failures/webhook failures)

