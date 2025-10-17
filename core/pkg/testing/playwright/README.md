# Playwright Testing Framework

Production-grade Go wrapper for Playwright end-to-end testing with full CI/CD integration.

## Features

- ✅ **Smart Dependency Management** - Auto-install npm/bun dependencies
- ✅ **Browser Caching** - Skip reinstall if browsers already present
- ✅ **Server Lifecycle** - Automatic server startup/shutdown with health checks
- ✅ **Retry Logic** - Configure retries for flaky tests
- ✅ **Parallel Execution** - Control worker count
- ✅ **Test Filtering** - Run specific tests with grep patterns
- ✅ **CI/CD Integration** - JUnit XML, GitHub Actions reporters
- ✅ **Artifact Collection** - Screenshots, videos, traces
- ✅ **Debug Mode** - Playwright Inspector, headed browser
- ✅ **Rich Error Reporting** - Stage-by-stage timing and context

## Quick Start

```bash
# Initialize new test project
go run . playwright init my-tests --name=myapp

# Run tests
cd my-tests
go run . playwright run

# CI/CD mode
go run . playwright run \
  --workers=2 --retries=3 \
  --reporter=junit --reporter-output=junit.xml \
  --trace=on-first-retry --collect-artifacts
```

## Real-World Use Cases

### Test Fly.io Deployment
```bash
go run . playwright run \
  --base-url https://myapp.fly.dev \
  --skip-server --retries=3
```

### Test Cloudflare Worker
```bash
go run . playwright run \
  --base-url https://worker.example.workers.dev \
  --skip-server
```

### Test Core UI
```bash
go run . playwright run \
  --server-command "go run . web --addr :3400" \
  --base-url http://localhost:3400
```

## Documentation

See [IMPROVEMENTS.md](IMPROVEMENTS.md) for detailed feature list and implementation status.

See [example/](example/) for working examples demonstrating all features.

## CLI Reference

### Init Command
```bash
go run . playwright init [directory] [flags]
  --name        Project name
  --workflow    bun or node (default: bun)
```

### Run Command
```bash
go run . playwright run [directory] [flags]

Test Execution:
  --workers N              Parallel workers
  --retries N              Retry attempts
  --grep "pattern"         Filter tests
  --project name           Run specific project
  --debug                  Playwright Inspector
  --headed                 Show browser

CI/CD:
  --reporter junit         Reporter type
  --reporter-output file   Output file
  --trace on-first-retry   Trace mode
  --collect-artifacts      Collect artifacts

Server:
  --server-command "cmd"   Server command
  --binary ./server        Binary path
  --skip-server            No server
  --base-url http://...    Base URL
```

## Programmatic Usage

```go
cfg := playwright.DefaultConfig()
cfg.SourceDir = "."
cfg.BaseURL = "http://localhost:8080"
cfg.Retries = 2
cfg.Workers = 4
cfg.Reporter = "junit"
cfg.CollectArtifacts = true

result, err := playwright.Run(ctx, cfg)
if err != nil {
    log.Fatalf("Tests failed:\n%s", result.String())
}
```

## Comparison with datastarui

| Feature | datastarui | This Framework |
|---------|-----------|----------------|
| Basic execution | ✅ | ✅ |
| CLI command | ✅ | ✅ Enhanced |
| Retry logic | ❌ | ✅ |
| Test filtering | ❌ | ✅ |
| Multiple reporters | ❌ | ✅ |
| Artifact collection | ❌ | ✅ |
| Debug mode | ❌ | ✅ |
| Test generator | ❌ | ✅ |
| CI/CD ready | Partial | ✅ Full |
