package cli

import (
	"encoding/json"
	"fmt"

	"github.com/joeblew999/infra/core/tooling/pkg/fly"
	"github.com/spf13/cobra"
)

// newBrowserActionsCommand exports browser action definitions for Playwright tests.
//
// This ensures DRY: The Go code defines what buttons to click,
// and Playwright reads this definition.
func newBrowserActionsCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "browser-actions",
		Short: "Export browser action definitions for testing",
		Long: `Export browser action definitions that Playwright tests can use.

This ensures the Go code and Playwright tests stay in sync:
- Go defines what the human clicks
- Playwright uses the same definitions
- When UI changes, update Go code once`,
		RunE: runBrowserActions,
	}
}

func runBrowserActions(cmd *cobra.Command, args []string) error {
	// Export all provider actions
	actions := map[string]interface{}{
		"fly": fly.FlyAuthBrowserActions(),
		// Future: Add Cloudflare, GitHub, etc.
	}

	// Output as JSON for Playwright to consume
	jsonData, err := json.MarshalIndent(actions, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal actions: %w", err)
	}

	fmt.Println(string(jsonData))
	return nil
}
