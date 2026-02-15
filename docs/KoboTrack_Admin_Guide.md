# KoboTrack Admin Guide

This guide covers admin-only actions and responsibilities.

## Admin Responsibilities
- Create and manage system users
- Review audit logs
- Manage blocked IPs (rate limiting)
- Oversee reconciliation and reports

## User Management
There is no dedicated admin UI yet. Use API endpoints:
- `GET /api/admin/users`
- `POST /api/admin/users`

Example:
```bash
curl -X POST http://localhost:8080/api/admin/users \
  -H "Authorization: Bearer TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"email":"staff@school.com","password":"SecurePass123!","full_name":"Staff User","role":"accountant"}'
```

## Audit Logs
- `GET /api/admin/audit` returns recent logs (security and critical actions).

## Rate Limiting / Blocked IPs
View blocked IPs:
```bash
curl -X GET http://localhost:8080/api/admin/blocked-ips \
  -H "Authorization: Bearer TOKEN"
```

Unblock IP:
```bash
curl -X POST http://localhost:8080/api/admin/blocked-ips/unblock \
  -H "Authorization: Bearer TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"ip":"127.0.0.1"}'
```

## Security Notes
- Change default passwords immediately after deployment.
- Use strong passwords (12+ chars, mixed case, digits, special).

**Last updated:** 2026-02-07
