# Playwright Testing Example

Complete working example demonstrating the Playwright automation framework with Go.

## What's Included

- **Web Server** (`server/main.go`) - Simple HTTP server with forms and navigation
- **Playwright Tests** (`tests/*.spec.ts`) - TypeScript browser automation tests
- **Go Test Integration** (`example_test.go`) - Run tests via `go test`

## Quick Start

### 1. Install Dependencies

Requires either Bun or Node.js/pnpm:

```bash
# Option 1: Bun (recommended, faster)
brew install oven-sh/bun/bun

# Option 2: Node.js with pnpm
npm install -g pnpm
```

### 2. Run the Tests

```bash
# Run all tests (headless)
go test -v

# Show browser while testing (headed mode)
PLAYWRIGHT_HEADED=1 go test -v

# Run specific test
go test -v -run TestPlaywrightExample
```

On first run, Playwright will automatically:
1. Install browser binaries (Chromium)
2. Start the example server
3. Wait for server to be ready
4. Run all TypeScript tests
5. Stop the server

## What Gets Tested

### Homepage Tests (`tests/homepage.spec.ts`)
- Page loads with correct title
- Navigation links are present
- Title text is correct

### Navigation Tests (`tests/navigation.spec.ts`)
- Can navigate to About page
- Can navigate to Contact page
- Can navigate back to Home

### Form Tests (`tests/form.spec.ts`)
- Contact form displays correctly
- Can submit form with valid data
- Form validation requires all fields

## Server Details

The example server (`server/main.go`) provides:
- **GET /** - Homepage with navigation
- **GET /about** - About page
- **GET /contact** - Contact form
- **POST /submit** - Form submission handler

Default port: `8888` (configurable via `PORT` environment variable)

## Running Tests Different Ways

### Method 1: Go Test (Automated Everything)

```bash
# Let the framework handle server lifecycle
go test -v
```

**What happens:**
1. Framework starts server: `go run ./server`
2. Waits for `http://localhost:8888` to respond
3. Runs Playwright tests
4. Stops server (SIGINT → SIGKILL if needed)

### Method 2: Pre-compiled Binary

```bash
# Build server first
go build -o server-bin ./server

# Run tests with binary
go test -v -run TestPlaywrightExampleWithBinary
```

**Advantage:** Faster server startup

### Method 3: External Server

```bash
# Terminal 1: Start server manually
go run ./server

# Terminal 2: Run tests against running server
go test -v -run TestPlaywrightExampleExternalServer
```

**Advantage:** Keep server running between test runs

## Configuration Options

### Server Configuration

```go
ServerConfig: playwright.ServerConfig{
    // Option 1: Run via command
    Command: []string{"go", "run", "./server"},

    // Option 2: Use pre-compiled binary
    Binary: "./server-bin",

    // Option 3: Skip server (already running)
    SkipServer: true,

    // Server readiness timeout
    StartTimeout: 30 * time.Second,
}
```

### Workflow Modes

```go
// Use Bun (default, faster)
Workflow: playwright.WorkflowBun

// Use Node.js/pnpm
Workflow: playwright.WorkflowNode
```

### Browser Display

```go
// Headless (default, background)
Headed: false

// Headed (show browser window)
Headed: true

// Or via environment variable
PLAYWRIGHT_HEADED=1 go test -v
```

## Troubleshooting

### "bun not found" or "pnpm not found"

Install the runtime:
```bash
# Bun
brew install oven-sh/bun/bun

# pnpm
npm install -g pnpm
```

### Server port already in use

Change the port:
```go
BaseURL: "http://localhost:9999"

ServerConfig: playwright.ServerConfig{
    Command: []string{"sh", "-c", "PORT=9999 go run ./server"},
}
```

### Tests timeout

Increase timeout:
```go
Timeout: 5 * time.Minute
```

### Want to see what's happening

Run in headed mode:
```bash
PLAYWRIGHT_HEADED=1 go test -v
```

## File Structure

```
example/
  server/
    main.go              # HTTP server
  tests/
    homepage.spec.ts     # Homepage tests
    navigation.spec.ts   # Navigation tests
    form.spec.ts         # Form submission tests
  playwright.config.ts   # Playwright configuration
  package.json           # Node.js dependencies
  example_test.go        # Go test integration
  README.md              # This file
```

## Next Steps

### Use in Your Own Projects

1. Copy the pattern from `example_test.go`
2. Point `SourceDir` to your project
3. Configure your server command
4. Write your Playwright tests in `tests/`

### Example for Your Service

```go
func TestMyService(t *testing.T) {
    cfg := playwright.Config{
        SourceDir: "./",
        BaseURL:   "http://localhost:3000",
        Workflow:  playwright.WorkflowBun,

        ServerConfig: playwright.ServerConfig{
            Command: []string{"go", "run", "./cmd/myservice"},
            StartTimeout: 30 * time.Second,
        },
    }

    ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
    defer cancel()

    if err := playwright.Run(ctx, cfg); err != nil {
        t.Fatalf("tests failed: %v", err)
    }
}
```

## Learn More

- [Playwright Documentation](https://playwright.dev)
- [Parent README](../README.md) - Full framework documentation
- [DatastarUI Example](../../../../datastarui/) - More complex example with Tailwind CSS
