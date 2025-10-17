package example

import (
	"context"
	"testing"
	"time"

	"github.com/joeblew999/infra/core/pkg/testing/playwright"
)

// TestPlaywrightAdvanced demonstrates production features:
// - Retries for flaky tests
// - JUnit reporter for CI/CD
// - Trace collection on failure
// - Parallel worker control
// - Test filtering with grep
func TestPlaywrightAdvanced(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping advanced playwright test in short mode")
	}

	cfg := playwright.DefaultConfig()
	cfg.SourceDir = "."
	cfg.BaseURL = "http://localhost:8888"
	cfg.AutoInstallDeps = true
	cfg.Verbose = true

	// Production features
	cfg.Retries = 2                                            // Retry flaky tests twice
	cfg.Workers = 4                                             // Use 4 parallel workers
	cfg.Reporter = "junit"                                      // JUnit XML for CI/CD
	cfg.ReporterOutput = "test-results/junit.xml"              // Output file
	cfg.Trace = "on-first-retry"                                // Trace on failures
	cfg.CollectArtifacts = true                                 // Collect screenshots/videos/traces

	// Filter tests (example: only run homepage tests)
	cfg.Grep = "Homepage"

	// Server configuration
	cfg.ServerConfig = playwright.ServerConfig{
		Command: []string{"go", "run", "server.go"},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	result, err := playwright.Run(ctx, cfg)
	if err != nil {
		t.Logf("Test result:\n%s", result.String())

		// Show artifacts collected
		if len(result.Screenshots) > 0 {
			t.Logf("📸 Screenshots: %d", len(result.Screenshots))
			for _, s := range result.Screenshots {
				t.Logf("  - %s", s)
			}
		}
		if len(result.Videos) > 0 {
			t.Logf("🎥 Videos: %d", len(result.Videos))
			for _, v := range result.Videos {
				t.Logf("  - %s", v)
			}
		}
		if len(result.Traces) > 0 {
			t.Logf("🔍 Traces: %d", len(result.Traces))
			for _, tr := range result.Traces {
				t.Logf("  - %s", tr)
			}
		}

		t.Fatalf("Playwright tests failed: %v", err)
	}

	t.Logf("✅ Advanced test passed with %d retries configured", cfg.Retries)
	t.Logf("📊 JUnit report: %s", cfg.ReporterOutput)
}

// TestPlaywrightCIMode demonstrates CI/CD-optimized configuration
func TestPlaywrightCIMode(t *testing.T) {
	t.Skip("Example only - demonstrates CI/CD configuration")

	cfg := playwright.DefaultConfig()
	cfg.SourceDir = "."
	cfg.BaseURL = "http://localhost:8888"

	// CI/CD optimizations
	cfg.Workers = 2                    // Limit workers in CI
	cfg.Retries = 3                    // More retries in CI
	cfg.Reporter = "github"            // GitHub Actions reporter
	cfg.Trace = "retain-on-failure"    // Keep traces only on failure
	cfg.Video = "retain-on-failure"    // Keep videos only on failure
	cfg.Screenshot = "only-on-failure" // Screenshots only on failure
	cfg.CollectArtifacts = true        // Collect for CI artifacts upload

	ctx := context.Background()
	result, err := playwright.Run(ctx, cfg)
	if err != nil {
		t.Fatalf("CI tests failed:\n%s\nError: %v", result.String(), err)
	}
}

// TestPlaywrightDebug demonstrates debug mode for local development
func TestPlaywrightDebug(t *testing.T) {
	t.Skip("Example only - enables interactive debugging")

	cfg := playwright.DefaultConfig()
	cfg.SourceDir = "."
	cfg.BaseURL = "http://localhost:8888"

	// Debug mode
	cfg.Debug = true      // Enable Playwright Inspector
	cfg.Headed = true     // Show browser
	cfg.Workers = 1       // Single worker for debugging
	cfg.Grep = "Homepage" // Debug specific test

	cfg.ServerConfig = playwright.ServerConfig{
		Command: []string{"go", "run", "server.go"},
	}

	ctx := context.Background()
	_, err := playwright.Run(ctx, cfg)
	if err != nil {
		t.Fatalf("Debug run failed: %v", err)
	}
}

// TestPlaywrightSpecificFiles demonstrates running specific test files
func TestPlaywrightSpecificFiles(t *testing.T) {
	t.Skip("Example only - run specific test files")

	cfg := playwright.DefaultConfig()
	cfg.SourceDir = "."
	cfg.BaseURL = "http://localhost:8888"
	cfg.TestFiles = []string{
		"tests/homepage.spec.ts",
		"tests/navigation.spec.ts",
	}

	cfg.ServerConfig = playwright.ServerConfig{
		Command: []string{"go", "run", "server.go"},
	}

	ctx := context.Background()
	_, err := playwright.Run(ctx, cfg)
	if err != nil {
		t.Fatalf("Specific files test failed: %v", err)
	}
}
