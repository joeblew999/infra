package auth

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/joeblew999/infra/core/pkg/testing/guitest"
)

// AutomatedBrowserAuth performs fully automated browser-based authentication.
//
// This is used by Claude to autonomously authenticate without human intervention.
//
// For Fly:
//   1. Opens Fly auth URL (from flyapi.StartCLISessionWebAuth)
//   2. Playwright automates the login flow
//   3. Waits for callback/token
//
// For Cloudflare:
//   1. Opens Cloudflare token creation page
//   2. Playwright automates token creation
//   3. Extracts and returns the token
type AutomatedBrowserAuth struct {
	// Provider is "fly" or "cloudflare"
	Provider string

	// AuthURL is the authentication URL to open
	AuthURL string

	// Credentials for automated login (optional, may use stored session)
	Email    string
	Password string

	// Timeout for the entire auth flow
	Timeout time.Duration

	// Headless runs without visible browser (true for CI/CD, false for debugging)
	Headless bool

	// TestDir is where Playwright test files are located
	TestDir string
}

// Execute runs the automated browser auth flow.
//
// Returns the extracted token or error.
func (a *AutomatedBrowserAuth) Execute(ctx context.Context) (string, error) {
	if a.TestDir == "" {
		// Use tooling tests directory
		a.TestDir = filepath.Join("tooling", "tests")
	}

	// Create Playwright config
	cfg := playwright.DefaultConfig()
	cfg.SourceDir = a.TestDir
	cfg.BaseURL = a.AuthURL
	cfg.ServerConfig.SkipServer = true
	cfg.Headed = !a.Headless
	cfg.Workers = 1
	cfg.Verbose = true

	// Set environment variables for the test to use
	if a.Email != "" {
		os.Setenv("AUTH_EMAIL", a.Email)
	}
	if a.Password != "" {
		os.Setenv("AUTH_PASSWORD", a.Password)
	}
	os.Setenv("AUTH_PROVIDER", a.Provider)
	os.Setenv("AUTH_URL", a.AuthURL)

	defer func() {
		os.Unsetenv("AUTH_EMAIL")
		os.Unsetenv("AUTH_PASSWORD")
		os.Unsetenv("AUTH_PROVIDER")
		os.Unsetenv("AUTH_URL")
	}()

	// Run specific auth flow test
	switch a.Provider {
	case "fly":
		cfg.Grep = "Automated Fly Auth"
	case "cloudflare":
		cfg.Grep = "Automated Cloudflare Auth"
	default:
		return "", fmt.Errorf("unsupported provider: %s", a.Provider)
	}

	result, err := playwright.Run(ctx, cfg)
	if err != nil {
		return "", fmt.Errorf("browser auth failed: %w\n%s", err, result.String())
	}

	// TODO: Extract token from Playwright test results
	// For now, this is a placeholder - the actual token extraction
	// needs to be implemented in the Playwright tests
	return "", fmt.Errorf("token extraction not yet implemented")
}

// ValidateAuthFlow tests that the auth flow works without actually logging in.
//
// This is what Claude uses to verify the tooling's auth code is functional.
func ValidateAuthFlow(ctx context.Context, provider, authURL string, headless bool) error {
	cfg := playwright.DefaultConfig()
	cfg.SourceDir = filepath.Join("tooling", "tests")
	cfg.BaseURL = authURL
	cfg.ServerConfig.SkipServer = true
	cfg.Headed = !headless
	cfg.Workers = 1
	cfg.Verbose = true

	// Run validation tests (page loads, forms present, etc.)
	cfg.Grep = "Tooling Auth Flows"

	os.Setenv("AUTH_PROVIDER", provider)
	os.Setenv("AUTH_URL", authURL)
	defer func() {
		os.Unsetenv("AUTH_PROVIDER")
		os.Unsetenv("AUTH_URL")
	}()

	result, err := playwright.Run(ctx, cfg)
	if err != nil {
		return fmt.Errorf("auth flow validation failed: %w\n%s", err, result.String())
	}

	return nil
}

// VerifyTokenValid checks if a stored token is still valid.
//
// This is used by Claude to detect when tokens expire and need renewal.
func VerifyTokenValid(ctx context.Context, provider, token string) (bool, error) {
	switch provider {
	case "fly":
		// TODO: Use Fly API to verify token
		return false, fmt.Errorf("fly token verification not implemented")
	case "cloudflare":
		// TODO: Use Cloudflare API to verify token
		return false, fmt.Errorf("cloudflare token verification not implemented")
	default:
		return false, fmt.Errorf("unsupported provider: %s", provider)
	}
}
