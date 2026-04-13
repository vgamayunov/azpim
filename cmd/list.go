package cmd

import (
	"context"
	"time"

	"github.com/spf13/cobra"
	"github.com/victor/azpim/internal/output"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List roles you are eligible to activate",
	Long:  `Lists all PIM role eligibilities for the current user at the specified scope (subscription).`,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		client, scope, principalID, err := initClients(ctx)
		if err != nil {
			return err
		}

		output.Info("Fetching eligible roles for principal %s...", principalID[:8]+"...")

		roles, err := client.ListEligibleRoles(ctx, scope, principalID)
		if err != nil {
			return err
		}

		table := output.NewTable("ROLE", "SCOPE", "ELIGIBLE SINCE", "EXPIRES")
		for _, r := range roles {
			startStr := "—"
			if r.StartTime != nil {
				startStr = r.StartTime.Local().Format(time.DateTime)
			}
			endStr := "Never"
			if r.EndTime != nil {
				endStr = r.EndTime.Local().Format(time.DateTime)
			}
			table.AddRow(r.RoleName, r.Scope, startStr, endStr)
		}
		table.Render()

		return nil
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
