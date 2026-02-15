# KoboTrack Deployment Guide

This document mirrors the deployment steps in `docs/DEPLOYMENT.md`.

## Backend
```bash
cd c:\Final\kobotrack
go build -o kobotrack.exe main.go
kobotrack.exe
```

## Frontend
```bash
cd c:\Final\kobotrack-frontend
npm run build
```

Host the `build/` output on your web server and point it to the backend API.

**Last updated:** 2026-02-07
