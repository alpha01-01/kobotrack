# KoboTC Database Agent

A command-line MCP (Model Context Protocol) database agent for the KoboTC financial reconciliation system. Provides SQL query execution, schema inspection, data management, and test data seeding.

## Features

- **Query Execution**: Execute SELECT queries and retrieve results as JSON
- **Schema Inspection**: View database tables and column details
- **Data Management**: Query specific tables, insert/update/delete data
- **Database Stats**: Get row counts across all major tables
- **Test Data Seeding**: Populate test data (idempotent)

## Environment Variables

```
DB_SERVER=localhost\AB3EXPRESS      # SQL Server instance
DB_DATABASE=KoboTC                   # Database name
DB_TRUSTED_CONNECTION=true           # Use Windows auth (default: true)
DB_PORT=1433                         # SQL Server port (if not using trusted connection)
DB_USER=sa                           # SQL Server user (if not using trusted connection)
DB_PASSWORD=YourPassword             # SQL Server password (if not using trusted connection)
```

## Build & Run

```bash
cd c:\Final\tools\mcp-database-agent
go mod download
go run main.go agent.go
```

## Available Tools

### execute_query
Execute a SQL SELECT query and retrieve results.

```json
{
  "method": "execute_query",
  "params": {
    "query": "SELECT TOP 10 * FROM students"
  }
}
```

### list_tables
List all tables in the database with column counts.

```json
{
  "method": "list_tables"
}
```

### get_schema
Get detailed schema for all tables or a specific table.

```json
{
  "method": "get_schema",
  "params": {
    "table_name": "students"
  }
}
```

### get_table_data
Retrieve all rows from a specific table (with limit).

```json
{
  "method": "get_table_data",
  "params": {
    "table_name": "students",
    "limit": 50
  }
}
```

### execute_update
Execute INSERT, UPDATE, or DELETE queries.

```json
{
  "method": "execute_update",
  "params": {
    "query": "UPDATE students SET class_name = 'Primary 6' WHERE student_id = 'STUseed001'"
  }
}
```

### get_database_stats
Get row counts for all major tables.

```json
{
  "method": "get_database_stats"
}
```

### seed_test_data
Populate test data into the database (safe to run multiple times).

```json
{
  "method": "seed_test_data"
}
```

## Integration with VS Code

To use this agent as an MCP server in VS Code:

1. Build the agent:
   ```bash
   go build -o mcp-database-agent.exe
   ```

2. Add to VS Code settings (workspace `/.vscode/settings.json`) — example:

```json
{
  "mcp.servers": {
    "kobotrack-db": {
      "command": "c:\\Final\\tools\\mcp-database-agent\\agent.exe",
      "description": "KoboTC MCP database agent",
      "env": {
        "DB_SERVER": "localhost\\AB3EXPRESS",
        "DB_DATABASE": "KoboTC",
        "DB_TRUSTED_CONNECTION": "true"
      }
    }
  }
}
```

3. Restart VS Code and the MCP extension (if installed). The agent will appear under the registered MCP servers and accept JSON-RPC tool calls.

Notes:
- On Windows, use the compiled `agent.exe` path shown above. If you rebuild the agent with a different filename, update the path.
- If using SQL authentication, set `DB_TRUSTED_CONNECTION=false` and provide `DB_USER`/`DB_PASSWORD` in the `env` map or via OS environment variables.

## Examples

Query all students:
```bash
echo '{"method":"execute_query","params":{"query":"SELECT * FROM students"}}' | go run main.go agent.go
```

Check database health:
```bash
echo '{"method":"get_database_stats"}' | go run main.go agent.go
```


**Last updated: 2026-02-07**
