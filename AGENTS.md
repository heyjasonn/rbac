# AGENTS.md

## Cursor Cloud specific instructions

### Overview

Single-service Go codebase: an RBAC (Role-Based Access Control) HTTP API using in-memory stores. No external dependencies (DB, Redis, etc.) are required at runtime. See `README.md` for architecture and available `make` targets.

### Running the service

```bash
make run   # starts on port 8000 by default (override with SERVER_PORT env var)
```

- The README examples use port 3000 — that applies only to `docker-compose` which sets `SERVER_PORT=3000`. Local `make run` uses port **8000**.
- The service uses in-memory storage (`rbacbus.NewMemoryStores()`), so data does not persist across restarts.

### Lint / Test / Build

Standard commands via `make lint`, `make test`, `make build` — see `makefile` for details.

- `GOPATH/bin` must be on `PATH` for `staticcheck` / `govulncheck` / `goimports` to work. This is configured in `~/.bashrc`.
- `staticcheck` reports pre-existing style warnings (ST1020 — comment format on exported methods in `store_memory.go`). These are not errors introduced by changes.
