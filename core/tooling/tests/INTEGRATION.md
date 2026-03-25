# Playwright + Tooling Integration Guide

## The Complete Picture

### Two Separate Flows

#### 1. END USER FLOW (Production - No Changes)
```
User runs: go run . fly auth

Go Code (pkg/fly/auth.go):
├─ Calls flyapi.StartCLISessionWebAuth()
├─ Gets session.URL
├─ Calls open.Run(session.URL)  ← Opens user's browser
└─ User manually logs in → Token saved
```

**This stays exactly as-is.** End users continue to use manual browser auth.

#### 2. CLAUDE TESTING FLOW (New - For Validation)
```
Claude runs: go test -run TestFlyAuthURLGeneration ./tooling/pkg/fly

Test Code (pkg/fly/auth_test.go):
├─ Calls flyapi.StartCLISessionWebAuth()  ← SAME as production
├─ Gets session.URL
├─ Calls playwright.Run() with that URL  ← Playwright instead of browser
└─ Playwright verifies URL works → Claude knows auth is functional
```

**This is NEW.** Claude can now validate the auth code without manual intervention.

---

## Why This Matters for Claude (HIL Testing)

### Problem Before
- Claude writes/modifies auth code
- Can't test if it actually works
- Must ask user: "Can you run `go run . fly auth` and tell me if it works?"
- Slow feedback loop

### Solution Now
- Claude writes/modifies auth code
- Runs: `go test -run TestFlyAuthURLGeneration ./tooling/pkg/fly`
- Playwright validates the URL the code generates
- Claude knows immediately if it works
- **Hardware-in-the-loop (HIL)** - testing with real browsers, real URLs

### What Claude Can Now Do

**1. Validate Auth Code Works**
```bash
# Claude runs this after modifying auth code
go test -run TestFlyAuthURLGeneration ./tooling/pkg/fly
```
Output:
```
Generated Fly auth URL: https://fly.io/app/auth/cli/abc123
Validating auth URL with Playwright...
✅ Fly auth URL validated successfully
   Duration: 2.5s
```

**2. Detect Token Expiration**
```bash
# Claude runs this to check if tokens are still valid
go test -run TestTokenValidation ./tooling/pkg/fly
```
Output (if expired):
```
Token validation failed: unauthorized
```

Claude can then automatically re-authenticate without asking the user.

**3. Test Full Auth Flow (Optional)**
```bash
# With credentials in environment
FLY_EMAIL=user@example.com FLY_PASSWORD=secret \
  go test -run TestFlyAuthFlowIntegration ./tooling/pkg/fly
```

This actually logs in and gets a token - full automation.

---

## File Structure

```
tooling/
├── pkg/
│   ├── fly/
│   │   ├── auth.go              # Production auth code (unchanged)
│   │   └── auth_test.go         # NEW - Playwright validation tests
│   │
│   ├── cloudflare/
│   │   ├── auth.go              # Production auth code
│   │   └── auth_test.go         # TODO - Same pattern as Fly
│   │
│   └── auth/
│       ├── browser_automation.go    # Helpers for full automation
│       └── playwright_test.go       # Integration examples
│
└── tests/                       # Playwright test directory
    ├── tests/
    │   ├── tooling-auth-flow.spec.ts     # URL validation tests
    │   ├── automated-auth.spec.ts         # Full auth automation
    │   ├── fly-deployment.spec.ts         # Deployment verification
    │   └── cloudflare-worker.spec.ts      # Worker verification
    │
    └── README.md
```

---

## Usage Examples

### For Claude: Validate Auth Code

```bash
# After modifying Fly auth code
cd /Users/apple/workspace/go/src/github.com/joeblew999/infra/core
go test -v -run TestFlyAuthURLGeneration ./tooling/pkg/fly

# Check token is still valid
go test -v -run TestTokenValidation ./tooling/pkg/fly

# Validate Cloudflare auth page (TODO)
go test -v -run TestCloudflareAuthPage ./tooling/pkg/cloudflare
```

### For End Users: Normal Auth Flow

```bash
# Users continue to use this - nothing changes
go run . fly auth
go run . cloudflare auth
```

### For CI/CD: Automated Testing

```yaml
# GitHub Actions
- name: Validate Auth Flows
  run: |
    go test -v ./tooling/pkg/fly -run TestFlyAuthURLGeneration
    go test -v ./tooling/pkg/cloudflare -run TestCloudflareAuthPage
```

---

## The Integration Points

### In `pkg/fly/auth.go` (Line 99)
```go
// Production code - opens browser for end users
if !noBrowser {
    _ = open.Run(session.URL)
}
```

### In `pkg/fly/auth_test.go` (NEW)
```go
// Test code - validates with Playwright
session, err := flyapi.StartCLISessionWebAuth("test-host", false)
// ... get session.URL

// Use Playwright to validate it works
cfg := playwright.DefaultConfig()
cfg.BaseURL = session.URL
result, err := playwright.Run(ctx, cfg)
```

**Key Point**: Test uses THE SAME API call (`StartCLISessionWebAuth`) as production, so we're testing the REAL code path.

---

## Benefits

### For Claude
✅ Can validate auth code works without user intervention
✅ Can detect when tokens expire
✅ Can test deployment verification
✅ HIL testing with real browsers
✅ Fast feedback loop (seconds, not minutes)

### For End Users
✅ No changes to their workflow
✅ More reliable auth (Claude catches bugs)
✅ Faster issue resolution (Claude can test fixes)

### For CI/CD
✅ Automated auth flow validation
✅ Deployment verification tests
✅ Catch regressions before deployment

---

## Next Steps

1. **Currently Working**: Fly auth validation
2. **TODO**: Cloudflare auth validation (same pattern)
3. **TODO**: Full automation (extract tokens from Playwright tests)
4. **TODO**: Integrate with deployment workflows

This integration is now ready for Claude to use for autonomous testing!
