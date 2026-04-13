package cmd

import (
	"context"
	"time"

	"github.com/spf13/cobra"
	"github.com/victor/azpim/internal/output"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show currently active PIM role assignments",
	Long:  `Lists all currently active PIM role assignments for the current user, including both activated and permanently assigned roles.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		client, scope, principalID, err := initClients(ctx)
		if err != nil {
			return err
		}

		output.Info("Fetching active assignments for principal %s...", principalID[:8]+"...")

		assignments, err := client.ListActiveAssignments(ctx, scope, principalID)
		if err != nil {
			return err
		}

		table := output.NewTable("ROLE", "SCOPE", "TYPE", "ACTIVATED AT", "EXPIRES AT")
		for _, a := range assignments {
			startStr := "—"
			if a.StartTime != nil {
				startStr = a.StartTime.Local().Format(time.DateTime)
			}
			endStr := "Never"
			if a.EndTime != nil {
				endStr = a.EndTime.Local().Format(time.DateTime)
			}
			table.AddRow(a.RoleName, a.Scope, a.AssignmentType, startStr, endStr)
		}
		table.Render()

		return nil
	},
}

func init() {
	rootCmd.AddCommand(statusCmd)
}
