package playwright

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

// WorkflowMode describes how Playwright tests should be executed.
type WorkflowMode string

const (
	// WorkflowBun executes Playwright via Bun runtime
	WorkflowBun WorkflowMode = "bun"
	// WorkflowNode executes Playwright via pnpm/Node.js
	WorkflowNode WorkflowMode = "node"
)

// Config holds the complete Playwright test execution configuration.
type Config struct {
	// Required: Source directory containing tests
	SourceDir string

	// Required: Base URL for tests
	BaseURL string

	// Workflow mode (bun or node/pnpm)
	Workflow WorkflowMode

	// Browser display mode
	Headed bool

	// Overall execution timeout
	Timeout time.Duration

	// Optional prepare hook for custom setup
	Prepare func(ctx context.Context, sourceDir string) error

	// Server configuration
	ServerConfig ServerConfig

	// Readiness checking configuration
	ReadinessCheck ReadinessConfig

	// Output configuration
	ServerOut io.Writer // nil = os.Stdout
	TestOut   io.Writer // nil = os.Stdout
	Verbose   bool

	// Browser control
	Browsers []string // ["chromium"], empty = all browsers

	// Dependency management
	AutoInstallDeps    bool // Install npm/bun dependencies if needed
	SkipBrowserInstall bool // Skip browser install if already present
	ForceReinstall     bool // Force browser reinstall even if present

	// Test execution control
	Workers        int      // Number of parallel workers (0 = Playwright default)
	Retries        int      // Number of retries for flaky tests (0 = no retries)
	Grep           string   // Run tests matching this pattern
	GrepInvert     string   // Skip tests matching this pattern
	TestFiles      []string // Specific test files to run (empty = all)
	Project        string   // Specific project to run from playwright.config
	UpdateSnapshots bool    // Update visual snapshots instead of comparing
	Debug          bool     // Enable Playwright debug mode

	// Reporter configuration
	Reporter       string   // Reporter type: "list", "dot", "line", "json", "junit", "html", "github"
	ReporterOutput string   // Output file for reporter (e.g., "test-results/junit.xml")

	// Trace and artifact collection
	Trace          string   // Trace mode: "on", "off", "on-first-retry", "on-all-retries", "retain-on-failure"
	Screenshot     string   // Screenshot mode: "on", "off", "only-on-failure"
	Video          string   // Video mode: "on", "off", "retain-on-failure", "on-first-retry"
	CollectArtifacts bool   // Collect artifacts (screenshots, videos, traces) into Result
}

// ServerConfig controls how the test server is started and managed.
type ServerConfig struct {
	// Command is a custom command to start the server (e.g., ["go", "run", "."])
	// If empty, uses Binary instead
	Command []string

	// Binary is the path to a compiled binary to run as the server
	// Ignored if Command is set
	Binary string

	// SkipServer disables server startup (for testing external sites)
	SkipServer bool

	// StartTimeout is how long to wait for the server to be ready
	StartTimeout time.Duration

	// Environment variables for server
	Env map[string]string
}

// ReadinessConfig configures server readiness checking.
type ReadinessConfig struct {
	// Path to check (default: "/")
	Path string

	// HTTP method (default: "GET")
	Method string

	// Timeout for readiness check (default: 30s)
	Timeout time.Duration

	// Interval between checks (default: 500ms)
	Interval time.Duration

	// Expected success status codes (default: [200, 204])
	SuccessCodes []int

	// Use exponential backoff
	UseBackoff bool
}

// DefaultConfig returns sensible defaults for Playwright testing.
func DefaultConfig() Config {
	return Config{
		BaseURL:            "http://localhost:4242",
		Workflow:           WorkflowBun,
		Headed:             false,
		Timeout:            5 * time.Minute,
		ServerConfig:       DefaultServerConfig(),
		ReadinessCheck:     DefaultReadinessConfig(),
		AutoInstallDeps:    true,
		SkipBrowserInstall: false,
		ForceReinstall:     false,
		Browsers:           []string{}, // empty = all browsers
	}
}

// DefaultServerConfig returns sensible defaults for server management.
func DefaultServerConfig() ServerConfig {
	return ServerConfig{
		SkipServer:   false,
		StartTimeout: 30 * time.Second,
		Env:          make(map[string]string),
	}
}

// DefaultReadinessConfig returns sensible readiness check defaults.
func DefaultReadinessConfig() ReadinessConfig {
	return ReadinessConfig{
		Path:         "/",
		Method:       "GET",
		Timeout:      30 * time.Second,
		Interval:     500 * time.Millisecond,
		SuccessCodes: []int{200, 204},
		UseBackoff:   true,
	}
}

// Validate checks the configuration for errors.
func (c *Config) Validate() error {
	// Check source directory
	if c.SourceDir == "" {
		return errors.New("SourceDir is required")
	}

	absPath, err := filepath.Abs(c.SourceDir)
	if err != nil {
		return fmt.Errorf("invalid SourceDir: %w", err)
	}
	c.SourceDir = absPath

	if stat, err := os.Stat(c.SourceDir); err != nil {
		return fmt.Errorf("SourceDir does not exist: %s", c.SourceDir)
	} else if !stat.IsDir() {
		return fmt.Errorf("SourceDir is not a directory: %s", c.SourceDir)
	}

	// Check BaseURL
	if c.BaseURL == "" {
		return errors.New("BaseURL is required")
	}

	if _, err := url.Parse(c.BaseURL); err != nil {
		return fmt.Errorf("invalid BaseURL: %w", err)
	}

	// Check workflow
	if c.Workflow != WorkflowBun && c.Workflow != WorkflowNode && c.Workflow != "" {
		return fmt.Errorf("invalid Workflow: %s (must be 'bun' or 'node')", c.Workflow)
	}
	if c.Workflow == "" {
		c.Workflow = WorkflowBun
	}

	// Check timeout
	if c.Timeout <= 0 {
		c.Timeout = 5 * time.Minute
	}

	// Validate server config
	if err := c.ServerConfig.Validate(); err != nil {
		return fmt.Errorf("invalid ServerConfig: %w", err)
	}

	// Validate readiness config
	if err := c.ReadinessCheck.Validate(); err != nil {
		return fmt.Errorf("invalid ReadinessCheck: %w", err)
	}

	return nil
}

// Validate checks the server configuration for errors.
func (sc *ServerConfig) Validate() error {
	// Check for conflicting options
	if len(sc.Command) > 0 && sc.Binary != "" {
		return errors.New("cannot specify both Command and Binary")
	}

	// Check binary exists if specified
	if sc.Binary != "" {
		if _, err := os.Stat(sc.Binary); err != nil {
			return fmt.Errorf("Binary does not exist: %s", sc.Binary)
		}
	}

	// Set default timeout
	if sc.StartTimeout <= 0 {
		sc.StartTimeout = 30 * time.Second
	}

	// Initialize env map if nil
	if sc.Env == nil {
		sc.Env = make(map[string]string)
	}

	return nil
}

// Validate checks the readiness configuration for errors.
func (rc *ReadinessConfig) Validate() error {
	if rc.Path == "" {
		rc.Path = "/"
	}

	if rc.Method == "" {
		rc.Method = "GET"
	}

	if rc.Timeout <= 0 {
		rc.Timeout = 30 * time.Second
	}

	if rc.Interval <= 0 {
		rc.Interval = 500 * time.Millisecond
	}

	if len(rc.SuccessCodes) == 0 {
		rc.SuccessCodes = []int{200, 204}
	}

	return nil
}
