package auth

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// ClearAuthFiles removes cached authentication files for fresh auth flows.
//
// This is used by:
// - CLI: `auth clear` command
// - Tests: TestIsolation.Setup()
//
// FILES REMOVED:
// - Fly settings and tokens
// - Cloudflare settings and tokens
//
// Returns list of removed files and any errors.
func ClearAuthFiles(dataDir string, out io.Writer) ([]string, error) {
	if out == nil {
		out = os.Stderr
	}

	files := []string{
		// Fly
		filepath.Join(dataDir, "fly", "settings.json"),
		filepath.Join(dataDir, "secrets", "fly", "access_token"),
		filepath.Join(dataDir, "secrets", "fly", "access_token.bak"),
		filepath.Join(dataDir, "secrets", "local", "fly", "token"),

		// Cloudflare
		filepath.Join(dataDir, "cloudflare", "settings.json"),
		filepath.Join(dataDir, "secrets", "cloudflare", "api_token"),
		filepath.Join(dataDir, "secrets", "local", "cloudflare", "settings"),
		filepath.Join(dataDir, "cloudflare", "active_token.backup"),
		filepath.Join(dataDir, "cloudflare", "tokens", "bootstrap.backup"),
	}

	var removed []string
	var lastErr error

	for _, file := range files {
		if _, err := os.Stat(file); err == nil {
			fmt.Fprintf(out, "   🗑️  Removing: %s\n", file)
			if err := os.Remove(file); err != nil {
				fmt.Fprintf(out, "      ⚠️  Failed: %v\n", err)
				lastErr = err
			} else {
				removed = append(removed, file)
			}
		} else if !os.IsNotExist(err) {
			lastErr = err
		}
	}

	if len(removed) == 0 {
		fmt.Fprintf(out, "   ℹ️  No cached files found\n")
	}

	return removed, lastErr
}
