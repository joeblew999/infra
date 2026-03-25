package tui

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/joeblew999/infra/core/pkg/runtime/ui"
	"github.com/joeblew999/infra/core/pkg/runtime/ui/tui"
)

// Config for TUI testing
type Config struct {
	Page    string
	Timeout time.Duration
}

// Result contains test results
type Result struct {
	Output   string
	Duration time.Duration
	Passed   bool
	Error    error
}

// Run executes TUI test - calls REAL pkg/runtime/ui/tui.Run()
func Run(ctx context.Context, cfg Config) *Result {
	start := time.Now()

	// Set timeout
	if cfg.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, cfg.Timeout)
		defer cancel()
	}

	// Load test snapshot (REAL function that EXISTS)
	ui.LoadTestSnapshot()

	// Capture TUI output
	var buf bytes.Buffer

	// Call REAL TUI (EXISTS in pkg/runtime/ui/tui)
	err := tui.Run(ctx, &buf, cfg.Page, nil)

	output := buf.String()

	// Validate output contains expected services
	passed := true
	if err != nil {
		passed = false
	} else {
		// Check for expected services
		expectedServices := []string{"nats", "pocketbase", "caddy"}
		for _, svc := range expectedServices {
			if !strings.Contains(output, svc) {
				passed = false
				err = fmt.Errorf("output missing expected service: %s", svc)
				break
			}
		}
	}

	return &Result{
		Output:   output,
		Duration: time.Since(start),
		Passed:   passed,
		Error:    err,
	}
}

// DefaultConfig returns default test configuration
func DefaultConfig() Config {
	return Config{
		Page:    "index",
		Timeout: 5 * time.Second,
	}
}
