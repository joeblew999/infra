package auth

import (
	"context"
	"testing"
	"time"
)

// TestFlyAuthURLValidation shows how to validate Fly auth URLs.
//
// This demonstrates the integration point where the Go auth code
// can use Playwright to verify URLs before opening them.
func TestFlyAuthURLValidation(t *testing.T) {
	t.Skip("Requires a real Fly auth session URL - enable when testing auth flows")

	// In real usage, this URL comes from flyapi.StartCLISessionWebAuth()
	testURL := "https://fly.io/app/auth/cli/some-session-id"

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	err := TestFlyAuthURL(ctx, testURL)
	if err != nil {
		t.Fatalf("Fly auth URL validation failed: %v", err)
	}

	t.Log("✅ Fly auth URL is valid and loads correctly")
}

// TestCloudflareTokenPageLoads verifies the Cloudflare token page.
func TestCloudflareTokenPageLoads(t *testing.T) {
	t.Skip("This makes a real network request - enable for integration testing")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	err := TestCloudflareTokenPage(ctx)
	if err != nil {
		t.Fatalf("Cloudflare token page test failed: %v", err)
	}

	t.Log("✅ Cloudflare token page loads correctly")
}

// TestBrowserAuthIntegration demonstrates the full integration.
func TestBrowserAuthIntegration(t *testing.T) {
	t.Skip("Example test - enable when implementing full automation")

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	cfg := BrowserAuthConfig{
		URL:      "https://fly.io/app/auth/cli/test-session",
		Timeout:  2 * time.Minute,
		TestMode: true, // Just test page loads
		Headless: true, // Run without UI
	}

	err := RunBrowserAuth(ctx, cfg)
	if err != nil {
		t.Fatalf("Browser auth test failed: %v", err)
	}

	t.Log("✅ Browser auth integration working")
}
