package commands

import (
	"fmt"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

func statusCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show migration status",
		Long: `Display the status of all migrations, showing which have been applied and which are pending.

Example:
  migrate status --type postgres`,
		Run: func(cmd *cobra.Command, args []string) {
			manager, err := getManager()
			if err != nil {
				handleError(err)
			}
			defer manager.Driver.Close()

			migrations, err := manager.GetStatus()
			if err != nil {
				handleError(fmt.Errorf("failed to get status: %w", err))
			}

			if len(migrations) == 0 {
				fmt.Println("No migrations found")
				return
			}

			// Print header
			green := color.New(color.FgGreen)
			yellow := color.New(color.FgYellow)

			fmt.Println("\nMigration Status:")
			fmt.Println("=================")
			fmt.Printf("%-20s %-40s %s\n", "Version", "Name", "Status")
			fmt.Println("------------------------------------------------------------")

			appliedCount := 0
			pendingCount := 0

			for _, mig := range migrations {
				status := "PENDING"
				statusColor := yellow
				if mig.Applied {
					status = "APPLIED"
					statusColor = green
					appliedCount++
				} else {
					pendingCount++
				}

				fmt.Printf("%-20d %-40s ", mig.Version, mig.Name)
				statusColor.Println(status)
			}

			fmt.Println("------------------------------------------------------------")
			fmt.Printf("Total: %d | ", len(migrations))
			green.Printf("Applied: %d", appliedCount)
			fmt.Print(" | ")
			yellow.Printf("Pending: %d\n", pendingCount)
			fmt.Println()
		},
	}

	return cmd
}
