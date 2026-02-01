# rbac

Role-Based Access Control service with an Ardan-style Domain Driven, Data Oriented layout.

## Layout

- **api/** — Transport and tooling (HTTP/gRPC handlers, `main.go` per service, admin CLIs)
- **app/** — Application / use-case layer (orchestration, DTOs)
- **business/** — Core business logic (domain rules, repository interfaces)
- **foundation/** — Cross-cutting (logger, web, OpenTelemetry)
- **configs/** — Configuration schema and loading
- **zarf/** — Deployment (Docker, Compose, Kubernetes)

## Authorization flow (design patterns)

Request → **Authorization Service (Facade)** → **Permission Graph (Composite)** → **Policy Evaluation (Visitor)** → **Decision Strategies (Strategy)** → **Runtime Context (Flyweight)**.

- **Authorization Service** (`app/domain/rbacapp/authz.go`): Single entry; builds context, graph, evaluator, runs strategy.
- **Permission Graph** (`business/domain/rbacbus/graph.go`): Hierarchical permissions (Composite); built from permissions with optional `ParentID`.
- **Policy Evaluation** (`business/domain/rbacbus/evaluator.go`): Visitor over the graph; uses strategy to allow/deny.
- **Decision Strategies** (`business/domain/rbacbus/strategy.go`): Pluggable allow/deny (e.g. `RoleCheckStrategy`, `AllowIfGranted`, `DenyByDefault`).
- **Runtime Context** (`business/domain/rbacbus/context.go`): Immutable request context (subject, roles, resource, action) shared during evaluation.

## Requirements

- Go 1.22+
- Docker (for `compose-up`, `docker-build`)

## Commands

```bash
# Install dev tooling (linters, etc.)
make dev-gotooling

# Run the RBAC service
make run

# Run tests
make test

# Lint
make lint

# Build binary
make build

# Docker
make docker-build
make compose-up
make compose-down

# Dependencies
make tidy
make deps-reset
```

## Run locally

```bash
make run
```

Then:

- Liveness: `curl http://localhost:3000/v1/liveness`
- Readiness: `curl http://localhost:3000/v1/readiness`
- Authorize: `curl -X POST http://localhost:3000/v1/authorize -H "Content-Type: application/json" -d '{"subject_id":"<uuid>","role_ids":["<uuid>"],"resource":"orders","action":"read"}'`
