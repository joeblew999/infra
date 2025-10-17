package playwright

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// InstallPlaywright installs Playwright browsers for the specified workflow.
// Supports smart caching, selective browser installation, and progress feedback.
func InstallPlaywright(ctx context.Context, sourceDir string, workflow WorkflowMode, browsers []string, skipIfInstalled, forceReinstall, verbose bool, out io.Writer) error {
	runner, err := selectRunner(workflow)
	if err != nil {
		return err
	}

	if out == nil {
		out = os.Stdout
	}

	// Check if browsers are already installed (unless force reinstall)
	if !forceReinstall && skipIfInstalled {
		installed, err := checkBrowsersInstalled(sourceDir, workflow, browsers)
		if err != nil {
			if verbose {
				fmt.Fprintf(out, "[playwright] Warning: could not check installed browsers: %v\n", err)
			}
		} else if installed {
			if verbose {
				fmt.Fprintf(out, "[playwright] Browsers already installed, skipping\n")
			}
			return nil
		}
	}

	// Build install command
	installCmd := make([]string, len(runner.install))
	copy(installCmd, runner.install)

	// Add specific browsers if requested
	if len(browsers) > 0 {
		installCmd = append(installCmd, browsers...)
		if verbose {
			fmt.Fprintf(out, "[playwright] Installing browsers: %v\n", browsers)
		}
	} else {
		if verbose {
			fmt.Fprintf(out, "[playwright] Installing all browsers\n")
		}
	}

	// Add --with-deps for system dependencies (only on first install)
	if !skipIfInstalled || forceReinstall {
		installCmd = append(installCmd, "--with-deps")
	}

	cmd := exec.CommandContext(ctx, installCmd[0], installCmd[1:]...)
	cmd.Dir = sourceDir
	cmd.Stdout = out
	cmd.Stderr = out
	cmd.Env = os.Environ()

	if verbose {
		fmt.Fprintf(out, "[playwright] Running: %s\n", strings.Join(installCmd, " "))
	}

	return cmd.Run()
}

// checkBrowsersInstalled checks if the requested browsers are already installed.
// Returns true if all browsers are installed, false otherwise.
func checkBrowsersInstalled(sourceDir string, workflow WorkflowMode, browsers []string) (bool, error) {
	// Playwright caches browsers in ~/.cache/ms-playwright (Linux/macOS) or %USERPROFILE%\AppData\Local\ms-playwright (Windows)
	cacheDir, err := getPlaywrightCacheDir()
	if err != nil {
		return false, err
	}

	// If no specific browsers requested, check for common ones
	if len(browsers) == 0 {
		browsers = []string{"chromium", "firefox", "webkit"}
	}

	// Check if each browser directory exists
	for _, browser := range browsers {
		browserPath := filepath.Join(cacheDir, browser+"*")
		matches, err := filepath.Glob(browserPath)
		if err != nil {
			return false, err
		}
		if len(matches) == 0 {
			return false, nil // Browser not found
		}
	}

	return true, nil
}

// getPlaywrightCacheDir returns the Playwright browser cache directory.
func getPlaywrightCacheDir() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	// Platform-specific cache location
	if os.Getenv("PLAYWRIGHT_BROWSERS_PATH") != "" {
		return os.Getenv("PLAYWRIGHT_BROWSERS_PATH"), nil
	}

	// Default locations
	if os.Getenv("XDG_CACHE_HOME") != "" {
		return filepath.Join(os.Getenv("XDG_CACHE_HOME"), "ms-playwright"), nil
	}

	// macOS/Linux default
	return filepath.Join(homeDir, ".cache", "ms-playwright"), nil
}

// RunPlaywrightTests executes the Playwright test suite with full configuration support.
func RunPlaywrightTests(ctx context.Context, cfg Config, out io.Writer) error {
	runner, err := selectRunner(cfg.Workflow)
	if err != nil {
		return err
	}

	if out == nil {
		out = os.Stdout
	}

	// Build command with all flags
	testCmd := make([]string, len(runner.test))
	copy(testCmd, runner.test)

	// Add test execution flags
	if cfg.Workers > 0 {
		testCmd = append(testCmd, "--workers", fmt.Sprintf("%d", cfg.Workers))
	}

	if cfg.Retries > 0 {
		testCmd = append(testCmd, "--retries", fmt.Sprintf("%d", cfg.Retries))
	}

	if cfg.Grep != "" {
		testCmd = append(testCmd, "--grep", cfg.Grep)
	}

	if cfg.GrepInvert != "" {
		testCmd = append(testCmd, "--grep-invert", cfg.GrepInvert)
	}

	if cfg.Project != "" {
		testCmd = append(testCmd, "--project", cfg.Project)
	}

	if cfg.UpdateSnapshots {
		testCmd = append(testCmd, "--update-snapshots")
	}

	if cfg.Debug {
		testCmd = append(testCmd, "--debug")
	}

	// Reporter configuration
	if cfg.Reporter != "" {
		testCmd = append(testCmd, "--reporter", cfg.Reporter)
		if cfg.ReporterOutput != "" {
			// For junit/json reporters, use reporter-specific output flag
			if cfg.Reporter == "junit" || cfg.Reporter == "json" {
				testCmd = append(testCmd, "--reporter-output", cfg.ReporterOutput)
			}
		}
	}

	// Trace configuration
	if cfg.Trace != "" {
		testCmd = append(testCmd, "--trace", cfg.Trace)
	} else if cfg.Retries > 0 {
		// Default: enable traces on retry for debugging
		testCmd = append(testCmd, "--trace", "on-first-retry")
	}

	// Screenshot configuration
	if cfg.Screenshot != "" {
		testCmd = append(testCmd, "--screenshot", cfg.Screenshot)
	}

	// Video configuration
	if cfg.Video != "" {
		testCmd = append(testCmd, "--video", cfg.Video)
	}

	// Add specific test files if provided
	if len(cfg.TestFiles) > 0 {
		testCmd = append(testCmd, cfg.TestFiles...)
	}

	// Set up environment variables
	env := os.Environ()
	env = append(env, fmt.Sprintf("PLAYWRIGHT_BASE_URL=%s", cfg.BaseURL))
	if cfg.Headed {
		env = append(env, "PLAYWRIGHT_HEADED=1")
	}

	cmd := exec.CommandContext(ctx, testCmd[0], testCmd[1:]...)
	cmd.Dir = cfg.SourceDir
	cmd.Stdout = out
	cmd.Stderr = out
	cmd.Env = env

	if cfg.Verbose {
		fmt.Fprintf(out, "[playwright] Running tests: %s\n", strings.Join(testCmd, " "))
		fmt.Fprintf(out, "[playwright] Base URL: %s\n", cfg.BaseURL)
	}

	return cmd.Run()
}

// selectRunner returns the appropriate Playwright commands for the workflow mode.
func selectRunner(mode WorkflowMode) (*playwrightRunner, error) {
	switch mode {
	case "", WorkflowBun:
		// Use "bun x" to run local node_modules version (matches working datastarui implementation)
		return &playwrightRunner{
			install: []string{"bun", "x", "playwright", "install"},
			test:    []string{"bun", "x", "playwright", "test"},
		}, nil
	case WorkflowNode:
		// pnpm exec uses local node_modules by default
		return &playwrightRunner{
			install: []string{"pnpm", "exec", "playwright", "install"},
			test:    []string{"pnpm", "exec", "playwright", "test"},
		}, nil
	default:
		return nil, fmt.Errorf("unsupported workflow: %s", mode)
	}
}

// VerifyWorkflow checks that the required tools are available for the workflow.
func VerifyWorkflow(workflow WorkflowMode) error {
	switch workflow {
	case "", WorkflowBun:
		if _, err := exec.LookPath("bun"); err != nil {
			return errors.New("bun runtime not found: install with 'brew install oven-sh/bun/bun'")
		}
	case WorkflowNode:
		if _, err := exec.LookPath("pnpm"); err != nil {
			return errors.New("pnpm not found: install with 'npm install -g pnpm'")
		}
	default:
		return fmt.Errorf("unsupported workflow: %s", workflow)
	}
	return nil
}

type playwrightRunner struct {
	install []string
	test    []string
}
