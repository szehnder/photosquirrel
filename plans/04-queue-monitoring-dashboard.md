# Queue Monitoring Dashboard Implementation Plan

## Overview
Build a robust, real-time queue monitoring dashboard to replace the Redis/Asynqmon iframe with a native Svelte interface that interacts directly with our bbolt-based queue system.

## Phase 1: Backend API Endpoints (Week 1)

### 1.1 HTTP Server for Queue Monitoring
- Create `pkg/queue/server.go` with Gorilla Mux or Chi router
- WebSocket support for real-time updates
- CORS configuration for frontend access

### 1.2 REST API Endpoints
```go
GET /api/queues - List all queues with metrics
GET /api/queues/{name}/tasks - Get paginated tasks by status
GET /api/queues/{name}/task/{id} - Get specific task details
POST /api/queues/{name}/task/{id}/retry - Retry a failed task
POST /api/queues/{name}/task/{id}/cancel - Cancel a pending task
DELETE /api/queues/{name}/task/{id} - Delete a task
GET /api/metrics - Prometheus-compatible metrics
WS /api/ws - WebSocket for live updates
```

### 1.3 Task List Operations
- Implement pagination and filtering in `pkg/queue/operations.go`
- Add methods to list tasks by status with details
- Support sorting by priority, created time, updated time

### 1.4 Wire into Wails App
- Add queue server initialization in `pkg/app/app.go`
- Expose queue methods through Wails bindings
- Start HTTP server on configurable port (default 8081)

## Phase 2: Frontend Dashboard Components (Week 1-2)

### 2.1 Core Dashboard Layout
Create `frontend/src/components/QueueDashboard.svelte`:
- Split-pane layout (queue list | task details)
- Real-time metric cards at top
- Tab navigation for different task statuses

### 2.2 Queue Overview Component
Create `frontend/src/components/QueueOverview.svelte`:
- Live updating circular progress indicators
- Queue health status (healthy/degraded/stopped)
- Worker count and utilization
- Processing rate chart (tasks/minute)

### 2.3 Task List Component
Create `frontend/src/components/TaskList.svelte`:
- Virtual scrolling for large task lists
- Status badges with colors
- Bulk selection for operations
- Search and filter controls
- Sort by priority/time/retries

### 2.4 Task Details Panel
Create `frontend/src/components/TaskDetails.svelte`:
- JSON payload viewer with syntax highlighting
- Error stack trace display
- Retry history timeline
- Action buttons (retry/cancel/delete)

## Phase 3: Real-time Updates (Week 2)

### 3.1 WebSocket Integration
- Create `frontend/src/lib/websocket.ts` for connection management
- Auto-reconnect logic with exponential backoff
- Message queue for offline handling

### 3.2 Live Metrics Updates
- Server-sent events for queue metrics every 1s
- Animate metric card transitions
- Sparkline charts for recent activity

### 3.3 Task State Transitions
- Live task movement between status columns
- Toast notifications for important events
- Sound alerts for failures (optional)

## Phase 4: Interactive Features (Week 2-3)

### 4.1 Task Actions
- Single-click retry for failed tasks
- Bulk retry with confirmation dialog
- Cancel pending tasks
- Delete completed/failed tasks
- Export task list to CSV/JSON

### 4.2 Queue Controls
- Pause/resume queue processing
- Adjust worker count dynamically
- Clear all completed tasks
- Queue priority adjustment

### 4.3 Advanced Filtering
- Filter by task type
- Date range picker for time-based filtering
- Regex pattern matching for task IDs
- Save filter presets

## Phase 5: Visualization & Analytics (Week 3)

### 5.1 Performance Charts
- Processing rate over time (Chart.js or D3)
- Success/failure ratio pie chart
- Average task duration by type
- Queue depth history graph

### 5.2 Heat Map Calendar
- Show task volume by day/hour
- Identify peak processing times
- Failure rate patterns

### 5.3 Task Flow Diagram
- Sankey diagram showing task flow
- Visual representation of retry chains
- Task dependency visualization

## Phase 6: Polish & UX (Week 3-4)

### 6.1 Dark Mode Support
- Theme toggle in dashboard header
- Persist theme preference
- Smooth transitions

### 6.2 Responsive Design
- Mobile-friendly task list
- Collapsible sidebar on small screens
- Touch gestures for task actions

### 6.3 Keyboard Shortcuts
- `r` - retry selected task
- `d` - delete selected task
- `/` - focus search
- `1-4` - switch status tabs

### 6.4 Error Handling
- Graceful degradation when backend unavailable
- Retry failed API calls
- User-friendly error messages

## Technical Implementation Details

### Backend Structure
```
pkg/queue/
├── server.go         # HTTP server and routes
├── handlers.go       # Request handlers
├── websocket.go      # WebSocket hub
├── list_ops.go       # List and filter operations
└── monitoring.go     # Metrics collection
```

### Frontend Structure
```
frontend/src/
├── routes/
│   └── queue/
│       └── +page.svelte  # Main dashboard page
├── components/
│   ├── QueueDashboard.svelte
│   ├── QueueOverview.svelte
│   ├── TaskList.svelte
│   ├── TaskDetails.svelte
│   ├── TaskActions.svelte
│   └── QueueMetrics.svelte
└── lib/
    ├── queue-api.ts
    ├── websocket.ts
    └── queue-store.ts
```

### Key Dependencies
- Backend: Gorilla Mux/Chi, Gorilla WebSocket
- Frontend: Chart.js/D3, date-fns, lodash-es
- Shared: TypeScript types generated from Go structs

### Configuration
```yaml
queue:
  monitoring_enabled: true
  monitoring_port: 8081
  monitoring_auth: false  # Add basic auth later
  metrics_interval: 1s
  cleanup_interval: 1h
```

## Migration Path
1. Keep existing queue/+page.svelte initially
2. Add new route /queue-new for testing
3. Gradually migrate features
4. Remove iframe dependency
5. Deprecate old queue page

## Success Criteria
- ✅ All Asynqmon features replicated
- ✅ Sub-second metric updates
- ✅ Handle 10,000+ tasks in UI
- ✅ Mobile responsive design
- ✅ Zero external dependencies (no Redis/Asynqmon)
- ✅ Better UX than original Asynqmon