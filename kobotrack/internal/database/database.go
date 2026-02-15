package database

import (
	"KoboTC/internal/config"
	"database/sql"
	"fmt"

	_ "github.com/denisenkom/go-mssqldb"
)

func Connect(cfg *config.Config) (*sql.DB, error) {
	var connString string

	if cfg.DBTrustedConnection {
		connString = fmt.Sprintf(
			"server=%s;database=%s;trusted_connection=yes",
			cfg.DBServer,
			cfg.DBDatabase,
		)
	} else {
		connString = fmt.Sprintf(
			"server=%s;database=%s;port=%s",
			cfg.DBServer,
			cfg.DBDatabase,
			cfg.DBPort,
		)
	}

	db, err := sql.Open("mssql", connString)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return db, nil
}
