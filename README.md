# KoboTC Documentation Index

Welcome to the KoboTC Financial Reconciliation System! This document provides a roadmap to all available documentation.

---

## Quick Navigation

### 🚀 Getting Started
Start here if you're new to the project:

1. **[BUILD_COMPLETE.md](BUILD_COMPLETE.md)** ← **START HERE**
   - Executive summary of completed features
   - Build artifacts and verification
   - Deployment checklist
   - Testing recommendations

2. **[DATABASE_AGENT_GUIDE.md](DATABASE_AGENT_GUIDE.md)**
   - Quick start for the database agent
   - Tool usage examples
   - Common queries
   - Troubleshooting

3. **[INTEGRATION_GUIDE.md](INTEGRATION_GUIDE.md)**
   - How all 3 components work together
   - Architecture diagrams
   - Complete workflow examples
   - Error handling & performance

4. **[PROJECT_COMPLETE.md](PROJECT_COMPLETE.md)**
   - Feature overview of all systems
   - Technology stack details
   - File structure breakdown
   - Known features & limitations

---

## Reference Documentation

### Backend Documentation
- **[docs/API.md](docs/API.md)** - REST API reference
- **[docs/SETUP.md](docs/SETUP.md)** - Development environment setup
- **[docs/DEPLOYMENT.md](docs/DEPLOYMENT.md)** - Production deployment guide
- **[docs/RATE_LIMITING_GUIDE.md](docs/RATE_LIMITING_GUIDE.md)** - Rate limiting configuration

### Database
- **[database/schema.sql](database/schema.sql)** - SQL schema definition
- **[database/seed.sql](database/seed.sql)** - Sample data for testing

### Source Code
- **[kobotrack/README.md](kobotrack/README.md)** - Backend project README
- **[kobotrack-frontend/README.md](kobotrack-frontend/README.md)** - Frontend project README
- **[tools/mcp-database-agent/README.md](tools/mcp-database-agent/README.md)** - Agent documentation

---

## Key Features Overview

### 1. Reports System
**Files**: 
- Backend: `kobotrack/internal/service/report_service.go`, `internal/handler/report_handler.go`
- Frontend: `kobotrack-frontend/src/App.js` (ReportsView component)
- Export: `kobotrack/internal/export/excel_exporter.go`

**Features**:
- Payment Summary
- Outstanding Balances  
- Collection Rate
- Reconciliation Summary
- Date range filtering (start_date, end_date)
- Class filtering (All Classes, Primary 5-6, JHS 1-3)
- Term filtering (2025-T1 through 2026-T3)
- Excel XLSX export

**Documentation**: See [INTEGRATION_GUIDE.md#component-2-backend](INTEGRATION_GUIDE.md)

### 2. Structured Logging
**Files**: `kobotrack/internal/logging/`
- `logger.go` - Main logger configuration (Zap + Lumberjack)
- `request_logger.go` - Middleware for request logging
- `context_logger.go` - Request-scoped logger access

**Features**:
- JSON output in production, colored console in development
- Log rotation (100MB, 7-day retention)
- Request-scoped metadata (request_id, user_email, ip_address, duration_ms)
- Structured fields for searchability

**Documentation**: See [PROJECT_COMPLETE.md#1-structured-logging-system](PROJECT_COMPLETE.md)

### 3. Database Agent (MCP Server)
**Files**: `tools/mcp-database-agent/`
- `agent.go` - Core database operations
- `main.go` - MCP tool definitions
- `agent.exe` - Compiled binary (8.6 MB)

**Tools**:
- execute_query - Run SELECT queries
- list_tables - List all tables
- get_schema - Inspect table structure
- get_table_data - Retrieve table rows
- execute_update - Run INSERT/UPDATE/DELETE
- get_database_stats - Row counts per table
- seed_test_data - Populate test data

**Documentation**: See [DATABASE_AGENT_GUIDE.md](DATABASE_AGENT_GUIDE.md)

---

## Component Overview

### Backend (Go REST API)
```
kobotrack/
├── main.go                          # Server startup
├── internal/
│   ├── service/                     # Business logic (reports, payments, etc.)
│   ├── handler/                     # HTTP endpoint handlers
│   ├── repository/                  # Data access layer
│   ├── middleware/                  # Request processing (auth, logging, rate limiting)
│   ├── domain/                      # Data models (Student, Charge, Payment, etc.)
│   ├── export/                      # Excel export functionality
│   ├── logging/                     # Structured logging system
│   └── config/                      # Configuration management
└── logs/                            # Log files (logs/kobotrack.log)
```
**Port**: 8080 (configurable)  
**DB**: SQL Server (KoboTC)

### Frontend (React App)
```
kobotrack-frontend/
├── src/
│   ├── App.js                       # Main app (contains ReportsView)
│   ├── components/                  # React components
│   ├── services/                    # API service layer
│   ├── utils/                       # Utility functions
│   ├── index.js                     # Entry point
│   └── index.css                    # Styles
├── public/
│   └── index.html                   # HTML template
└── package.json                     # npm dependencies
```
**Port**: 3000 (dev), 80/443 (prod)  
**Framework**: React 18+

### Database Agent (MCP Server)
```
tools/mcp-database-agent/
├── agent.go                         # DatabaseAgent implementation
├── main.go                          # MCP tool definitions
├── agent.exe                        # Compiled binary
├── go.mod                           # Go dependencies
└── README.md                        # Tool documentation
```
**Runs**: Standalone MCP server  
**Communication**: stdin/stdout JSON-RPC  
**Database**: SQL Server

---

## Common Tasks

### I want to...

#### Run the Backend
```bash
cd kobotrack
go mod download
go run main.go
```
See: [docs/SETUP.md](docs/SETUP.md)

#### Run the Frontend
```bash
cd kobotrack-frontend
npm install
npm start
```
See: [kobotrack-frontend/README.md](kobotrack-frontend/README.md)

#### Use the Database Agent
```bash
cd tools/mcp-database-agent
.\agent.exe
# Send JSON requests via stdin
```
See: [DATABASE_AGENT_GUIDE.md](DATABASE_AGENT_GUIDE.md)

#### Query the Reports API
```bash
GET /api/reports/payments?start_date=2026-01-01&end_date=2026-01-31&class_name=Primary%205&term=2026-T1
```
See: [docs/API.md](docs/API.md)

#### Export a Report to Excel
```bash
GET /api/reports/export/payments?start_date=2026-01-01&end_date=2026-01-31
```
See: [docs/API.md](docs/API.md)

#### Inspect Database Schema
```bash
# Use agent
{"method": "get_schema", "params": {"tableName": "students"}}
```
See: [DATABASE_AGENT_GUIDE.md#get_schema](DATABASE_AGENT_GUIDE.md)

#### Check Database Statistics
```bash
# Use agent
{"method": "get_database_stats", "params": {}}
```
See: [DATABASE_AGENT_GUIDE.md#get_database_stats](DATABASE_AGENT_GUIDE.md)

#### Enable Debug Logging
```bash
set LOG_LEVEL=debug
go run main.go
```
See: [PROJECT_COMPLETE.md#logging-configuration](PROJECT_COMPLETE.md)

---

## Architecture Overview

```
┌─────────────────────────────────────────────────┐
│         Browser (ReportsView Component)         │
│         http://localhost:3000                   │
└────────────────────┬────────────────────────────┘
                     │
                GET /api/reports/*
                     │
      ┌──────────────▼──────────────┐
      │   Backend REST API (Go)     │
      │   http://localhost:8080     │
      │  - Validate parameters      │
      │  - Generate SQL queries     │
      │  - Format responses         │
      │  - Log all requests         │
      └──────────────┬──────────────┘
                     │
           SQL queries + updates
                     │
      ┌──────────────▼──────────────┐
      │   SQL Server Database       │
      │   KoboTC Instance           │
      │  - students                 │
      │  - charges                  │
      │  - payments                 │
      │  - allocations              │
      │  - ledger                   │
      │  - audit_log                │
      └─────────────────────────────┘

┌─────────────────────────────────────────────────┐
│   Database Agent (MCP Server)                   │
│   tools/mcp-database-agent/agent.exe            │
│                                                 │
│   JSON-RPC Interface:                          │
│   - execute_query                              │
│   - list_tables                                │
│   - get_schema                                 │
│   - get_table_data                             │
│   - execute_update                             │
│   - get_database_stats                         │
│   - seed_test_data                             │
└─────────────────────────────────────────────────┘
```

---

## Deployment Path

1. **Development**
   - Follow [docs/SETUP.md](docs/SETUP.md) to set up local environment
   - Run backend: `go run main.go`
   - Run frontend: `npm start`
   - Test with sample data

2. **Testing**
   - Follow testing checklist in [BUILD_COMPLETE.md#testing-recommendations](BUILD_COMPLETE.md)
   - Load test with concurrent requests
   - Verify error handling and logging

3. **Staging**
   - Follow [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md) for staging environment
   - Deploy backend binary
   - Deploy frontend built assets
   - Verify all endpoints work

4. **Production**
   - Follow [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md) for production deployment
   - Use deployment checklist in [BUILD_COMPLETE.md#deployment-checklist](BUILD_COMPLETE.md)
   - Configure monitoring and alerting
   - Set up automated backups

---

## Troubleshooting

### Backend Issues
- Won't start → Check LOG_LEVEL, verify DB connection, see logs/kobotrack.log
- API returns 500 → Check logs for error message
- Reports are slow → Check date range, verify SQL indexes

### Frontend Issues  
- Can't load reports → Check browser console (F12), verify backend is running
- Exports not working → Verify /api/reports/export/* endpoints
- Filter not working → Check query parameters in network tab

### Database Issues
- Can't connect → Verify SQL Server running, check connection string
- Invalid column → Use agent to inspect schema: `get_schema`
- Data missing → Check database backup and seed data

See [BUILD_COMPLETE.md#common-issues--solutions](BUILD_COMPLETE.md) for more details.

---

## Support Resources

| Document | Purpose |
|----------|---------|
| [BUILD_COMPLETE.md](BUILD_COMPLETE.md) | Current build status & checklist |
| [DATABASE_AGENT_GUIDE.md](DATABASE_AGENT_GUIDE.md) | Agent quick start & examples |
| [INTEGRATION_GUIDE.md](INTEGRATION_GUIDE.md) | System architecture & workflows |
| [PROJECT_COMPLETE.md](PROJECT_COMPLETE.md) | Complete feature overview |
| [docs/API.md](docs/API.md) | REST API reference |
| [docs/SETUP.md](docs/SETUP.md) | Environment setup |
| [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md) | Production deployment |
| [docs/RATE_LIMITING_GUIDE.md](docs/RATE_LIMITING_GUIDE.md) | Rate limiting config |

---

## Project Status

✅ **Complete & Ready for Deployment**

- Backend: Built, tested, production-ready
- Frontend: Built, responsive, error-handling included
- Database Agent: Compiled, functional, ready for use
- Documentation: Comprehensive, with examples
- Logging: Structured, request-scoped, production-grade
- Error Handling: Panic recovery, validation, audit trails

---

## Next Steps

1. **Review** [BUILD_COMPLETE.md](BUILD_COMPLETE.md) for current status
2. **Setup** your local environment using [docs/SETUP.md](docs/SETUP.md)
3. **Test** the system using deployment checklist
4. **Deploy** following [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md)
5. **Monitor** using structured logs and audit trail

---

**Welcome to KoboTC!**

For any questions, refer to the appropriate documentation or review the source code comments.

*Last Updated: Build Complete - January 2026*


**Last updated: 2026-02-07**
