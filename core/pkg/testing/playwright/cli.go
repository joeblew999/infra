package playwright

import (
	"fmt"
	"strings"
	"time"
)

// CLIOptions captures command-line overrides for Playwright testing.
type CLIOptions struct {
	// Test execution
	Workers        int
	Retries        int
	Grep           string
	GrepInvert     string
	Project        string
	UpdateSnapshots bool
	Debug          bool
	Headed         bool

	// Server configuration
	ServerCommand string
	Binary        string
	SkipServer    bool

	// Workflow
	Workflow string
	BaseURL  string
	Timeout  time.Duration

	// Reporter
	Reporter       string
	ReporterOutput string

	// Artifacts
	Trace            string
	Screenshot       string
	Video            string
	CollectArtifacts bool

	// Misc
	Verbose     bool
	ShowVersion bool
}

// DefaultCLIOptions returns sensible CLI defaults.
func DefaultCLIOptions() *CLIOptions {
	return &CLIOptions{
		BaseURL:  "http://localhost:4242",
		Workflow: "bun",
		Timeout:  5 * time.Minute,
		Verbose:  false,
	}
}

// Apply merges CLI options into a Config.
func (o *CLIOptions) Apply(cfg *Config) {
	if o.Workers > 0 {
		cfg.Workers = o.Workers
	}
	if o.Retries > 0 {
		cfg.Retries = o.Retries
	}
	if o.Grep != "" {
		cfg.Grep = o.Grep
	}
	if o.GrepInvert != "" {
		cfg.GrepInvert = o.GrepInvert
	}
	if o.Project != "" {
		cfg.Project = o.Project
	}
	if o.UpdateSnapshots {
		cfg.UpdateSnapshots = true
	}
	if o.Debug {
		cfg.Debug = true
	}
	if o.Headed {
		cfg.Headed = true
	}
	if o.ServerCommand != "" {
		cfg.ServerConfig.Command = strings.Fields(o.ServerCommand)
	}
	if o.Binary != "" {
		cfg.ServerConfig.Binary = o.Binary
	}
	if o.SkipServer {
		cfg.ServerConfig.SkipServer = true
	}
	if o.Workflow != "" {
		cfg.Workflow = WorkflowMode(o.Workflow)
	}
	if o.BaseURL != "" {
		cfg.BaseURL = o.BaseURL
	}
	if o.Timeout > 0 {
		cfg.Timeout = o.Timeout
	}
	if o.Reporter != "" {
		cfg.Reporter = o.Reporter
	}
	if o.ReporterOutput != "" {
		cfg.ReporterOutput = o.ReporterOutput
	}
	if o.Trace != "" {
		cfg.Trace = o.Trace
	}
	if o.Screenshot != "" {
		cfg.Screenshot = o.Screenshot
	}
	if o.Video != "" {
		cfg.Video = o.Video
	}
	if o.CollectArtifacts {
		cfg.CollectArtifacts = true
	}
	if o.Verbose {
		cfg.Verbose = true
	}
}

// Report logs the resolved configuration for debugging.
func (o *CLIOptions) Report(version, sourceDir string, cfg Config) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Playwright Test Runner %s\n", version)
	fmt.Fprintf(&b, "Source: %s\n", sourceDir)
	fmt.Fprintf(&b, "Config:\n")
	fmt.Fprintf(&b, "  base-url=%s\n", cfg.BaseURL)
	fmt.Fprintf(&b, "  workflow=%s\n", cfg.Workflow)
	if cfg.Workers > 0 {
		fmt.Fprintf(&b, "  workers=%d\n", cfg.Workers)
	}
	if cfg.Retries > 0 {
		fmt.Fprintf(&b, "  retries=%d\n", cfg.Retries)
	}
	if cfg.Grep != "" {
		fmt.Fprintf(&b, "  grep=%s\n", cfg.Grep)
	}
	if cfg.Reporter != "" {
		fmt.Fprintf(&b, "  reporter=%s\n", cfg.Reporter)
		if cfg.ReporterOutput != "" {
			fmt.Fprintf(&b, "  reporter-output=%s\n", cfg.ReporterOutput)
		}
	}
	if !cfg.ServerConfig.SkipServer {
		if len(cfg.ServerConfig.Command) > 0 {
			fmt.Fprintf(&b, "  server-command=%v\n", cfg.ServerConfig.Command)
		} else if cfg.ServerConfig.Binary != "" {
			fmt.Fprintf(&b, "  server-binary=%s\n", cfg.ServerConfig.Binary)
		} else {
			fmt.Fprintf(&b, "  server-command=[go run .]\n")
		}
	}
	return b.String()
}
