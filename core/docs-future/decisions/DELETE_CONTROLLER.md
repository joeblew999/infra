# Decision: Delete controller/ Directory

## Status: READY TO DELETE

## Context

The `controller/` directory is **unused tech debt**:
- ❌ Not referenced in any process-compose.yaml
- ❌ Not imported by any other code in the repo
- ❌ Separate Go module with only cloudflare-go dependency
- ❌ Incomplete implementation (Fly provider is just stubs)
- 📊 Total: 976 lines of code across 9 files

## Analysis

### What's in controller/

```
controller/
├── main.go                     (2.8 KB) - HTTP server + reconciliation loop
├── go.mod                      (412 B) - Separate module
├── spec.yaml                   (999 B) - Example spec
├── README.md                   (2.3 KB) - Documentation
└── pkg/
    ├── reconcile/
    │   ├── reconciler.go       (2.6 KB) - Reconciliation loop logic
    │   └── stubs.go            (1.3 KB) - NullMachines, NullRouting stubs
    ├── spec/
    │   ├── spec.go             (6.6 KB) - DesiredState types
    │   └── spec_test.go        (4.0 KB) - Tests
    ├── apiserver/
    │   ├── server.go           (3.6 KB) - HTTP API + SSE events
    │   ├── router.go           (1.2 KB) - Update endpoint
    │   └── server_test.go      (1.4 KB) - Tests
    └── providers/
        └── cloudflare/
            └── provider.go     (~3 KB) - Cloudflare DNS reconciliation
```

### What's Valuable

**Concepts/Patterns** (keep as reference):
1. **Reconciliation loop pattern** - Valuable for future implementation
2. **Desired state spec** - Good YAML schema for infrastructure
3. **SSE event stream** - Pattern for real-time updates
4. **Provider interfaces** - MachinesProvider, RoutingProvider

**Actual implementations**: Mostly stubs and incomplete

### What's Already in Tooling

Tooling already has **better, working implementations**:
- ✅ `tooling/pkg/fly/` - Working Fly deployment (vs controller's stubs)
- ✅ `tooling/pkg/cloudflare/` - Working Cloudflare DNS (vs controller's basic version)
- ✅ `tooling/pkg/orchestrator/` - Deployment workflow orchestration
- ✅ `tooling/pkg/server/sse/` - SSE server for deployment events

## Decision

**DELETE `controller/` directory entirely.**

**Rationale**:
1. **Unused** - Not integrated anywhere in the system
2. **Incomplete** - Fly provider is just stubs
3. **Redundant** - Tooling has working implementations
4. **Separate module** - Adding complexity with no benefit
5. **Tech debt** - Maintaining unused code

## What to Save (Archive as Reference)

Before deleting, **archive the concepts** for future reference:

Create `docs-future/reference/controller-patterns.md`:
```markdown
# Controller Patterns (Archived)

## Reconciliation Loop Pattern
[Copy from reconciler.go]

## Infrastructure Spec Schema
[Copy from spec.go]

## SSE Event Streaming
[Copy from apiserver/server.go]

## Provider Interface Design
[Copy interface definitions]
```

## Migration Path (Future)

When we're ready to implement infrastructure reconciliation:

1. **Use tooling as base** - It has working Fly/Cloudflare code
2. **Add reconcile subcommand** - `./core-tool serve --enable-reconcile`
3. **Implement in tooling** - Leverage existing providers
4. **Reference archived patterns** - Use reconciler.go pattern, spec.yaml schema

## Implementation Plan

### Step 1: Archive Patterns (Optional)
```bash
# Create reference doc
cat > docs-future/reference/controller-patterns.md <<EOF
# Controller Reconciliation Patterns

## Reconciliation Loop
[paste from controller/pkg/reconcile/reconciler.go]

## Infrastructure Spec
[paste from controller/pkg/spec/spec.go]
EOF
```

### Step 2: Delete Controller
```bash
# Simple - just delete it
rm -rf controller/

# Remove from core/go.mod
# Line 11: github.com/joeblew999/infra/core/controller v0.0.0
sed -i '' '/core\/controller/d' go.mod
go mod tidy
```

### Step 3: Verify
```bash
# Ensure no references remain
grep -r "core/controller" . --include="*.go" --include="*.yaml"
# (Should return nothing)

# Verify build
go build ./...
```

## Benefits

✅ **Remove tech debt** - 976 lines of unused code deleted
✅ **Simplify architecture** - One less module to maintain
✅ **Clear path forward** - Tooling is the base for future reconciliation
✅ **No functional loss** - Nothing was using it anyway

## Risks

⚠️ **Losing reference patterns** - Mitigated by archiving to docs-future/
⚠️ **Rework when needed** - Will need to implement reconciliation later (but starting from working tooling code is better)

## Alternatives Considered

### Alternative A: Keep as Reference
**Rejected** - Git history is sufficient reference, no need to keep in main branch

### Alternative B: Merge into Tooling Now
**Rejected** - Incomplete implementation, stubs don't add value. Better to implement fresh when needed.

### Alternative C: Move to /archive Directory
**Rejected** - Git history + docs-future reference doc is cleaner

## Decision

**DELETE `controller/` directory.** Archive key patterns to `docs-future/reference/` for future reference.

---

**Ready to execute**: Yes
**Approver**: @user
**Execution**: See implementation plan above
