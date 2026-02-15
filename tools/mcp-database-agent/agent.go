package main

import (
	"database/sql"
	"fmt"
	"os"
	"strings"

	_ "github.com/denisenkom/go-mssqldb"
)

// DatabaseAgent manages SQL Server connections and operations
type DatabaseAgent struct {
	db *sql.DB
}

// NewDatabaseAgent creates and connects to the KoboTC database
func NewDatabaseAgent() (*DatabaseAgent, error) {
	server := os.Getenv("DB_SERVER")
	if server == "" {
		server = "localhost\\AB3EXPRESS"
	}
	database := os.Getenv("DB_DATABASE")
	if database == "" {
		database = "KoboTC"
	}

	trusted := os.Getenv("DB_TRUSTED_CONNECTION")
	if trusted == "" {
		trusted = "true"
	}

	var connString string
	if strings.ToLower(trusted) == "true" {
		connString = fmt.Sprintf("server=%s;database=%s;trusted_connection=yes", server, database)
	} else {
		port := os.Getenv("DB_PORT")
		if port == "" {
			port = "1433"
		}
		user := os.Getenv("DB_USER")
		password := os.Getenv("DB_PASSWORD")
		connString = fmt.Sprintf("server=%s;database=%s;port=%s;user id=%s;password=%s", server, database, port, user, password)
	}

	db, err := sql.Open("mssql", connString)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	return &DatabaseAgent{db: db}, nil
}

// Close closes the database connection
func (da *DatabaseAgent) Close() error {
	return da.db.Close()
}

// ExecuteQuery runs a SQL query and returns results as JSON
func (da *DatabaseAgent) ExecuteQuery(query string) (interface{}, error) {
	rows, err := da.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	cols, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("failed to get columns: %w", err)
	}

	var results []map[string]interface{}
	for rows.Next() {
		vals := make([]interface{}, len(cols))
		valPtrs := make([]interface{}, len(cols))
		for i := range cols {
			valPtrs[i] = &vals[i]
		}

		if err := rows.Scan(valPtrs...); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		entry := make(map[string]interface{})
		for i, col := range cols {
			var v interface{}
			val := vals[i]
			b, ok := val.([]byte)
			if ok {
				v = string(b)
			} else {
				v = val
			}
			entry[col] = v
		}
		results = append(results, entry)
	}

	return results, rows.Err()
}

// GetSchema returns table and column information
func (da *DatabaseAgent) GetSchema(tableName string) (interface{}, error) {
	query := `
	SELECT 
		TABLE_NAME,
		COLUMN_NAME,
		DATA_TYPE,
		IS_NULLABLE,
		COLUMN_DEFAULT
	FROM INFORMATION_SCHEMA.COLUMNS
	`
	if tableName != "" {
		query += fmt.Sprintf(" WHERE TABLE_NAME = '%s'", strings.ReplaceAll(tableName, "'", "''"))
	}
	query += " ORDER BY TABLE_NAME, ORDINAL_POSITION"

	return da.ExecuteQuery(query)
}

// ListTables returns all user tables in the database
func (da *DatabaseAgent) ListTables() (interface{}, error) {
	query := `
	SELECT 
		TABLE_NAME,
		(SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_NAME = T.TABLE_NAME) AS COLUMN_COUNT
	FROM INFORMATION_SCHEMA.TABLES T
	WHERE TABLE_TYPE = 'BASE TABLE'
	ORDER BY TABLE_NAME
	`
	return da.ExecuteQuery(query)
}

// GetTableData returns all rows from a table with optional limit
func (da *DatabaseAgent) GetTableData(tableName string, limit int) (interface{}, error) {
	if limit <= 0 {
		limit = 100
	}
	query := fmt.Sprintf("SELECT TOP %d * FROM [%s]", limit, strings.ReplaceAll(tableName, "]", "]]"))
	return da.ExecuteQuery(query)
}

// ExecuteUpdate runs an INSERT, UPDATE, or DELETE query
func (da *DatabaseAgent) ExecuteUpdate(query string) (interface{}, error) {
	result, err := da.db.Exec(query)
	if err != nil {
		return nil, fmt.Errorf("update failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("failed to get rows affected: %w", err)
	}

	return map[string]interface{}{
		"rows_affected": rowsAffected,
		"message":       fmt.Sprintf("Successfully executed: %d rows affected", rowsAffected),
	}, nil
}

// GetDatabaseStats returns counts of key tables
func (da *DatabaseAgent) GetDatabaseStats() (interface{}, error) {
	query := `
	SELECT
		(SELECT COUNT(*) FROM users) AS users_count,
		(SELECT COUNT(*) FROM students) AS students_count,
		(SELECT COUNT(*) FROM charges) AS charges_count,
		(SELECT COUNT(*) FROM payments) AS payments_count,
		(SELECT COUNT(*) FROM allocations) AS allocations_count,
		(SELECT COUNT(*) FROM ledger) AS ledger_entries,
		(SELECT COUNT(*) FROM audit_log) AS audit_log_entries
	`
	return da.ExecuteQuery(query)
}

// SeedTestData inserts sample test data (idempotent)
func (da *DatabaseAgent) SeedTestData() (interface{}, error) {
	results := make(map[string]interface{})

	// Check if seed data already exists
	var count int
	err := da.db.QueryRow("SELECT COUNT(*) FROM students WHERE student_id LIKE 'STUseed%'").Scan(&count)
	if err == nil && count > 0 {
		results["message"] = "Test data already exists, skipping seed"
		return results, nil
	}

	// Run seed script
	seedSQL := `
	IF NOT EXISTS (SELECT * FROM students WHERE student_id LIKE 'STUseed%')
	BEGIN
		INSERT INTO students (student_id, first_name, last_name, phone_number, parent_phone, class_name)
		VALUES 
			('STUseed001', 'Kwame', 'Mensah', '0241234567', '0241234567', 'Primary 6'),
			('STUseed002', 'Akosua', 'Boateng', NULL, '0541234568', 'Primary 5'),
			('STUseed003', 'Kofi', 'Asante', '0271234569', '0271234569', 'Primary 6');
	END
	`

	if _, err := da.db.Exec(seedSQL); err != nil {
		return nil, fmt.Errorf("failed to seed test data: %w", err)
	}

	results["message"] = "Test data seeded successfully"
	results["students_created"] = 3
	return results, nil
}
