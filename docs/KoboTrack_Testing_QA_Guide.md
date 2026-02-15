# KoboTrack Testing & QA Guide

## Current Status
- Manual testing completed for core flows.
- Automated tests not yet implemented.

## Manual Test Checklist
1. **Auth**
   - Login (valid/invalid)
   - Change password
2. **Students**
   - Create, edit, list
3. **Charges**
   - Create (single + bulk)
4. **Payments**
   - Import CSV for MTN/Vodafone/AirtelTigo
5. **Reconciliation**
   - Get matches
   - Allocate payment
   - Unallocate payment
6. **Reports**
   - Load each report type
   - Export XLSX for all report types
7. **Receipts**
   - Generate receipt by allocation ID

## Suggested Future Automation
- Auth and role access tests
-, Allocation/unallocation tests
- Report API tests

**Last updated:** 2026-02-07
