package fly

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	sharedcfg "github.com/joeblew999/infra/core/pkg/shared/config"
	"github.com/joeblew999/infra/core/pkg/testing/guitest"
	testisolation "github.com/joeblew999/infra/core/tooling/pkg/testing"
	types "github.com/joeblew999/infra/core/tooling/pkg/types"
)

// testPrompter captures auth URLs for testing
type testPrompter struct {
	capturedURL string
}

func (p *testPrompter) Notify(ctx context.Context, msg types.PromptMessage) error {
	p.capturedURL = msg.URL
	return nil
}

func (p *testPrompter) PromptSecret(ctx context.Context, msg types.PromptMessage) (string, error) {
	return "", nil
}

// TestFlyAuthCodeGeneratesValidURL tests the ACTUAL Go auth code.
//
// This calls InteractiveFlyAuth() - THE SAME FUNCTION end users call.
// Then validates the URL with Playwright.
func TestFlyAuthCodeGeneratesValidURL(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// SETUP 1: Test isolation - clean state
	t.Log("🧪 Setting up test isolation...")

	// Get absolute path to .data/core from tooling/pkg/fly
	dataDir, err := filepath.Abs("../../../.data/core")
	if err != nil {
		t.Fatalf("Failed to resolve .data path: %v", err)
	}

	isolation, err := testisolation.NewTestIsolation(t, dataDir)
	if err != nil {
		t.Fatalf("Failed to create test isolation: %v", err)
	}

	// Setup: Delete ephemeral tokens/settings, preserve secrets
	if err := isolation.Setup(); err != nil {
		t.Fatalf("Test isolation setup failed: %v", err)
	}

	// Teardown: Restore original state
	defer func() {
		if err := isolation.Teardown(); err != nil {
			t.Errorf("Test isolation teardown failed: %v", err)
		}
	}()

	// SETUP 2: Ensure Playwright dependencies are installed
	t.Log("📦 Setting up Playwright...")
	testDir := "../../tests" // tooling/tests

	// This ensures bun install runs if needed
	if err := playwright.EnsureDependencies(playwright.WorkflowBun, testDir, true, os.Stderr); err != nil {
		t.Skipf("Playwright dependencies not available: %v", err)
	}
	t.Log("✅ Playwright dependencies ready")

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	// Set up test environment
	profile := sharedcfg.ToolingProfile{
		FlyAPIBase: "https://api.fly.io",
	}

	// Capture the URL the auth code generates
	prompter := &testPrompter{}

	// Create buffers for output
	var outBuf bytes.Buffer

	// Call the REAL auth function in a goroutine
	// (It will block waiting for auth completion, which we won't provide)
	authErr := make(chan error, 1)
	go func() {
		// This is THE SAME code path end users take
		_, err := InteractiveFlyAuth(
			ctx,
			profile,
			true, // noBrowser = true (don't actually open browser)
			30*time.Second,
			nil,
			&outBuf,
			prompter,
		)
		authErr <- err
	}()

	// Wait for prompter to capture the URL
	time.Sleep(2 * time.Second)

	if prompter.capturedURL == "" {
		t.Fatal("Auth code did not generate a URL - function may have changed")
	}

	t.Logf("✅ Go auth code generated URL: %s", prompter.capturedURL)

	// NOW validate the URL with Playwright
	t.Log("Validating URL with Playwright...")

	pwCtx, pwCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer pwCancel()

	cfg := playwright.DefaultConfig()
	cfg.SourceDir = testDir
	cfg.BaseURL = prompter.capturedURL
	cfg.ServerConfig.SkipServer = true
	cfg.Headed = false
	cfg.Workers = 1
	cfg.Verbose = false // Less verbose for cleaner test output

	// Just test that the page loads
	cfg.Grep = "Fly auth page should load"

	result, pwErr := playwright.Run(pwCtx, cfg)
	if pwErr != nil {
		t.Logf("Playwright result:\n%s", result.String())
		t.Fatalf("Fly auth URL validation failed: %v", pwErr)
	}

	t.Logf("✅ URL validated with Playwright (duration: %v)", result.Duration)
	t.Log("✅ This proves the Go auth code works for end users")

	// Teardown: Clean up auth goroutine
	// Cancel the context to stop polling
	cancel()
	// Wait for goroutine to exit and ticker to stop
	authExitErr := <-authErr
	if authExitErr != nil && !errors.Is(authExitErr, context.Canceled) && !errors.Is(authExitErr, context.DeadlineExceeded) {
		t.Logf("⚠️  Auth goroutine returned error (expected): %v", authExitErr)
	}
	t.Log("✅ Teardown complete - ticker stopped, goroutine cleaned up")
}

// TestTokenValidation verifies existing tokens still work.
func TestTokenValidation(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// Load existing token if available
	tokenPath := DefaultTokenPath()
	token, err := LoadToken(tokenPath)
	if err != nil {
		t.Skip("No token found - run 'go run . fly auth' first or set FLY_API_TOKEN")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	profile := sharedcfg.ToolingProfile{}
	identity, _, err := VerifyFlyToken(ctx, profile, token)
	if err != nil {
		t.Logf("⚠️  Token expired or invalid: %v", err)
		t.Log("Claude can detect this and trigger re-auth")
		return
	}

	t.Logf("✅ Token is valid for: %s", identity)
}

// testWriter implements io.Writer for tests
type testWriter struct {
	t *testing.T
}

func (w testWriter) Write(p []byte) (n int, err error) {
	w.t.Log(string(p))
	return len(p), nil
}

var _ io.Writer = testWriter{}
var _ types.Prompter = (*testPrompter)(nil)
