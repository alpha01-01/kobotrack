# Backup and Restore Runbook (KoboTC)

## Purpose
Provide a repeatable backup and restore procedure for the KoboTC SQL Server database.

## Scope
- Database: `KoboTC`
- Environment: staging/production
- Owner: DevOps + Backend

## Preconditions
1. SQL Server service is healthy.
2. Service account has read/write access to backup directory.
3. Maintenance window approved for restore drills.

## Backup Procedure
1. Confirm DB connectivity:
   - `sqlcmd -S <server> -Q "SELECT @@SERVERNAME, DB_NAME();"`
2. Run full backup:
   - `sqlcmd -S <server> -Q "BACKUP DATABASE [KoboTC] TO DISK = N'<backup_path>\\KoboTC_full_<yyyyMMdd_HHmm>.bak' WITH INIT, COMPRESSION, CHECKSUM, STATS = 10;"`
3. Verify backup:
   - `sqlcmd -S <server> -Q "RESTORE VERIFYONLY FROM DISK = N'<backup_file>.bak';"`
4. Record metadata:
   - backup file path
   - timestamp
   - operator
   - VERIFYONLY result
5. Save evidence in:
   - `docs/BACKUP_RESTORE_DRILL_RECORD.md`

## Restore Drill Procedure (Non-Prod First)
1. Identify target DB:
   - preferred: `KoboTC_RestoreDrill`
2. Restore:
   - `sqlcmd -S <server> -Q "RESTORE DATABASE [KoboTC_RestoreDrill] FROM DISK = N'<backup_file>.bak' WITH REPLACE, RECOVERY, STATS = 10;"`
3. Post-restore checks:
   - row counts on core tables (`schools`, `users`, `payments`, `obligations`, `allocations`)
   - run SQL validation script:
     - `sqlcmd -S <server> -d KoboTC_RestoreDrill -i c:\Final\tools\scripts\restore_drill_validate.sql`
   - login flow sanity check
   - API health check `/health`
4. Capture evidence:
   - command outputs
   - validation checklist
   - elapsed restore time

## Production Restore (Emergency)
1. Announce outage and enable maintenance mode.
2. Stop API services writing to DB.
3. Restore latest validated backup to production DB.
4. Run schema compatibility checks/migrations if needed.
5. Smoke test critical flows:
   - auth
   - payments list
   - reconciliation list
   - parent portal
6. Re-enable traffic and monitor error/latency dashboards.

## RPO/RTO Targets
- Target RPO: <= 24 hours (daily full backup minimum)
- Target RTO: <= 2 hours (restore + smoke test)

## Frequency
- Full backup: daily
- Restore drill: at least monthly

## Drill Artifact
- Use `docs/BACKUP_RESTORE_DRILL_RECORD.md` to capture each drill run and sign-off.
