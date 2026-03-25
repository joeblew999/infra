# Playwright Integration Plan

## Current State: Where Config Lives

### Disk Storage (via secrets backend)

All auth state is stored in **`.data/core/secrets/local/`**:

```
.data/core/secrets/local/
├── fly/
│   ├── token           # Fly API token (key: "fly.token")
│   └── settings        # Fly org/region prefs (key: "fly.settings")
└── cloudflare/
    ├── token           # Cloudflare API token (key: "cloudflare.token")
    └── settings        # CF zone/account settings (key: "cloudflare.settings")
```

**Storage Backend**: `pkg/shared/secrets`
- Used by: `pkg/fly/storage.go`, `pkg/cloudflare/storage.go`
- Keys: `fly.token`, `fly.settings`, `cloudflare.token`, `cloudflare.settings`
- User ID: `"local"` (constant for CLI mode)

### Memory State (GUI Store)

The GUI Store tracks **runtime** state:

```go
type Snapshot struct {
    FlyAuth         AuthStatus  // Valid, User, Organization
    CloudflareAuth  AuthStatus  // Valid, User, Organization
    Phase           string      // Current deployment phase
    Progress        []ProgressEvent  // Event log
}
```

**Flow**:
1. Disk (secrets backend) → `LoadSettings()` → Memory
2. Memory → GUI → SSE updates
3. Auth changes → `SaveSettings()` → Disk

## Problem: GUI Doesn't Show Disk State

**Issue**: When you `go run . auth fly`, it saves to disk, but GUI doesn't reload.

**Why**: Store initializes once with `InitialSnapshot()`, never re-reads from disk.

**Solution**: Add API endpoint to reload auth state from disk.

## Proposed Architecture

### 1. Storage Layer (Already Good!)

Location: `pkg/shared/secrets/` + `pkg/fly/storage.go` + `pkg/cloudflare/storage.go`

**Files**:
- [x] `pkg/shared/secrets/backend.go` - Generic secrets interface
- [x] `pkg/fly/storage.go` - Fly-specific Load/SaveToken, Load/SaveSettings
- [x] `pkg/cloudflare/storage.go` - Cloudflare-specific Load/SaveToken, Load/SaveSettings

**API**:
```go
// Fly
fly.SaveToken(path, token string) error
fly.LoadToken(path string) (string, error)
fly.SaveSettings(settings Settings) error
fly.LoadSettings() (Settings, error)

// Cloudflare
cloudflare.SaveToken(token cloudflare.Token) error
cloudflare.LoadToken() (cloudflare.Token, error)
cloudflare.SaveSettings(settings cloudflare.Settings) error
cloudflare.LoadSettings() (cloudflare.Settings, error)
```

**Path Resolution** (from `pkg/fly/storage.go:40`):
```go
DefaultTokenPath() string {
    tooling := sharedcfg.Tooling()
    if path := strings.TrimSpace(tooling.Active.TokenPath); path != "" {
        return path
    }
    return filepath.Join(sharedcfg.GetDataPath(), "core", "secrets", "fly", "access_token")
}
```

### 2. GUI Integration (Needs Work)

**Missing**: Store doesn't reload from disk after CLI changes.

**Add** `pkg/ui/store.go`:
```go
// ReloadAuthFromDisk reads current auth state from disk
func (s *Store) ReloadAuthFromDisk() error {
    // Load Fly settings
    flySettings, err := fly.LoadSettings()
    if err == nil {
        s.Update(func(snap *Snapshot) {
            snap.FlyAuth.Valid = true
            snap.FlyAuth.Organization = flySettings.OrgSlug
            // TODO: Get user from token (fly.LoadToken + parse)
        })
    }

    // Load Cloudflare settings
    cfSettings, err := cloudflare.LoadSettings()
    if err == nil {
        s.Update(func(snap *Snapshot) {
            snap.CloudflareAuth.Valid = true
            snap.CloudflareAuth.Organization = cfSettings.AccountID
            // TODO: Get user from token
        })
    }

    return nil
}
```

**Add** `pkg/ui/server.go`:
```go
// GET /api/auth/reload - Reload auth state from disk
mux.HandleFunc("/api/auth/reload", s.handleAuthReload)

func (s *Server) handleAuthReload(w http.ResponseWriter, r *http.Request) {
    if err := s.store.ReloadAuthFromDisk(); err != nil {
        http.Error(w, fmt.Sprintf("failed to reload: %v", err), 500)
        return
    }

    snap := s.store.Snapshot()
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(snap)
}
```

### 3. Playwright Test Structure (The Hard Part)

**Goal**: Tests can modify auth state (via CLI or directly), and GUI shows changes.

**Proposed Structure**:
```
pkg/testing/playwright/
├── common.go           # Shared test helpers
├── browser.go          # Browser automation utilities
├── state.go            # State manipulation helpers
├── server/             # Server interaction tests
│   ├── gui_test.go     # GUI rendering tests
│   ├── deploy_test.go  # Deployment workflow tests
│   └── auth_test.go    # Auth reload tests
└── integration/        # Full E2E tests
    ├── fly_auth_test.go      # Fly auth flow + GUI updates
    ├── cloudflare_auth_test.go  # CF auth flow + GUI updates
    └── deploy_flow_test.go   # Full deploy with real Fly/CF
```

**Key Principles**:

1. **Isolated Test Environments**
   ```go
   func setupTestEnv(t *testing.T) (*TestEnv, func()) {
       // Create temp .data directory
       tmpDir := t.TempDir()
       os.Setenv("CORE_DATA_PATH", tmpDir)

       // Start test server
       store := ui.NewStore(ui.InitialSnapshot())
       listener, _ := net.Listen("tcp", "127.0.0.1:0")
       serverURL := "http://" + listener.Addr().String()

       ctx, cancel := context.WithCancel(context.Background())
       go ui.RunServer(ctx, listener, store)

       return &TestEnv{
           DataDir:   tmpDir,
           ServerURL: serverURL,
           Store:     store,
       }, cancel
   }
   ```

2. **State Manipulation Helpers**
   ```go
   // pkg/testing/playwright/state.go
   func SetFlyAuth(t *testing.T, env *TestEnv, token, org, region string) {
       // Save to disk using real storage API
       err := fly.SaveToken("", token)
       require.NoError(t, err)

       err = fly.SaveSettings(fly.Settings{
           OrgSlug:    org,
           RegionCode: region,
           UpdatedAt:  time.Now(),
       })
       require.NoError(t, err)

       // Trigger GUI reload
       resp, err := http.Post(env.ServerURL+"/api/auth/reload", "", nil)
       require.NoError(t, err)
       require.Equal(t, 200, resp.StatusCode)
   }
   ```

3. **Browser Assertions**
   ```go
   func TestAuthStateShownInGUI(t *testing.T) {
       env, cleanup := setupTestEnv(t)
       defer cleanup()

       // Set auth via "CLI" (direct storage call)
       SetFlyAuth(t, env, "test-token", "personal", "syd")

       // Open browser
       pw := playwright.MustRun()
       browser := pw.Chromium.MustLaunch()
       page := browser.MustNewPage()
       page.MustGoto(env.ServerURL)

       // Assert GUI shows auth status
       flyCard := page.MustLocator("article:has-text('fly-auth')")
       expect.Locator(flyCard).ToContainText("personal")
       expect.Locator(flyCard).ToContainText("authenticated")
   }
   ```

### 4. Avoid "Shit Everywhere" Pattern

**Bad**:
```
tooling/
├── test1.go              # ❌ Tests scattered
├── test2.go
├── pkg/
│   ├── fly/
│   │   ├── test_helpers.go  # ❌ Test code in prod packages
│   │   └── fly.go
│   └── ui/
│       ├── test_util.go     # ❌ More test pollution
│       └── server.go
└── tests/                # ❌ Vague name
    ├── stuff1.go
    └── stuff2.go
```

**Good**:
```
tooling/
├── pkg/
│   ├── fly/              # ✅ Only prod code
│   │   ├── storage.go
│   │   └── deploy.go
│   ├── ui/               # ✅ Only prod code
│   │   ├── server.go
│   │   └── store.go
│   └── testing/          # ✅ Clearly separated
│       └── playwright/
│           ├── common.go    # Shared test utilities
│           ├── state.go     # State manipulation helpers
│           ├── browser.go   # Browser automation
│           ├── server/      # Server tests
│           │   ├── gui_test.go
│           │   └── deploy_test.go
│           └── integration/ # E2E tests
│               ├── fly_auth_test.go
│               └── deploy_flow_test.go
```

**Rule**: Test code ONLY in `pkg/testing/` subdirectories. Production packages have NO test helpers.

### 5. Config Display in GUI/CLI

**Add to CLI**:
```bash
$ go run . config show
Fly.io:
  Token: ***abc (expires 2025-12-31)
  Organization: personal
  Region: syd (Sydney, Australia)
  Path: /path/to/.data/core/secrets/local/fly/

Cloudflare:
  Token: ***xyz (expires 2026-01-01)
  Account: abc123
  Zone: example.com
  Path: /path/to/.data/core/secrets/local/cloudflare/

Data Directory: /path/to/.data/
```

**Add to GUI** (already in adapter!):
```go
// In adapter.go ToCore(), add details:
core.Details = map[string]string{
    "data_dir":     sharedcfg.GetDataPath(),
    "fly_token":    maskToken(flyToken),
    "fly_org":      snap.FlyAuth.Organization,
    "cf_account":   snap.CloudflareAuth.Organization,
}
```

Then GUI shows this in the "Details" section automatically.

## Implementation Steps

### Phase 1: Fix GUI Reload (30 minutes)

- [x] Add `ReloadAuthFromDisk()` to Store
- [x] Add `GET /api/auth/reload` endpoint
- [x] Test: `go run . auth fly`, then curl `/api/auth/reload`, check GUI updates

### Phase 2: Config Display (20 minutes)

- [ ] Add `go run . config show` command
- [ ] Update adapter to include data paths in Details
- [ ] Verify GUI shows paths in details panel

### Phase 3: Playwright Structure (1 hour)

- [ ] Create `pkg/testing/playwright/` directory structure
- [ ] Add `common.go` with `setupTestEnv()`
- [ ] Add `state.go` with `SetFlyAuth()`, `SetCloudflareAuth()`
- [ ] Add `browser.go` with navigation/assertion helpers

### Phase 4: Basic Playwright Tests (2 hours)

- [ ] `server/gui_test.go` - GUI renders correctly
- [ ] `server/auth_test.go` - Auth reload works
- [ ] `integration/fly_auth_test.go` - Full Fly auth flow
- [ ] `integration/deploy_flow_test.go` - Deployment with mocked Fly

### Phase 5: Real Integration (Later)

- [ ] Add Playwright-driven browser auth
- [ ] Test real Fly.io deployments (requires org access)
- [ ] Test real Cloudflare DNS updates

## Key Decisions

### 1. Test Data Isolation

**Use `t.TempDir()` for EVERY test**:
```go
func TestSomething(t *testing.T) {
    tmpDir := t.TempDir()  // Cleaned up automatically
    os.Setenv("CORE_DATA_PATH", tmpDir)
    // Test uses tmpDir, doesn't pollute real .data/
}
```

### 2. No Mocks for Storage

**Use real storage backend** in tests:
- ✅ Tests actual file I/O
- ✅ Catches permission issues
- ✅ Verifies JSON serialization
- ✅ Ensures paths work cross-platform

**Mock only external APIs** (Fly, Cloudflare):
- Use `httptest.Server` for Fly API
- Use `httptest.Server` for Cloudflare API
- Real network calls = flaky tests

### 3. Server Lifecycle

**Start fresh server for each test**:
```go
func TestSomething(t *testing.T) {
    env, cleanup := setupTestEnv(t)
    defer cleanup()  // Stops server, cleans tmpDir

    // Test with env.ServerURL
}
```

**Why**: Prevents state leakage between tests.

### 4. Browser Reuse

**One Playwright instance per test file**:
```go
var pw *playwright.Playwright

func TestMain(m *testing.M) {
    pw = playwright.MustRun()
    code := m.Run()
    pw.Stop()
    os.Exit(code)
}

func TestSomething(t *testing.T) {
    browser := pw.Chromium.MustLaunch()
    defer browser.MustClose()
    // Use browser
}
```

**Why**: Playwright startup is slow (~2s), reuse across tests in same file.

## Testing Scenarios

### Scenario 1: CLI Auth → GUI Shows It

```go
func TestCLIAuthReflectedInGUI(t *testing.T) {
    env, cleanup := setupTestEnv(t)
    defer cleanup()

    // Simulate CLI: go run . auth fly
    SetFlyAuth(t, env, "fake-token", "personal", "syd")

    // Open GUI
    browser := pw.Chromium.MustLaunch()
    page := browser.MustNewPage()
    page.MustGoto(env.ServerURL)

    // Wait for SSE update (or reload manually)
    resp, _ := http.Post(env.ServerURL+"/api/auth/reload", "", nil)
    require.Equal(t, 200, resp.StatusCode)

    // Assert GUI shows auth
    flyCard := page.MustLocator("article:has-text('fly-auth')")
    expect.Locator(flyCard).ToContainText("personal")
}
```

### Scenario 2: GUI Triggers Deployment

```go
func TestDeploymentViaGUI(t *testing.T) {
    env, cleanup := setupTestEnv(t)
    defer cleanup()

    // Pre-auth
    SetFlyAuth(t, env, "fake-token", "personal", "syd")

    // Mock Fly API
    flyAPI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Return fake deployment response
        json.NewEncoder(w).Encode(map[string]string{"status": "success"})
    }))
    defer flyAPI.Close()
    os.Setenv("FLY_API_BASE_URL", flyAPI.URL)

    // Open GUI
    browser := pw.Chromium.MustLaunch()
    page := browser.MustNewPage()
    page.MustGoto(env.ServerURL)

    // Click "Deploy" button (TODO: add to GUI)
    page.MustLocator("button:has-text('Deploy')").MustClick()

    // Assert deployment started
    page.MustWaitForSelector("text=deployment")
    page.MustWaitForSelector("text=running")
}
```

### Scenario 3: Browser Auth Flow

```go
func TestFlyBrowserAuth(t *testing.T) {
    env, cleanup := setupTestEnv(t)
    defer cleanup()

    // Open GUI
    browser := pw.Chromium.MustLaunch()
    page := browser.MustNewPage()
    page.MustGoto(env.ServerURL)

    // Click "Authenticate Fly"
    page.MustLocator("button:has-text('Authenticate')").MustClick()

    // Wait for auth URL prompt
    authURL := page.MustLocator("[data-prompt-type='browser_auth']").MustGetAttribute("data-url")

    // Open auth URL in new page
    authPage := browser.MustNewPage()
    authPage.MustGoto(authURL)

    // Fill Fly login form (mock server)
    authPage.MustFill("input[name='email']", "test@example.com")
    authPage.MustFill("input[name='password']", "password")
    authPage.MustClick("button[type='submit']")

    // Wait for redirect back to app
    authPage.MustWaitForURL("**/auth/callback*")

    // GUI should now show authenticated
    page.MustWaitForSelector("text=authenticated")
}
```

## Summary

**What We're Building**:
1. **Storage**: Already good (secrets backend)
2. **GUI Reload**: Add endpoint to refresh from disk
3. **Config Display**: Show paths in CLI and GUI
4. **Playwright Tests**: Structured, isolated, maintainable
5. **Integration**: Tests can modify state, GUI reflects it

**Key Constraints**:
- ✅ All test code in `pkg/testing/playwright/`
- ✅ Use real storage backend (with `t.TempDir()`)
- ✅ Mock external APIs only
- ✅ Fresh server per test
- ✅ Clear test scenarios

**Next Step**: Implement Phase 1 (GUI reload) and verify it works before adding Playwright tests.
