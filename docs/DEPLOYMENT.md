# KoboTrack Deployment (Production)

## Backend (Go)
1. Build:
```bash
cd c:\Final\kobotrack
go build -o kobotrack.exe main.go
```

2. Configure environment variables:
```bash
DB_SERVER=<prod-sql-host>
DB_PORT=1433
DB_DATABASE=KoboTC
DB_TRUSTED_CONNECTION=false
DB_USER=<sql-user>
DB_PASSWORD=<sql-password>
SERVER_PORT=8080
CORS_ORIGIN=https://your-frontend-domain
SENTRY_DSN=<your-sentry-dsn>
```

3. Run:
```bash
kobotrack.exe
```

---

## Frontend (React)
1. Configure frontend env before build:
`c:\Final\kobotrack-frontend\.env`
```bash
REACT_APP_API_URL=https://app.example.com/api
```

2. Build:
```bash
cd c:\Final\kobotrack-frontend
npm run build
```

3. Host the build output (`build/`) on your web server.

---

## Recommended Production Pattern
- Serve one frontend build across:
  - `https://staff.<tenant>.example.com`
  - `https://portal.<tenant>.example.com`
- Reverse proxy `/api` on both hosts to the Go backend.
- Configure wildcard DNS:
  - `*.example.com` -> frontend/reverse-proxy edge
- Set backend `CORS_ORIGIN` to allow both surfaces:
  - `https://staff.<tenant>.example.com,https://portal.<tenant>.example.com`
- Keep single-domain fallback available:
  - `https://app.example.com/staff`
  - `https://app.example.com/portal`

### Reverse Proxy Host Rules (Nginx-style)
```nginx
# Staff surface
server {
  server_name ~^staff\.(?<tenant>[a-z0-9-]+)\.example\.com$;
  root /var/www/kobotrack/build;
  location /api/ { proxy_pass http://127.0.0.1:8080/api/; }
  location / { try_files $uri /index.html; }
}

# Portal/customer surface
server {
  server_name ~^portal\.(?<tenant>[a-z0-9-]+)\.example\.com$;
  root /var/www/kobotrack/build;
  location /api/ { proxy_pass http://127.0.0.1:8080/api/; }
  location / { try_files $uri /index.html; }
}
```

---

## Smoke Checks
- `GET https://<api-host>/health`
- Staff login on `https://staff.<tenant>.example.com`
- Portal login on `https://portal.<tenant>.example.com`
- Cross-surface switch redirects correctly (host changes, not only path)
- Dashboard/report load for correct tenant
