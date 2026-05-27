# Agents

## Dev Commands

```bash
make build   # ./bin/ab w/ version/commit/date ldflags
make test    # go test ./...
make run     # build + run
make lint    # golangci-lint run ./...
make fmt     # go fmt ./... + prettier
```

## Conventional Commits

All lowercase, prefix `feat:`, `fix:`, `docs:`, `chore:`, `refactor:`, `test:`, `perf:`.

```
feat: add workspace scaffold command
fix: resolve race condition in queue processing
docs: document logging pattern
chore: update dependencies
refactor: extract deployment interface
```

## Architecture

- Go module at root; entrypoint `cmd/ab/main.go`
- CLI: Cobra + bubbletea + huh (TUI forms) + lipgloss (styling)
- Subcommands: `scaffold` (TUI), `version`
- Internal: `internal/commands/`, `internal/logger`

## Logging

Use `logger.Create(prefix)` from `internal/logger`.

Log messages: verb-first, fragment OK. Structured keyvals for context.

```go
var log = logger.Create("ScaffoldCommand")

log.Info("scaffold cancelled")
log.Info("collected workspace configuration", "data", input)
log.Info("summarized data")
```

## Vision

AB: AI agent deployment. Workflow: Write → Deploy → Invoke → Observe.

Key concepts:

- Workspace: `ab.yaml` (multiple agents)
- Agent: `agent.yaml` (`runtime` + `entrypoint`)
- Runtime: Deno (TypeScript)
- Control plane: deployments, auth, secrets, usage tracking
- Runtime service: execution + isolation

## Clean Architecture

Organize around business domains, not technical layers. Modular monolith.

**Rule 1:** Dependencies flow inward.

```
HTTP
  ↓
Application
  ↓
Domain
  ↓
Infrastructure
```

**Rule 2:** Domains know nothing of infrastructure. Only interfaces.

```go
// Bad
package deployment
import "github.com/jackc/pgx/v5"

// Good
package deployment
type Repository interface {
    Save(...)
}
```

**Rule 3:** No cross-package DB imports. Only interfaces.
