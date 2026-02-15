# KoboTrack SME Scaling Roadmap

This roadmap outlines a future pivot from schools to SMEs.

## Phase 1: Multi-Tenancy
- Add `companies` table
- Add `company_id` foreign keys to all core tables
- Restrict data access by company

## Phase 2: Invoicing Model
- Rename terminology:
  - Students -> Customers
  - Charges -> Invoices
- Add invoice fields:
  - `invoice_number`, `due_date`, `tax_rate`, `tax_amount`

## Phase 3: Recurring Billing
- Subscription schedules
- Auto-create invoices per cycle

## Phase 4: Payment Links & Methods
- Add Paystack or card processor
- Support bank transfer, card, cash

## Phase 5: Communication
- Email invoices via SMTP
- Automated reminders (SMS/Email/WhatsApp)

**Last updated:** 2026-02-07
