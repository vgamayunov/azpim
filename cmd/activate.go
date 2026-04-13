package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/victor/azpim/internal/output"
	"github.com/victor/azpim/internal/pim"
)

var (
	activateRole          string
	activateDuration      string
	activateJustification string
)

var activateCmd = &cobra.Command{
	Use:   "activate",
	Short: "Activate an eligible PIM role",
	Long: `Activate a role you are eligible for via Azure PIM.

Examples:
  azpim activate -r Contributor -j "Deploy to production" -s <subscription-id>
  azpim activate -r "Storage Blob Data Contributor" -j "Data migration" -d PT4H
  azpim activate --role Owner --justification "Emergency fix" --duration PT1H`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if activateRole == "" {
			return fmt.Errorf("--role is required")
		}
		if activateJustification == "" {
			return fmt.Errorf("--justification is required")
		}

		ctx := context.Background()

		client, scope, principalID, err := initClients(ctx)
		if err != nil {
			return err
		}

		output.Info("Looking up eligible role %q...", activateRole)

		// Find the eligible role
		roles, err := client.ListEligibleRoles(ctx, scope, principalID)
		if err != nil {
			return err
		}

		eligible, err := pim.FindEligibleRoleByName(roles, activateRole)
		if err != nil {
			return err
		}

		output.Info("Activating role %q at scope %s for %s...", eligible.RoleName, eligible.Scope, activateDuration)

		// Activate the role
		result, err := client.ActivateRole(ctx, eligible.Scope, pim.ActivateParams{
			RoleDefinitionID: eligible.RoleDefinitionID,
			EligibilityID:    eligible.EligibilityID,
			PrincipalID:      principalID,
			Justification:    activateJustification,
			Duration:         activateDuration,
		})
		if err != nil {
			return err
		}

		output.Success("Role activated successfully!")
		fmt.Println()
		fmt.Printf("  Role:          %s\n", result.RoleName)
		fmt.Printf("  Scope:         %s\n", result.Scope)
		fmt.Printf("  Status:        %s\n", result.Status)
		fmt.Printf("  Duration:      %s\n", activateDuration)
		fmt.Printf("  Justification: %s\n", result.Justification)

		return nil
	},
}

func init() {
	activateCmd.Flags().StringVarP(&activateRole, "role", "r", "", "Role name to activate (required)")
	activateCmd.Flags().StringVarP(&activateDuration, "duration", "d", "PT8H", "Activation duration in ISO 8601 format (e.g. PT1H, PT8H)")
	activateCmd.Flags().StringVarP(&activateJustification, "justification", "j", "", "Justification for the activation (required)")

	_ = activateCmd.MarkFlagRequired("role")
	_ = activateCmd.MarkFlagRequired("justification")

	rootCmd.AddCommand(activateCmd)
}
