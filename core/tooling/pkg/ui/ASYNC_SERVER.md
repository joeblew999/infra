# Async Server Architecture

## Overview

The tooling server is now a **full application server** capable of:

1. **Serving the reactive GUI** (Datastar + SSE)
2. **Executing async deployment jobs** in the background
3. **Streaming real-time progress** to connected clients
4. **Managing job lifecycle** (pending → running → completed/failed)
5. **Persisting job history** for inspection

This transforms the server from a passive UI renderer into an **autonomous deployment orchestrator**.

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                     Browser (GUI)                            │
│  ┌──────────────┐    ┌──────────────┐    ┌──────────────┐  │
│  │  Main Page   │    │  SSE Stream  │    │  API Client  │  │
│  │   (HTML)     │◄───┤   (Live)     │    │    (POST)    │  │
│  └──────────────┘    └──────────────┘    └──────────────┘  │
└───────────────────┬───────────────────┬────────────┬────────┘
                    │                   │            │
                HTTP GET /            SSE /live    POST /api/deploy/start
                    │                   │            │
┌───────────────────▼───────────────────▼────────────▼────────┐
│                     Server (Go)                              │
│  ┌──────────────────────────────────────────────────────┐   │
│  │                  HTTP Handlers                        │   │
│  │  GET /             → Render page with current state   │   │
│  │  GET /live         → SSE stream (Store.Subscribe)     │   │
│  │  POST /api/deploy  → Start async deployment job       │   │
│  │  GET /api/jobs/:id → Get job status                   │   │
│  │  GET /api/jobs     → List all jobs                    │   │
│  └────────────────────────┬─────────────────────────────┘   │
│                           │                                  │
│  ┌────────────────────────▼──────────────────────────────┐  │
│  │              JobOrchestrator                          │  │
│  │  • Manages async jobs                                 │  │
│  │  • Launches deployments via deployment.Service       │  │
│  │  • Updates Store with progress                        │  │
│  │  • Tracks job lifecycle (pending/running/completed)   │  │
│  └────────────────────────┬──────────────────────────────┘  │
│                           │                                  │
│  ┌────────────────────────▼──────────────────────────────┐  │
│  │                   Store (Reactive)                    │  │
│  │  • Immutable snapshots                                │  │
│  │  • Subscribe/Update pattern                           │  │
│  │  • Broadcasts to all SSE clients                      │  │
│  └────────────────────────┬──────────────────────────────┘  │
│                           │                                  │
│  ┌────────────────────────▼──────────────────────────────┐  │
│  │          DeploymentEmitter (Bridge)                   │  │
│  │  • Implements deployment.ProgressEmitter              │  │
│  │  • Maps deployment phases → Store updates             │  │
│  │  • Extracts auth status from events                   │  │
│  └────────────────────────┬──────────────────────────────┘  │
│                           │                                  │
│  ┌────────────────────────▼──────────────────────────────┐  │
│  │        deployment.Service (Workflow)                  │  │
│  │  • Launch() → async execution with channels           │  │
│  │  • Emits progress events                              │  │
│  │  • Handles auth (Fly, Cloudflare)                     │  │
│  │  • Executes ko build + fly deploy                     │  │
│  └───────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────┘
```

## Key Components

### 1. JobOrchestrator ([jobs.go](jobs.go))

**Purpose**: Manages async job execution and lifecycle.

**Key Methods**:
- `StartDeployment(ctx, req)` → Launches async deployment, returns job ID
- `GetJob(id)` → Retrieve job status
- `ListJobs()` → Get all jobs (sorted by created time)
- `runDeployment()` → Background goroutine that executes deployment

**Job States**:
```go
JobStatusPending   → Job queued, not started
JobStatusRunning   → Job executing
JobStatusCompleted → Job finished successfully
JobStatusFailed    → Job failed with error
```

**Integration**:
- Creates `DeploymentEmitter` that updates Store
- Uses `deployment.Service.Launch()` for async execution
- Listens on result/error channels
- Updates job status on completion

### 2. Server ([server.go](server.go))

**Purpose**: HTTP server with routing and job orchestration.

**Endpoints**:
```
GET  /                 → Main GUI page (HTML)
GET  /live             → SSE stream (real-time updates)
GET  /api/status       → Current snapshot (JSON)
POST /api/deploy/start → Start async deployment
GET  /api/jobs         → List all jobs
GET  /api/jobs/:id     → Get job status
```

**Request/Response**:

**POST /api/deploy/start**:
```json
// Request
{
  "app_name": "core-monolith",
  "org_slug": "personal",
  "region": "syd",
  "profile": "tooling",  // optional
  "repo_root": "/path",  // optional
  "core_dir": "/path"    // optional
}

// Response (202 Accepted)
{
  "job_id": "deploy-1",
  "status": "started"
}
```

**GET /api/jobs/:id**:
```json
{
  "ID": "deploy-1",
  "Type": "deployment",
  "Status": "running",
  "CreatedAt": "2025-10-17T15:00:00Z",
  "StartedAt": "2025-10-17T15:00:01Z",
  "FinishedAt": null,
  "Error": null,
  "Result": null
}
```

### 3. Store ([store.go](store.go))

**Purpose**: Reactive state container following CQRS pattern.

**Key Features**:
- Immutable snapshots (CloneSnapshot on every update)
- Subscribe/Update pattern for SSE streaming
- Thread-safe with RWMutex
- Broadcasts to all subscribers on update

**Methods**:
```go
Subscribe() (<-chan Snapshot, cancel func())  // SSE clients
Update(fn func(*Snapshot))                     // Atomic update
UpdateDeploymentPhase(phase, msg string)      // Helper
AddProgressEvent(phase, msg, level string)    // Log events
UpdateFlyAuth(valid bool, user, org string)   // Auth status
UpdateCloudflareAuth(...)                      // Auth status
```

### 4. DeploymentEmitter ([emitter.go](emitter.go))

**Purpose**: Bridge between deployment.Service and UI Store.

**Implementation**:
```go
type DeploymentEmitter struct {
    store *Store
    ctx   context.Context
}

func (e *DeploymentEmitter) Emit(evt deployment.ProgressEvent) {
    // Map phase to UI state
    e.store.AddProgressEvent(string(evt.Phase), evt.Message, level)
    e.store.UpdateDeploymentPhase(string(evt.Phase), evt.Message)

    // Extract auth status
    if evt.Phase == deployment.PhaseFlyAuthCompleted {
        e.store.UpdateFlyAuth(...)
    }
}
```

**Deployment Phases Mapped**:
- `PhaseStarted` → "Starting deployment workflow..."
- `PhaseFlyAuth` → "Authenticating with Fly.io..."
- `PhaseFlyAuthCompleted` → Updates FlyAuth status
- `PhaseCloudflareAuth` → "Authenticating with Cloudflare..."
- `PhaseCloudflareComplete` → Updates CloudflareAuth status
- `PhaseDeploying` → "Building and deploying..."
- `PhaseCloudflareDNS` → "Configuring Cloudflare DNS..."
- `PhaseSucceeded` → "✅ Deployment successful!"
- `PhaseFailed` → "❌ Deployment failed"

### 5. Snapshot ([snapshot.go](snapshot.go))

**Purpose**: Tooling-specific state structure.

**Fields**:
```go
type Snapshot struct {
    Phase       string              // Current deployment phase
    Status      string              // Status message
    Details     map[string]string   // Key-value details
    Progress    []ProgressEvent     // Progress event history
    Prompts     []PromptState       // Active prompts
    FlyAuth     AuthStatus          // Fly.io auth state
    CloudflareAuth AuthStatus       // Cloudflare auth state
    GeneratedAt time.Time           // Snapshot timestamp
    Environment string              // "tooling"
    Profile     string              // Active profile
}
```

**Adapter Pattern**:
```go
func (snap Snapshot) ToCore() coreui.Snapshot {
    // Convert tooling state → core state
    // Enables 100% template reuse from core
}
```

## Async Execution Flow

### Starting a Deployment

1. **Browser** → POST `/api/deploy/start` with JSON
2. **Server** → Validates request fields
3. **JobOrchestrator** → Creates job record (status: pending)
4. **Store** → Updated with "deployment queued"
5. **Goroutine** → Launched to run deployment
6. **Response** → 202 Accepted with `job_id`

### Running Deployment

1. **Job** → Status changes to "running"
2. **DeploymentEmitter** → Created for this job
3. **deployment.Service.Launch()** → Returns channels
4. **Progress Events** → Emitted via emitter
5. **Store** → Updated on each event
6. **SSE Clients** → Receive real-time updates
7. **GUI** → Automatically updates via Datastar

### Completion

1. **Result** → Arrives on result channel OR error channel
2. **Job** → Status changed to "completed" or "failed"
3. **Store** → Final update with outcome
4. **SSE** → Final patch sent to GUI

## Benefits of This Architecture

### 1. True Async Operation
- GUI doesn't block waiting for deployment
- Multiple deployments can run concurrently
- Server remains responsive during long operations

### 2. Real-time Feedback
- Progress streamed via SSE as it happens
- No polling required
- Instant UI updates via Datastar morphing

### 3. Job Persistence
- Job history maintained in memory
- Can query status of past deployments
- Useful for debugging and audit trails

### 4. Separation of Concerns
- **Server**: HTTP routing, job scheduling
- **JobOrchestrator**: Job lifecycle management
- **Store**: Reactive state management
- **Emitter**: Deployment → UI bridge
- **deployment.Service**: Actual deployment logic

### 5. Testability
- Each component can be tested independently
- Mock deployment.Service for integration tests
- Test SSE streaming without actual deployments

## Usage Examples

### Start Deployment via curl

```bash
# Start deployment
curl -X POST http://127.0.0.1:3000/api/deploy/start \
  -H "Content-Type: application/json" \
  -d '{
    "app_name": "core-monolith",
    "org_slug": "personal",
    "region": "syd"
  }'

# Response
{"job_id":"deploy-1","status":"started"}
```

### Monitor Progress

```bash
# Watch SSE stream
curl -N http://127.0.0.1:3000/live

# Get job status
curl http://127.0.0.1:3000/api/jobs/deploy-1 | jq

# List all jobs
curl http://127.0.0.1:3000/api/jobs | jq
```

### Via JavaScript (in browser)

```javascript
// Start deployment
const response = await fetch('/api/deploy/start', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    app_name: 'core-monolith',
    org_slug: 'personal',
    region: 'syd'
  })
});

const { job_id } = await response.json();
console.log('Deployment started:', job_id);

// SSE automatically updates the page via Datastar!
```

## Future Enhancements

### 1. Job Cancellation
Add endpoint: `DELETE /api/jobs/:id`
- Cancel running deployment
- Clean up resources
- Update job status to "cancelled"

### 2. Job Persistence (Database)
- Store jobs in SQLite/PocketBase
- Survive server restarts
- Query historical deployments

### 3. GUI-based Auth Prompts
- Currently: `NoBrowser: true` (no browser popups)
- Future: Show auth URL in GUI
- User clicks "Authenticate" button
- Opens browser window from client side

### 4. Websocket Alternative
- Current: SSE (server → client)
- Future: Websocket (bidirectional)
- Enables: Interactive prompts, cancellation, etc.

### 5. Multiple Job Types
- Currently: Only deployment jobs
- Future: Auth refresh, status checks, rollback, etc.

### 6. Job Queue Management
- Max concurrent jobs
- Priority queues
- Resource limits

## Comparison: CLI vs Server

| Feature | CLI (`go run . workflow deploy`) | Server (POST `/api/deploy/start`) |
|---------|----------------------------------|-----------------------------------|
| **Execution** | Synchronous, blocks terminal | Async, returns immediately |
| **Progress** | stdout/stderr | SSE stream to GUI |
| **Auth** | Opens browser automatically | NoBrowser mode (TODO: GUI prompts) |
| **Concurrency** | One at a time | Multiple jobs |
| **History** | Terminal scroll | Job list API |
| **UI** | Terminal output | Reactive web GUI |
| **Scripting** | Pipe stdout/stderr | Poll job status API |

## Summary

This async server architecture transforms the tooling GUI from a **passive viewer** into an **active orchestrator**:

- ✅ Launches deployments on demand
- ✅ Runs jobs in background goroutines
- ✅ Streams progress in real-time via SSE
- ✅ Maintains job history
- ✅ Updates GUI automatically via Datastar
- ✅ Provides REST API for programmatic access

The server now has **everything needed** to eventually talk to Fly and Cloudflare autonomously via browser automation (Playwright), with the GUI showing real-time progress of those operations.

**Next Step**: Integrate Playwright to handle browser-based authentication flows from the server, triggered by deployment jobs!
