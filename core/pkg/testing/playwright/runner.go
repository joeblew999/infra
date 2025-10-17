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

// RunPlaywrightTests executes the Playwright test suite.
func RunPlaywrightTests(ctx context.Context, sourceDir, baseURL string, workflow WorkflowMode, headed bool, verbose bool, out io.Writer) error {
	runner, err := selectRunner(workflow)
	if err != nil {
		return err
	}

	if out == nil {
		out = os.Stdout
	}

	// Set up environment variables
	env := os.Environ()
	env = append(env, fmt.Sprintf("PLAYWRIGHT_BASE_URL=%s", baseURL))
	if headed {
		env = append(env, "PLAYWRIGHT_HEADED=1")
	}

	cmd := exec.CommandContext(ctx, runner.test[0], runner.test[1:]...)
	cmd.Dir = sourceDir
	cmd.Stdout = out
	cmd.Stderr = out
	cmd.Env = env

	if verbose {
		fmt.Fprintf(out, "[playwright] Running tests: %s\n", strings.Join(runner.test, " "))
		fmt.Fprintf(out, "[playwright] Base URL: %s\n", baseURL)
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
