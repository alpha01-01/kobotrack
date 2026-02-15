# Rate Limiting Guide

This project includes an in-memory rate limiter that protects the login endpoint from brute force attacks.

## Behavior
- **Max attempts:** 5 failed login attempts
- **Attempt window:** 15 minutes
- **Block window:** 15 minutes
- **Storage:** In-memory map (cleared on server restart)
- **Cleanup:** Runs every 5 minutes

## Where It Lives
- Middleware: `c:\Final\kobotrack\internal\middleware\rate_limiter.go`
- Login protection: `LoginRateLimitMiddleware` on `POST /api/auth/login` (see `main.go`)

## Admin Management
Admins can view and unblock IPs:
- `GET /api/admin/blocked-ips`
- `POST /api/admin/blocked-ips/unblock`
```json
{ "ip": "127.0.0.1" }
```

## Testing (Quick)
1. Make 5 failed login attempts:
```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@kobotrack.com","password":"WrongPassword"}'
```

2. Attempt a 6th login:
**Expected:** HTTP 429 with a message containing the unblock time.

3. Login as admin from another IP (or wait), then:
```bash
curl -X GET http://localhost:8080/api/admin/blocked-ips \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

4. Unblock:
```bash
curl -X POST http://localhost:8080/api/admin/blocked-ips/unblock \
  -H "Authorization: Bearer YOUR_TOKEN_HERE" \
  -H "Content-Type: application/json" \
  -d '{"ip":"127.0.0.1"}'
```

## Notes
- In-memory limits reset on server restart.
- For multi-instance deployments, move this to Redis.

**Last updated:** 2026-02-07
