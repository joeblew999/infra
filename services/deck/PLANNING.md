# Deck Service - Implementation Planning

> **Status**: Planning - Not yet implemented

## Overview

Deck is an SVG visualization service that watches `.dsh` files, converts them to various formats (XML, SVG, PNG, PDF), and provides a web UI for viewing/editing visualizations.

## Integration with Core Platform

### Core Dependencies

| Platform Service | Usage |
|-----------------|-------|
| **NATS** | Publish file change events (`deck.file.created`, `deck.file.updated`) |
| **PocketBase** | Store generated assets, metadata, user preferences |
| **Caddy** | Reverse proxy for web viewer UI (`deck.localhost` → `:8080`) |

### Shared SDK Usage

```go
import (
    "github.com/joeblew999/infra/core/pkg/shared/bus"       // NATS integration
    "github.com/joeblew999/infra/core/pkg/shared/pocketbase" // Asset storage
    "github.com/joeblew999/infra/core/pkg/shared/caddy"     // Route registration
    "github.com/joeblew999/infra/core/pkg/shared/ui/web"    // Datastar UI helpers
)
```

## Service Architecture

### File Watching

- Watch directory for `.dsh` file changes (using `fsnotify` or similar)
- On change: Convert `.dsh` → XML → SVG/PNG/PDF
- Publish event to NATS: `deck.file.updated` with file metadata
- Store generated assets in PocketBase

### Web UI

- **Viewer**: Display SVG visualizations with zoom/pan
- **Editor**: Edit `.dsh` files with syntax highlighting
- **Gallery**: Browse all visualizations from PocketBase
- Built with **Datastar** (leveraging `pkg/shared/ui/web`)
- SSE streaming from NATS for real-time updates

### API Endpoints

| Endpoint | Method | Purpose |
|----------|--------|---------|
| `/` | GET | Viewer UI (list of visualizations) |
| `/view/:id` | GET | View specific visualization |
| `/edit/:id` | GET | Edit `.dsh` source |
| `/api/render` | POST | Manual render trigger |
| `/api/export/:id` | GET | Export as PNG/PDF |
| `/sse/events` | GET | SSE stream for real-time updates |

## Directory Structure

```
/infra/services/deck/
├── PLANNING.md           # This file
├── service.json          # Process-compose manifest (to be created)
├── go.mod                # Go module (to be created)
├── main.go               # Entry point (to be created)
├── deck/
│   ├── watcher.go        # File system watcher
│   ├── converter.go      # .dsh → XML → SVG/PNG/PDF
│   ├── events.go         # NATS event publishing
│   ├── storage.go        # PocketBase integration
│   └── ui/
│       ├── viewer.go     # Viewer UI handlers
│       ├── editor.go     # Editor UI handlers
│       └── templates/    # Datastar HTML templates
└── config/
    └── deck.yaml         # Configuration (watch paths, output formats, etc.)
```

## Process Manifest (service.json)

```json
{
  "name": "deck",
  "version": "1.0.0",
  "description": "SVG visualization service for .dsh files",
  "build": {
    "command": "go build -o deck .",
    "output": "deck"
  },
  "process": {
    "command": "${service_dir}/deck",
    "args": ["--config", "${service_dir}/config/deck.yaml"],
    "env": {
      "NATS_URL": "nats://127.0.0.1:4222",
      "POCKETBASE_URL": "http://127.0.0.1:8090",
      "CADDY_ADMIN_URL": "http://127.0.0.1:2019",
      "DECK_WATCH_DIR": "${data}/deck/watch",
      "DECK_OUTPUT_DIR": "${data}/deck/output"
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
          "url": "http://127.0.0.1:8080/health"
        },
        "period_seconds": 10,
        "timeout_seconds": 3
      }
    }
  },
  "ports": [
    {"name": "http", "port": 8080, "protocol": "http"}
  ]
}
```

## PocketBase Schema

### Collection: `deck_visualizations`

| Field | Type | Description |
|-------|------|-------------|
| `id` | text | Auto-generated ID |
| `name` | text | Visualization name (from filename) |
| `dsh_source` | text | Original `.dsh` source code |
| `xml_output` | text | Generated XML |
| `svg_url` | url | URL to generated SVG asset |
| `png_url` | url | URL to generated PNG asset (optional) |
| `pdf_url` | url | URL to generated PDF asset (optional) |
| `watch_path` | text | Original file path |
| `created` | date | Auto timestamp |
| `updated` | date | Auto timestamp |
| `user` | relation | User who owns this visualization |

## NATS Event Schema

### Event: `deck.file.created`

```json
{
  "type": "deck.file.created",
  "timestamp": "2025-10-16T12:00:00Z",
  "payload": {
    "file_path": "/data/deck/watch/diagram.dsh",
    "file_name": "diagram.dsh",
    "visualization_id": "abc123"
  }
}
```

### Event: `deck.file.updated`

```json
{
  "type": "deck.file.updated",
  "timestamp": "2025-10-16T12:05:00Z",
  "payload": {
    "file_path": "/data/deck/watch/diagram.dsh",
    "visualization_id": "abc123",
    "formats_generated": ["xml", "svg", "png"]
  }
}
```

### Event: `deck.render.completed`

```json
{
  "type": "deck.render.completed",
  "timestamp": "2025-10-16T12:05:01Z",
  "payload": {
    "visualization_id": "abc123",
    "formats": ["svg", "png"],
    "svg_size_bytes": 45678,
    "render_time_ms": 123
  }
}
```

## Implementation Tasks

See parent [SERVICE_INTEGRATION.md](../../core/docs-future/architecture/SERVICE_INTEGRATION.md) for integration patterns.

### Phase 1: Core Integration

- [ ] Create `main.go` with core SDK imports
- [ ] Connect to NATS, PocketBase, Caddy on startup
- [ ] Register route: `deck.localhost` → `127.0.0.1:8080`
- [ ] Implement health check endpoint

### Phase 2: File Watching

- [ ] Implement file system watcher for `.dsh` files
- [ ] On file change: trigger conversion pipeline
- [ ] Publish events to NATS (`deck.file.created`, `deck.file.updated`)

### Phase 3: Conversion Pipeline

- [ ] `.dsh` → XML conversion
- [ ] XML → SVG conversion
- [ ] Optional: SVG → PNG conversion (using headless browser or inkscape)
- [ ] Optional: SVG → PDF conversion

### Phase 4: PocketBase Storage

- [ ] Create `deck_visualizations` collection schema
- [ ] Store generated assets on each conversion
- [ ] Upload SVG/PNG/PDF to PocketBase file storage

### Phase 5: Web UI

- [ ] Viewer page: Display list of visualizations from PocketBase
- [ ] Detail page: View single visualization with zoom/pan
- [ ] Editor page: Edit `.dsh` source inline
- [ ] Real-time updates via SSE (subscribe to NATS events)
- [ ] Use Datastar for reactive UI

### Phase 6: Export API

- [ ] `/api/export/:id?format=png` - Export as PNG
- [ ] `/api/export/:id?format=pdf` - Export as PDF
- [ ] Stream large files efficiently

## Future Enhancements

- **Collaborative editing**: Multiple users editing same `.dsh` file via PocketBase realtime
- **Version history**: Track changes to `.dsh` files
- **Templates**: Pre-defined diagram templates
- **AI assistance**: Generate `.dsh` from natural language descriptions
- **Embeds**: Embed visualizations in other apps via iframe

## References

- [Deck Upstream Project](https://github.com/dsh-lang/deck) (if exists)
- [Core Service Integration](../../core/docs-future/architecture/SERVICE_INTEGRATION.md)
- [Datastar Documentation](https://data-star.dev/)
