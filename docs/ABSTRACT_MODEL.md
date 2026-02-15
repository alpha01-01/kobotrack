# Abstract model (Option A): Schools + SMEs

## Overview

One product serves **schools** (students, charges, parents) and **SMEs** (customers, invoices, payers) via a single abstract domain:

| Concept    | School        | SME / Business   |
|-----------|----------------|------------------|
| **Account**  | Student       | Customer         |
| **Obligation** | Charge (fee) | Invoice          |
| **Contact**  | Parent (payer) | Payer / contact  |

Same engine: payments, allocations, ledger, reconciliation.

## Database

- **schools** – add `organization_type` (`school` \| `business`).
- **accounts** – id, school_id, account_type (student \| customer), account_code, first_name, last_name, phone_number, contact_phone, class_name (nullable), legacy_student_id.
- **obligations** – id, account_id, obligation_code, amount, description, term (nullable), due_date (nullable), status, legacy_charge_id.
- **allocations** – keep charge_id; add obligation_id (same value after migration).
- **ledger** – account_id references accounts; add obligation_id.
- **parent_sessions** – add account_id; keep student_id during transition.

Migration: `database/migration_002_abstract_model.sql`. Students and charges tables are **kept** until backend is fully switched; then they can be dropped or replaced by views.

## Backend (Go)

- **Domain:** `Account`, `Obligation` (and existing Allocation, Payment, Ledger).
- **Repositories:** AccountRepository, ObligationRepository (read/write accounts and obligations).
- **Services / handlers:** Use accounts and obligations; expose “students” / “charges” as school-specific labels where needed.

## Frontend

- **Org type:** On create/login, organization is school or business.
- **Labels:** “Students” / “Charges” / “Parents” for school; “Customers” / “Invoices” / “Payers” for business.
- **Flows:** Same screens, different copy and optional fields (e.g. class/term for school, due date for business).

## Rollout

1. Run migration 002 (adds tables and columns; migrates data).
2. Refactor backend to use Account/Obligation; keep student/charge compatibility layer if needed.
3. Add org type to API and frontend; switch UI labels by type.
4. (Later) Drop students/charges or replace with views; remove legacy IDs.
