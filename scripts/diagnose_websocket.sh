#!/bin/bash

# WebSocket Diagnostic Script for Photo Squirrel
# This script helps diagnose WebSocket connection issues

echo "=== Photo Squirrel WebSocket Diagnostics ==="
echo ""

# Check if the application is running
echo "1. Checking if application processes are running..."
PROCESSES=$(ps aux | grep -E "(photosquirrel|wails)" | grep -v grep)
if [ -z "$PROCESSES" ]; then
    echo "❌ No Photo Squirrel processes found running"
    echo "   You need to start the application first:"
    echo "   - Development: wails dev"
    echo "   - Production: ./build/bin/photosquirrel"
else
    echo "✅ Photo Squirrel processes found:"
    echo "$PROCESSES"
fi
echo ""

# Check port 8081
echo "2. Checking port 8081 availability..."
PORT_CHECK=$(netstat -tulpn 2>/dev/null | grep :8081)
if [ -z "$PORT_CHECK" ]; then
    echo "❌ Port 8081 is not in use"
    echo "   The monitoring server is not running"
else
    echo "✅ Port 8081 is in use:"
    echo "$PORT_CHECK"
fi
echo ""

# Check alternative ports
echo "3. Checking alternative ports (8080, 8082, 3000)..."
for port in 8080 8082 3000; do
    ALT_PORT_CHECK=$(netstat -tulpn 2>/dev/null | grep ":$port")
    if [ ! -z "$ALT_PORT_CHECK" ]; then
        echo "ℹ️  Port $port is in use: $ALT_PORT_CHECK"
    fi
done
echo ""

# Check data directory
echo "4. Checking data directory and queue database..."
if [ -d "data" ]; then
    echo "✅ Data directory exists"
    ls -la data/

    if [ -f "data/queues.db" ]; then
        echo "✅ Queue database exists"
        QUEUE_DB_SIZE=$(stat -c%s "data/queues.db" 2>/dev/null || echo "unknown")
        echo "   Queue database size: $QUEUE_DB_SIZE bytes"

        # Check for lock files
        if [ -f "data/queues.db-shm" ] || [ -f "data/queues.db-wal" ]; then
            echo "⚠️  Database lock files present:"
            ls -la data/*.db-shm data/*.db-wal 2>/dev/null
            echo "   This might indicate the database is still in use or wasn't properly closed"
        fi
    else
        echo "❌ Queue database (data/queues.db) not found"
    fi
else
    echo "❌ Data directory does not exist"
    echo "   Create it with: mkdir -p data"
fi
echo ""

# Check environment variables
echo "5. Checking relevant environment variables..."
ENV_VARS=("QUEUE_ENABLED" "QUEUE_MONITORING_ENABLED" "QUEUE_MONITORING_PORT" "DATABASE_TYPE")
for var in "${ENV_VARS[@]}"; do
    value=$(printenv "$var")
    if [ ! -z "$value" ]; then
        echo "   $var = $value"
    else
        echo "   $var = (not set, using default)"
    fi
done
echo ""

# Test HTTP endpoint
echo "6. Testing HTTP API endpoint..."
if command -v curl >/dev/null 2>&1; then
    HTTP_TEST=$(curl -s -o /dev/null -w "%{http_code}" "http://localhost:8081/api/queues" 2>/dev/null)
    if [ "$HTTP_TEST" = "200" ]; then
        echo "✅ HTTP API is responding (status: $HTTP_TEST)"
    else
        echo "❌ HTTP API test failed (status: $HTTP_TEST)"
        echo "   The monitoring server is likely not running"
    fi
else
    echo "⚠️  curl not available, skipping HTTP test"
fi
echo ""

# Test WebSocket endpoint
echo "7. Testing WebSocket endpoint..."
if command -v nc >/dev/null 2>&1; then
    # Try to connect to the WebSocket port
    timeout 2 nc -z localhost 8081 2>/dev/null
    if [ $? -eq 0 ]; then
        echo "✅ Port 8081 is accepting connections"
    else
        echo "❌ Cannot connect to port 8081"
    fi
else
    echo "⚠️  netcat not available, skipping WebSocket connectivity test"
fi
echo ""

# Recommendations
echo "8. Recommendations:"
echo ""

if [ -z "$PROCESSES" ]; then
    echo "🔧 REQUIRED: Start the Photo Squirrel application"
    echo "   Development: wails dev"
    echo "   Production: ./build/bin/photosquirrel"
    echo ""
fi

if [ -z "$PORT_CHECK" ]; then
    echo "🔧 The monitoring server is not running. Possible causes:"
    echo "   - Application not started"
    echo "   - QUEUE_ENABLED=false in environment"
    echo "   - QUEUE_MONITORING_ENABLED=false in environment"
    echo "   - Port 8081 is blocked or in use by another service"
    echo "   - Application startup error (check console output)"
    echo ""
    echo "   Try starting with explicit configuration:"
    echo "   QUEUE_ENABLED=true QUEUE_MONITORING_ENABLED=true wails dev"
    echo ""
fi

if [ -f "data/queues.db-shm" ] || [ -f "data/queues.db-wal" ]; then
    echo "🔧 Database lock files present. Try:"
    echo "   1. Stop all Photo Squirrel processes"
    echo "   2. Remove lock files: rm -f data/*.db-shm data/*.db-wal"
    echo "   3. Restart the application"
    echo ""
fi

echo "9. Next Steps:"
echo ""
echo "   If the monitoring server still won't start:"
echo "   1. Check the application console output for error messages"
echo "   2. Try a different port: QUEUE_MONITORING_PORT=8082"
echo "   3. Enable debug logging: LOG_LEVEL=debug"
echo "   4. Check the troubleshooting guide: WEBSOCKET_TROUBLESHOOTING.md"
echo ""

echo "=== Diagnostics Complete ==="