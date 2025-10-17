# Future Work Documentation

> **Status**: Planning documents for features NOT yet implemented

## ⚠️ Critical Distinction

- **`docs/`** = Current production documentation (what exists NOW in the codebase)
- **`docs-future/`** = Future work, proposals, planning (what we WILL build)

**Do not confuse the two!**

As features move from planning → implementation:
1. Build the feature
2. Create/update docs in `docs/` with actual implementation details
3. Archive or remove planning docs from `docs-future/`

## Contents

### Architecture

**[SERVICE_INTEGRATION.md](architecture/SERVICE_INTEGRATION.md)** - Complete service integration architecture

Defines how runtime services (Bento, Deck, Mox, etc.) will integrate with core platform:
- Core vs Runtime Services distinction
- Integration patterns (custom Go builds vs external binaries)
- Shared platform SDK (`pkg/shared/bus`, `pkg/shared/pocketbase`, `pkg/shared/caddy`)
- Service directory structure (`/infra/services/`)
- Complete user flows

**Status**: Consolidated from 5 previous overlapping docs

### Features

**[observability/](features/observability/)** - Event-driven observability system (planned)

- `architecture.md` - Event system design
- `usage.md` - How to use observability
- `testing.md` - How to test observability

## Service Planning

**Service-specific implementation planning** is located in `/infra/services/`:

- **[/infra/services/bento/PLANNING.md](../../services/bento/PLANNING.md)** - Bento data transformation service
- **[/infra/services/deck/PLANNING.md](../../services/deck/PLANNING.md)** - Deck SVG visualization service

**Why `/infra/services/` instead of `docs-future/`?**

Services mirror the structure in `core/services/`:
- `core/services/` = Core platform services (NATS, PocketBase, Caddy) - part of binary
- `/infra/services/` = Runtime-addable services (Bento, Deck, Redis, etc.) - discovered at runtime

Each service directory contains:
- `PLANNING.md` - Implementation planning (future)
- `service.json` - Process manifest (when implemented)
- Source code (when implemented)

This keeps planning docs co-located with their implementation.

## Implementation Status

### Not Yet Implemented

**Core Platform SDK**:
- ❌ `pkg/shared/bus` - NATS client helpers (Connect, Publish, Subscribe)
- ❌ `pkg/shared/pocketbase` - PocketBase client API (Query, Create, Update)
- ❌ `pkg/shared/caddy` - Caddy route registration API
- ❌ `pkg/shared/ui/web` - Datastar SSE/fragment helpers

**Services**:
- ❌ Bento service with core integration
- ❌ Deck service with core integration
- ❌ Event Adapter observability service

**Features**:
- ❌ Observability event system

### Currently Exists (Production)

See `docs/` for documentation on what currently works:
- ✅ Core services (NATS, PocketBase, Caddy) running in core
- ✅ `pkg/shared` infrastructure (config, log, events, controller)
- ✅ Service registry and manifest loading
- ✅ Process-compose generation
- ✅ Stack commands (`stack up`, `stack down`, etc.)

## Next Steps

**For implementation priorities**, see:
- `TODO.md` in project root
- Individual service `PLANNING.md` files in `/infra/services/`

**For architectural context**, see:
- [SERVICE_INTEGRATION.md](architecture/SERVICE_INTEGRATION.md) - Complete integration architecture
- [features/observability/](features/observability/) - Observability system design
