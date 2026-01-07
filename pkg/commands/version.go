package commands

import (
	"fmt"

	"github.com/spf13/cobra"
)

func versionCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "version",
		Short: "Show current migration version",
		Long: `Display the current migration version (the latest applied migration).

Example:
  migrate version --type postgres`,
		Run: func(cmd *cobra.Command, args []string) {
			manager, err := getManager()
			if err != nil {
				handleError(err)
			}
			defer manager.Driver.Close()

			version, err := manager.GetCurrentVersion()
			if err != nil {
				handleError(fmt.Errorf("failed to get version: %w", err))
			}

			if version == 0 {
				fmt.Println("No migrations have been applied yet")
			} else {
				fmt.Printf("Current migration version: %d\n", version)
			}
		},
	}

	return cmd
}
