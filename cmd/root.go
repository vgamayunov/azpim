package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/victor/azpim/internal/auth"
	"github.com/victor/azpim/internal/output"
	"github.com/victor/azpim/internal/pim"
)

var (
	subscriptionID string
	scopeFlag      string
)

// rootCmd represents the base command when called without any subcommands.
var rootCmd = &cobra.Command{
	Use:   "azpim",
	Short: "Azure PIM CLI — activate and manage Privileged Identity Management roles",
	Long: `azpim is a command-line tool for managing Azure Privileged Identity Management (PIM) roles.

It allows you to list eligible roles, activate/deactivate role assignments,
and view active PIM assignments — all from the terminal.

Prerequisites:
  - Azure CLI installed and authenticated (run 'az login' first)
  - Appropriate PIM role eligibilities configured in Azure AD`,
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&subscriptionID, "subscription", "s", "", "Azure subscription ID (defaults to 'az' default subscription)")
	rootCmd.PersistentFlags().StringVar(&scopeFlag, "scope", "", "Full ARM scope (overrides --subscription)")
}

// resolveScope determines the ARM scope to use for PIM operations.
func resolveScope() (string, error) {
	if scopeFlag != "" {
		return scopeFlag, nil
	}
	if subscriptionID != "" {
		return fmt.Sprintf("/subscriptions/%s", subscriptionID), nil
	}

	// Try to get default subscription from az CLI
	subID, err := getDefaultSubscription()
	if err != nil {
		return "", fmt.Errorf("no subscription specified and could not determine default: %w\nUse --subscription or --scope flag, or run 'az account set -s <subscription>'", err)
	}
	return fmt.Sprintf("/subscriptions/%s", subID), nil
}

// getDefaultSubscription retrieves the default subscription from az CLI config.
func getDefaultSubscription() (string, error) {
	// Use az CLI to get default subscription
	cmd := execCommand("az", "account", "show", "--query", "id", "--output", "tsv")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get default subscription from az CLI: %w", err)
	}
	subID := trimSpace(string(out))
	if subID == "" {
		return "", fmt.Errorf("az account show returned empty subscription ID")
	}
	return subID, nil
}

// initClients creates the auth credential, PIM client, and resolves the principal ID.
// This is a convenience function used by all subcommands.
func initClients(ctx context.Context) (*pim.Client, string, string, error) {
	// Create credential
	cred, err := auth.NewCredential()
	if err != nil {
		return nil, "", "", err
	}

	// Resolve scope
	scope, err := resolveScope()
	if err != nil {
		return nil, "", "", err
	}

	output.Info("Using scope: %s", scope)

	// Get principal ID
	principalID, err := auth.GetCurrentPrincipalID(ctx, cred)
	if err != nil {
		return nil, "", "", fmt.Errorf("failed to determine your Azure AD identity: %w", err)
	}

	// Create PIM client
	client, err := pim.NewClient(cred)
	if err != nil {
		return nil, "", "", err
	}

	return client, scope, principalID, nil
}
