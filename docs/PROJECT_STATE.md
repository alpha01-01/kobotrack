# KoboTrack - Project State Document (Updated)
**Last Updated:** February 7, 2026  
**Status:** Phase 5 (Parent Portal) implemented; Phase 3 (UX Polish) complete

---

## Project Overview
**Name:** KoboTrack - Financial Reconciliation System for Schools  
**Purpose:** Automate reconciliation of Mobile Money payments to school fees in Ghana  
**Target Users:** School administrators, accountants, parents  
**Tech Stack:** Go 1.21 (backend), React 18 (frontend), SQL Server 2019+, Hubtel/Twilio APIs

---

## What’s Already Built (Current Codebase)

### Backend (Go) - `c:\Final\kobotrack\`
- Authentication system (JWT tokens, bcrypt passwords, 24hr sessions)
- Role-based authorization (admin, accountant, viewer)
- User management (CRUD operations, password hashing)
- Student management (CRUD with balance calculations)
- Charge management (individual + bulk creation)
- Payment import (CSV parsing for MTN/Vodafone/AirtelTigo)
- Idempotency (duplicate payment prevention via transaction_ref)
- AI reconciliation engine (confidence scoring algorithm)
- Atomic allocation service (SERIALIZABLE transactions)
- Ledger system (append-only, immutable via trigger in schema)
- Receipt generation (HTML to PDF)
- SMS notifications (Hubtel integration, async goroutines)
- WhatsApp bot (Twilio integration, balance queries)
- Audit logging (security-sensitive actions tracked)
- CORS middleware (configurable origin)
- Health check endpoint (`/health`)
- Rate limiting middleware (5 failed login attempts = 30min IP block)
- Error monitoring (Sentry integration with panic recovery)
- Password complexity validation (12+ chars, upper/lower/digit/special, common password blacklist, email substring check)
- Session inactivity tracking (single inactivity duration, not role-based)
- Parent portal authentication (parent sessions, multi-child support)

### Frontend (React) - `c:\Final\kobotrack-frontend\src\App.js`
- Single-file React app (all views in one file)
- Authentication flow (login, logout, session management)
- Dashboard view (stats cards)
- Student list/create/view
- Charge list/create (individual + bulk for entire class)
- Payment list/import (CSV upload UI)
- Reconciliation view (AI match suggestions with confidence scores)
- Allocation UI (one-click allocation from suggestions)
- Receipt generation (PDF download button)
- Bulk operations view (class-wide charge creation)
- Tailwind classes via CDN (see `public/index.html`)
- Parent portal UI (login, balance, payments, receipts, WhatsApp statement)
- Staff/Parent separation via `/staff` and `/parent` paths

### Database (SQL Server) - `c:\Final\database\schema.sql`
- Core tables: **schools**, users (with school_id), sessions, parent_sessions, audit_log, students (with school_id), charges, payments (with school_id), allocations, payment_credits (reserved for later), ledger
- Views: vw_student_balances (includes school_id), vw_charge_details, vw_payment_details (includes school_id)
- **Migration:** Run `database/migration_001_schools.sql` on existing databases to add schools and school_id columns
- Immutability trigger on ledger (prevents UPDATE/DELETE)
- Indexes: transaction_ref, sender_phone, parent_phone, token
- Seed scripts: `c:\Final\database\seed.sql` and `c:\Final\kobotrack\seed_users.go`

### Documentation (Docs Folder)
Markdown docs in `c:\Final\docs\`:
- KoboTrack_Quick_Start_Guide.md
- KoboTrack_Architecture_Documentation.md
- KoboTrack_Admin_Guide.md
- KoboTrack_Accountant_Guide.md
- KoboTrack_Parent_Guide.md
- KoboTrack_API_Documentation.md
- KoboTrack_Deployment_Guide.md
- KoboTrack_SME_Scaling_Roadmap.md
- KoboTrack_Testing_QA_Guide.md

---

## Reports & Analytics (Phase 4) - Implemented
- Payment summary report (by date range, class, term)
- Outstanding balance report (who owes what)
- Collection rate dashboard (% of fees paid)
- Reconciliation summary (match rate, avg confidence)
- Monthly collection report (grouped by class/term/student)
- Payment trends (collections over time)
- Export to Excel for all report types

Note: If export routes return 404, restart the Go backend so new routes are loaded.

---

## Phase 3: UX Polish (Implemented)
- Loading indicators (CSV import, AI matching, report loads)
- Confirmation dialogs (delete, unallocate, destructive actions)
- Pagination (students, charges, payments, reports)
- Toast notifications (stacked success/error/info)

---

## Phase 5: Parent Portal (Implemented)
- Parent login (phone + optional student ID)
- Multi-child selection (switch between children)
- Balance view (per child)
- Payment history
- Download past receipts (parent-scoped receipt URLs)
- Request statement via WhatsApp
- **Make payment (MoMo):** Initiate Hubtel checkout from portal; webhook records payment for reconciliation
- **Payment statement PDF:** Single HTML statement (print/save as PDF)
- **WhatsApp notifications:** Auto-send to parent when staff allocate a payment to their child’s charge

---

## Advanced Reconciliation (Implemented)
- Batch auto-allocation (80%+ confidence)
- Split payments (allocate one payment to multiple charges)

---

## Multi-School Support (Phase 1 – Implemented)
- **School entity:** `schools` table; `school_id` on users, students, payments
- **Default school:** New installs and migration seed a default school; existing data is assigned to it
- **Scoping:** All staff data (dashboard, students, charges, payments, reconciliation, import, user list) is filtered by the logged-in user’s `school_id`
- **School API:** `GET /api/schools` (list), `POST /api/admin/schools` (create school – admin only)
- **Parent/Webhook:** Parent initiate-payment and Hubtel webhook set/parse school from payment reference

---

## File Structure (Actual)
```
c:\Final\
  database\
    schema.sql
    seed.sql
  docs\
    (Word and markdown docs)
  kobotrack\
    main.go
    internal\
      config\
      database\
      domain\
      export\
      handler\
      jobs\
      logging\
      middleware\
      repository\
      sentryutil\
      service\
      validator\
    seed_users.go
  kobotrack-frontend\
    public\
      index.html  # Tailwind via CDN
    src\
      App.js
      index.js
      index.css
    package.json
```

---

## Environment Variables (.env)
```bash
# Database (Windows Auth for local dev)
DB_SERVER=AB3K33\AB3EXPRESS
DB_PORT=1433
DB_DATABASE=KoboTC
DB_TRUSTED_CONNECTION=true

# For production (SQL Auth):
# DB_USER=sa
# DB_PASSWORD=YourPassword
# DB_TRUSTED_CONNECTION=false

# Server
SERVER_PORT=8080
CORS_ORIGIN=http://localhost:3000

# SMS (Hubtel - Ghana)
HUBTEL_API_KEY=your_key_here
HUBTEL_CLIENT_ID=your_client_id
HUBTEL_CLIENT_SECRET=your_secret

# WhatsApp (Twilio)
TWILIO_ACCOUNT_SID=your_sid
TWILIO_AUTH_TOKEN=your_token
TWILIO_WHATSAPP_NUMBER=whatsapp:+14155238886

# Hubtel payment (MoMo) – optional; enables "Pay with MoMo" in parent portal
HUBTEL_PAYMENT_CALLBACK_URL=https://your-domain.com/api/webhooks/hubtel-payment
HUBTEL_PAYMENT_RETURN_URL=https://your-domain.com/parent

# Error Monitoring (Sentry)
SENTRY_DSN=https://your-key@o123456.ingest.sentry.io/789012

# Session Configuration
SESSION_INACTIVITY_MINUTES=30
SESSION_CLEANUP_INTERVAL_MINUTES=5
```

---

## Dependencies (Actual)

### Backend (go.mod)
- github.com/gorilla/mux
- github.com/golang-jwt/jwt/v4
- golang.org/x/crypto/bcrypt
- github.com/denisenkom/go-mssqldb
- github.com/getsentry/sentry-go
- github.com/xuri/excelize/v2

### Frontend (package.json)
- react@18.2.0
- react-dom@18.2.0
- react-scripts@5.0.1
- lucide-react
- @sentry/react

---

## How to Run (Quick Reference)

**Backend:**
```bash
cd kobotrack
go run main.go
# Runs on http://localhost:8080
```

**Frontend:**
```bash
cd kobotrack-frontend
npm install
npm start
# Runs on http://localhost:3000
```

**Database:**
1. Open SQL Server Management Studio  
2. Run `c:\Final\database\schema.sql`  
3. Run `go run c:\Final\kobotrack\seed_users.go`

---

## Known Deviations From Older Plan
- Entry point is `kobotrack/main.go` (not `/cmd/server/main.go`)
- Frontend is `kobotrack-frontend` (not `/frontend`)
- Tailwind is loaded via CDN (not NPM)
- No react-router-dom or axios (fetch is used)
- Session timeout is single inactivity value (not role-based)
