package commands

import (
	"fmt"

	"github.com/spf13/cobra"
)

func createCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create <name>",
		Short: "Create a new migration",
		Long: `Create a new migration with the given name.
This will generate two files: one for the "up" migration and one for the "down" migration.

Example:
  migrate create add_users_table --type postgres
  migrate create add_products_collection --type mongo`,
		Args: cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			name := args[0]

			manager, err := getManager()
			if err != nil {
				handleError(err)
			}
			defer manager.Driver.Close()

			if err := manager.CreateMigration(name); err != nil {
				handleError(fmt.Errorf("failed to create migration: %w", err))
			}
		},
	}

	return cmd
}
