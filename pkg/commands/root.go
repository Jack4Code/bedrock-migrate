package commands

import (
	"fmt"
	"os"

	"github.com/Jack4Code/bedrock-migrate/pkg/migration"
	"github.com/spf13/cobra"
)

var (
	migrationsDir string
	dbType        string
	verbose       bool
	dryRun        bool
)

// MigrateCommand returns the root migrate command that can be embedded in other applications
func MigrateCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "migrate",
		Short: "Database migration tool for PostgreSQL and MongoDB",
		Long: `bedrock-migrate is a database migration tool that supports both PostgreSQL and MongoDB.
It can be used as a standalone CLI or embedded as a library in your applications.`,
	}

	// Add persistent flags
	cmd.PersistentFlags().StringVar(&migrationsDir, "dir", "./migrations", "Migrations directory path")
	cmd.PersistentFlags().StringVarP(&dbType, "type", "t", "", "Database type (postgres or mongo)")
	cmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Verbose output")
	cmd.PersistentFlags().BoolVar(&dryRun, "dry-run", false, "Show what would be executed without running")

	// Add subcommands
	cmd.AddCommand(createCommand())
	cmd.AddCommand(upCommand())
	cmd.AddCommand(downCommand())
	cmd.AddCommand(statusCommand())
	cmd.AddCommand(versionCommand())

	return cmd
}

// getManager creates a migration manager based on the database type
func getManager() (*migration.Manager, error) {
	if dbType == "" {
		return nil, fmt.Errorf("database type is required (use --type postgres or --type mongo)")
	}

	var driver migration.DatabaseDriver
	var err error

	switch dbType {
	case "postgres":
		driver, err = migration.NewPostgresDriver()
		if err != nil {
			return nil, fmt.Errorf("failed to create postgres driver: %w", err)
		}
	case "mongo":
		driver, err = migration.NewMongoDriver()
		if err != nil {
			return nil, fmt.Errorf("failed to create mongo driver: %w", err)
		}
	default:
		return nil, fmt.Errorf("unsupported database type: %s (supported: postgres, mongo)", dbType)
	}

	config := &migration.Config{
		MigrationsDir: migrationsDir,
		DBType:        dbType,
		Verbose:       verbose,
		DryRun:        dryRun,
	}

	return migration.NewManager(driver, config), nil
}

// handleError prints an error and exits
func handleError(err error) {
	fmt.Fprintf(os.Stderr, "Error: %v\n", err)
	os.Exit(1)
}
