#!/bin/bash

# Reset testdata to known state for Photo Squirrel testing
# This script creates realistic duplicate detection scenarios

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

echo "🔄 Resetting Photo Squirrel testdata..."
echo "📁 Project root: $PROJECT_ROOT"

# Change to project root
cd "$PROJECT_ROOT"

# Run the Go script to generate test scenarios
echo "🚀 Generating test scenarios..."
go run scripts/reset-testdata.go

# Also clean up any existing application data to ensure clean state
echo "🧹 Cleaning up existing scan data..."

# Remove any existing SQLite databases in data directories
find data* -name "*.db" -type f -delete 2>/dev/null || true
find data* -name "*.db-*" -type f -delete 2>/dev/null || true

# Clean up any temp processing files
rm -rf /tmp/photosquirrel-* 2>/dev/null || true

# Remove any .duplicates folders from testdata directories
echo "🗑️  Removing .duplicates archive folders..."
find "$PROJECT_ROOT/testdata" -name ".duplicates" -type d -exec rm -rf {} + 2>/dev/null || true

echo "✅ Testdata reset complete!"
echo ""
echo "📊 You can now:"
echo "  • Run 'task find-downloads testdata/reset-scenarios' to scan test images"
echo "  • Use 'wails dev' to test the application with known duplicate scenarios"
echo "  • Reset again anytime with 'task reset-testdata'"
echo ""
echo "🎯 Test scenarios include exact dupes, resized versions, crops, quality"
echo "   variations, screenshots, and family photo scenarios for comprehensive testing."