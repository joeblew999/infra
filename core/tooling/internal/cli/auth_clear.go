package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/joeblew999/infra/core/tooling/pkg/auth"
)

func newAuthClearCommand(profileFlag *string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "clear",
		Short: "Clear cached authentication credentials",
		Long: `Remove cached authentication tokens and settings.

This forces fresh authentication on the next workflow run.

WHAT GETS CLEARED:
  • Fly.io settings and tokens
  • Cloudflare settings and tokens

LOCATIONS:
  .data/core/fly/settings.json
  .data/core/secrets/fly/access_token
  .data/core/cloudflare/settings.json
  .data/core/secrets/cloudflare/api_token

NOTE: This does NOT delete your actual tokens on Fly/Cloudflare servers.
It only removes locally cached copies, requiring you to re-authenticate.`,
		Example: `  # Clear all cached credentials:
  core-tool auth clear

  # The command will show you exactly what files it removes`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runAuthClear()
		},
	}

	return cmd
}

func runAuthClear() error {
	// Determine data directory
	dataDir := filepath.Join(".data", "core")
	if absPath, err := filepath.Abs(dataDir); err == nil {
		dataDir = absPath
	}

	fmt.Printf("🧹 Clearing cached credentials from: %s\n\n", dataDir)

	// Use the auth.ClearAuthFiles function
	removed, err := auth.ClearAuthFiles(dataDir, os.Stdout)

	fmt.Println()
	if len(removed) > 0 {
		fmt.Printf("✅ Cleared %d file(s)\n", len(removed))
		fmt.Printf("\n💡 Next deployment will require browser authentication\n")
	}

	if err != nil {
		fmt.Printf("\n⚠️  Some errors occurred (see above)\n")
		return fmt.Errorf("failed to clear some credentials")
	}

	return nil
}
