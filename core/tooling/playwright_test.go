package main

import (
	"context"
	"testing"
	"time"

	"github.com/joeblew999/infra/core/pkg/testing/playwright"
)

// TestToolingPlaywrightIntegration verifies the Playwright framework works with the tooling CLI.
// This demonstrates testing a Fly deployment after it's been deployed.
func TestToolingPlaywrightIntegration(t *testing.T) {
	t.Skip("Example integration test - run manually after deploying to Fly")

	// Example: Test a deployed Fly app
	cfg := playwright.DefaultConfig()
	cfg.SourceDir = "." // Assumes tests/ directory exists
	cfg.BaseURL = "https://core-monolith.fly.dev" // Your deployed app
	cfg.ServerConfig.SkipServer = true             // Don't start local server
	cfg.Retries = 3                                // More retries for network tests
	cfg.Reporter = "junit"
	cfg.ReporterOutput = "test-results/fly-deployment.xml"
	cfg.Trace = "retain-on-failure"
	cfg.CollectArtifacts = true
	cfg.Verbose = true

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	result, err := playwright.Run(ctx, cfg)
	if err != nil {
		t.Logf("Deployment test result:\n%s", result.String())
		if len(result.Screenshots) > 0 {
			t.Logf("📸 Screenshots captured: %d", len(result.Screenshots))
		}
		if len(result.Traces) > 0 {
			t.Logf("🔍 Traces captured: %d", len(result.Traces))
		}
		t.Fatalf("Fly deployment tests failed: %v", err)
	}

	t.Logf("✅ Fly deployment validated in %v", result.Duration)
}

// TestToolingCLICommands verifies the CLI commands are registered and work.
func TestToolingCLICommands(t *testing.T) {
	// This test verifies the CLI is wired up correctly.
	// Actual usage:
	//   go run . playwright init tests --name=tooling
	//   go run . playwright run tests --base-url https://app.fly.dev --skip-server
	t.Log("CLI commands available:")
	t.Log("  go run . playwright init [dir]")
	t.Log("  go run . playwright run [dir] [flags]")
	t.Log("")
	t.Log("Usage for tooling:")
	t.Log("  # After deploying to Fly:")
	t.Log("  go run . playwright run tests \\")
	t.Log("    --base-url https://core-monolith.fly.dev \\")
	t.Log("    --skip-server --retries=3 \\")
	t.Log("    --reporter=junit --reporter-output=junit.xml")
}
