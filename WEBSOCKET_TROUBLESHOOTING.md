# WebSocket Connection Error - Troubleshooting Guide

## Issue Analysis

The websocket connection error you're experiencing is likely due to the monitoring server not running on port 8081. Here's the analysis and solution:

## Root Cause

The queue monitoring server should be running automatically when the Wails application starts, but it appears to be failing silently or the application isn't running.

## Quick Diagnostics

### 1. Check if Application is Running
```bash
# Check if any process is listening on port 8081
netstat -tulpn | grep :8081

# Or check if the Wails app is running
ps aux | grep photosquirrel
```

### 2. Check Configuration
The queue system should be enabled by default with these settings:
- **Queue Enabled**: `true` (can be overridden with `QUEUE_ENABLED=false`)
- **Monitoring Port**: `8081` (can be overridden with `QUEUE_MONITORING_PORT=8082`)
- **Monitoring Enabled**: `true` (can be overridden with `QUEUE_MONITORING_ENABLED=false`)

## Solutions

### Solution 1: Restart the Application

1. **Stop the application** if it's running
2. **Start the application** either via:
   ```bash
   # Development mode
   wails dev

   # Or run the built binary
   ./build/bin/photosquirrel
   ```

3. **Check logs** for any startup errors related to the queue system

### Solution 2: Check Environment Variables

Create a `.env` file or set environment variables to ensure the queue system is enabled:

```bash
# Enable queue system explicitly
export QUEUE_ENABLED=true
export QUEUE_MONITORING_ENABLED=true
export QUEUE_MONITORING_PORT=8081

# Then restart the application
wails dev
```

### Solution 3: Manual Port Configuration

If port 8081 is in use, change the monitoring port:

```bash
export QUEUE_MONITORING_PORT=8082
```

Then update the frontend WebSocket URL in `frontend/src/lib/websocket.ts`:

```typescript
// Change this line:
constructor(baseUrl: string = 'ws://localhost:8081') {
// To:
constructor(baseUrl: string = 'ws://localhost:8082') {
```

### Solution 4: Debug Mode

To get more detailed information about what's happening during startup:

1. **Enable debug logging** by setting:
   ```bash
   export LOG_LEVEL=debug
   ```

2. **Check the console output** when starting the application for messages like:
   - "Queue system disabled" (indicates QUEUE_ENABLED=false)
   - "Queue manager initialized successfully"
   - "Queue monitoring server started on port 8081"
   - Any error messages related to bbolt store or queue initialization

## Expected Startup Messages

When working correctly, you should see these messages in the console:

```
ImageHoarder Wails app started
Queue manager initialized successfully
Queue monitoring server started on port 8081
```

## Verification Steps

### 1. Test WebSocket Connection
Once the server is running, you can test the WebSocket connection:

```bash
# Using websocat (if installed)
websocat ws://localhost:8081/api/ws

# Or using curl to test the HTTP API
curl http://localhost:8081/api/queues
```

### 2. Frontend Connection
Open the browser developer tools and check the Network/WebSocket tab to see:
- Connection attempts to `ws://localhost:8081/api/ws`
- Any error messages in the console

### 3. Expected WebSocket Messages
When connected, you should see messages like:
```json
{
  "type": "welcome",
  "timestamp": 1695735421,
  "data": {
    "message": "Connected to queue monitoring",
    "version": "1.0"
  }
}
```

## Common Issues

### Issue 1: Permission Errors
If you see permission errors for the queue database:
```bash
# Ensure the data directory is writable
chmod 755 data/
chmod 644 data/queues.db
```

### Issue 2: Port Already in Use
If port 8081 is in use:
```bash
# Find what's using the port
lsof -i :8081

# Kill the process or use a different port
export QUEUE_MONITORING_PORT=8082
```

### Issue 3: Database Lock Errors
If you see "database is locked" errors:
```bash
# Stop all instances of the application
pkill photosquirrel

# Remove lock files
rm -f data/*.db-shm data/*.db-wal

# Restart the application
wails dev
```

## Advanced Debugging

### Enable Verbose Logging
Create a custom config file or modify the startup to enable more detailed logging:

```go
// Add this to your main.go or app startup
log.SetLevel(log.DebugLevel)
```

### Check Database State
You can inspect the queue database:

```bash
# If you have sqlite3 installed
sqlite3 data/queues.db ".tables"
sqlite3 data/queues.db "SELECT name FROM sqlite_master WHERE type='table';"
```

## Temporary Workaround

If the websocket connection continues to fail, you can temporarily disable real-time updates by modifying the frontend:

In `frontend/src/components/QueueDashboard.svelte`, comment out the WebSocket initialization:

```typescript
// Temporarily disable WebSocket
// const ws = getQueueWebSocket();
// ws.connect();
```

This will allow the UI to function without real-time updates while you troubleshoot the server connection.

## Recovery Steps

1. **Stop the application completely**
2. **Check for any remaining processes**: `ps aux | grep photosquirrel`
3. **Clear any lock files**: `rm -f data/*.db-shm data/*.db-wal`
4. **Restart with explicit configuration**:
   ```bash
   QUEUE_ENABLED=true QUEUE_MONITORING_ENABLED=true wails dev
   ```
5. **Monitor the console output** for startup messages
6. **Test the connection** once you see "Queue monitoring server started"

## Prevention

To prevent this issue in the future:

1. **Always check console output** when starting the application
2. **Monitor the data directory** for database lock files
3. **Use environment variables** to explicitly enable features
4. **Implement health checks** in your monitoring setup

If the issue persists, please share:
1. Console output from application startup
2. Results of `netstat -tulpn | grep :8081`
3. Any error messages from browser developer tools
4. Contents of the data directory: `ls -la data/`