# KoboTrack Setup (Local Development)

## Prerequisites
- Go 1.21+
- Node.js 18+
- SQL Server 2019+ (local instance or container)

---

## 1) Database
1. Open SQL Server Management Studio.
2. Run `c:\Final\database\schema.sql`.
3. **If you already had a database** (created before multi-school support), run `c:\Final\database\migration_001_schools.sql` to add the `schools` table and `school_id` columns.
4. Optional seed data:
   - `c:\Final\database\seed.sql`, or
   - `go run c:\Final\kobotrack\seed_users.go`

---

## 2) Backend
```bash
cd c:\Final\kobotrack
go run main.go
```
Runs on `http://localhost:8080`.

---

## 3) Frontend
```bash
cd c:\Final\kobotrack-frontend
npm install
npm start
```
Runs on `http://localhost:3000`.

---

## 4) Environment Variables
Use `c:\Final\kobotrack\.env` or system env vars.
Key settings:
```bash
SERVER_PORT=8080
CORS_ORIGIN=http://localhost:3000
DB_SERVER=AB3K33\AB3EXPRESS
DB_DATABASE=KoboTC
DB_TRUSTED_CONNECTION=true
```

---

## Notes
- Default credentials are defined in `c:\Final\kobotrack\seed_users.go`.
- If you change frontend/backend ports, update `CORS_ORIGIN` and frontend `REACT_APP_API_URL` in `kobotrack-frontend/.env`.
- Parent/customer portal is accessible at `/portal` (legacy `/parent` still works); staff is at `/staff`.
