package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/joeblew999/infra/core/pkg/testing/guitest"
)

// BrowserAuthConfig configures browser-based authentication flows.
type BrowserAuthConfig struct {
	// URL to open in browser
	URL string

	// Timeout for the auth flow
	Timeout time.Duration

	// TestMode runs a simple page load test instead of full auth
	TestMode bool

	// Headless runs browser without UI
	Headless bool
}

// RunBrowserAuth uses Playwright to automate browser-based authentication.
//
// This replaces manual browser opening (open.Run(url)) with automated browser control.
//
// Usage:
//   cfg := BrowserAuthConfig{
//     URL: session.URL,  // From flyapi.StartCLISessionWebAuth()
//     Timeout: 5 * time.Minute,
//     Headless: false,  // Show browser for debugging
//   }
//   err := RunBrowserAuth(ctx, cfg)
func RunBrowserAuth(ctx context.Context, cfg BrowserAuthConfig) error {
	// Create temporary test directory for this auth session
	testDir := "/tmp/playwright-auth-" + fmt.Sprintf("%d", time.Now().Unix())

	// Configure Playwright
	pwCfg := playwright.DefaultConfig()
	pwCfg.SourceDir = testDir
	pwCfg.BaseURL = cfg.URL
	pwCfg.ServerConfig.SkipServer = true // No local server needed
	pwCfg.Headed = !cfg.Headless         // Show browser
	pwCfg.Workers = 1                     // Single browser instance

	if cfg.TestMode {
		// Just verify the page loads
		return testAuthPageLoads(ctx, cfg.URL)
	}

	// TODO: Full automation requires auth-specific logic
	// For now, just open the browser to the URL
	return fmt.Errorf("full browser automation not implemented yet - use testMode for page load testing")
}

// testAuthPageLoads verifies an auth URL loads correctly.
func testAuthPageLoads(ctx context.Context, url string) error {
	// This is a simple check - just verify the page is accessible
	// Real implementation would use Playwright to verify specific elements

	cfg := playwright.DefaultConfig()
	cfg.SourceDir = "/tmp/playwright-auth-test"
	cfg.BaseURL = url
	cfg.ServerConfig.SkipServer = true
	cfg.Workers = 1

	result, err := playwright.Run(ctx, cfg)
	if err != nil {
		return fmt.Errorf("auth page test failed: %w\n%s", err, result.String())
	}

	return nil
}

// TestFlyAuthURL verifies a Fly auth URL is valid and loads correctly.
//
// This can be called from the auth flow to verify the URL before showing it to the user.
func TestFlyAuthURL(ctx context.Context, authURL string) error {
	return testAuthPageLoads(ctx, authURL)
}

// TestCloudflareTokenPage verifies the Cloudflare token page loads.
func TestCloudflareTokenPage(ctx context.Context) error {
	return testAuthPageLoads(ctx, "https://dash.cloudflare.com/profile/api-tokens")
}
