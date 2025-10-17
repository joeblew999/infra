package example_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	playwright "github.com/joeblew999/infra/core/pkg/testing/playwright"
)

// TestPlaywrightExample demonstrates how to use the Playwright framework
// with a real web server and browser automation tests.
//
// Run with:
//   go test -v
//   go test -v -run TestPlaywrightExample
//
// Run in headed mode (show browser):
//   PLAYWRIGHT_HEADED=1 go test -v
func TestPlaywrightExample(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping playwright tests in short mode")
	}

	// Get path to example directory (where tests/ and server/ live)
	exampleDir, err := filepath.Abs(".")
	if err != nil {
		t.Fatalf("failed to get example directory: %v", err)
	}

	// Configure the test run
	cfg := playwright.Config{
		SourceDir: exampleDir,
		BaseURL:   "http://localhost:8888",
		Workflow:  playwright.WorkflowBun, // or WorkflowNode
		Headed:    false,                  // set to true to see browser
		Timeout:   2 * time.Minute,

		ServerConfig: playwright.ServerConfig{
			// Run the example server
			Command: []string{"go", "run", "./server"},

			// Wait up to 30s for server to be ready
			StartTimeout: 30 * time.Second,
		},

		// Use smart caching - skip browser install if already present
		SkipBrowserInstall: true,

		// Auto-install npm/bun dependencies if needed
		AutoInstallDeps: true,

		// Only install chromium (faster than all browsers)
		Browsers: []string{"chromium"},
	}

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeout)
	defer cancel()

	// Run the complete workflow - now returns Result
	result, err := playwright.Run(ctx, cfg)
	if err != nil {
		// Show detailed result even on failure
		t.Logf("Playwright execution result:\n%s", result.String())
		t.Fatalf("playwright tests failed: %v", err)
	}

	// Success - show result summary
	t.Logf("Playwright execution result:\n%s", result.String())
	t.Log("✅ All Playwright tests passed!")
}

// TestPlaywrightExampleVerbose demonstrates using verbose mode for debugging.
func TestPlaywrightExampleVerbose(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping playwright tests in short mode")
	}

	exampleDir, err := filepath.Abs(".")
	if err != nil {
		t.Fatalf("failed to get example directory: %v", err)
	}

	cfg := playwright.Config{
		SourceDir: exampleDir,
		BaseURL:   "http://localhost:8888",
		Workflow:  playwright.WorkflowBun,
		Timeout:   2 * time.Minute,
		Verbose:   true, // Enable verbose logging

		ServerConfig: playwright.ServerConfig{
			Command:      []string{"go", "run", "./server"},
			StartTimeout: 30 * time.Second,
		},

		SkipBrowserInstall: true,
		AutoInstallDeps:    true,
		Browsers:           []string{"chromium"},
	}

	ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeout)
	defer cancel()

	result, err := playwright.Run(ctx, cfg)
	if err != nil {
		t.Logf("Result:\n%s", result.String())
		t.Fatalf("playwright tests failed: %v", err)
	}

	t.Logf("Result:\n%s", result.String())
}

// TestPlaywrightExampleWithOutputCapture demonstrates capturing server and test output.
func TestPlaywrightExampleWithOutputCapture(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping playwright tests in short mode")
	}

	exampleDir, err := filepath.Abs(".")
	if err != nil {
		t.Fatalf("failed to get example directory: %v", err)
	}

	// Capture output to buffers
	var serverBuf, testBuf bytes.Buffer

	cfg := playwright.Config{
		SourceDir: exampleDir,
		BaseURL:   "http://localhost:8888",
		Workflow:  playwright.WorkflowBun,
		Timeout:   2 * time.Minute,

		ServerConfig: playwright.ServerConfig{
			Command:      []string{"go", "run", "./server"},
			StartTimeout: 30 * time.Second,
		},

		// Capture output while still showing it
		ServerOut: &serverBuf,
		TestOut:   &testBuf,

		SkipBrowserInstall: true,
		AutoInstallDeps:    true,
		Browsers:           []string{"chromium"},
	}

	ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeout)
	defer cancel()

	result, err := playwright.Run(ctx, cfg)
	if err != nil {
		t.Logf("Server output:\n%s", serverBuf.String())
		t.Logf("Test output:\n%s", testBuf.String())
		t.Logf("Result:\n%s", result.String())
		t.Fatalf("playwright tests failed: %v", err)
	}

	// Output is also captured in Result
	if result.ServerLogs.Len() > 0 {
		t.Logf("Server logs (%d bytes captured)", result.ServerLogs.Len())
	}
	if result.TestOutput.Len() > 0 {
		t.Logf("Test output (%d bytes captured)", result.TestOutput.Len())
	}
}

// TestPlaywrightExampleWithBinary demonstrates using a pre-compiled binary
// instead of 'go run' for faster server startup.
//
// Build first:
//   go build -o server-bin ./server
//
// Then run:
//   go test -v -run TestPlaywrightExampleWithBinary
func TestPlaywrightExampleWithBinary(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping playwright tests in short mode")
	}

	exampleDir, err := filepath.Abs(".")
	if err != nil {
		t.Fatalf("failed to get example directory: %v", err)
	}

	cfg := playwright.Config{
		SourceDir: exampleDir,
		BaseURL:   "http://localhost:8888",
		Workflow:  playwright.WorkflowBun,
		Timeout:   2 * time.Minute,

		ServerConfig: playwright.ServerConfig{
			// Use pre-compiled binary
			Binary: "./server-bin",

			StartTimeout: 30 * time.Second,
		},

		SkipBrowserInstall: true,
		AutoInstallDeps:    true,
		Browsers:           []string{"chromium"},
	}

	ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeout)
	defer cancel()

	result, err := playwright.Run(ctx, cfg)
	if err != nil {
		t.Logf("Result:\n%s", result.String())
		t.Fatalf("playwright tests failed: %v", err)
	}

	t.Logf("Result:\n%s", result.String())
}

// TestPlaywrightExampleExternalServer demonstrates testing against
// a server that's already running (started separately).
//
// Start server first:
//   go run ./server
//
// Then in another terminal:
//   go test -v -run TestPlaywrightExampleExternalServer
func TestPlaywrightExampleExternalServer(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping playwright tests in short mode")
	}

	exampleDir, err := filepath.Abs(".")
	if err != nil {
		t.Fatalf("failed to get example directory: %v", err)
	}

	cfg := playwright.Config{
		SourceDir: exampleDir,
		BaseURL:   "http://localhost:8888",
		Workflow:  playwright.WorkflowBun,
		Timeout:   2 * time.Minute,

		ServerConfig: playwright.ServerConfig{
			// Don't start server - it's already running
			SkipServer: true,
		},

		SkipBrowserInstall: true,
		AutoInstallDeps:    true,
		Browsers:           []string{"chromium"},
	}

	ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeout)
	defer cancel()

	result, err := playwright.Run(ctx, cfg)
	if err != nil {
		t.Logf("Result:\n%s", result.String())
		t.Fatalf("playwright tests failed: %v", err)
	}

	t.Logf("Result:\n%s", result.String())
}

// TestPlaywrightExampleForceReinstall demonstrates forcing browser reinstallation.
// Only run this when you need to update browsers.
func TestPlaywrightExampleForceReinstall(t *testing.T) {
	t.Skip("Skip by default - only run manually to force browser reinstall")

	exampleDir, err := filepath.Abs(".")
	if err != nil {
		t.Fatalf("failed to get example directory: %v", err)
	}

	cfg := playwright.Config{
		SourceDir: exampleDir,
		BaseURL:   "http://localhost:8888",
		Workflow:  playwright.WorkflowBun,
		Timeout:   5 * time.Minute, // Longer timeout for download

		ServerConfig: playwright.ServerConfig{
			Command:      []string{"go", "run", "./server"},
			StartTimeout: 30 * time.Second,
		},

		// Force reinstall browsers
		ForceReinstall:     true,
		SkipBrowserInstall: false,
		AutoInstallDeps:    true,
		Browsers:           []string{"chromium"},
		Verbose:            true,
		TestOut:            os.Stdout,
	}

	ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeout)
	defer cancel()

	result, err := playwright.Run(ctx, cfg)
	if err != nil {
		t.Logf("Result:\n%s", result.String())
		t.Fatalf("playwright tests failed: %v", err)
	}

	t.Logf("Result:\n%s", result.String())
}
