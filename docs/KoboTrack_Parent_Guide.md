# KoboTrack Parent Guide

The Parent Portal allows guardians to view a single child's balance, payment history, and receipts.

## Parent Portal Login
Parents log in with:
- **Parent phone** (as captured on the student record)
- **Student ID** (optional if the parent has multiple children)

Portal URL (local dev): `http://localhost:3000/parent`

## What Parents Can Do
- View outstanding balance
- Review payment history
- Download past receipts
- Request a statement via WhatsApp

## Multiple Children
If a parent has more than one child, a dropdown appears to switch between students after login.

### WhatsApp Commands
- `balance <phone>`
- `payments <phone>`
- `help`

Example:
```
balance 0241234567
```

## Receipts
Receipts are generated after payment allocation and can be downloaded directly in the portal.

**Last updated:** 2026-02-07
