package commands

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	downTo    int64
	downCount int
)

func downCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "down",
		Short: "Revert applied migrations",
		Long: `Revert the last migration or a specific number/version of migrations.

Examples:
  migrate down --type postgres                    # Revert last migration
  migrate down --to 20240101120000 --type postgres # Revert migrations down to specific version
  migrate down -n 2 --type postgres               # Revert last 2 migrations
  migrate down --dry-run --type postgres          # Show what would be reverted without executing`,
		Run: func(cmd *cobra.Command, args []string) {
			manager, err := getManager()
			if err != nil {
				handleError(err)
			}
			defer manager.Driver.Close()

			// Default: revert last migration if no flags specified
			count := downCount
			if count == 0 && downTo < 0 {
				count = 1
			}

			if err := manager.MigrateDown(downTo, count); err != nil {
				handleError(fmt.Errorf("migration rollback failed: %w", err))
			}
		},
	}

	cmd.Flags().Int64Var(&downTo, "to", -1, "Revert migrations down to this version")
	cmd.Flags().IntVarP(&downCount, "n", "n", 0, "Revert last N migrations")

	return cmd
}
