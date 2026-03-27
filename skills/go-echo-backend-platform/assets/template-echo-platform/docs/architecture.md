# Template Architecture

This template is a starting point for a DDD modular monolith on Echo.

## Runtime Baseline

- structured logging via `log/slog`
- HTTP middleware for request IDs, recovery, body limits, request logging, and auth subject injection
- `/health`, `/ready`, `/version`, `/metrics`
- optional PostgreSQL and Redis connectivity with readiness integration
- shared PostgreSQL transaction helper and outbox primitives for application-driven consistency
- explicit `http.Server` timeouts and graceful shutdown

## Included Modules

- `system`: operational endpoints
- `example`: one sample bounded context

## Main Rules

- manual DI only
- vertical ownership by module
- handlers call application services
- repositories stay inside module infrastructure
- `internal/app` is the only composition root
- use `internal/shared/postgres.WithinTransaction` from application use cases when write consistency matters
- record integration events through shared outbox primitives instead of publishing inline from handlers
- new modules should be inserted using the app markers and module constructor pattern
