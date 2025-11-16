# WebSocket Connection Fix

## Issue Identified

After diagnosis, the issue is that while the HTTP server is running on port 8081, the WebSocket upgrade is failing. The server is responding but the WebSocket handshake is not completing successfully.

## Root Cause Analysis

1. **Server is running** ✅ - HTTP API works on port 8081
2. **WebSocket endpoint exists** ✅ - `/api/ws` route is configured
3. **WebSocket upgrade fails** ❌ - Returns 400 Bad Request

The most likely cause is an Origin header validation issue or a missing WebSocket handshake header.

## Solution

### Quick Fix 1: Add Origin Header

The frontend WebSocket client needs to include the correct Origin header. Modify the WebSocket client:

**File: `frontend/src/lib/websocket.ts`**

```typescript
// Change line 57 from:
this.ws = new WebSocket(this.url);

// To:
const wsOptions = {};
this.ws = new WebSocket(this.url);

// OR if the browser doesn't automatically set Origin, try:
// (Note: This is usually not needed as browsers set Origin automatically)
```

### Quick Fix 2: Debug the Upgrade Process

Add better error logging to see what's happening. Modify the WebSocket handler:

**File: `pkg/queue/server.go`**

Add more detailed logging in the `handleWebSocket` function:

```go
func (ms *MonitoringServer) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	// Add debug logging
	log.Printf("WebSocket upgrade attempt from %s", r.RemoteAddr)
	log.Printf("Origin header: %s", r.Header.Get("Origin"))
	log.Printf("Upgrade header: %s", r.Header.Get("Upgrade"))
	log.Printf("Connection header: %s", r.Header.Get("Connection"))

	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			origin := r.Header.Get("Origin")
			log.Printf("Checking origin: %s", origin)
			for _, allowedOrigin := range ms.config.AllowOrigins {
				if origin == allowedOrigin {
					log.Printf("Origin %s is allowed", origin)
					return true
				}
			}
			if origin == "" {
				log.Printf("No origin header, allowing connection")
				return true
			}
			log.Printf("Origin %s is not in allowed list: %v", origin, ms.config.AllowOrigins)
			return false
		},
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		http.Error(w, fmt.Sprintf("WebSocket upgrade failed: %v", err), http.StatusBadRequest)
		return
	}

	log.Printf("WebSocket connection established successfully")

	client := &WebSocketClient{
		conn: conn,
		send: make(chan []byte, 256),
	}

	ms.hub.RegisterClient(client)

	// Start goroutines for this client
	go client.WritePump(ms.hub)
	go client.ReadPump(ms.hub)
}
```

### Quick Fix 3: Relaxed Origin Checking

Temporarily allow all origins for testing:

**File: `pkg/queue/server.go`**

```go
upgrader := websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		// Temporarily allow all origins for debugging
		return true
	},
}
```

### Quick Fix 4: Frontend Origin Configuration

Ensure the frontend is connecting from an allowed origin. Check the current config:

**File: `pkg/queue/server.go`** (line 43)

The default allowed origins are:
- `http://localhost:5173` (Vite dev server)
- `http://localhost:3000`
- `http://localhost:8080`

If your frontend is running on a different port, add it:

```go
if config.AllowOrigins == nil {
	config.AllowOrigins = []string{
		"http://localhost:5173",
		"http://localhost:3000",
		"http://localhost:8080",
		"http://localhost:1420", // Add Wails dev server port
		"tauri://localhost",      // Add Tauri protocol if used
		"wails://wails",          // Add Wails protocol if used
	}
}
```

## Implementation Steps

### Step 1: Apply the Debug Logging Fix

1. **Edit the server code** to add debug logging (Fix 2 above)
2. **Restart the application**: `wails dev`
3. **Try connecting** and check the console output for detailed logs
4. **Look for** specific error messages about the WebSocket upgrade

### Step 2: Test with Relaxed Origin Checking

1. **Temporarily allow all origins** (Fix 3 above)
2. **Restart the application**
3. **Test the WebSocket connection**
4. **If it works**, the issue is origin validation

### Step 3: Fix Origin Configuration

1. **Identify the correct origin** from the frontend
2. **Add it to the allowed origins list** (Fix 4 above)
3. **Remove the temporary "allow all" fix**
4. **Test the final configuration**

## Testing the Fix

### Manual Test with JavaScript

Open the test file in your browser:
```bash
# Serve the test file (if you have Python)
cd scripts
python3 -m http.server 8080

# Then open: http://localhost:8080/test_websocket.html
```

### Test with Browser Dev Tools

1. **Open the Photo Squirrel frontend**
2. **Open browser developer tools** (F12)
3. **Go to Network tab**
4. **Filter by WS (WebSocket)**
5. **Look for connection attempts** and any error messages

### Expected Success Indicators

When working correctly, you should see:

1. **Console logs**:
   ```
   WebSocket upgrade attempt from 127.0.0.1:xxxxx
   Origin header: http://localhost:1420
   Checking origin: http://localhost:1420
   Origin http://localhost:1420 is allowed
   WebSocket connection established successfully
   WebSocket client connected. Total clients: 1
   ```

2. **Browser Network tab**: WebSocket connection shows as "101 Switching Protocols"

3. **Frontend logs**: "Queue WebSocket connected"

## Common Issues and Solutions

### Issue 1: CORS/Origin Problems
- **Symptom**: 400 Bad Request, origin not allowed
- **Solution**: Add the frontend origin to `AllowOrigins`

### Issue 2: Missing WebSocket Headers
- **Symptom**: 400 Bad Request, upgrade fails
- **Solution**: Browser should set these automatically, check for proxy/firewall issues

### Issue 3: Port Conflicts
- **Symptom**: Connection refused
- **Solution**: Change `QUEUE_MONITORING_PORT` to different port

### Issue 4: Firewall/Security Software
- **Symptom**: Connection timeout or blocked
- **Solution**: Allow localhost connections on port 8081

## Permanent Fix

Once you identify the root cause, implement the permanent fix:

1. **Add the correct origin** to the default allowed origins list
2. **Remove debug logging** (or leave minimal logging)
3. **Test thoroughly** with the actual frontend application
4. **Update documentation** with any new configuration requirements

## Verification Commands

```bash
# Check if the fix worked
curl -i -H "Origin: http://localhost:1420" \
     -H "Connection: Upgrade" \
     -H "Upgrade: websocket" \
     -H "Sec-WebSocket-Version: 13" \
     -H "Sec-WebSocket-Key: SGVsbG8sIHdvcmxkIQ==" \
     http://localhost:8081/api/ws

# Should return: HTTP/1.1 101 Switching Protocols
```

The key is identifying exactly what Origin header the frontend is sending and ensuring it's in the allowed list. The debug logging will show you this information clearly.