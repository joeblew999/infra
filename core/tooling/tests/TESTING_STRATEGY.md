# Testing Strategy: Multi-Layer Integration Testing

This document explains our comprehensive testing approach that enables **autonomous operation** by Claude and **reliable deployment** for users.

## Architecture Overview

```
┌──────────────────────────────────────────────────────┐
│  CLI Layer (For Humans)                              │
│  go run . tooling fly auth                           │
│  ├─ Interactive prompts                              │
│  ├─ Opens browser with open.Run(url)                 │
│  └─ Waits for human to click "Authorize"             │
└──────────────────────────────────────────────────────┘
                        │
                        │ Calls
                        ▼
┌──────────────────────────────────────────────────────┐
│  Library Layer (For Testing & Automation)            │
│  fly.InteractiveFlyAuth() - Core Implementation      │
│  ├─ Can run with or without browser                  │
│  ├─ Generates auth URLs                              │
│  ├─ Polls for token completion                       │
│  └─ Returns tokens                                   │
└──────────────────────────────────────────────────────┘
                        │
                        │ Used by
                        ▼
┌──────────────────────────────────────────────────────┐
│  Test Layer (Three Levels)                           │
│  1. URL Validation (Quick)                           │
│  2. Page Load Verification (Medium)                  │
│  3. Complete HIL Auth (Full)                         │
└──────────────────────────────────────────────────────┘
```

## Key Principle: Test the Library, Not the CLI

**WHY?**
- CLI is a thin wrapper for human interaction
- Library contains the actual business logic
- Tests can call library functions directly
- No need to spawn CLI processes

**Example:**
```go
// ❌ DON'T: Test through CLI
cmd := exec.Command("go", "run", ".", "tooling", "fly", "auth")
cmd.Run() // Hard to control, hard to assert

// ✅ DO: Test library directly
token, err := fly.InteractiveFlyAuth(ctx, profile, noBrowser, timeout, in, out, prompter)
// Full control, easy assertions
```

## Three Testing Levels

### Level 1: URL Validation (Fast)

**Purpose**: Verify auth code generates valid URLs

**Location**: `tooling/pkg/fly/auth_test.go::TestFlyAuthCodeGeneratesValidURL`

**What it tests**:
- Go code generates Fly auth URL
- URL format is correct
- Playwright verifies page loads (no 4xx/5xx)

**Duration**: ~3-4 seconds

**When to use**:
- Quick validation during development
- CI/CD pipelines
- Smoke testing

**Example**:
```bash
go test -v -run TestFlyAuthCodeGeneratesValidURL ./tooling/pkg/fly
```

### Level 2: Page Load Verification (Medium)

**Purpose**: Verify auth pages are accessible and functional

**Location**: `tooling/playwright_test.go::TestFlyAuthFlow`

**What it tests**:
- Complete page rendering
- No JavaScript errors
- Auth form present
- Network requests succeed

**Duration**: ~3-5 seconds

**When to use**:
- Integration testing
- Deployment verification
- External system health checks

**Example**:
```bash
go test -v -run TestFlyAuthFlow ./tooling
```

### Level 3: Complete HIL Auth (Full)

**Purpose**: Autonomously complete entire auth flow

**Location**: `tooling/pkg/fly/auth_hil_test.go::TestFlyAuthCompleteFlow`

**What it tests**:
- Go code starts auth
- Playwright acts as human
- Clicks "Authorize" button
- Completes OAuth flow
- Returns **REAL working token**

**Duration**: ~2-3 minutes

**When to use**:
- Token acquisition for deployments
- Token expiration recovery
- End-to-end validation

**Example**:
```bash
FLY_EMAIL=you@example.com FLY_PASSWORD=yourpass \
  go test -v -run TestFlyAuthCompleteFlow ./tooling/pkg/fly
```

## Test Isolation Pattern

Every test uses **test isolation** to ensure repeatability:

```go
isolation, err := testisolation.NewTestIsolation(t, dataDir)
isolation.Setup()    // Delete ephemeral data
defer isolation.Teardown()  // Restore original state
```

**What gets deleted** (backed up first):
- `.data/core/fly/settings.json` - Ephemeral config
- `.data/core/cloudflare/settings.json` - Ephemeral config
- `.data/core/cloudflare/*.backup` - Ephemeral tokens

**What gets preserved**:
- `.data/core/secrets/fly/access_token` - **YOUR REAL TOKEN** (irreplaceable!)
- `.data/core/secrets/cloudflare/api_token` - **YOUR REAL TOKEN** (irreplaceable!)
- Email/password secrets

**WHY?**
- Tests run from known clean state
- Detects when auth flows break
- Simulates token expiration scenarios
- Never loses user credentials

## Autonomous Operation Strategy

This testing architecture enables Claude to **operate autonomously**:

### Scenario 1: Token Expired

```
1. Claude tries deployment
2. Deployment fails: "Invalid token"
3. Claude runs: go test -run TestFlyAuthCompleteFlow
4. Test completes auth via Playwright
5. New token stored
6. Deployment retried → SUCCESS
```

### Scenario 2: Fresh Environment

```
1. Claude starts on new machine
2. No tokens exist
3. Test isolation ensures clean state
4. HIL tests acquire all needed tokens
5. Claude fully autonomous
```

### Scenario 3: Settings Corrupted

```
1. Settings file damaged
2. Test isolation deletes it
3. Tests run from scratch
4. Settings regenerated
5. System recovers
```

## Hardware-in-the-Loop (HIL) Details

**What is HIL?**
Hardware-in-the-Loop means using **real browsers**, **real APIs**, **real auth flows** - not mocks.

**Why HIL?**
- Mocks can drift from reality
- Auth providers change flows
- Real testing catches real problems

**How it works**:

```
┌──────────────┐         ┌──────────────┐
│   Go Test    │         │  Playwright  │
│              │         │              │
│ 1. Start    │────────▶│ 2. Open      │
│    Auth     │         │    Browser   │
│             │         │              │
│             │◀────────│ 3. Click     │
│             │         │    Authorize │
│             │         │              │
│ 4. Poll for │         │              │
│    Token    │         │              │
│             │         │              │
│ 5. Receive  │◀────────│ 6. Complete  │
│    Token    │         │              │
└──────────────┘         └──────────────┘
```

## Test File Organization

```
tooling/
├── playwright_test.go           # High-level integration tests
├── tests/
│   ├── tests/
│   │   ├── tooling-auth-flow.spec.ts      # Level 1: URL validation
│   │   ├── fly-auth-complete.spec.ts      # Level 3: Complete auth
│   │   ├── fly-deployment.spec.ts         # Deployment verification
│   │   └── cloudflare-worker.spec.ts      # Worker verification
│   └── playwright.config.ts
└── pkg/
    ├── fly/
    │   ├── auth_test.go          # Level 1: URL validation (detailed)
    │   └── auth_hil_test.go      # Level 3: Complete HIL auth
    ├── cloudflare/
    │   └── auth_test.go          # Cloudflare auth tests
    └── testing/
        └── isolation.go          # Test isolation helper
```

## Running Tests

### Quick Validation (CI/CD)
```bash
# Level 1 only - fast feedback
go test -short ./tooling/...
```

### Full Integration (Pre-Deploy)
```bash
# Level 1 + Level 2
go test -v ./tooling/...
```

### Complete HIL (Token Acquisition)
```bash
# Level 1 + Level 2 + Level 3
# Requires credentials
export FLY_EMAIL=you@example.com
export FLY_PASSWORD=yourpassword
go test -v -run TestFlyAuthCompleteFlow ./tooling/pkg/fly
```

### Deployment Verification
```bash
# After deploying to Fly
export FLY_APP_URL=https://your-app.fly.dev
go test -v -run TestFlyDeployment ./tooling
```

## Security Considerations

### Credentials

**NEVER commit credentials to git!**

Use environment variables:
```bash
export FLY_EMAIL=...
export FLY_PASSWORD=...
export CLOUDFLARE_API_TOKEN=...
```

### Test Isolation Backups

Test isolation creates timestamped backups:
```
.data/.TEST_BACKUP_20251017_114513/
├── fly-settings.json
├── cloudflare-settings.json
└── cloudflare-*.backup
```

These are **automatically cleaned up** after tests complete.

If a test crashes, you can manually restore:
```bash
cp -r .data/.TEST_BACKUP_*/core/* .data/core/
```

## Troubleshooting

### Test Hangs

**Symptom**: Test runs for 2+ minutes, then times out

**Causes**:
1. Playwright browser not responding
2. Auth page changed structure
3. Network issues

**Fix**:
```bash
# Run with headed browser to see what's happening
HEADED=1 go test -v -run TestFlyAuthCompleteFlow ./tooling/pkg/fly
```

### Token Not Received

**Symptom**: "Timeout waiting for token"

**Causes**:
1. Playwright didn't click authorize
2. Auth flow changed
3. Credentials incorrect

**Fix**:
```bash
# Check Playwright output
# Verify credentials
# Check fly-auth-state.png screenshot
```

### Settings Not Restored

**Symptom**: Settings missing after test

**Causes**:
1. Test crashed before teardown
2. Backup failed

**Fix**:
```bash
# Check backup directory
ls -la .data/.TEST_BACKUP_*/

# Restore manually
cp -r .data/.TEST_BACKUP_20251017_114513/core/* .data/core/
```

## Future Enhancements

### TODO: Cloudflare Complete HIL
- [ ] Create Cloudflare HIL test
- [ ] Handle Cloudflare token creation UI
- [ ] Store tokens in `.data/core/secrets/cloudflare/`

### TODO: Token Expiration Detection
- [ ] Implement `TestTokenExpirationDetection`
- [ ] Auto-trigger HIL auth on expiration
- [ ] Retry failed deployments with fresh tokens

### TODO: Multi-Provider Orchestration
- [ ] Test Fly → Cloudflare deployment flow
- [ ] Verify DNS propagation
- [ ] Check SSL cert issuance

## Summary

This multi-layer testing strategy provides:

✅ **Fast feedback** (Level 1: 3 seconds)
✅ **Thorough validation** (Level 2: 5 seconds)
✅ **Autonomous operation** (Level 3: 2 minutes)
✅ **Repeatable tests** (test isolation)
✅ **Real-world confidence** (HIL with real browsers)
✅ **Zero credential loss** (secrets preserved)

Claude can now:
- Deploy without human intervention
- Recover from token expiration
- Validate deployments work
- Run in fresh environments
- Operate 24/7 autonomously
