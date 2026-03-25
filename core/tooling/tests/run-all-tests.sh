#!/bin/bash
# Comprehensive test runner for tooling tests
#
# This script runs all levels of testing:
# 1. Go unit tests
# 2. Go integration tests with Playwright
# 3. Playwright end-to-end tests (if URLs provided)

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"

echo "🧪 Tooling Test Suite"
echo "===================="
echo ""

# Step 1: Generate browser-actions.json
echo "📝 Step 1: Generating browser-actions.json..."
"$SCRIPT_DIR/generate-browser-actions.sh"
echo ""

# Step 2: Run Go tests
echo "🔬 Step 2: Running Go tests..."
cd "$PROJECT_ROOT"

echo ""
echo "  → Unit tests..."
go test -v ./tooling/pkg/cloudflare ./tooling/pkg/configinit ./tooling/pkg/orchestrator ./tooling/pkg/release

echo ""
echo "  → Integration tests (with Playwright)..."
go test -v ./tooling/pkg/fly -run TestFlyAuthCodeGeneratesValidURL
go test -v ./tooling -run TestFlyAuthFlow

echo ""

# Step 3: Playwright tests
echo "🎭 Step 3: Running Playwright tests..."
cd "$SCRIPT_DIR"

# Check for optional environment variables
if [ -n "$FLY_AUTH_TEST_URL" ]; then
    echo "  ✅ FLY_AUTH_TEST_URL is set - will test Fly auth page"
fi

if [ -n "$FLY_APP_URL" ]; then
    echo "  ✅ FLY_APP_URL is set - will test Fly deployment"
fi

if [ -n "$CLOUDFLARE_WORKER_URL" ]; then
    echo "  ✅ CLOUDFLARE_WORKER_URL is set - will test Cloudflare Worker"
fi

if [ -n "$CLOUDFLARE_EMAIL" ] && [ -n "$CLOUDFLARE_PASSWORD" ]; then
    echo "  ✅ Cloudflare credentials set - will test auth flows"
fi

echo ""
echo "  Running Playwright test suite..."
bun x playwright test

echo ""
echo "✅ All tests complete!"
echo ""
echo "📊 Test Summary"
echo "==============="
echo "✅ Go unit tests: PASS"
echo "✅ Go integration tests: PASS"
echo "✅ Playwright tests: PASS (see output above)"
echo ""
echo "🎉 Success! All tooling tests passed."
