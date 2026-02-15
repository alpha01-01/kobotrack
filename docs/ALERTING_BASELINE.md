# Alerting Baseline (Pre-Production)

## Scope
Applies to metrics exposed by `GET /metrics` in KoboTC backend.

Prometheus starter rules file:
- `ops/prometheus/kobotc-alert-rules.yml`

## Required Alerts (P0)

1. `AuthTokenValidationFailuresSpike`
- Metric: `kobotc_auth_token_validation_failed_total`
- Condition: increase > 50 in 5 minutes
- Severity: High
- Action: investigate token expiry/session store/auth middleware behavior

2. `AuthForbiddenSpike`
- Metric: `kobotc_auth_forbidden_total`
- Condition: increase > 100 in 10 minutes
- Severity: Medium
- Action: check role misconfiguration/RBAC regression

3. `WebhookSignatureFailed`
- Metric: `kobotc_webhook_signature_failed_total`
- Condition: increase > 5 in 5 minutes
- Severity: Critical
- Action: verify webhook secret/config and source IP expectations

4. `WebhookProcessingFailed`
- Metric: `kobotc_webhook_processing_failed_total`
- Condition: increase > 5 in 5 minutes
- Severity: Critical
- Action: inspect webhook_events table, payment insert path, DB health

5. `WebhookDuplicateRateAbnormal`
- Metric pair:
  - `kobotc_webhook_duplicate_ignored_total`
  - `kobotc_webhook_processed_total`
- Condition: duplicates > processed for 15 minutes
- Severity: Medium
- Action: inspect upstream retries/replay storms

6. `WebhookNoProcessedPayments`
- Metric: `kobotc_webhook_processed_total`
- Condition: no increase for 60 minutes during business hours
- Severity: Medium
- Action: check provider connectivity and callback endpoint availability

## Optional Alerts (P1)

1. `AuthMissingHeaderAnomaly`
- Metric: `kobotc_auth_missing_header_total`
- Condition: increase > 200 in 10 minutes
- Severity: Low

2. `AuthInvalidHeaderFormatAnomaly`
- Metric: `kobotc_auth_invalid_header_format_total`
- Condition: increase > 100 in 10 minutes
- Severity: Low

## Dashboard Panels (Minimum)

1. Auth anomalies over time:
- missing header
- invalid header format
- token validation failed
- unauthorized
- forbidden

2. Webhook outcomes over time:
- processed
- duplicate ignored
- signature failed
- payload invalid
- processing failed

## Pre-Go-Live Validation

1. Fire a test alert for each P0 rule.
2. Confirm on-call notification route works.
3. Confirm runbook link is attached to each alert:
- `docs/BACKUP_RESTORE_RUNBOOK.md`
- `docs/DEPLOYMENT_ROLLBACK_RUNBOOK.md`
