package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/victor/azpim/internal/output"
	"github.com/victor/azpim/internal/pim"
)

var (
	deactivateRole string
)

var deactivateCmd = &cobra.Command{
	Use:   "deactivate",
	Short: "Deactivate an active PIM role",
	Long: `Deactivate a currently active PIM role assignment.

Examples:
  azpim deactivate -r Contributor -s <subscription-id>
  azpim deactivate --role "Storage Blob Data Contributor"`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if deactivateRole == "" {
			return fmt.Errorf("--role is required")
		}

		ctx := context.Background()

		client, scope, principalID, err := initClients(ctx)
		if err != nil {
			return err
		}

		output.Info("Looking up active assignment for %q...", deactivateRole)

		// Find the active assignment
		assignments, err := client.ListActiveAssignments(ctx, scope, principalID)
		if err != nil {
			return err
		}

		active, err := pim.FindActiveAssignmentByName(assignments, deactivateRole)
		if err != nil {
			return err
		}

		output.Info("Deactivating role %q at scope %s...", active.RoleName, active.Scope)

		// Deactivate the role
		err = client.DeactivateRole(ctx, active.Scope, pim.DeactivateParams{
			RoleDefinitionID: active.RoleDefinitionID,
			PrincipalID:      principalID,
		})
		if err != nil {
			return err
		}

		output.Success("Role %q deactivated successfully!", active.RoleName)
		fmt.Println()
		fmt.Printf("  Role:  %s\n", active.RoleName)
		fmt.Printf("  Scope: %s\n", active.Scope)

		return nil
	},
}

func init() {
	deactivateCmd.Flags().StringVarP(&deactivateRole, "role", "r", "", "Role name to deactivate (required)")

	_ = deactivateCmd.MarkFlagRequired("role")

	rootCmd.AddCommand(deactivateCmd)
}
