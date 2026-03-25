#!/bin/bash
# Generate browser-actions.json for Playwright tests
#
# This script calls the Go CLI to export browser action definitions,
# ensuring the Playwright tests use the SAME selectors as the Go code.

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TOOLING_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"

cd "$TOOLING_DIR"

echo "🔄 Generating browser-actions.json from Go code..."

# Run the browser-actions command and save to tests directory
go run . browser-actions > "$SCRIPT_DIR/browser-actions.json"

if [ -f "$SCRIPT_DIR/browser-actions.json" ]; then
    echo "✅ Generated: $SCRIPT_DIR/browser-actions.json"

    # Show a preview
    echo ""
    echo "Preview:"
    head -20 "$SCRIPT_DIR/browser-actions.json"
    echo ""
    echo "✅ Browser actions exported successfully"
else
    echo "❌ Failed to generate browser-actions.json"
    exit 1
fi
