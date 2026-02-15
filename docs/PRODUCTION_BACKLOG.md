# Production Backlog (Fast Track)

## P0 (New - Role UX and Sysadmin Scope)

1. `RBAC-UI-001` Sysadmin can edit schools and users from frontend  
Owner: Backend + Frontend  
Estimate: 1.5 days  
Dependencies: existing school/user APIs (add update endpoints if missing)  
Status: Done  
Notes: Add edit actions in Sysadmin views for Schools and Users, with role-safe validation.

2. `RBAC-UI-002` Admin can edit users within own organization only  
Owner: Backend + Frontend  
Estimate: 1 day  
Dependencies: `RBAC-UI-001`  
Status: Done  
Notes: Admin must be blocked from editing users outside their `school_id`; Sysadmin remains global.

3. `DASH-001` Sysadmin dashboard should support cross-school view (not default school only)  
Owner: Backend + Frontend  
Estimate: 1.5 days  
Dependencies: dashboard aggregation/scoping query updates  
Status: Done  
Notes: Align with Reports behavior by adding school selector (or “All schools”) for Sysadmin.

4. `AUTH-UX-001` Professional tenant login split (staff vs portal/customer)  
Owner: Backend + Frontend  
Estimate: 1 day  
Dependencies: host routing/reverse proxy config  
Status: Done  
Notes: Neutral portal endpoints (`/api/portal/*`), host-based org detection, cross-host switch logic, and deployment docs for `staff.<tenant>` / `portal.<tenant>` routing are in place.

## P0 (Do First)

1. `SEC-001` Enforce `system_admin` role constraint in all environments  
Owner: Backend  
Estimate: 0.5 day  
Dependencies: none  
Status: Done (migration added: `database/migration_003_system_admin_role.sql`)

2. `SEC-002` Tenant isolation and role-guard tests  
Owner: Backend  
Estimate: 1 day  
Dependencies: none  
Status: Done  
Notes: Added coverage for role middleware, report school scoping (including non-platform override prevention), auth permission matrix, and user repository school-scoped queries.

3. `PAY-001` Payment webhook signature verification  
Owner: Backend  
Estimate: 1 day  
Dependencies: gateway docs/secret config  
Status: Done

4. `PAY-002` Webhook idempotency and replay safety  
Owner: Backend  
Estimate: 1.5 days  
Dependencies: `PAY-001`  
Status: Done  
Notes: Added in-flight duplicate suppression in webhook ledger (`processing` -> skip), endpoint-level replay tests, and DB-level provider+transaction uniqueness migration (`migration_006_payment_replay_guard.sql`).

5. `OPS-001` Backup + restore drill runbook  
Owner: DevOps  
Estimate: 1 day  
Dependencies: infra access  
Status: In progress  
Notes: Runbook hardened with drill evidence template (`docs/BACKUP_RESTORE_DRILL_RECORD.md`) and SQL validation script (`tools/scripts/restore_drill_validate.sql`); pending execution in staging/prod and evidence capture.

6. `OPS-002` Alerts for payment/auth failures and 5xx spikes  
Owner: DevOps  
Estimate: 1 day  
Dependencies: logging/metrics sink  
Status: In progress  
Notes: Baseline alert definitions documented and starter Prometheus rules file added (`ops/prometheus/kobotc-alert-rules.yml`); pending deployment to monitoring stack and test-fire validation.

## P1 (Launch-Critical)

1. `PAR-001` Parent payment-history PDF export (all payments)  
Owner: Backend + Frontend  
Estimate: 1.5 days  
Dependencies: PDF templates  
Status: Todo

2. `BRAND-001` School branding (name/logo/colors) per tenant  
Owner: Backend + Frontend  
Estimate: 2 days  
Dependencies: school settings model  
Status: Todo

3. `BILL-001` Subscription billing foundation for schools  
Owner: Backend  
Estimate: 3 days  
Dependencies: plan model + payment method  
Status: Todo

4. `QA-001` Pilot UAT with 2 schools and bug triage  
Owner: Product + QA  
Estimate: 2 days  
Dependencies: P0 complete  
Status: Todo

## First 72 Hours

1. Apply migration `database/migration_003_system_admin_role.sql` in dev/staging.
2. Complete tenant isolation tests (admin/school scoping for users, schools, reports).
3. Implement webhook signature verification (`PAY-001`).
4. Apply `database/migration_006_payment_replay_guard.sql` in staging/prod and verify replay tests in CI.

## Go/No-Go Gate

1. No critical security findings.
2. Tenant isolation tests all passing.
3. Payment webhook replay tests passing.
4. Backup restore drill successful.
5. Alerts configured and firing in test.
