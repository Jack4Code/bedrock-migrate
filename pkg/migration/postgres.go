package migration

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/lib/pq"
)

// PostgresDriver implements DatabaseDriver for PostgreSQL
type PostgresDriver struct {
	db *sql.DB
}

// NewPostgresDriver creates a new PostgreSQL driver
func NewPostgresDriver() (*PostgresDriver, error) {
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		// Build connection string from individual env vars
		host := os.Getenv("PG_HOST")
		if host == "" {
			host = "localhost"
		}
		port := os.Getenv("PG_PORT")
		if port == "" {
			port = "5432"
		}
		user := os.Getenv("PG_USER")
		if user == "" {
			user = "postgres"
		}
		password := os.Getenv("PG_PASSWORD")
		dbname := os.Getenv("PG_DATABASE")
		if dbname == "" {
			dbname = "postgres"
		}

		connStr = fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
			host, port, user, password, dbname)
	}

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to PostgreSQL: %w", err)
	}

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping PostgreSQL: %w", err)
	}

	return &PostgresDriver{db: db}, nil
}

// Initialize creates the schema_migrations table if it doesn't exist
func (p *PostgresDriver) Initialize() error {
	query := `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version BIGINT PRIMARY KEY,
			applied_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		)
	`

	_, err := p.db.Exec(query)
	if err != nil {
		return fmt.Errorf("failed to create schema_migrations table: %w", err)
	}

	return nil
}

// GetAppliedMigrations returns all applied migration versions
func (p *PostgresDriver) GetAppliedMigrations() ([]int64, error) {
	query := "SELECT version FROM schema_migrations ORDER BY version ASC"

	rows, err := p.db.Query(query)
	if err != nil {
		// If table doesn't exist, return empty list
		if err.Error() == `pq: relation "schema_migrations" does not exist` {
			return []int64{}, nil
		}
		return nil, fmt.Errorf("failed to query applied migrations: %w", err)
	}
	defer rows.Close()

	var versions []int64
	for rows.Next() {
		var version int64
		if err := rows.Scan(&version); err != nil {
			return nil, fmt.Errorf("failed to scan migration version: %w", err)
		}
		versions = append(versions, version)
	}

	return versions, rows.Err()
}

// MarkMigrationApplied marks a migration as applied
func (p *PostgresDriver) MarkMigrationApplied(version int64) error {
	query := "INSERT INTO schema_migrations (version) VALUES ($1)"

	_, err := p.db.Exec(query, version)
	if err != nil {
		return fmt.Errorf("failed to mark migration as applied: %w", err)
	}

	return nil
}

// MarkMigrationReverted removes a migration from applied list
func (p *PostgresDriver) MarkMigrationReverted(version int64) error {
	query := "DELETE FROM schema_migrations WHERE version = $1"

	_, err := p.db.Exec(query, version)
	if err != nil {
		return fmt.Errorf("failed to mark migration as reverted: %w", err)
	}

	return nil
}

// GetCurrentVersion returns the latest applied migration version
func (p *PostgresDriver) GetCurrentVersion() (int64, error) {
	query := "SELECT version FROM schema_migrations ORDER BY version DESC LIMIT 1"

	var version int64
	err := p.db.QueryRow(query).Scan(&version)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("failed to get current version: %w", err)
	}

	return version, nil
}

// ExecuteMigration executes a migration file
func (p *PostgresDriver) ExecuteMigration(migrationFile string, isUp bool) error {
	// Read migration file
	content, err := os.ReadFile(migrationFile)
	if err != nil {
		return fmt.Errorf("failed to read migration file: %w", err)
	}

	// Begin transaction
	tx, err := p.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	// Execute migration
	_, err = tx.Exec(string(content))
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to execute migration: %w", err)
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// GetDBType returns the database type
func (p *PostgresDriver) GetDBType() string {
	return "postgres"
}

// Close closes the database connection
func (p *PostgresDriver) Close() error {
	if p.db != nil {
		return p.db.Close()
	}
	return nil
}
