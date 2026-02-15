# KoboTC System Integration Guide

## Overview
This guide shows how the three major components (Backend, Frontend, Database Agent) work together to provide a complete financial reconciliation system.

---

## Architecture Diagram

```
┌─────────────────────────────────────────────────────────────┐
│                    KOBOTRACK SYSTEM                         │
├──────────────────────┬──────────────┬──────────────────────┤
│                      │              │                      │
│  Frontend (React)    │   Backend    │   Database Agent     │
│  Port: 3000          │   (Go)       │   (MCP Server)       │
│                      │   Port: 8080 │   stdin/stdout       │
└──────────────────────┴──────────────┴──────────────────────┘
         ↓                  ↓               ↓
    Browser UI        HTTP API         SQL Queries
         ↓                  ↓               ↓
    ┌─────────────────────────────────────────┐
    │   SQL Server (KoboTC Database)         │
    │                                         │
    │  - students                            │
    │  - charges                             │
    │  - payments                            │
    │  - allocations                         │
    │  - ledger                              │
    │  - sessions                            │
    │  - audit_log                           │
    └─────────────────────────────────────────┘
```

---

## Component 1: Frontend (React)

### Purpose
Provides user interface for reports and data visualization.

### Key Files
- **App.js**: Main component containing ReportsView
- **services/**: API communication layer
- **components/**: Reusable React components

### Data Flow: User Action → API Call

```
User selects report type: "Payment Summary"
     ↓
User enters date range: 2026-01-01 to 2026-01-31
     ↓
User selects class: "Primary 5"
     ↓
User selects term: "2026-T1"
     ↓
User clicks "Load Report"
     ↓
Frontend builds query string:
  /api/reports/payments?
    start_date=2026-01-01&
    end_date=2026-01-31&
    class_name=Primary%205&
    term=2026-T1
     ↓
Frontend makes HTTP GET to backend
     ↓
Backend processes request → Database Agent runs SQL query
     ↓
Results returned to Frontend
     ↓
Frontend renders table with results
```

### Example Component Structure

```jsx
<ReportsView>
  ├── <select> Report Type
  ├── <input> Start Date
  ├── <input> End Date
  ├── <select> Class (All, Primary 5-6, JHS 1-3)
  ├── <select> Term (2025-T1 through 2026-T3)
  ├── <button> Load Report
  ├── <button> Export to Excel
  ├── <div> Loading Indicator (if loading)
  ├── <div> Error Message (if error)
  └── <table> Report Data (responsive grid)
```

### Frontend → Backend Communication

```javascript
// Example: Load Payment Summary report
const response = await fetch(
  '/api/reports/payments?start_date=2026-01-01&end_date=2026-01-31&class_name=Primary%205',
  {
    method: 'GET',
    headers: {
      'Authorization': 'Bearer ' + token,
      'Content-Type': 'application/json'
    }
  }
);
const data = await response.json();
// data is now array of payment records ready to display
```

---

## Component 2: Backend (Go REST API)

### Purpose
Handles business logic, database queries, and data transformation.

### Key Files
- **main.go**: Server initialization and route registration
- **internal/service/report_service.go**: Report generation logic
- **internal/handler/report_handler.go**: HTTP endpoint handlers
- **internal/export/excel_exporter.go**: Excel file generation
- **internal/logging/**: Structured logging system
- **internal/repository/**: Data access layer

### Data Flow: API Request → Database

```
HTTP GET /api/reports/payments
  Headers: Authorization, Content-Type
  Query Params: start_date, end_date, class_name, term
     ↓
Gorilla Mux routes request to handler
     ↓
Handler validates parameters
     ↓
Handler calls ReportService.GeneratePaymentSummary()
     ↓
ReportService builds SQL query:
     SELECT 
       s.first_name + ' ' + s.last_name as full_name,
       p.amount,
       p.payment_date,
       ... 
     FROM payments p
     JOIN allocations a ON p.id = a.payment_id
     JOIN charges c ON a.charge_id = c.id
     JOIN students s ON c.student_id = s.id
     WHERE p.payment_date >= @start_date
       AND p.payment_date <= @end_date
       AND (s.class_name = @class OR @class = 'All Classes')
       AND (c.term = @term OR @term = '')
     ↓
Query executed via StudentRepository/ChargeRepository/PaymentRepository
     ↓
Results returned as []PaymentSummaryRow
     ↓
Handler converts to JSON and sends response
     ↓
Frontend receives JSON array
```

### Request-Scoped Logging

Every request automatically logs:
```json
{
  "timestamp": "2026-01-15T10:30:45.123Z",
  "level": "info",
  "message": "GET /api/reports/payments completed",
  "request_id": "550e8400-e29b-41d4-a716-446655440000",
  "user_email": "admin@school.com",
  "ip_address": "192.168.1.100",
  "duration_ms": 245,
  "path": "/api/reports/payments",
  "method": "GET",
  "status": 200
}
```

### Available Endpoints

| Endpoint | Method | Purpose |
|----------|--------|---------|
| `/api/reports/payments` | GET | Payment summary with filters |
| `/api/reports/outstanding-balances` | GET | Unpaid charges by student |
| `/api/reports/collection-rate` | GET | Overall collection metrics |
| `/api/reports/reconciliation-summary` | GET | Payment match statistics |
| `/api/reports/export/payments` | GET | Download payments as XLSX |
| `/api/reports/export/outstanding-balances` | GET | Download balances as XLSX |

### Response Format

**Success (200 OK)**
```json
{
  "data": [
    {
      "student_name": "John Doe",
      "amount": 5000,
      "payment_date": "2026-01-10",
      "term": "2026-T1"
    },
    ...
  ],
  "count": 42
}
```

**Error (400/500)**
```json
{
  "error": "Invalid date format",
  "message": "start_date must be ISO 8601 format (YYYY-MM-DD)"
}
```

---

## Component 3: Database Agent (MCP Server)

### Purpose
Provides command-line access to database for inspection, queries, and management.

### Key Files
- **agent.go**: Core DatabaseAgent struct and operations
- **main.go**: MCP tool definitions and CLI handler
- **README.md**: Tool documentation

### Use Cases

#### 1. Diagnose Data Issues
```bash
# Start agent
cd c:\Final\tools\mcp-database-agent
.\agent.exe

# Send query to inspect students table
{"method": "get_table_data", "params": {"table_name": "students", "limit": 10}}

# Response shows first 10 students with all columns
```

#### 2. Verify Database Connection
```bash
{"method": "get_database_stats", "params": {}}

# Returns:
{
  "users": 5,
  "students": 250,
  "charges": 1850,
  "payments": 642,
  "allocations": 1205,
  "ledger": 3420,
  "audit_log": 8950
}
```

#### 3. Inspect Schema
```bash
# Get all tables and columns
{"method": "list_tables", "params": {}}

# Get specific table structure
{"method": "get_schema", "params": {"tableName": "charges"}}

# Response:
{
  "columns": [
    {"name": "id", "type": "int", "nullable": false},
    {"name": "student_id", "type": "int", "nullable": false},
    {"name": "amount", "type": "decimal", "nullable": false},
    {"name": "status", "type": "varchar", "nullable": false},
    {"name": "term", "type": "varchar", "nullable": true}
  ]
}
```

#### 4. Run Complex Queries
```bash
{"method": "execute_query", "params": {
  "query": "SELECT s.first_name, s.last_name, COUNT(c.id) as charge_count, SUM(c.amount) as total_owed FROM students s LEFT JOIN charges c ON s.id = c.student_id WHERE c.status IN ('unallocated', 'partially_allocated') GROUP BY s.id, s.first_name, s.last_name ORDER BY total_owed DESC"
}}
```

#### 5. Seed Test Data
```bash
{"method": "seed_test_data", "params": {}}

# Idempotently inserts test students, charges, payments
# Safe to run multiple times
```

### Architecture: Request → Database

```
JSON-RPC Request via stdin
  {
    "method": "execute_query",
    "params": {"query": "SELECT * FROM students"}
  }
     ↓
main.go receives request
     ↓
Deserialize JSON to map[string]interface{}
     ↓
Dispatch to executeToolCall() based on method
     ↓
Call corresponding agent.DatabaseAgent method
     ↓
Method executes SQL query via database/sql package
     ↓
Results marshaled to JSON
     ↓
Send JSON response to stdout
     ↓
Client receives and processes results
```

### MCP Tool Reference

| Tool | Input | Output |
|------|-------|--------|
| `execute_query` | SQL SELECT | Array of rows (JSON) |
| `get_schema` | tableName (opt) | Column metadata |
| `list_tables` | — | Table names + column counts |
| `get_table_data` | tableName, limit | Top N rows from table |
| `execute_update` | SQL INSERT/UPDATE/DELETE | rows_affected |
| `get_database_stats` | — | Row counts per table |
| `seed_test_data` | — | count of inserted rows |

---

## Integration Workflow: Complete Example

### Scenario: Principal wants to see outstanding balances for Primary 5 students

#### Step 1: Frontend User Interface
User opens ReportsView and selects:
- Report Type: "Outstanding Balances"
- Start Date: 2026-01-01
- End Date: 2026-01-31
- Class: "Primary 5"
- Term: "2026-T1"

#### Step 2: Frontend API Call
```javascript
const params = new URLSearchParams({
  start_date: '2026-01-01',
  end_date: '2026-01-31',
  class_name: 'Primary 5',
  term: '2026-T1'
});

fetch('/api/reports/outstanding-balances?' + params.toString(), {
  headers: { 'Authorization': 'Bearer ' + authToken }
})
.then(r => r.json())
.then(data => {
  // Display data in table
  setReportData(data.data);
});
```

#### Step 3: Backend Processing
```go
// Handler receives request
func (h *ReportHandler) GetOutstandingBalances(w http.ResponseWriter, r *http.Request) {
  // Extract query params
  startDate := r.URL.Query().Get("start_date")
  endDate := r.URL.Query().Get("end_date")
  className := r.URL.Query().Get("class_name")
  term := r.URL.Query().Get("term")
  
  // Log request
  logger := logging.FromContext(r.Context())
  logger.Info("Getting outstanding balances", 
    zap.String("class", className),
    zap.String("term", term),
  )
  
  // Call service
  balances, err := h.ReportService.GenerateOutstandingBalances(
    startDate, endDate, className, term,
  )
  
  // Return JSON
  json.NewEncoder(w).Encode(balances)
}
```

#### Step 4: Service Layer SQL
```go
func (s *ReportService) GenerateOutstandingBalances(...) {
  query := `
    SELECT 
      s.first_name + ' ' + s.last_name as full_name,
      s.class_name,
      c.amount,
      c.description,
      c.status,
      c.term
    FROM charges c
    JOIN students s ON c.student_id = s.id
    WHERE c.status IN ('unallocated', 'partially_allocated')
      AND s.class_name = ?
      AND c.term = ?
    ORDER BY s.first_name, s.last_name
  `
  // Execute via repository
  rows, _ := s.repo.ExecuteQuery(query, className, term)
  
  // Convert to BalanceRow structs
  var balances []BalanceRow
  for _, row := range rows {
    balances = append(balances, BalanceRow{
      StudentName: row["full_name"],
      ClassName: row["class_name"],
      Amount: row["amount"],
      // ...
    })
  }
  return balances
}
```

#### Step 5: Database Query
```sql
SELECT 
  s.first_name + ' ' + s.last_name as full_name,
  s.class_name,
  c.amount,
  c.description,
  c.status,
  c.term
FROM charges c
JOIN students s ON c.student_id = s.id
WHERE c.status IN ('unallocated', 'partially_allocated')
  AND s.class_name = 'Primary 5'
  AND c.term = '2026-T1'
ORDER BY s.first_name, s.last_name
```

#### Step 6: Frontend Display
Data is rendered in responsive table:
```
┌────────────────┬──────────┬──────────┬──────────┬────────┐
│ Student Name   │  Amount  │ Status   │ Term     │ Class  │
├────────────────┼──────────┼──────────┼──────────┼────────┤
│ Alice Johnson  │ 2,500    │ Unpaid   │ 2026-T1  │ Prim 5 │
│ Bob Smith      │ 1,200    │ Partial  │ 2026-T1  │ Prim 5 │
│ Carol White    │ 3,800    │ Unpaid   │ 2026-T1  │ Prim 5 │
└────────────────┴──────────┴──────────┴──────────┴────────┘
```

#### Step 7: Database Agent (If Need to Verify)
To verify the query manually:
```bash
# Start agent
.\agent.exe

# Send JSON request
{"method": "execute_query", "params": {"query": "SELECT COUNT(*) as primary_5_unpaid FROM charges c JOIN students s ON c.student_id = s.id WHERE s.class_name = 'Primary 5' AND c.status IN ('unallocated', 'partially_allocated')"}}

# Response: {"primary_5_unpaid": 47}
```

---

## Data Security & Permissions

### Frontend
- All API calls include Authorization header with JWT token
- Frontend respects user role (admin/teacher/accountant)

### Backend
- [internal/middleware/auth.go](internal/middleware/auth.go) validates JWT token on all protected endpoints
- Request logger captures user_email for audit trail
- [internal/repository/audit_repository.go](internal/repository/audit_repository.go) logs all data modifications

### Database Agent
- Env vars configured with appropriate SQL Server credentials
- Can be restricted to read-only queries or full access
- Logs all operations for audit trail

---

## Error Handling & Recovery

### Frontend Error Handling
```javascript
try {
  const response = await fetch('/api/reports/payments?' + query);
  const data = await response.json();
  setReportData(data.data);
} catch (error) {
  showNotification({
    type: 'error',
    message: 'Failed to load report: ' + error.message
  });
}
```

### Backend Error Recovery
```go
// Middleware catches panics
defer func() {
  if r := recover(); r != nil {
    logger.Error("Request panic", zap.Any("panic", r))
    http.Error(w, "Internal Server Error", 500)
  }
}()
```

### Structured Logging for Debugging
```
Log Level: ERROR
Timestamp: 2026-01-15T14:32:10.456Z
Message: Failed to execute query
Request ID: 550e8400-e29b-41d4-a716-446655440000
User: admin@school.com
Error: "column 'unknown_col' does not exist"
Query: "SELECT unknown_col FROM charges"
Duration: 34ms
```

---

## Performance Considerations

### Frontend Optimization
- Lazy load ReportsView component
- Debounce filter changes before API call
- Cache report results for re-renders
- Responsive grid reduces layout shifts

### Backend Optimization
- SQL query parameters (bind variables) prevent injection
- Database indexes on frequently queried columns
- Request-scoped logger doesn't allocate per-log
- Connection pooling via database/sql package

### Database Optimization
- Indexes on: student_id, charge_id, payment_date
- Partitioning by year/term for large tables
- Query plans pre-compiled

### Database Agent Optimization
- Connections created per-request (stateless)
- Limit query results (default 100 rows)
- Avoid expensive aggregations without WHERE clause

---

## Deployment Checklist

- [ ] Set environment variables (DB_SERVER, LOG_LEVEL, JWT_SECRET)
- [ ] Build backend: `go build -o server.exe main.go`
- [ ] Build frontend: `npm run build`
- [ ] Build agent: `go build -o agent.exe main.go agent.go`
- [ ] Verify SQL Server connection works
- [ ] Test report endpoints with sample data
- [ ] Verify logging to log files
- [ ] Test Excel export
- [ ] Load test with concurrent requests
- [ ] Check database backup procedures
- [ ] Document incident response procedures

---

## Quick Troubleshooting

### Frontend shows "Failed to load report"
**Debug**: Check browser console for exact error message
- Network error? → Check backend is running on correct port
- 401 Unauthorized? → JWT token expired or invalid
- 400 Bad Request? → Verify date format is YYYY-MM-DD
- 500 Server Error? → Check backend logs for SQL error

### Backend returns invalid column error
**Debug**: Verify column names in queries match database schema
```bash
# Use agent to inspect table
{"method": "get_schema", "params": {"tableName": "students"}}
```

### Database agent won't connect
**Debug**: Verify environment variables
```bash
# Check SQL Server is running
# Check Windows authentication works
# Check DB_SERVER instance name is correct
```

### Slow report generation
**Debug**: Check database query execution time
```bash
# Set LOG_LEVEL=debug to see query duration
# Check SQL Server indexes
# Consider date range is too large
```

---

**System Integration Complete!**

All three components (Frontend, Backend, Database Agent) work seamlessly together to provide a complete financial reconciliation platform.


**Last updated: 2026-02-07**
