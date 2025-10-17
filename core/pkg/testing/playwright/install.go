package playwright

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// EnsureDependencies checks if required tools are installed and optionally installs them.
// Returns the path to the tool or error if installation fails.
func EnsureDependencies(workflow WorkflowMode, depDir string, autoInstall bool, out io.Writer) error {
	if depDir == "" {
		depDir = ".dep"
	}

	if err := os.MkdirAll(depDir, 0755); err != nil {
		return fmt.Errorf("create dependency directory: %w", err)
	}

	switch workflow {
	case "", WorkflowBun:
		return ensureBun(depDir, autoInstall, out)
	case WorkflowNode:
		return ensurePnpm(depDir, autoInstall, out)
	default:
		return fmt.Errorf("unsupported workflow: %s", workflow)
	}
}

// ensureBun checks if bun is installed, optionally installing it.
func ensureBun(depDir string, autoInstall bool, out io.Writer) error {
	// Check if bun is already in PATH
	if _, err := exec.LookPath("bun"); err == nil {
		if out != nil {
			fmt.Fprintln(out, "✓ bun already installed (found in PATH)")
		}
		return nil
	}

	// Check if we have it in .dep/
	bunPath := filepath.Join(depDir, "bun")
	if _, err := os.Stat(bunPath); err == nil {
		if out != nil {
			fmt.Fprintf(out, "✓ bun found at %s\n", bunPath)
		}
		return nil
	}

	if !autoInstall {
		return fmt.Errorf("bun not found: install with 'brew install oven-sh/bun/bun' or enable auto-install")
	}

	if out != nil {
		fmt.Fprintln(out, "📦 Installing bun...")
	}

	// Download and install bun
	return installBunTo(depDir, out)
}

// ensurePnpm checks if pnpm is installed.
func ensurePnpm(depDir string, autoInstall bool, out io.Writer) error {
	// Check if pnpm is already in PATH
	if _, err := exec.LookPath("pnpm"); err == nil {
		if out != nil {
			fmt.Fprintln(out, "✓ pnpm already installed (found in PATH)")
		}
		return nil
	}

	if !autoInstall {
		return fmt.Errorf("pnpm not found: install with 'npm install -g pnpm' or enable auto-install")
	}

	if out != nil {
		fmt.Fprintln(out, "📦 Installing pnpm via npm...")
	}

	// Install pnpm globally via npm
	cmd := exec.Command("npm", "install", "-g", "pnpm")
	cmd.Stdout = out
	cmd.Stderr = out

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("install pnpm: %w", err)
	}

	if out != nil {
		fmt.Fprintln(out, "✅ pnpm installed successfully")
	}

	return nil
}

// installBunTo downloads and installs bun to the specified directory.
func installBunTo(depDir string, out io.Writer) error {
	var downloadURL string

	// Determine platform and architecture
	switch runtime.GOOS {
	case "darwin":
		switch runtime.GOARCH {
		case "amd64":
			downloadURL = "https://github.com/oven-sh/bun/releases/latest/download/bun-darwin-x64.zip"
		case "arm64":
			downloadURL = "https://github.com/oven-sh/bun/releases/latest/download/bun-darwin-aarch64.zip"
		default:
			return fmt.Errorf("unsupported darwin architecture: %s", runtime.GOARCH)
		}
	case "linux":
		switch runtime.GOARCH {
		case "amd64":
			downloadURL = "https://github.com/oven-sh/bun/releases/latest/download/bun-linux-x64.zip"
		case "arm64":
			downloadURL = "https://github.com/oven-sh/bun/releases/latest/download/bun-linux-aarch64.zip"
		default:
			return fmt.Errorf("unsupported linux architecture: %s", runtime.GOARCH)
		}
	default:
		return fmt.Errorf("unsupported OS: %s (use 'curl -fsSL https://bun.sh/install | bash')", runtime.GOOS)
	}

	if out != nil {
		fmt.Fprintf(out, "  Downloading from %s...\n", downloadURL)
	}

	// Download the zip file
	resp, err := http.Get(downloadURL)
	if err != nil {
		return fmt.Errorf("download bun: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download bun: HTTP %d", resp.StatusCode)
	}

	// Save to temporary file
	tmpFile, err := os.CreateTemp("", "bun-*.zip")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := io.Copy(tmpFile, resp.Body); err != nil {
		return fmt.Errorf("download bun: %w", err)
	}
	tmpFile.Close()

	// Extract using unzip
	if out != nil {
		fmt.Fprintln(out, "  Extracting...")
	}

	extractCmd := exec.Command("unzip", "-o", tmpFile.Name(), "-d", depDir)
	extractCmd.Stdout = out
	extractCmd.Stderr = out

	if err := extractCmd.Run(); err != nil {
		return fmt.Errorf("extract bun: %w", err)
	}

	// Move binary to correct location
	// The zip contains bun-{os}-{arch}/bun
	var bunDirName string
	switch runtime.GOOS {
	case "darwin":
		if runtime.GOARCH == "arm64" {
			bunDirName = "bun-darwin-aarch64"
		} else {
			bunDirName = "bun-darwin-x64"
		}
	case "linux":
		if runtime.GOARCH == "arm64" {
			bunDirName = "bun-linux-aarch64"
		} else {
			bunDirName = "bun-linux-x64"
		}
	}

	srcPath := filepath.Join(depDir, bunDirName, "bun")
	dstPath := filepath.Join(depDir, "bun")

	if err := os.Rename(srcPath, dstPath); err != nil {
		return fmt.Errorf("move bun binary: %w", err)
	}

	// Clean up extracted directory
	os.RemoveAll(filepath.Join(depDir, bunDirName))

	// Make executable
	if err := os.Chmod(dstPath, 0755); err != nil {
		return fmt.Errorf("chmod bun: %w", err)
	}

	if out != nil {
		fmt.Fprintf(out, "✅ bun installed to %s\n", dstPath)
	}

	return nil
}

// InstallNodeModules checks if node_modules needs installation and runs the appropriate package manager.
// Returns true if installation was performed, false if skipped.
func InstallNodeModules(ctx context.Context, sourceDir string, workflow WorkflowMode, verbose bool, out io.Writer) (bool, error) {
	if out == nil {
		out = os.Stdout
	}

	// Check if package.json exists
	packageJSON := filepath.Join(sourceDir, "package.json")
	if _, err := os.Stat(packageJSON); err != nil {
		if verbose {
			fmt.Fprintf(out, "[playwright] No package.json found, skipping dependency install\n")
		}
		return false, nil
	}

	// Check if node_modules exists and is up to date
	needsInstall, err := checkNeedsInstall(sourceDir, workflow, verbose, out)
	if err != nil {
		return false, err
	}

	if !needsInstall {
		if verbose {
			fmt.Fprintf(out, "[playwright] Dependencies already installed, skipping\n")
		}
		return false, nil
	}

	// Run install command
	if verbose {
		fmt.Fprintf(out, "[playwright] Installing dependencies...\n")
	}

	cmd, err := getInstallCommand(ctx, sourceDir, workflow)
	if err != nil {
		return false, err
	}

	cmd.Stdout = out
	cmd.Stderr = out

	if err := cmd.Run(); err != nil {
		return false, fmt.Errorf("dependency installation failed: %w", err)
	}

	if verbose {
		fmt.Fprintf(out, "[playwright] Dependencies installed successfully\n")
	}

	return true, nil
}

// checkNeedsInstall determines if dependencies need to be installed.
func checkNeedsInstall(sourceDir string, workflow WorkflowMode, verbose bool, out io.Writer) (bool, error) {
	nodeModules := filepath.Join(sourceDir, "node_modules")

	// Check if node_modules exists
	if _, err := os.Stat(nodeModules); err != nil {
		if os.IsNotExist(err) {
			if verbose {
				fmt.Fprintf(out, "[playwright] node_modules not found, installation required\n")
			}
			return true, nil
		}
		return false, err
	}

	// Check if @playwright/test is installed
	playwrightTest := filepath.Join(nodeModules, "@playwright", "test")
	if _, err := os.Stat(playwrightTest); err != nil {
		if os.IsNotExist(err) {
			if verbose {
				fmt.Fprintf(out, "[playwright] @playwright/test not found, installation required\n")
			}
			return true, nil
		}
		return false, err
	}

	// Check if playwright.config.ts or playwright.config.js exists
	hasConfig := false
	for _, configFile := range []string{"playwright.config.ts", "playwright.config.js", "playwright.config.mjs"} {
		configPath := filepath.Join(sourceDir, configFile)
		if _, err := os.Stat(configPath); err == nil {
			hasConfig = true
			break
		}
	}

	if !hasConfig && verbose {
		fmt.Fprintf(out, "[playwright] Warning: no playwright.config.ts found\n")
	}

	// Check lock file freshness for package manager
	needsUpdate, err := checkLockFileFreshness(sourceDir, workflow, verbose, out)
	if err != nil {
		// Don't fail on lock file check errors, just warn
		if verbose {
			fmt.Fprintf(out, "[playwright] Warning: could not check lock file freshness: %v\n", err)
		}
		return false, nil
	}

	return needsUpdate, nil
}

// checkLockFileFreshness checks if the lock file is older than package.json.
func checkLockFileFreshness(sourceDir string, workflow WorkflowMode, verbose bool, out io.Writer) (bool, error) {
	packageJSON := filepath.Join(sourceDir, "package.json")
	packageInfo, err := os.Stat(packageJSON)
	if err != nil {
		return false, err
	}

	// Determine lock file based on workflow
	var lockFile string
	switch workflow {
	case WorkflowBun:
		lockFile = "bun.lockb"
	case WorkflowNode:
		lockFile = "pnpm-lock.yaml"
	default:
		lockFile = "bun.lockb"
	}

	lockPath := filepath.Join(sourceDir, lockFile)
	lockInfo, err := os.Stat(lockPath)
	if err != nil {
		if os.IsNotExist(err) {
			if verbose {
				fmt.Fprintf(out, "[playwright] Lock file %s not found, installation required\n", lockFile)
			}
			return true, nil
		}
		return false, err
	}

	// If package.json is newer than lock file, need to reinstall
	if packageInfo.ModTime().After(lockInfo.ModTime()) {
		if verbose {
			fmt.Fprintf(out, "[playwright] package.json newer than %s, installation required\n", lockFile)
		}
		return true, nil
	}

	return false, nil
}

// getInstallCommand returns the appropriate install command for the workflow.
func getInstallCommand(ctx context.Context, sourceDir string, workflow WorkflowMode) (*exec.Cmd, error) {
	var cmd *exec.Cmd

	switch workflow {
	case "", WorkflowBun:
		cmd = exec.CommandContext(ctx, "bun", "install")
	case WorkflowNode:
		cmd = exec.CommandContext(ctx, "pnpm", "install")
	default:
		return nil, fmt.Errorf("unsupported workflow: %s", workflow)
	}

	cmd.Dir = sourceDir
	cmd.Env = os.Environ()

	return cmd, nil
}

// VerifyPlaywrightConfig checks that a Playwright config file exists and is valid.
func VerifyPlaywrightConfig(sourceDir string, verbose bool, out io.Writer) error {
	if out == nil {
		out = os.Stdout
	}

	// Check for config file
	configFiles := []string{
		"playwright.config.ts",
		"playwright.config.js",
		"playwright.config.mjs",
	}

	var foundConfig string
	for _, configFile := range configFiles {
		configPath := filepath.Join(sourceDir, configFile)
		if _, err := os.Stat(configPath); err == nil {
			foundConfig = configFile
			break
		}
	}

	if foundConfig == "" {
		return fmt.Errorf("no playwright config found (tried: %s)", strings.Join(configFiles, ", "))
	}

	if verbose {
		fmt.Fprintf(out, "[playwright] Found config: %s\n", foundConfig)
	}

	// Check for test directory
	testDirs := []string{"tests", "test", "e2e", "spec"}
	var foundTestDir string
	for _, testDir := range testDirs {
		testPath := filepath.Join(sourceDir, testDir)
		if stat, err := os.Stat(testPath); err == nil && stat.IsDir() {
			foundTestDir = testDir
			break
		}
	}

	if foundTestDir == "" {
		return fmt.Errorf("no test directory found (tried: %s)", strings.Join(testDirs, ", "))
	}

	if verbose {
		fmt.Fprintf(out, "[playwright] Found test directory: %s\n", foundTestDir)
	}

	return nil
}
