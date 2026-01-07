package migration

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/fatih/color"
)

// Migration represents a single migration file
type Migration struct {
	Version   int64
	Name      string
	UpFile    string
	DownFile  string
	Applied   bool
	AppliedAt *time.Time
}

// MigrationTracker defines the interface for tracking applied migrations
type MigrationTracker interface {
	// Initialize creates the tracking table/collection if it doesn't exist
	Initialize() error
	// GetAppliedMigrations returns all applied migration versions
	GetAppliedMigrations() ([]int64, error)
	// MarkMigrationApplied marks a migration as applied
	MarkMigrationApplied(version int64) error
	// MarkMigrationReverted removes a migration from applied list
	MarkMigrationReverted(version int64) error
	// GetCurrentVersion returns the latest applied migration version
	GetCurrentVersion() (int64, error)
	// Close closes the database connection
	Close() error
}

// DatabaseDriver defines the interface for database-specific operations
type DatabaseDriver interface {
	MigrationTracker
	// ExecuteMigration executes a migration file
	ExecuteMigration(migrationFile string, isUp bool) error
	// GetDBType returns the database type (postgres, mongo)
	GetDBType() string
}

// Config holds the migration configuration
type Config struct {
	MigrationsDir string
	DBType        string
	Verbose       bool
	DryRun        bool
}

// Manager handles migration operations
type Manager struct {
	Driver DatabaseDriver
	Config *Config
}

// NewManager creates a new migration manager
func NewManager(driver DatabaseDriver, config *Config) *Manager {
	return &Manager{
		Driver: driver,
		Config: config,
	}
}

// GetMigrationsDir returns the migrations directory for the current database type
func (m *Manager) GetMigrationsDir() string {
	return filepath.Join(m.Config.MigrationsDir, m.Driver.GetDBType())
}

// LoadMigrations loads all migration files from the migrations directory
func (m *Manager) LoadMigrations() ([]*Migration, error) {
	dir := m.GetMigrationsDir()

	// Check if directory exists
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return []*Migration{}, nil
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("failed to read migrations directory: %w", err)
	}

	// Get applied migrations
	appliedVersions, err := m.Driver.GetAppliedMigrations()
	if err != nil {
		return nil, fmt.Errorf("failed to get applied migrations: %w", err)
	}

	appliedMap := make(map[int64]bool)
	for _, v := range appliedVersions {
		appliedMap[v] = true
	}

	// Parse migration files
	migrationsMap := make(map[int64]*Migration)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		if !strings.HasSuffix(name, ".up.sql") &&
			!strings.HasSuffix(name, ".down.sql") &&
			!strings.HasSuffix(name, ".up.js") &&
			!strings.HasSuffix(name, ".down.js") {
			continue
		}

		// Parse version and name
		parts := strings.SplitN(name, "_", 2)
		if len(parts) != 2 {
			continue
		}

		version, err := strconv.ParseInt(parts[0], 10, 64)
		if err != nil {
			continue
		}

		// Get migration name without extension
		var migrationName string
		var isUp bool
		if strings.HasSuffix(name, ".up.sql") {
			migrationName = strings.TrimSuffix(parts[1], ".up.sql")
			isUp = true
		} else if strings.HasSuffix(name, ".down.sql") {
			migrationName = strings.TrimSuffix(parts[1], ".down.sql")
			isUp = false
		} else if strings.HasSuffix(name, ".up.js") {
			migrationName = strings.TrimSuffix(parts[1], ".up.js")
			isUp = true
		} else if strings.HasSuffix(name, ".down.js") {
			migrationName = strings.TrimSuffix(parts[1], ".down.js")
			isUp = false
		}

		// Create or update migration entry
		if _, exists := migrationsMap[version]; !exists {
			migrationsMap[version] = &Migration{
				Version: version,
				Name:    migrationName,
				Applied: appliedMap[version],
			}
		}

		if isUp {
			migrationsMap[version].UpFile = filepath.Join(dir, name)
		} else {
			migrationsMap[version].DownFile = filepath.Join(dir, name)
		}
	}

	// Convert map to slice and sort
	migrations := make([]*Migration, 0, len(migrationsMap))
	for _, m := range migrationsMap {
		migrations = append(migrations, m)
	}

	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].Version < migrations[j].Version
	})

	return migrations, nil
}

// GetPendingMigrations returns migrations that haven't been applied
func (m *Manager) GetPendingMigrations() ([]*Migration, error) {
	all, err := m.LoadMigrations()
	if err != nil {
		return nil, err
	}

	pending := make([]*Migration, 0)
	for _, mig := range all {
		if !mig.Applied {
			pending = append(pending, mig)
		}
	}

	return pending, nil
}

// GetAppliedMigrations returns migrations that have been applied
func (m *Manager) GetAppliedMigrations() ([]*Migration, error) {
	all, err := m.LoadMigrations()
	if err != nil {
		return nil, err
	}

	applied := make([]*Migration, 0)
	for _, mig := range all {
		if mig.Applied {
			applied = append(applied, mig)
		}
	}

	return applied, nil
}

// Log prints a message with optional color
func (m *Manager) Log(msg string, c *color.Color) {
	if m.Config.Verbose || c != nil {
		if c != nil {
			c.Println(msg)
		} else {
			fmt.Println(msg)
		}
	}
}

// LogSuccess prints a success message in green
func (m *Manager) LogSuccess(msg string) {
	m.Log(msg, color.New(color.FgGreen))
}

// LogError prints an error message in red
func (m *Manager) LogError(msg string) {
	m.Log(msg, color.New(color.FgRed))
}

// LogInfo prints an info message in yellow
func (m *Manager) LogInfo(msg string) {
	m.Log(msg, color.New(color.FgYellow))
}

// MigrateUp applies pending migrations
func (m *Manager) MigrateUp(targetVersion int64, count int) error {
	if err := m.Driver.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize migration tracker: %w", err)
	}

	pending, err := m.GetPendingMigrations()
	if err != nil {
		return err
	}

	if len(pending) == 0 {
		m.LogInfo("No pending migrations")
		return nil
	}

	// Filter migrations based on target version or count
	toApply := pending
	if targetVersion > 0 {
		toApply = make([]*Migration, 0)
		for _, mig := range pending {
			if mig.Version <= targetVersion {
				toApply = append(toApply, mig)
			}
		}
	} else if count > 0 {
		if count < len(pending) {
			toApply = pending[:count]
		}
	}

	if len(toApply) == 0 {
		m.LogInfo("No migrations to apply")
		return nil
	}

	m.LogInfo(fmt.Sprintf("Applying %d migration(s)...", len(toApply)))

	for _, mig := range toApply {
		if mig.UpFile == "" {
			return fmt.Errorf("migration %d (%s) has no up file", mig.Version, mig.Name)
		}

		if m.Config.DryRun {
			m.LogInfo(fmt.Sprintf("[DRY RUN] Would apply: %d_%s", mig.Version, mig.Name))
			continue
		}

		m.Log(fmt.Sprintf("Applying: %d_%s", mig.Version, mig.Name), nil)

		if err := m.Driver.ExecuteMigration(mig.UpFile, true); err != nil {
			m.LogError(fmt.Sprintf("Failed to apply migration %d: %v", mig.Version, err))
			return err
		}

		if err := m.Driver.MarkMigrationApplied(mig.Version); err != nil {
			return fmt.Errorf("failed to mark migration as applied: %w", err)
		}

		m.LogSuccess(fmt.Sprintf("✓ Applied: %d_%s", mig.Version, mig.Name))
	}

	if !m.Config.DryRun {
		m.LogSuccess(fmt.Sprintf("Successfully applied %d migration(s)", len(toApply)))
	}

	return nil
}

// MigrateDown reverts applied migrations
func (m *Manager) MigrateDown(targetVersion int64, count int) error {
	if err := m.Driver.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize migration tracker: %w", err)
	}

	applied, err := m.GetAppliedMigrations()
	if err != nil {
		return err
	}

	if len(applied) == 0 {
		m.LogInfo("No applied migrations to revert")
		return nil
	}

	// Sort in reverse order for rollback
	sort.Slice(applied, func(i, j int) bool {
		return applied[i].Version > applied[j].Version
	})

	// Filter migrations based on target version or count
	toRevert := applied
	if targetVersion >= 0 {
		toRevert = make([]*Migration, 0)
		for _, mig := range applied {
			if mig.Version > targetVersion {
				toRevert = append(toRevert, mig)
			}
		}
	} else if count > 0 {
		if count < len(applied) {
			toRevert = applied[:count]
		}
	}

	if len(toRevert) == 0 {
		m.LogInfo("No migrations to revert")
		return nil
	}

	m.LogInfo(fmt.Sprintf("Reverting %d migration(s)...", len(toRevert)))

	for _, mig := range toRevert {
		if mig.DownFile == "" {
			return fmt.Errorf("migration %d (%s) has no down file", mig.Version, mig.Name)
		}

		if m.Config.DryRun {
			m.LogInfo(fmt.Sprintf("[DRY RUN] Would revert: %d_%s", mig.Version, mig.Name))
			continue
		}

		m.Log(fmt.Sprintf("Reverting: %d_%s", mig.Version, mig.Name), nil)

		if err := m.Driver.ExecuteMigration(mig.DownFile, false); err != nil {
			m.LogError(fmt.Sprintf("Failed to revert migration %d: %v", mig.Version, err))
			return err
		}

		if err := m.Driver.MarkMigrationReverted(mig.Version); err != nil {
			return fmt.Errorf("failed to mark migration as reverted: %w", err)
		}

		m.LogSuccess(fmt.Sprintf("✓ Reverted: %d_%s", mig.Version, mig.Name))
	}

	if !m.Config.DryRun {
		m.LogSuccess(fmt.Sprintf("Successfully reverted %d migration(s)", len(toRevert)))
	}

	return nil
}

// GetStatus returns the migration status
func (m *Manager) GetStatus() ([]*Migration, error) {
	if err := m.Driver.Initialize(); err != nil {
		return nil, fmt.Errorf("failed to initialize migration tracker: %w", err)
	}

	return m.LoadMigrations()
}

// GetCurrentVersion returns the current migration version
func (m *Manager) GetCurrentVersion() (int64, error) {
	if err := m.Driver.Initialize(); err != nil {
		return 0, fmt.Errorf("failed to initialize migration tracker: %w", err)
	}

	return m.Driver.GetCurrentVersion()
}

// CreateMigration creates new migration files
func (m *Manager) CreateMigration(name string) error {
	dir := m.GetMigrationsDir()

	// Create directory if it doesn't exist
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create migrations directory: %w", err)
	}

	// Generate timestamp
	timestamp := time.Now().Format("20060102150405")
	version := fmt.Sprintf("%s_%s", timestamp, name)

	// Determine file extension
	ext := ".sql"
	if m.Driver.GetDBType() == "mongo" {
		ext = ".js"
	}

	upFile := filepath.Join(dir, version+".up"+ext)
	downFile := filepath.Join(dir, version+".down"+ext)

	// Create up migration file
	upContent := m.getTemplateContent(true)
	if err := os.WriteFile(upFile, []byte(upContent), 0644); err != nil {
		return fmt.Errorf("failed to create up migration file: %w", err)
	}

	// Create down migration file
	downContent := m.getTemplateContent(false)
	if err := os.WriteFile(downFile, []byte(downContent), 0644); err != nil {
		return fmt.Errorf("failed to create down migration file: %w", err)
	}

	m.LogSuccess(fmt.Sprintf("Created migration files:"))
	fmt.Printf("  %s\n", upFile)
	fmt.Printf("  %s\n", downFile)

	return nil
}

// getTemplateContent returns template content based on database type
func (m *Manager) getTemplateContent(isUp bool) string {
	dbType := m.Driver.GetDBType()

	if dbType == "mongo" {
		if isUp {
			return `// Migration up
db.getCollection('your_collection').insertOne({
  // Your migration logic here
});
`
		}
		return `// Migration down
db.getCollection('your_collection').deleteOne({
  // Your rollback logic here
});
`
	}

	// PostgreSQL
	if isUp {
		return `-- Migration up
-- Your SQL migration here

`
	}
	return `-- Migration down
-- Your SQL rollback here

`
}
