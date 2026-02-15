# Deployment Rollback Runbook (KoboTC)

## Purpose
Safely roll back backend/frontend deployments when critical issues are detected.

## Rollback Triggers
1. Sustained 5xx spike after release.
2. Authentication failures increase materially.
3. Payment webhook processing errors or missed callbacks.
4. Tenant isolation/security regression.

## Preconditions
1. Previous known-good backend binary/image available.
2. Previous known-good frontend build available.
3. DB migration strategy known for this release:
   - backward compatible
   - or requires DB rollback plan

## Standard Rollback Steps
1. Freeze release:
   - stop new deployments
   - notify stakeholders
2. Route traffic protection:
   - enable maintenance page or drain traffic
3. Backend rollback:
   - deploy previous stable version
   - verify `/health` and auth login
4. Frontend rollback:
   - redeploy previous static bundle
   - invalidate CDN cache if used
5. Database decision:
   - if migrations were backward compatible, keep DB as-is
   - if not backward compatible, execute DB restore plan from backup runbook
6. Smoke tests:
   - login/logout
   - users/schools list (role scoped)
   - payments and reconciliation pages
   - parent portal payments/receipts
7. Re-open traffic gradually and monitor.

## Verification Checklist
1. Error rate back to baseline.
2. P95 latency acceptable.
3. Webhook success rate normal.
4. No auth token/session anomalies.
5. No cross-tenant data access anomalies.

## Post-Rollback Actions
1. Incident summary with timeline.
2. Root cause analysis ticket.
3. Fix-forward plan with test additions.
4. Update release checklist to prevent recurrence.

