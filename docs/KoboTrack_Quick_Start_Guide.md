# KoboTrack Quick Start Guide

This guide gets a developer or admin running KoboTrack locally.

## Prerequisites
- Go 1.21+
- Node.js 18+
- SQL Server 2019+

## 1) Database
1. Open SQL Server Management Studio.
2. Run `c:\Final\database\schema.sql`.
3. (Optional) Seed:
   - `c:\Final\database\seed.sql`, or
   - `go run c:\Final\kobotrack\seed_users.go`

## 2) Backend
```bash
cd c:\Final\kobotrack
go run main.go
```
Backend runs on `http://localhost:8080`.

## 3) Frontend
```bash
cd c:\Final\kobotrack-frontend
npm install
npm start
```
Frontend runs on `http://localhost:3000`.

## 4) Default Credentials
- Admin: `admin@kobotrack.com` / `Admin123!`
- Accountant: `accountant@kobotrack.com` / `Accountant123!`

## 4a) Portal URLs
- Staff portal: `http://localhost:3000/staff`
- Parent/customer portal: `http://localhost:3000/portal` (`/parent` remains supported for compatibility)

## 5) Typical Demo Flow
1. Login as Admin or Accountant.
2. Create students or import students CSV.
3. Create charges (individual or bulk by class).
4. Import payments CSV (MTN/Vodafone/AirtelTigo).
5. Reconcile unmatched payments using AI suggestions.
6. View reports and export to Excel.

## Troubleshooting
- If API calls fail: confirm backend is running.
- If CORS errors: set `CORS_ORIGIN=http://localhost:3000`.
- If reports export 404: restart backend after pulling latest code.

**Last updated:** 2026-02-07
