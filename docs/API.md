# KoboTrack API Documentation

**Base URL:** `http://localhost:8080/api`  
**Authentication:** Bearer Token (JWT)  
**Content-Type:** `application/json`

All error responses:
```json
{ "error": "Message" }
```

---

## Authentication

### POST `/auth/login` (Public)
Login to get a JWT token.

**Rate limiting:** 5 failed attempts within 15 minutes = 15 minute block (HTTP 429).  
**Blocked response:** `{"error":"Too many failed login attempts. Try again after <RFC3339>" }`

**Request:**
```json
{ "email": "admin@kobotrack.com", "password": "Admin123!" }
```

**Response:**
```json
{
  "user": {
    "id": 1,
    "user_id": "USR12345",
    "email": "admin@kobotrack.com",
    "full_name": "System Administrator",
    "role": "admin",
    "is_active": true
  },
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

### GET `/auth/me`
Get current user info.

### POST `/auth/logout`
Logout and invalidate token.

### POST `/auth/change-password`
Change user password.
```json
{ "old_password": "OldPass123!", "new_password": "NewPass123!" }
```

---

## Dashboard

### GET `/dashboard`
```json
{
  "total_expected": 15000.00,
  "total_collected": 12000.00,
  "outstanding": 3000.00,
  "collection_rate": 80.0,
  "unmatched_payments": 5,
  "total_students": 50,
  "total_charges": 75,
  "total_payments": 68
}
```

---

## Students

### GET `/students`
List all students.

### GET `/students/{id}`
Get single student with balance.

### POST `/students` (Admin/Accountant)
Create new student.

### PUT `/students/{id}` (Admin/Accountant)
Update student.

### DELETE `/students/{id}` (Admin Only)
Delete student.

### POST `/students/bulk` (Admin/Accountant)
CSV upload to create students (multipart `file`).

---

## Charges

### GET `/charges`
List all charges.

### GET `/charges/{id}`
Get single charge.

### POST `/charges` (Admin/Accountant)
Create new charge.

### POST `/charges/bulk` (Admin/Accountant)
CSV upload to create charges (multipart `file`).

---

## Payments

### GET `/payments`
List all payments.

### GET `/payments/{id}`
Get single payment.

### POST `/payments/import`
Import payments from CSV (multipart).
- `file`: CSV file
- `provider`: `MTN`, `VODAFONE`, `AIRTELTIGO`

**Response:**
```json
{ "total": 100, "processed": 100, "imported": 95, "skipped": 5, "failed": 0 }
```

---

## Reconciliation (AI Matching)

### GET `/reconciliation/matches/{paymentId}`
Get AI match suggestions for a payment.

### POST `/reconciliation/allocate` (Admin/Accountant)
```json
{ "payment_id": 1, "charge_id": 5, "amount": 1200.00, "allocated_by": "admin" }
```

### POST `/reconciliation/unallocate` (Admin Only)
```json
{ "allocation_id": 10, "unallocated_by": "admin" }
```

### POST `/reconciliation/allocate-batch` (Admin/Accountant)
Allocate one payment to multiple charges in a single request.
```json
{
  "payment_id": 1,
  "allocated_by": "admin",
  "allocations": [
    { "charge_id": 5, "amount": 600.00 },
    { "charge_id": 6, "amount": 400.00 }
  ]
}
```

### POST `/reconciliation/auto-allocate` (Admin/Accountant)
Auto-allocate matches above a confidence threshold.
```json
{ "threshold": 80, "max_payments": 0, "allocated_by": "system" }
```

---

## Allocations

### GET `/allocations/payment/{paymentId}`
Get allocations for a payment.

### GET `/allocations/charge/{chargeId}`
Get allocations for a charge.

---

## Receipts

### GET `/receipts/{allocationId}`
Returns HTML receipt.
- `Content-Type: text/html`
- `Content-Disposition: inline; filename=receipt-<id>.html`

---

## Parent Portal

### POST `/parent/login` (Public)
Login using parent phone and optional student ID.
```json
{ "parent_phone": "0241234567", "student_id": "STU12345" }
```
If `student_id` is omitted, the API returns the list of children and selects the first one by default.

**Response (example):**
```json
{
  "student": { "id": 1, "student_id": "STU12345", "first_name": "Kwame", "last_name": "Mensah" },
  "students": [
    { "id": 1, "student_id": "STU12345", "first_name": "Kwame", "last_name": "Mensah" },
    { "id": 2, "student_id": "STU67890", "first_name": "Akosua", "last_name": "Mensah" }
  ],
  "token": "..."
}
```

### GET `/parent/me`
Returns student details and balance for the logged-in parent token.
Optional query param: `student_id` (select a specific child).

### GET `/parent/payments`
Parent-facing payment history (allocations).
Optional query param: `student_id`.

### GET `/parent/receipts`
Receipt list with `receipt_url` for downloads.
Optional query param: `student_id`.

### POST `/parent/request-statement`
Sends a WhatsApp statement to the parent phone.
Optional query param: `student_id`.

### POST `/parent/initiate-payment` (Parent token)
Initiates a MoMo payment via Hubtel. Requires `HUBTEL_CLIENT_ID`, `HUBTEL_CLIENT_SECRET`, and `HUBTEL_PAYMENT_CALLBACK_URL` to be set.
Optional query param: `student_id`.

**Request:**
```json
{ "amount": 500.00, "description": "Term 1 fees" }
```

**Response (success):**
```json
{ "checkout_url": "https://...", "reference": "KOBOP-1-1234567890" }
```
Parent completes payment in the opened checkout; Hubtel then calls the webhook to record the payment.

### GET `/parent/statement-pdf`
Returns a single HTML document with the full payment statement for the selected child (print or save as PDF from browser).
Optional query param: `student_id`.
- `Content-Type: text/html`

### GET `/parent/receipts/{id}`
Returns HTML receipt for one allocation. Parent token required; only receipts for the parent’s children are allowed.
- `Content-Type: text/html`

### POST `/parent/logout`
Ends the parent session.

---

## Webhooks

### POST `/webhooks/hubtel-payment` (Public)
Hubtel payment callback when a parent completes a MoMo payment. Creates a payment record with status `unmatched` and `import_batch: hubtel-webhook` for staff to reconcile. Expects Hubtel-style JSON (e.g. `responseCode`, `data.transactionId`, `data.amount`, `data.customerMobileNumber`).

---

## Bulk Operations

### POST `/bulk/students/import` (Admin/Accountant)
CSV upload for students.

### POST `/bulk/students/validate` (Admin/Accountant)
Validate student CSV (no import).

### POST `/bulk/charges/import` (Admin/Accountant)
CSV upload for charges.

### POST `/bulk/charges/class` (Admin/Accountant)
Create charges for a whole class.
```json
{ "class_name": "Primary 6", "amount": 1200.00, "description": "Tuition Fee", "term": "2025-T1" }
```

---

## Reports & Analytics

### GET `/reports/payments`
Query params: `start_date`, `end_date`, optional `class_name`, `term`.

### GET `/reports/outstanding-balances`
Query params: optional `class_name`.

### GET `/reports/collection-rate`
Query params: `term`.

### GET `/reports/reconciliation-summary`
Query params: `start_date`, `end_date`.

### GET `/reports/collection-monthly`
Monthly collection totals by group.
Query params: `start_date`, `end_date`, `group_by` (`class|term|student`).

### GET `/reports/payment-trends`
Monthly collection totals over time.
Query params: `start_date`, `end_date`.

**Export (XLSX):**
- GET `/reports/export/payments`
- GET `/reports/export/outstanding-balances`
- GET `/reports/export/collection-rate`
- GET `/reports/export/reconciliation-summary`
- GET `/reports/export/collection-monthly`
- GET `/reports/export/payment-trends`

---

## Schools (multi-tenant)

### GET `/schools`
List schools (active only by default; `?active_only=false` for all). Authenticated.

### POST `/admin/schools` (Admin Only)
Create a new school.
```json
{ "name": "New School", "short_name": "NS", "address": "...", "phone": "..." }
```

---

## Admin

### GET `/admin/users` (Admin Only)
Returns users for the **current user’s school** only.

### POST `/admin/users` (Admin Only)
Creates a user in the **same school** as the creating admin.

### GET `/admin/audit` (Admin Only)

### GET `/admin/blocked-ips` (Admin Only)
### POST `/admin/blocked-ips/unblock` (Admin Only)
```json
{ "ip": "127.0.0.1" }
```

---

## WhatsApp Bot (Webhook)

### POST `/whatsapp/webhook` (Public)
Twilio webhook endpoint.

When staff allocate a payment to a charge, the parent receives an automatic WhatsApp message with the amount and updated balance (if Twilio is configured).

---

## Health Check

### GET `/health` (Public, not under `/api`)
```json
{ "status": "healthy" }
```

---

## Role-Based Access (Summary)

| Area | Viewer | Accountant | Admin |
|------|--------|------------|-------|
| Dashboard | ✅ | ✅ | ✅ |
| View Students/Charges/Payments | ✅ | ✅ | ✅ |
| Reports & Exports | ✅ | ✅ | ✅ |
| Create Students/Charges | ❌ | ✅ | ✅ |
| Bulk Operations | ❌ | ✅ | ✅ |
| Allocate Payments | ❌ | ✅ | ✅ |
| Unallocate Payments | ❌ | ❌ | ✅ |
| User Management | ❌ | ❌ | ✅ |
| Audit Logs | ❌ | ❌ | ✅ |
| Blocked IPs / Unblock | ❌ | ❌ | ✅ |

---

**Last updated:** 2026-02-07
