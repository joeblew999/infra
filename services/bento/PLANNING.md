# Bento Service - Implementation Planning

> **Status**: Planning - Not yet implemented

## Overview

Bento is a data streaming/transformation service that processes events from NATS, transforms them via configurable pipelines, and outputs to various destinations including PocketBase.

## Integration with Core Platform

### Core Dependencies

| Platform Service | Usage |
|-----------------|-------|
| **NATS** | Primary input source (subscribe to topics) and output destination |
| **PocketBase** | Store transformed data, pipeline configurations, metrics |
| **Caddy** | Reverse proxy for admin UI (`bento.localhost` → `:4195`) |

### Shared SDK Usage

```go
import (
    "github.com/joeblew999/infra/core/pkg/shared/bus"       // NATS integration
    "github.com/joeblew999/infra/core/pkg/shared/pocketbase" // Data storage
    "github.com/joeblew999/infra/core/pkg/shared/caddy"     // Route registration
    "github.com/joeblew999/infra/core/pkg/shared/ui/web"    // Admin UI helpers
)
```

## Service Architecture

### Custom Bento Build

Bento is built as a **custom Go binary** that imports both:
1. **Bento SDK** (`github.com/warpstreamlabs/bento/public/service`) - Core Bento functionality
2. **Core SDK** (`github.com/joeblew999/infra/core/pkg/shared/*`) - Platform integration

### Custom Components

**Core-integrated components** that extend Bento:

| Component Type | Name | Purpose |
|---------------|------|---------|
| Input | `core_nats` | Subscribe to NATS subjects |
| Output | `core_nats` | Publish to NATS subjects |
| Output | `core_pocketbase` | Write records to PocketBase collections |
| Processor | `core_event_envelope` | Wrap/unwrap core event envelopes |

### User Pipeline Example

Users write Bento YAML configs that use core components:

```yaml
# /infra/services/bento/config/order-processing.yaml

input:
  core_nats:
    subject: "orders.created"
    queue_group: "order-processors"

pipeline:
  processors:
    # Unwrap core event envelope
    - core_event_envelope:
        action: unwrap

    # Transform order data
    - mapping: |
        root.order_id = this.id
        root.customer = this.customer_email
        root.total = this.items.map_each(item -> item.price * item.qty).sum()
        root.processed_at = now()
        root.status = "validated"

output:
  # Write to PocketBase
  core_pocketbase:
    collection: "processed_orders"

  # Also publish to NATS for downstream consumers
  core_nats:
    subject: "orders.processed"
```

## Directory Structure

```
/infra/services/bento/
├── PLANNING.md           # This file
├── service.json          # Process-compose manifest (to be created)
├── go.mod                # Go module (to be created)
├── main.go               # Entry point (to be created)
├── bento/
│   ├── service.go        # Core service logic
│   ├── nats_input.go     # Custom NATS input component
│   ├── nats_output.go    # Custom NATS output component
│   ├── pb_output.go      # Custom PocketBase output component
│   ├── event_processor.go # Event envelope processor
│   └── ui/
│       ├── admin.go      # Admin UI HTTP handlers
│       ├── metrics.go    # Metrics dashboard
│       └── templates/    # Datastar HTML templates
└── config/
    ├── bento.yaml        # Default/example pipeline
    └── pipelines/        # Additional pipeline configs
```

## Process Manifest (service.json)

```json
{
  "name": "bento",
  "version": "1.0.0",
  "description": "Data streaming and transformation service with core platform integration",
  "build": {
    "command": "go build -o bento .",
    "output": "bento"
  },
  "process": {
    "command": "${service_dir}/bento",
    "args": ["run", "${service_dir}/config/bento.yaml"],
    "env": {
      "NATS_URL": "nats://127.0.0.1:4222",
      "POCKETBASE_URL": "http://127.0.0.1:8090",
      "CADDY_ADMIN_URL": "http://127.0.0.1:2019",
      "BENTO_CONFIG_DIR": "${service_dir}/config",
      "BENTO_DATA_DIR": "${data}/bento"
    },
    "compose": {
      "is_daemon": true,
      "availability": {
        "restart": "always"
      },
      "depends_on": {
        "nats": {"condition": "process_healthy"},
        "pocketbase": {"condition": "process_healthy"},
        "caddy": {"condition": "process_healthy"}
      },
      "readiness_probe": {
        "http_get": {
          "url": "http://127.0.0.1:4195/ready"
        },
        "period_seconds": 10,
        "timeout_seconds": 3
      }
    }
  },
  "ports": [
    {"name": "http", "port": 4195, "protocol": "http"},
    {"name": "metrics", "port": 4196, "protocol": "http"}
  ]
}
```

## Custom Component Implementations

### NATS Input (`core_nats`)

**Configuration**:
```yaml
input:
  core_nats:
    subject: "events.>"           # NATS subject pattern
    queue_group: "my-processors"  # Optional queue group
    durable: false                # JetStream durable consumer
```

**Behavior**:
- Connects to NATS via `pkg/shared/bus.Connect()`
- Subscribes to subject
- Converts NATS messages → Bento messages
- Handles reconnection automatically

### NATS Output (`core_nats`)

**Configuration**:
```yaml
output:
  core_nats:
    subject: "processed.data"     # Publish to this subject
    max_in_flight: 64             # Batching control
```

**Behavior**:
- Publishes Bento output messages to NATS
- Uses `pkg/shared/bus.Publish()`
- Handles backpressure

### PocketBase Output (`core_pocketbase`)

**Configuration**:
```yaml
output:
  core_pocketbase:
    collection: "my_collection"   # Target PocketBase collection
    batch_size: 100               # Batch insert optimization
    upsert_key: "id"              # Optional: upsert instead of insert
```

**Behavior**:
- Connects to PocketBase via `pkg/shared/pocketbase.Connect()`
- Converts Bento message → JSON → PocketBase record
- Creates records in specified collection
- Optional batching for performance

### Event Envelope Processor (`core_event_envelope`)

**Configuration**:
```yaml
pipeline:
  processors:
    - core_event_envelope:
        action: unwrap  # or "wrap"
```

**Behavior**:
- **Unwrap**: Extract payload from core event envelope
- **Wrap**: Wrap message data in core event envelope format

**Event Envelope Format**:
```json
{
  "type": "orders.created",
  "timestamp": "2025-10-16T12:00:00Z",
  "source": "api-server",
  "payload": {
    "id": "order-123",
    "customer_email": "user@example.com",
    "items": [...]
  }
}
```

## Admin UI

### Pages

| Page | Path | Purpose |
|------|------|---------|
| Dashboard | `/` | Pipeline status, throughput metrics |
| Pipelines | `/pipelines` | List/manage pipeline configs |
| Editor | `/editor` | Edit YAML pipeline configs |
| Metrics | `/metrics` | Real-time metrics dashboard |
| Logs | `/logs` | Stream Bento logs via SSE |

### Features

- **Real-time metrics**: Subscribe to NATS `bento.metrics` for live updates
- **Pipeline management**: CRUD operations on pipeline configs stored in PocketBase
- **Inline editor**: Edit YAML with syntax highlighting
- **Datastar-powered**: Reactive UI with SSE streaming

## PocketBase Schema

### Collection: `bento_pipelines`

| Field | Type | Description |
|-------|------|-------------|
| `id` | text | Auto-generated ID |
| `name` | text | Pipeline name |
| `config_yaml` | text | Pipeline YAML configuration |
| `enabled` | bool | Whether pipeline is active |
| `created` | date | Auto timestamp |
| `updated` | date | Auto timestamp |
| `created_by` | relation | User who created pipeline |

### Collection: `bento_metrics`

| Field | Type | Description |
|-------|------|-------------|
| `id` | text | Auto-generated ID |
| `pipeline_id` | relation | Reference to pipeline |
| `timestamp` | date | Metric timestamp |
| `messages_in` | number | Messages received |
| `messages_out` | number | Messages sent |
| `errors` | number | Error count |
| `latency_ms` | number | Average latency |

## NATS Event Schema

### Event: `bento.pipeline.started`

```json
{
  "type": "bento.pipeline.started",
  "timestamp": "2025-10-16T12:00:00Z",
  "payload": {
    "pipeline_id": "abc123",
    "pipeline_name": "order-processing",
    "config_file": "/config/order-processing.yaml"
  }
}
```

### Event: `bento.pipeline.error`

```json
{
  "type": "bento.pipeline.error",
  "timestamp": "2025-10-16T12:05:00Z",
  "payload": {
    "pipeline_id": "abc123",
    "error_type": "mapping_error",
    "error_message": "field 'items' not found",
    "message_subject": "orders.created"
  }
}
```

### Event: `bento.metrics`

Published periodically (e.g., every 10 seconds):

```json
{
  "type": "bento.metrics",
  "timestamp": "2025-10-16T12:05:00Z",
  "payload": {
    "pipeline_id": "abc123",
    "messages_in_last_10s": 1523,
    "messages_out_last_10s": 1520,
    "errors_last_10s": 3,
    "avg_latency_ms": 45
  }
}
```

## Implementation Tasks

See parent [SERVICE_INTEGRATION.md](../../core/docs-future/architecture/SERVICE_INTEGRATION.md) for integration patterns.

### Phase 1: Core Integration

- [ ] Create `main.go` with Bento SDK + Core SDK imports
- [ ] Connect to NATS, PocketBase, Caddy on startup
- [ ] Register route: `bento.localhost` → `127.0.0.1:4195`
- [ ] Initialize Bento environment with custom components

### Phase 2: NATS Components

- [ ] Implement `core_nats` input component
  - [ ] Subscribe to NATS subjects
  - [ ] Handle queue groups
  - [ ] Convert NATS msg → Bento msg
- [ ] Implement `core_nats` output component
  - [ ] Publish to NATS subjects
  - [ ] Handle backpressure

### Phase 3: PocketBase Output

- [ ] Implement `core_pocketbase` output component
  - [ ] Create records in collections
  - [ ] Handle batching for performance
  - [ ] Optional upsert support

### Phase 4: Event Envelope Processor

- [ ] Implement `core_event_envelope` processor
  - [ ] Unwrap core event envelopes
  - [ ] Wrap messages in envelopes

### Phase 5: Admin UI

- [ ] Dashboard page with pipeline status
- [ ] Pipeline management (CRUD on PocketBase configs)
- [ ] YAML editor for pipelines
- [ ] Real-time metrics via SSE
- [ ] Log streaming

### Phase 6: Metrics & Observability

- [ ] Publish metrics to NATS (`bento.metrics`)
- [ ] Store metrics in PocketBase for historical analysis
- [ ] Expose Prometheus metrics endpoint (`:4196/metrics`)

## Example Use Cases

### Use Case 1: Order Processing

```yaml
input:
  core_nats:
    subject: "orders.>"

pipeline:
  processors:
    - core_event_envelope: {action: unwrap}
    - mapping: |
        root.total = this.items.sum()
        root.validated = true

output:
  core_pocketbase:
    collection: "orders"
```

### Use Case 2: Event Aggregation

```yaml
input:
  core_nats:
    subject: "logs.>"

pipeline:
  processors:
    - core_event_envelope: {action: unwrap}
    - mapping: |
        root.severity = this.level
        root.service = this.source
    - group_by:
        check: this.service
        processors:
          - metric: {type: counter_by, path: severity}

output:
  core_nats:
    subject: "metrics.aggregated"
```

### Use Case 3: Data Enrichment

```yaml
input:
  core_nats:
    subject: "events.user.action"

pipeline:
  processors:
    - branch:
        request_map: 'root.user_id = this.user_id'
        processors:
          - http:
              url: "http://pocketbase:8090/api/collections/users/records/${! this.user_id }"
              verb: GET
        result_map: 'root.user = this'

output:
  core_pocketbase:
    collection: "enriched_events"
```

## Future Enhancements

- **Visual pipeline builder**: Drag-and-drop pipeline editor in admin UI
- **Pipeline templates**: Pre-built pipelines for common patterns
- **A/B testing**: Route messages to different pipeline versions
- **Schema validation**: Validate messages against JSON schemas
- **Dead letter queue**: Automatic DLQ for failed messages

## References

- [Bento Documentation](https://warpstreamlabs.com/bento/docs/)
- [Bento Public Service SDK](https://github.com/warpstreamlabs/bento/tree/main/public/service)
- [Core Service Integration](../../core/docs-future/architecture/SERVICE_INTEGRATION.md)
- [NATS JetStream](https://docs.nats.io/nats-concepts/jetstream)
