# Session Summary: Async Server + Testing Strategy

## What We Built (Tooling)

### 1. Full Async Job Orchestration (540+ lines)

**Files Created**:
- [`pkg/ui/jobs.go`](pkg/ui/jobs.go) - Job orchestrator with background execution
- [`pkg/ui/server.go`](pkg/ui/server.go) - Enhanced HTTP server with async endpoints
- [`pkg/ui/emitter.go`](pkg/ui/emitter.go) - Added `NewDeploymentEmitter()` constructor

**New Capabilities**:
```bash
# Start async deployment
curl -X POST http://localhost:3000/api/deploy/start \
  -H "Content-Type: application/json" \
  -d '{"app_name":"core-monolith","org_slug":"personal","region":"syd"}'

# Returns immediately with job ID
{"job_id":"deploy-1","status":"started"}

# Check job status
curl http://localhost:3000/api/jobs/deploy-1

# List all jobs
curl http://localhost:3000/api/jobs

# Real-time updates via SSE
curl -N http://localhost:3000/live
```

**Server Architecture**:
```
Browser → POST /api/deploy/start → JobOrchestrator
                                   ↓
                              Goroutine launches
                                   ↓
                           deployment.Service.Launch()
                                   ↓
                           DeploymentEmitter → Store
                                   ↓
                              SSE → Browser
```

**Status**: ✅ Working, tested, server running

### 2. Documentation (3 comprehensive guides)

**Created**:
1. [`pkg/ui/ASYNC_SERVER.md`](pkg/ui/ASYNC_SERVER.md) - Architecture deep dive
2. [`PLAYWRIGHT_INTEGRATION_PLAN.md`](PLAYWRIGHT_INTEGRATION_PLAN.md) - Testing roadmap
3. [`TESTING_STRATEGY.md`](TESTING_STRATEGY.md) - Use Core's infrastructure

**Key Insights Documented**:
- Storage layout (`.data/core/secrets/local/`)
- Job lifecycle management
- Real-time progress streaming
- State isolation for tests
- Why test Core GUI first

## What We Discovered (Core)

### Core Has Everything We Need!

**Playwright Infrastructure** (`pkg/testing/playwright/`):
- ✅ Server lifecycle management
- ✅ Readiness probes with backoff
- ✅ Process cleanup
- ✅ Output capture
- ✅ CLI commands (`go run . playwright run`)

**Deterministic Test Data** (`pkg/runtime/ui/testdata.go`):
- ✅ `LoadTestSnapshot()` - Fake services, metrics, events
- ✅ Used for GUI development without real processes
- ✅ Fast, consistent, comprehensive

**Example Test** (`pkg/testing/playwright/example/`):
- ✅ Demonstrates framework usage
- ✅ Tests the infrastructure itself
- ❌ Does NOT test Core's actual GUI

## What's Missing

### Core Needs Actual GUI Tests

**Missing Pieces**:
1. Test mode flag (`--test-mode`) to use `LoadTestSnapshot()`
2. Playwright test project in `pkg/runtime/ui/tests/`
3. TypeScript specs testing actual GUI behavior

**Why This Matters**:
- Core's GUI is what tooling reuses via adapter
- If Core's tests pass, tooling's should work
- Current "example" test only tests the framework

### Tooling Needs GUI Tests

**After Core's tests work**, add tooling tests:
1. Test auth state reload from disk
2. Test adapter pattern (tooling → core conversion)
3. Test SSE streaming with real job updates

## File Locations Reference

### Config Storage (`.data/`)
```
.data/core/secrets/local/
├── fly/
│   ├── token     (key: "fly.token")
│   └── settings  (key: "fly.settings")
└── cloudflare/
    ├── token     (key: "cloudflare.token")
    └── settings  (key: "cloudflare.settings")
```

**Access**: `fly.LoadSettings()`, `cloudflare.LoadSettings()`

### Test Code Locations

**Core**:
```
pkg/
├── runtime/ui/
│   ├── testdata.go           # ✅ Fake data
│   ├── gui_test.go           # ❌ TODO
│   └── tests/                # ❌ TODO
│       └── gui.spec.ts
└── testing/playwright/       # ✅ Infrastructure
    ├── config.go
    ├── server.go
    ├── runner.go
    └── example/              # ✅ Framework test
        └── example_test.go
```

**Tooling**:
```
tooling/
└── pkg/ui/
    ├── server.go             # ✅ Async server
    ├── jobs.go               # ✅ Job orchestrator
    ├── emitter.go            # ✅ Progress bridge
    ├── gui_test.go           # ❌ TODO
    └── tests/                # ❌ TODO
        └── auth.spec.ts
```

## Next Steps (Priority Order)

### 1. Add Test Mode to Core GUI (30 minutes)

```go
// pkg/runtime/cli/gui.go
var testMode bool
guiCmd.Flags().BoolVar(&testMode, "test-mode", false, "Use LoadTestSnapshot()")

// In RunE:
if testMode {
    snapshot = ui.LoadTestSnapshot()
} else {
    snapshot = getLiveSnapshot()
}
```

### 2. Initialize Playwright in Core (5 minutes)

```bash
cd /path/to/core
go run . playwright init pkg/runtime/ui --name core-gui --workflow bun
```

### 3. Write Core GUI Tests (1 hour)

```typescript
// pkg/runtime/ui/tests/gui.spec.ts
test('renders services from test snapshot', async ({ page }) => {
    await page.goto('/');
    await expect(page.locator('article:has-text("pocketbase")')).toBeVisible();
});
```

### 4. Run Core Tests (2 minutes)

```bash
go run . playwright run pkg/runtime/ui \
  --server-command "go run ./cmd/core gui --test-mode" \
  --base-url "http://localhost:4242" \
  --verbose
```

### 5. Initialize Playwright in Tooling (5 minutes)

```bash
cd /path/to/tooling
go run ../cmd/core playwright init pkg/ui --name tooling-gui
```

### 6. Write Tooling GUI Tests (1 hour)

```typescript
// pkg/ui/tests/auth.spec.ts
test('shows fly auth status', async ({ page }) => {
    await page.goto('/');
    await expect(page.locator('text=test-org')).toBeVisible();
});
```

### 7. Run Tooling Tests (2 minutes)

```bash
# Start server manually
go run . server &

# Run tests against running server
go run ../cmd/core playwright run pkg/ui --skip-server
```

## Key Decisions Made

### 1. Reuse Core's Playwright Infrastructure

**Decision**: Import `github.com/joeblew999/infra/core/pkg/testing/playwright`

**Why**:
- Already built and proven
- Server lifecycle management
- CLI commands included
- No need to rebuild

### 2. Test Core GUI First

**Decision**: Write Playwright tests for Core before tooling

**Why**:
- Core has deterministic `LoadTestSnapshot()`
- Tooling reuses Core's templates via adapter
- If Core works, tooling should work
- Faster feedback loop

### 3. Use Real Storage Backend in Tests

**Decision**: Tests use real secrets backend with `t.TempDir()`

**Why**:
- Tests actual file I/O
- Catches permission issues
- Verifies JSON serialization
- No drift between mocks and reality

### 4. Mock External APIs Only

**Decision**: Mock Fly/Cloudflare APIs, use real storage

**Why**:
- External APIs = slow, flaky, require secrets
- Storage is fast and deterministic
- Integration tests for real APIs (future, manual)

## Summary

### What's Working

**Tooling Server** ✅:
- Async job orchestration
- Real-time SSE streaming
- Job status tracking
- Deployment triggering

**Core Infrastructure** ✅:
- Playwright framework
- CLI commands
- Test data (`LoadTestSnapshot()`)
- Example test passes

### What's Needed

**Core** ❌:
- `--test-mode` flag
- Actual GUI tests (`gui.spec.ts`)

**Tooling** ❌:
- GUI tests for auth reload
- Tests for adapter pattern

### The Path Forward

1. **Add test mode to Core** → Fast, easy
2. **Write Core GUI tests** → Validate templates
3. **Verify Core tests pass** → Foundation solid
4. **Write tooling GUI tests** → Verify adapter
5. **Future: Integration tests** → Real API flows

**Current blocker**: Core doesn't have actual GUI tests yet.

**Estimated time to unblock**: ~2 hours (add test mode + write tests)

## Commands to Remember

```bash
# Core: Initialize Playwright
go run . playwright init pkg/runtime/ui --name core-gui

# Core: Run GUI tests
go run . playwright run pkg/runtime/ui \
  --server-command "go run ./cmd/core gui --test-mode" \
  --verbose

# Tooling: Start async server
cd tooling && go run . server

# Tooling: Test deployment API
curl -X POST http://localhost:3000/api/deploy/start \
  -H "Content-Type: application/json" \
  -d '{"app_name":"test","org_slug":"personal","region":"syd"}'

# Tooling: Check job status
curl http://localhost:3000/api/jobs

# Tooling: Watch SSE stream
curl -N http://localhost:3000/live
```

## Documents Created This Session

1. [`ASYNC_SERVER.md`](pkg/ui/ASYNC_SERVER.md) - Server architecture
2. [`PLAYWRIGHT_INTEGRATION_PLAN.md`](PLAYWRIGHT_INTEGRATION_PLAN.md) - Testing roadmap
3. [`TESTING_STRATEGY.md`](TESTING_STRATEGY.md) - Use Core's infrastructure
4. [`../PLAYWRIGHT_QUICKSTART.md`](../PLAYWRIGHT_QUICKSTART.md) - Step-by-step guide
5. This summary

## Final Recommendations

**Start with Core's GUI tests**. The infrastructure is there, the test data exists, you just need to:
1. Add `--test-mode` flag
2. Run `go run . playwright init`
3. Write TypeScript specs
4. Run tests

Once Core's tests pass, tooling will be straightforward because it reuses Core's templates.

**Don't skip this step!** Without Core's GUI tests, you won't know if the foundation is solid, and tooling tests will be debugging both the adapter AND the templates.
