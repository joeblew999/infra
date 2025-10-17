package example_test

import (
	"context"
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
	}

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeout)
	defer cancel()

	// Run the complete workflow:
	// 1. Verify bun/pnpm is available
	// 2. Install Playwright browsers (if needed)
	// 3. Start the server (go run ./server)
	// 4. Wait for HTTP endpoint to be ready
	// 5. Run Playwright tests (from tests/ directory)
	// 6. Stop the server gracefully
	if err := playwright.Run(ctx, cfg); err != nil {
		t.Fatalf("playwright tests failed: %v", err)
	}

	t.Log("✅ All Playwright tests passed!")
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
	}

	ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeout)
	defer cancel()

	if err := playwright.Run(ctx, cfg); err != nil {
		t.Fatalf("playwright tests failed: %v", err)
	}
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
	}

	ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeout)
	defer cancel()

	if err := playwright.Run(ctx, cfg); err != nil {
		t.Fatalf("playwright tests failed: %v", err)
	}
}
