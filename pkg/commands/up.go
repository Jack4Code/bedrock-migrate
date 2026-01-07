package commands

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	upTo    int64
	upCount int
)

func upCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "up",
		Short: "Apply pending migrations",
		Long: `Apply all pending migrations or a specific number/version of migrations.

Examples:
  migrate up --type postgres                    # Apply all pending migrations
  migrate up --to 20240101120000 --type postgres # Apply migrations up to specific version
  migrate up -n 2 --type postgres               # Apply next 2 migrations
  migrate up --dry-run --type postgres          # Show what would be applied without executing`,
		Run: func(cmd *cobra.Command, args []string) {
			manager, err := getManager()
			if err != nil {
				handleError(err)
			}
			defer manager.Driver.Close()

			if err := manager.MigrateUp(upTo, upCount); err != nil {
				handleError(fmt.Errorf("migration failed: %w", err))
			}
		},
	}

	cmd.Flags().Int64Var(&upTo, "to", 0, "Apply migrations up to this version")
	cmd.Flags().IntVarP(&upCount, "n", "n", 0, "Apply next N migrations")

	return cmd
}
