# Testing Strategy: Use Core's Infrastructure

## Key Discovery: Don't Reinvent the Wheel!

You were RIGHT to be cautious. Core **already has everything we need**:

### ✅ What Core Already Has

1. **Deterministic Test Data** ([pkg/runtime/ui/testdata.go](../pkg/runtime/ui/testdata.go))
   ```go
   func LoadTestSnapshot() Snapshot {
       // Returns fake services, metrics, events
       // Used for GUI development without real processes
   }
   ```

2. **Playwright Test Infrastructure** ([pkg/testing/playwright/](../pkg/testing/playwright/))
   - `server.go` - Start/stop test servers
   - `runner.go` - Execute Playwright tests
   - `config.go` - Test configuration
   - `example/` - Working example tests

3. **Existing Tests** (20+ test files)
   - `pkg/runtime/ui/templates/web/templates_test.go` - Template rendering
   - `pkg/shared/secrets/integration_test.go` - Secrets backend
   - `pkg/shared/state/projection_test.go` - State management
   - And many more...

### 🎯 The Right Approach

**Instead of creating Playwright tests in tooling**, we should:

1. **Test Core's GUI first** (it has deterministic fake data)
2. **Use tooling for integration tests only** (real auth flows)
3. **Reuse Core's Playwright infrastructure** (import the package)

## Why This Matters

### Core Has Deterministic State

```go
// In core/pkg/runtime/ui/testdata.go
var fallbackServices = []ServiceCard{
    {
        ID:            "pocketbase",
        Status:        "running",
        Command:       "core pocketbase run",
        Ports:         []string{"primary → 8090/http"},
        Health:        "healthy",
        Description:   "Embedded PocketBase instance",
    },
    // ... more fake services
}
```

**Benefits**:
- ✅ Tests run without starting real processes
- ✅ Consistent results every time
- ✅ Fast (no waiting for services to boot)
- ✅ Can test error states (fake unhealthy services)

### Tooling Has Real State

Tooling deals with:
- Real Fly.io API tokens (stored in `.data/`)
- Real Cloudflare tokens (stored in `.data/`)
- Real browser authentication flows
- Real deployment outcomes (can fail unpredictably)

**This is HARD to test deterministically!**

## Recommended Testing Layers

### Layer 1: Core GUI Tests (High Priority)

**Goal**: Verify Core's reactive GUI works correctly

**Location**: `core/pkg/runtime/ui/gui_test.go` (new file)

**Strategy**:
```go
func TestCoreGUIRendersTestSnapshot(t *testing.T) {
    // Use existing Playwright infrastructure
    cfg := playwright.Config{
        SourceDir: ".",
        BaseURL:   "http://localhost:8080",
        Workflow:  playwright.WorkflowBun,
        ServerConfig: playwright.ServerConfig{
            Command: []string{"go", "run", ".", "stack", "gui", "--test-mode"},
        },
        // ...
    }

    result, err := playwright.Run(ctx, cfg)
    // Assertions...
}
```

**What to Test**:
- [x] GUI renders with LoadTestSnapshot()
- [x] Service cards show correct status
- [x] Navigation works
- [x] SSE updates work (simulate state changes)
- [x] Metrics display correctly
- [x] Event log shows events

**Data Source**: `LoadTestSnapshot()` - fake but deterministic

### Layer 2: Tooling GUI Tests (Medium Priority)

**Goal**: Verify tooling GUI correctly displays auth state

**Location**: `tooling/pkg/ui/gui_test.go` (new file)

**Strategy**:
```go
func TestToolingGUIShowsAuthState(t *testing.T) {
    // Create temp .data directory
    tmpDir := t.TempDir()
    os.Setenv("CORE_DATA_PATH", tmpDir)

    // Pre-populate with fake auth
    fly.SaveToken("", "fake-token")
    fly.SaveSettings(fly.Settings{
        OrgSlug:    "test-org",
        RegionCode: "syd",
    })

    // Start server
    cfg := playwright.Config{
        SourceDir: ".",
        BaseURL:   "http://localhost:3000",
        ServerConfig: playwright.ServerConfig{
            Command: []string{"go", "run", ".", "server"},
            Env: map[string]string{
                "CORE_DATA_PATH": tmpDir,
            },
        },
        // ...
    }

    result, err := playwright.Run(ctx, cfg)
    // Assertions: Check GUI shows "test-org" in fly-auth card
}
```

**What to Test**:
- [ ] GUI shows Fly auth status from disk
- [ ] GUI shows Cloudflare auth status from disk
- [ ] Reload endpoint (`/api/auth/reload`) works
- [ ] Job list shows started deployments
- [ ] SSE updates deployment progress

**Data Source**: Fake tokens written to `t.TempDir()` - controlled but uses real storage API

### Layer 3: Integration Tests (Low Priority / Future)

**Goal**: Test real browser authentication flows

**Location**: `tooling/integration_test.go` (future)

**Strategy**: Only run these manually or in CI with real credentials

**What to Test**:
- [ ] Fly browser auth flow (requires real Fly account)
- [ ] Cloudflare browser auth flow (requires real CF account)
- [ ] Full deployment (requires real Fly org access)

**Data Source**: Real APIs - unpredictable, slow, requires secrets

## Current Status

### ✅ What Works Now

1. **Core GUI** - Can be viewed with `LoadTestSnapshot()`
2. **Core Playwright** - Infrastructure exists and works
3. **Tooling Server** - Async server running with job orchestration
4. **Tooling Storage** - Auth state saved to `.data/core/secrets/local/`

### ❌ What Doesn't Exist Yet

1. **Core GUI tests** - No Playwright tests for Core's GUI
2. **Tooling GUI tests** - No Playwright tests for tooling GUI
3. **Test mode flag** - Core doesn't have `--test-mode` to force LoadTestSnapshot()
4. **Tooling adapter tested** - Haven't verified tooling → core adapter with browser

## Implementation Plan

### Phase 1: Test Core GUI First (Highest ROI)

**Why**: Core's GUI is what tooling's GUI reuses via adapter. If Core's GUI works, tooling's should too.

**Steps**:
1. Add `--test-mode` flag to Core CLI
   ```go
   // cmd/core/main.go or pkg/runtime/cli/gui.go
   if testMode {
       snapshot := ui.LoadTestSnapshot()
       // Use snapshot instead of live state
   }
   ```

2. Create `pkg/runtime/ui/gui_test.go`:
   ```go
   func TestGUIRendersServices(t *testing.T) {
       cfg := playwright.Config{ /* ... */ }
       result, err := playwright.Run(ctx, cfg)
       require.NoError(t, err)
   }
   ```

3. Add actual Playwright test in `pkg/runtime/ui/tests/`:
   ```typescript
   // gui.spec.ts
   import { test, expect } from '@playwright/test';

   test('shows services from test snapshot', async ({ page }) => {
       await page.goto('/');
       await expect(page.locator('article:has-text("pocketbase")')).toBeVisible();
       await expect(page.locator('text=running')).toBeVisible();
   });
   ```

4. Run: `cd pkg/runtime/ui && go test -v -run TestGUI`

### Phase 2: Test Tooling GUI (After Core Works)

**Why**: Verifies the adapter pattern and SSE streaming work correctly.

**Steps**:
1. Create test helpers in `tooling/pkg/ui/testutil.go`:
   ```go
   func SetupTestEnv(t *testing.T) (*TestEnv, func()) {
       tmpDir := t.TempDir()
       os.Setenv("CORE_DATA_PATH", tmpDir)

       // Start server
       store := NewStore(InitialSnapshot())
       listener, _ := net.Listen("tcp", "127.0.0.1:0")
       serverURL := "http://" + listener.Addr().String()

       ctx, cancel := context.WithCancel(context.Background())
       go RunServer(ctx, listener, store)

       return &TestEnv{
           DataDir:   tmpDir,
           ServerURL: serverURL,
           Store:     store,
       }, cancel
   }
   ```

2. Create `tooling/pkg/ui/gui_test.go`:
   ```go
   func TestGUIShowsAuthFromDisk(t *testing.T) {
       env, cleanup := SetupTestEnv(t)
       defer cleanup()

       // Write fake auth to disk
       fly.SaveToken("", "fake-token")

       // Run Playwright test
       cfg := playwright.Config{
           BaseURL: env.ServerURL,
           ServerConfig: playwright.ServerConfig{
               SkipServer: true, // Already started above
           },
       }
       result, err := playwright.Run(ctx, cfg)
       require.NoError(t, err)
   }
   ```

3. Add Playwright spec in `tooling/tests/`:
   ```typescript
   test('shows fly auth status', async ({ page }) => {
       await page.goto('/');
       await page.click('button:text("Reload Auth")'); // Trigger /api/auth/reload
       await expect(page.locator('text=test-org')).toBeVisible();
   });
   ```

### Phase 3: Integration Tests (Future)

Only when needed for CI/CD validation of real auth flows.

## File Layout

### Core
```
pkg/
├── runtime/ui/
│   ├── testdata.go        # ✅ Exists - fake data
│   ├── gui_test.go        # ❌ TODO - Playwright wrapper
│   └── tests/             # ❌ TODO - Playwright specs
│       └── gui.spec.ts
└── testing/playwright/    # ✅ Exists - infrastructure
    ├── config.go
    ├── server.go
    ├── runner.go
    └── example/           # ✅ Exists - working example
        └── example_test.go
```

### Tooling
```
tooling/
├── pkg/ui/
│   ├── server.go          # ✅ Exists - async server
│   ├── store.go           # ✅ Exists - reactive state
│   ├── testutil.go        # ❌ TODO - test helpers
│   ├── gui_test.go        # ❌ TODO - Playwright wrapper
│   └── tests/             # ❌ TODO - Playwright specs
│       └── auth.spec.ts
└── integration_test.go    # ❌ Future - real API tests
```

**Rule**: Test code stays in `_test.go` files or `tests/` directories. No test helpers in production packages.

## Key Insights

### 1. Core's Test Data is the Foundation

```go
// This is GOLD - reuse it!
snapshot := ui.LoadTestSnapshot()
```

Benefits:
- Fast (no real processes)
- Deterministic (same every time)
- Comprehensive (covers all UI states)
- Already exists (don't reinvent)

### 2. Tooling's Real State is the Challenge

Tooling deals with:
- External APIs (Fly, Cloudflare)
- Browser auth flows (user interaction)
- Deployment outcomes (can fail)

**Solution**: Test these at integration layer, not unit layer.

### 3. Playwright Infrastructure is Ready

Core has:
- Server lifecycle management
- Readiness probes
- Output capture
- Process cleanup
- Multiple workflow examples

**Just use it!** Import `github.com/joeblew999/infra/core/pkg/testing/playwright`

## Next Steps (Recommended Order)

1. **Add `--test-mode` to Core** - Force LoadTestSnapshot()
2. **Write Core GUI tests** - Verify templates work
3. **Run Core tests** - Ensure they pass
4. **Write tooling GUI tests** - Verify adapter works
5. **Future: Integration tests** - Real API flows

## Summary

**Your instinct was correct**:
- ✅ Core has deterministic test data
- ✅ Core has Playwright infrastructure
- ✅ Tooling should reuse both
- ✅ Don't create test mess in production code

**Wrong approach** (what we almost did):
- ❌ Create separate Playwright setup in tooling
- ❌ Try to make real auth flows deterministic
- ❌ Put test helpers in production packages

**Right approach** (what we should do):
- ✅ Test Core GUI with fake data first
- ✅ Import Core's Playwright package in tooling
- ✅ Use isolated test environments (`t.TempDir()`)
- ✅ Integration tests only for real API validation

**Current blocker**: Core GUI doesn't have Playwright tests yet!

**Solution**: Start there, then tooling will be easy because it reuses Core's templates.
