package web

import (
	"context"
	"fmt"
	"net"
	"time"

	"github.com/joeblew999/infra/core/pkg/runtime/ui"
	"github.com/joeblew999/infra/core/pkg/runtime/ui/web"
	"github.com/joeblew999/infra/core/pkg/testing/playwright"
)

// Config for web testing
type Config struct {
	TestsDir string        // Directory with Playwright tests
	Port     string        // Port for web server
	Headed   bool          // Show browser
	Timeout  time.Duration // Overall timeout
}

// Result contains test results
type Result struct {
	Duration         time.Duration
	PlaywrightResult *playwright.Result
	Passed           bool
	Error            error
}

// Run executes web UI test - starts REAL web server + runs Playwright
func Run(ctx context.Context, cfg Config) *Result {
	start := time.Now()

	// Set timeout
	if cfg.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, cfg.Timeout)
		defer cancel()
	}

	// Load test snapshot
	ui.LoadTestSnapshot()

	// Start web server
	addr := "127.0.0.1:" + cfg.Port
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return &Result{
			Duration: time.Since(start),
			Passed:   false,
			Error:    fmt.Errorf("failed to start server: %w", err),
		}
	}
	defer listener.Close()

	// Start server in background
	serverCtx, serverCancel := context.WithCancel(ctx)
	defer serverCancel()

	serverErr := make(chan error, 1)
	go func() {
		serverErr <- web.Run(serverCtx, listener, nil, web.Options{Page: "index"})
	}()

	// Wait for server to be ready
	time.Sleep(500 * time.Millisecond)

	// Configure Playwright
	pwCfg := playwright.DefaultConfig()
	pwCfg.SourceDir = cfg.TestsDir
	pwCfg.BaseURL = "http://" + addr
	pwCfg.Headed = cfg.Headed
	pwCfg.ServerConfig.SkipServer = true // We already started the server
	pwCfg.Timeout = cfg.Timeout

	// Run Playwright tests
	pwResult, err := playwright.Run(ctx, pwCfg)

	// Stop server
	serverCancel()

	passed := err == nil && pwResult != nil && pwResult.Success
	if err != nil {
		err = fmt.Errorf("playwright tests failed: %w", err)
	}

	return &Result{
		Duration:         time.Since(start),
		PlaywrightResult: pwResult,
		Passed:           passed,
		Error:            err,
	}
}

// DefaultConfig returns default test configuration
func DefaultConfig() Config {
	return Config{
		TestsDir: "pkg/runtime/ui/tests",
		Port:     "3400",
		Headed:   false,
		Timeout:  30 * time.Second,
	}
}
