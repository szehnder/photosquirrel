#!/bin/bash

# Run database migration for scan timing table
echo "🔄 Running database migration for scan timing table..."

# Check if we're in the right directory
if [ ! -f "go.mod" ]; then
    echo "❌ Error: Please run this script from the project root directory"
    exit 1
fi

# Run the migration
echo "📦 Running migration: 20250101000004_add_scan_timing.sql"
go run ./cmd/goose-migrate/main.go migrate up

if [ $? -eq 0 ]; then
    echo "✅ Migration completed successfully!"
    echo ""
    echo "📊 New observability features added:"
    echo "   - Detailed timing metrics for each processing step"
    echo "   - Performance analytics dashboard"
    echo "   - Error tracking and success rates"
    echo "   - Historical performance comparison"
    echo ""
    echo "🎯 You can now view performance metrics at:"
    echo "   - Performance page: /performance"
    echo "   - Console output during scans"
else
    echo "❌ Migration failed!"
    exit 1
fi 