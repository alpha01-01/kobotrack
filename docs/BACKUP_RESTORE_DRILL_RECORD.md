# Backup/Restore Drill Record Template

Use this after each monthly restore drill.

## Drill Metadata
- Date (UTC):
- Environment:
- Operator:
- Backup file:
- Backup timestamp:
- Target restored DB name:

## Step Timings
- Backup start:
- Backup finish:
- VERIFYONLY start:
- VERIFYONLY finish:
- Restore start:
- Restore finish:
- Total drill duration:

## Command Evidence
- Backup command output:
- VERIFYONLY output:
- Restore command output:
- Validation script output (`tools/scripts/restore_drill_validate.sql`):
- API health check (`GET /health`) output:

## Validation Checklist
- [ ] `schools` row count captured
- [ ] `users` row count captured
- [ ] `payments` row count captured
- [ ] `obligations` row count captured
- [ ] `allocations` row count captured
- [ ] Staff login smoke pass
- [ ] Portal/customer login smoke pass
- [ ] Reports load smoke pass

## Outcome
- Drill result: `PASS` / `FAIL`
- RPO observed:
- RTO observed:
- Issues found:
- Corrective actions:
- Owner + due date:

