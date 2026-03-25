# Tooling Testing Roadmap

This document tracks the **complete vision** for autonomous tooling testing and deployment.

## ✅ Completed (Phase 1)

### Foundation
- [x] Playwright framework extracted from datastarui
- [x] Production features (retries, artifacts, reporters)
- [x] CLI integration (`go run . playwright init/run`)
- [x] Generator for test scaffolding

### Test Isolation
- [x] `TestIsolation` helper for clean state
- [x] Automatic backup/restore of settings
- [x] Preservation of irreplaceable secrets
- [x] Timestamped backups

### Fly Auth Testing
- [x] `FlyAuthBrowserActions()` - Single source of truth
- [x] `go run . browser-actions` - Export for Playwright
- [x] Level 1: URL validation tests
- [x] Level 2: Page load verification
- [x] DRY pattern: Go → Playwright selector sharing

### Documentation
- [x] `TESTING_STRATEGY.md` - Multi-layer approach
- [x] `INTEGRATION.md` - How pieces fit together

## 🚧 In Progress (Phase 2)

### Cloudflare Integration
- [ ] Create `CloudflareBrowserActions()` like Fly
- [ ] Handle manual token creation flow
- [ ] Test Cloudflare API token validation
- [ ] Complete HIL auth for Cloudflare

### Complete HIL Tests
- [ ] `TestFlyAuthCompleteFlow` - Full auth with credentials
- [ ] Handle login page detection
- [ ] Click authorize automatically
- [ ] Return real token to Go code
- [ ] Verify token works with Fly API

## 📋 Phase 3: Token Management

### Token Expiration Detection
- [ ] `TestTokenExpirationDetection` - Detect 401/403
- [ ] Auto-trigger HIL auth on expiration
- [ ] Store new tokens automatically
- [ ] Retry failed operations with fresh tokens

### Token Rotation
- [ ] Periodic token refresh tests
- [ ] Multiple token storage (primary/backup)
- [ ] Token health checks
- [ ] Alert on token issues

## 🚀 Phase 4: Deployment Verification

### Individual Service Tests
- [ ] Test Fly deployment succeeds
- [ ] Test Cloudflare DNS configuration
- [ ] Test Cloudflare Worker deployment
- [ ] Test R2 bucket access

### End-to-End Flow
- [ ] ko build → Fly deploy → Cloudflare DNS
- [ ] Verify app accessible via custom domain
- [ ] Check SSL certificate issuance
- [ ] Monitor DNS propagation
- [ ] Test health endpoints

## 🔍 Phase 5: Monitoring & Recovery

### Health Checks
- [ ] Deployed app responds to requests
- [ ] SSL certificates valid
- [ ] DNS resolves correctly
- [ ] API endpoints functional

### Autonomous Recovery
- [ ] Detect deployment failures
- [ ] Auto-rollback on errors
- [ ] Re-auth on token expiration
- [ ] Cleanup orphaned resources

## 🧹 Phase 6: Cleanup & Maintenance

### Resource Management
- [ ] Delete test deployments
- [ ] Clean up orphaned apps
- [ ] Remove unused DNS records
- [ ] Archive old tokens

### Cost Control
- [ ] Monitor Fly resource usage
- [ ] Track Cloudflare API calls
- [ ] Alert on cost thresholds

## 🤖 Phase 7: Full Autonomy

### Claude Self-Service
- [ ] Claude can deploy without user
- [ ] Claude can refresh tokens
- [ ] Claude can verify deployments
- [ ] Claude can troubleshoot failures

### Scenarios
- [ ] **Fresh environment**: Bootstrap from zero
- [ ] **Token expired**: Auto-refresh and retry
- [ ] **Deployment failed**: Diagnose and fix
- [ ] **DNS issues**: Verify and repair

## 📊 Phase 8: CI/CD Integration

### GitHub Actions
- [ ] Run tests on PR
- [ ] Deploy staging on merge to main
- [ ] Deploy production on release
- [ ] Smoke tests after deployment

### Quality Gates
- [ ] All tests pass before deploy
- [ ] Token validation required
- [ ] Health checks mandatory
- [ ] Rollback on failure

## 🔧 Technical Debt

### Current Issues
- [ ] Playwright called multiple times in tests (inefficient)
- [ ] No caching of browser actions
- [ ] Hardcoded timeouts (should be configurable)
- [ ] No structured logging

### Future Improvements
- [ ] Parallel test execution
- [ ] Test result caching
- [ ] Better error messages
- [ ] Performance metrics

## 🎯 Critical Path (What We Need NOW)

**For Claude to be fully autonomous:**

1. **Cloudflare Auth** (HIGH PRIORITY)
   - Create `CloudflareBrowserActions()`
   - Build HIL test for token creation
   - Handle manual token flow

2. **Token Expiration** (HIGH PRIORITY)
   - Detect when tokens expire
   - Auto-trigger HIL auth
   - Retry operations

3. **Deployment Verification** (MEDIUM PRIORITY)
   - Test Fly app works after deploy
   - Test Cloudflare DNS propagates
   - Verify end-to-end accessibility

4. **Autonomous Recovery** (MEDIUM PRIORITY)
   - Detect failures automatically
   - Re-auth without user intervention
   - Cleanup on errors

## 📝 Notes

### Why This Matters

**Before**: Claude needs user for:
- Entering tokens
- Verifying deployments work
- Troubleshooting auth failures
- Manual cleanup

**After**: Claude can:
- ✅ Get tokens autonomously
- ✅ Verify deployments work
- ✅ Recover from failures
- ✅ Run 24/7 unattended

### Design Principles

1. **DRY**: Single source of truth (Go exports, Playwright imports)
2. **HIL**: Real browsers, real APIs, real deployments
3. **Isolation**: Tests don't pollute each other
4. **Recovery**: Auto-fix common problems
5. **Visibility**: Clear logging and reporting

### Success Metrics

- [ ] Claude can deploy from fresh checkout
- [ ] Claude can recover from expired tokens
- [ ] Claude can verify deployments work
- [ ] Claude can run unattended for 1 week
- [ ] Zero manual intervention required

## 🚦 Current Status

**Phase 1**: ✅ COMPLETE
**Phase 2**: 🚧 50% (Fly auth done, Cloudflare pending)
**Phase 3**: ⏸️ NOT STARTED
**Phase 4**: ⏸️ NOT STARTED
**Phase 5**: ⏸️ NOT STARTED
**Phase 6**: ⏸️ NOT STARTED
**Phase 7**: ⏸️ NOT STARTED
**Phase 8**: ⏸️ NOT STARTED

**Next Up**: Complete Phase 2 (Cloudflare browser actions + HIL test)
