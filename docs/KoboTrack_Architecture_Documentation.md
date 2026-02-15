# KoboTrack Architecture Documentation

## Overview
KoboTrack is a Go + React system that reconciles mobile money payments to school fees. The backend exposes a REST API, and the frontend is a single-file React app.

## Components
- **Frontend:** `c:\Final\kobotrack-frontend\src\App.js`
- **Backend:** `c:\Final\kobotrack\main.go` + `internal/*`
- **Database:** SQL Server, schema in `c:\Final\database\schema.sql`

## Core Design Principles
- **Ledger-first accounting:** balances are derived from ledger entries, not stored.
- **Immutability:** ledger updates are append-only.
- **Atomicity:** allocation/unallocation uses SERIALIZABLE transactions.
- **Idempotency:** payment imports skip duplicate `transaction_ref`.

## Data Flow (High Level)
1. CSV payments imported into `payments` table.
2. AI matching suggests allocations.
3. Allocation writes:
   - `allocations` record
   - ledger entry
   - updates charge/payment status
4. Reports query aggregated data for export and review.

## Security
- JWT authentication
- Role-based access (admin, accountant, viewer)
- Rate limiting for login
- Password complexity validation
- Sentry error monitoring

## Reports
Reports are generated server-side and returned as JSON or XLSX:
- Payment summary
- Outstanding balances
- Collection rate
- Reconciliation summary

## File Structure (Key Paths)
```
c:\Final\kobotrack\
  main.go
  internal\
    handler\
    service\
    repository\
    middleware\
    export\
```

**Last updated:** 2026-02-07
