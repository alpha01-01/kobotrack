# KoboTC Database Agent - Quick Start Guide

## Overview
The database agent is an MCP (Model Context Protocol) server that provides comprehensive database management tools for the KoboTC project. It's built in Go and can connect to your SQL Server database.

## Location
**Binary**: `c:\Final\tools\mcp-database-agent\agent.exe` (8.6 MB)

## Setup

### 1. Environment Configuration
Create a `.env` file in the agent directory or set environment variables:

```
DB_SERVER=localhost\AB3EXPRESS
DB_DATABASE=KoboTC
DB_TRUSTED_CONNECTION=true
DB_PORT=1433
DB_USER=sa
DB_PASSWORD=YourPassword
```

> **Note**: If `DB_TRUSTED_CONNECTION=true`, the agent uses Windows authentication and ignores DB_USER/DB_PASSWORD.

### 2. Starting the Agent
```powershell
cd c:\Final\tools\mcp-database-agent
.\agent.exe
```

The agent runs as a JSON-RPC MCP server listening on stdin.

## Available Tools

### 1. execute_query
Execute SELECT queries and retrieve results as JSON.

**Example**:
```json
{
  "method": "execute_query",
  "params": {
    "query": "SELECT TOP 10 first_name, last_name, class_name FROM students"
  }
}
```

### 2. list_tables
List all database tables with column counts.

**Example**:
```json
{
  "method": "list_tables",
  "params": {}
}
```

### 3. get_schema
Inspect column details for a specific table.

**Example**:
```json
{
  "method": "get_schema",
  "params": {
    "tableName": "students"
  }
}
```

Returns: Column names, data types, and nullable status.

### 4. get_table_data
Retrieve rows from a table with optional limit.

**Example**:
```json
{
  "method": "get_table_data",
  "params": {
    "tableName": "charges",
    "limit": 50
  }
}
```

### 5. execute_update
Run INSERT, UPDATE, or DELETE operations.

**Example**:
```json
{
  "method": "execute_update",
  "params": {
    "query": "UPDATE charges SET status = 'allocated' WHERE id = 123"
  }
}
```

### 6. get_database_stats
Get row counts for all major tables.

**Example**:
```json
{
  "method": "get_database_stats",
  "params": {}
}
```

Returns counts for: users, students, charges, payments, allocations, ledger, audit_log.

### 7. seed_test_data
Populate test data (idempotent - safe to run multiple times).

**Example**:
```json
{
  "method": "seed_test_data",
  "params": {}
}
```

## Using with VS Code

### Option 1: Manual Testing
Open a terminal and run:
```powershell
cd c:\Final\tools\mcp-database-agent
.\agent.exe | Tee-Object log.txt
```

Then send JSON requests via stdin.

### Option 2: MCP Server Integration (Future)
You can register this as an MCP server in VS Code settings:

```json
{
  "mcp.servers": {
    "kobotrack-db": {
      "command": "c:\\Final\\tools\\mcp-database-agent\\agent.exe"
    }
  }
}
```

## Common Queries

### Get all students by class
```sql
SELECT first_name, last_name, class_name, parent_phone FROM students ORDER BY class_name, first_name
```

### Get outstanding charges
```sql
SELECT s.first_name, s.last_name, c.amount, c.description, c.term 
FROM charges c
JOIN students s ON c.student_id = s.id
WHERE c.status = 'unallocated' OR c.status = 'partially_allocated'
ORDER BY c.term DESC
```

### Get payment summary
```sql
SELECT s.first_name + ' ' + s.last_name AS full_name, COUNT(p.id) as payment_count, SUM(p.amount) as total_paid
FROM payments p
JOIN allocations a ON p.id = a.payment_id
JOIN charges c ON a.charge_id = c.id
JOIN students s ON c.student_id = s.id
GROUP BY s.first_name, s.last_name
ORDER BY full_name
```

## Architecture

The agent consists of:
- **agent.go**: Core database operations (ExecuteQuery, GetSchema, ListTables, etc.)
- **main.go**: MCP tool definitions and stdin JSON request handler
- **go.mod**: Dependencies (go-mssqldb, mcp-go)

All database connections are stateless and created per-request for reliability.

## Troubleshooting

### "Cannot connect to database"
- Verify SQL Server is running: `SELECT @@VERSION` via SQL Server Management Studio
- Check connection string environment variables
- For trusted connection, ensure your Windows user has database access

### "Invalid column name"
- Verify table and column names match the schema (case-insensitive in SQL Server, but use correct casing)
- Use `get_schema` tool to inspect available columns

### Agent won't start
- Check for port conflicts
- Verify Go version: `go version` (requires Go 1.21+)
- Rebuild: `go build -o agent.exe main.go agent.go`

## Files Structure

```
c:\Final\tools\mcp-database-agent\
├── go.mod                 # Go module definition
├── go.sum                 # Dependency checksums
├── agent.go               # Core database operations
├── main.go                # MCP tool definitions
├── README.md              # Detailed documentation
└── agent.exe              # Compiled binary (8.6 MB)
```

## Next Steps

1. **Test locally**: Run agent and execute a simple `list_tables` query
2. **Integrate with workflows**: Use in CI/CD pipelines for database backups, migrations
3. **Extend tools**: Add custom queries specific to reporting needs
4. **Production deployment**: Deploy agent binary to server for remote management

## Support

For issues or enhancements, see the full README.md in the agent directory or review the source code in main.go and agent.go.


**Last updated: 2026-02-07**
