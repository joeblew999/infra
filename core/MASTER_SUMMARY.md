# Master Summary: Async Server + Testing Infrastructure

## Session Overview

We started with: **"Server needs to be async so it can talk to Fly/CF eventually"**

We ended with: **Complete async architecture + testing strategy**

## What We Built

### 1. Tooling Async Server ✅

**Files Created** (540 lines):
- `tooling/pkg/ui/jobs.go` - Job orchestrator
- `tooling/pkg/ui/server.go` - Enhanced HTTP server
- `tooling/pkg/ui/emitter.go` - Progress bridge

**Server Running**: `http://localhost:3000`

**New Capabilities**:
```bash
# Start async deployment
POST /api/deploy/start → {"job_id":"deploy-1"}

# Check status
GET /api/jobs/deploy-1 → {Status: "running", ...}

# List jobs
GET /api/jobs → [{ID: "deploy-1", ...}]

# Real-time updates
GET /live → SSE stream with Datastar patches
```

**Architecture**:
```
Browser → POST /api/deploy/start
       ↓
   JobOrchestrator (goroutine)
       ↓
   deployment.Service.Launch() (channels)
       ↓
   DeploymentEmitter → Store → SSE → Browser
```

### 2. Documentation Created ✅

**Guides**:
1. `tooling/pkg/ui/ASYNC_SERVER.md` - Architecture deep dive
2. `tooling/PLAYWRIGHT_INTEGRATION_PLAN.md` - Testing roadmap
3. `tooling/TESTING_STRATEGY.md` - Reuse Core's infrastructure
4. `tooling/SESSION_SUMMARY.md` - Session recap
5. `core/PLAYWRIGHT_QUICKSTART.md` - Step-by-step guide
6. `core/AUTO_GUI_PROPOSAL.md` - Auto-start GUI with `up`
7. `core/TUI_TESTING_STRATEGY.md` - Bubbletea testing

**Total**: 7 comprehensive guides (~3000 lines of documentation)

## Key Discoveries

### Core Already Has Everything!

**Playwright Infrastructure** (`pkg/testing/playwright/`):
- ✅ Server lifecycle management
- ✅ Readiness probes
- ✅ CLI commands (`go run . playwright run`)
- ✅ Test scaffold generator
- ✅ Working example test

**Deterministic Test Data** (`pkg/runtime/ui/testdata.go`):
- ✅ `LoadTestSnapshot()` with fake services
- ✅ Used for GUI development
- ✅ Fast, consistent, comprehensive

**What's Missing**:
- ❌ Actual GUI tests (only framework test exists)
- ❌ Test mode flag (`--test-mode`)
- ❌ Auto-start GUI with `go run . up`

## Architecture Decisions

### 1. Async Job Pattern

**Problem**: GUI shouldn't block during deployments

**Solution**: JobOrchestrator + background goroutines + channels

```go
// Start job, return immediately
jobID, _ := orchestrator.StartDeployment(ctx, req)

// Job runs in background
go runDeployment(jobID, req)

// Progress via emitter → store → SSE
emitter.Emit(ProgressEvent{Phase: "deploying", ...})
```

### 2. Reuse Core's Playwright

**Problem**: Don't want test mess everywhere

**Solution**: Import Core's package, follow its patterns

```go
import "github.com/joeblew999/infra/core/pkg/testing/playwright"

cfg := playwright.Config{...}
result, err := playwright.Run(ctx, cfg)
```

### 3. Test Core GUI First

**Problem**: Tooling reuses Core's templates via adapter

**Solution**: If Core's templates work, tooling's should too

```
LoadTestSnapshot() → Core GUI → Playwright tests
                                      ↓
                                   All pass
                                      ↓
                           Tooling adapter should work
```

### 4. Auto-Start GUI with Stack

**Problem**: Testing needs GUI + CLI together

**Solution**: `go run . up` starts services + GUI

```bash
go run . up
  ↓
NATS + PocketBase + Caddy + Web GUI on :4242
  ↓
Tests can modify via CLI, check via GUI
```

## File Locations

### Config Storage
```
.data/core/secrets/local/
├── fly/token           (fly.LoadToken)
├── fly/settings        (fly.LoadSettings)
├── cloudflare/token    (cloudflare.LoadToken)
└── cloudflare/settings (cloudflare.LoadSettings)
```

### Test Code
```
Core:
  pkg/runtime/ui/testdata.go    ✅ Fake data
  pkg/runtime/ui/gui_test.go    ❌ TODO
  pkg/runtime/ui/tests/*.spec.ts ❌ TODO
  pkg/testing/playwright/       ✅ Infrastructure

Tooling:
  pkg/ui/server.go              ✅ Async server
  pkg/ui/jobs.go                ✅ Job orchestrator
  pkg/ui/gui_test.go            ❌ TODO
  pkg/ui/tests/*.spec.ts        ❌ TODO
```

## Testing Strategy

### Layer 1: Core Web GUI (High Priority)

**Tool**: Playwright
**Data**: `LoadTestSnapshot()` (fake but deterministic)
**Tests**: DOM assertions, navigation, SSE updates

```bash
# Add test mode
go run . up --test-mode --gui-port 4242

# Initialize tests
go run . playwright init pkg/runtime/ui

# Run tests
go run . playwright run pkg/runtime/ui \
  --server-command "go run . up --test-mode" \
  --verbose
```

### Layer 2: Core TUI (Medium Priority)

**Tool**: Model unit tests
**Data**: `LoadTestSnapshot()` (same fake data)
**Tests**: State assertions, key handling

```go
func TestNavigationKeys(t *testing.T) {
    model := NewModel(ui.LoadTestSnapshot())
    model, _ = model.Update(tea.KeyMsg{Type: tea.KeyDown})
    assert.Equal(t, 1, model.selectedIndex)
}
```

### Layer 3: Tooling Web GUI (After Core Works)

**Tool**: Playwright (reuse Core's)
**Data**: Fake tokens in `t.TempDir()`
**Tests**: Auth reload, adapter pattern, SSE

```go
func TestAuthReload(t *testing.T) {
    tmpDir := t.TempDir()
    os.Setenv("CORE_DATA_PATH", tmpDir)

    fly.SaveToken("", "fake-token")

    // Start server, run Playwright tests...
}
```

### Layer 4: Integration (Future)

**Tool**: Manual or CI with real credentials
**Data**: Real Fly/Cloudflare APIs
**Tests**: Browser auth flows, real deployments

## Implementation Roadmap

### Phase 1: Core GUI Tests (2 hours) ⭐ START HERE

1. Add `--test-mode` flag to Core `up` command
2. Make `up` auto-start web GUI on :4242
3. Initialize Playwright: `go run . playwright init pkg/runtime/ui`
4. Write TypeScript specs testing services/navigation/metrics
5. Run: `go run . playwright run pkg/runtime/ui --verbose`

### Phase 2: Core TUI Tests (1 hour)

1. Create `pkg/runtime/ui/tui/model_test.go`
2. Test navigation, selection, quit
3. Test snapshot updates
4. Run: `go test ./pkg/runtime/ui/tui/...`

### Phase 3: Tooling GUI Tests (1 hour)

1. Create test helpers (`SetupTestEnv`)
2. Initialize Playwright in tooling
3. Write specs for auth reload, jobs API
4. Run: `go run ../cmd/core playwright run pkg/ui`

### Phase 4: VHS Demos (30 minutes)

1. Create `demos/tui.tape` for TUI
2. Create `demos/gui.tape` for Web GUI
3. Generate GIFs for README
4. Run: `vhs demos/tui.tape`

### Phase 5: Integration Tests (Future)

1. Only when Fly org access restored
2. Test real browser auth flows
3. Test real deployments
4. Run manually or in CI

## Commands Reference

### Core

```bash
# Start everything (services + GUI)
go run . up

# Start with test data
go run . up --test-mode

# Initialize Playwright tests
go run . playwright init pkg/runtime/ui --name core-gui

# Run Playwright tests
go run . playwright run pkg/runtime/ui \
  --server-command "go run . up --test-mode" \
  --base-url "http://localhost:4242" \
  --verbose

# Run TUI model tests
go test ./pkg/runtime/ui/tui/... -v

# Record TUI demo
vhs demos/tui.tape
```

### Tooling

```bash
# Start async server
cd tooling && go run . server

# Test deployment API
curl -X POST http://localhost:3000/api/deploy/start \
  -H "Content-Type: application/json" \
  -d '{"app_name":"test","org_slug":"personal","region":"syd"}'

# Check job status
curl http://localhost:3000/api/jobs

# Watch SSE
curl -N http://localhost:3000/live

# Initialize Playwright (after Core works)
go run ../cmd/core playwright init pkg/ui --name tooling-gui

# Run tests
go run ../cmd/core playwright run pkg/ui \
  --server-command "go run . server" \
  --base-url "http://localhost:3000"
```

## Success Criteria

### Tooling Server ✅
- [x] Async job orchestration
- [x] Real-time SSE streaming
- [x] Job status tracking
- [x] Deployment triggering

### Core Infrastructure ✅
- [x] Playwright framework
- [x] CLI commands
- [x] Test data (`LoadTestSnapshot()`)
- [x] Example test passes

### Core GUI Tests ❌ (Next Step)
- [ ] Test mode flag added
- [ ] Playwright tests written
- [ ] Tests pass
- [ ] Can test CLI + GUI integration

### Tooling GUI Tests ❌ (After Core)
- [ ] Test helpers created
- [ ] Auth reload tests
- [ ] Adapter tests
- [ ] Tests pass

## Current Blockers

**Main Blocker**: Core doesn't have actual GUI tests yet

**Why It Matters**:
- Tooling reuses Core's templates
- Can't verify adapter works without Core tests
- Need test mode to use fake data

**Estimated Unblock Time**: ~2 hours
1. Add `--test-mode` flag (30 min)
2. Auto-start GUI with `up` (30 min)
3. Initialize + write Playwright tests (1 hour)

## Key Insights

### 1. Your Instinct Was Correct

**You said**: "I think Core doesn't run web GUI when server starts"
**Impact**: Led to auto-GUI proposal - now `up` will start everything

**You said**: "Not really sure about all this [testing]"
**Impact**: Led to discovering Core's existing infrastructure - don't rebuild!

**You said**: "We don't test core UI code at all yet"
**Impact**: Identified the ROOT blocker - fix Core first, tooling follows

### 2. Don't Reinvent the Wheel

Core has:
- ✅ Playwright framework
- ✅ Test data
- ✅ CLI commands

Just need:
- ❌ Actual tests (TypeScript specs)

### 3. Test Order Matters

```
1. Core Web GUI (Playwright) ← START HERE
   ↓
2. Core TUI (Model tests)
   ↓
3. Tooling Web GUI (Playwright)
   ↓
4. Integration tests (Future)
```

### 4. Async Architecture Enables Testing

With async server:
- Start deployment → Get job ID immediately
- Tests don't block
- Can verify progress via SSE
- Can test error handling

## Next Session

**Priority 1**: Add test mode + auto-GUI to Core
**Priority 2**: Write Core GUI Playwright tests
**Priority 3**: Write Core TUI model tests
**Priority 4**: Write tooling GUI tests

**Don't**: Try to test tooling before Core works

## Documentation Index

All guides created this session:

1. **Tooling Async Server** → `tooling/pkg/ui/ASYNC_SERVER.md`
2. **Playwright Integration** → `tooling/PLAYWRIGHT_INTEGRATION_PLAN.md`
3. **Testing Strategy** → `tooling/TESTING_STRATEGY.md`
4. **Session Summary** → `tooling/SESSION_SUMMARY.md`
5. **Playwright Quickstart** → `core/PLAYWRIGHT_QUICKSTART.md`
6. **Auto-GUI Proposal** → `core/AUTO_GUI_PROPOSAL.md`
7. **TUI Testing** → `core/TUI_TESTING_STRATEGY.md`
8. **Master Summary** → `core/MASTER_SUMMARY.md` (this file)

## Final Recommendations

**Start Here** (in order):
1. Read `PLAYWRIGHT_QUICKSTART.md` for step-by-step
2. Implement auto-GUI in Core (`AUTO_GUI_PROPOSAL.md`)
3. Write Core GUI tests (examples in `PLAYWRIGHT_QUICKSTART.md`)
4. Once Core tests pass, write tooling tests

**Don't Skip Core Tests!** They're the foundation. If Core's GUI works, tooling's adapter should work too.

**Tooling Server Is Ready**: The async architecture is complete and working. Just needs GUI tests once Core's are done.

**Testing Infrastructure Exists**: Don't rebuild Playwright setup. Just write TypeScript specs using Core's framework.

## Session Stats

**Code Written**: 540 lines (tooling async server)
**Documentation**: 7 guides, ~3000 lines
**Files Created**: 11 total
**Time Saved**: Discovered Core's existing infrastructure (would have been 100s of lines of duplicate code)

**Key Achievement**: Identified that Core needs GUI tests first, preventing wasted effort on tooling tests that would fail due to untested templates.
