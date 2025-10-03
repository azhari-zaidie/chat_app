package database

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"

	"chatapp.com/config"
)

func NewPostgresDB(cfg *config.Config) (*sql.DB, error) {
	connStr := cfg.GetDatabaseURL()

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		// return nil, err
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Set connection pool settings if needed
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	// db.SetConnMaxLifetime(5 * time.Minute)

	// Test the connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return db, nil
}
