# Architecture

Use a DDD modular monolith layout for large Echo services.

## Table Of Contents

- Canonical layout
- Composition root
- Module contract
- Cross-module interaction
- Anti-patterns

## Canonical Layout

```text
cmd/service/
internal/app/
internal/shared/
internal/modules/
  billing/
    domain/
    application/
    infrastructure/
    interfaces/http/
  identity/
  orders/
migrations/
tests/integration/
configs/
deploy/
docs/
```

## Main Responsibilities

- `cmd/service`: process entrypoint only
- `internal/app`: composition root and lifecycle
- `internal/shared`: cross-cutting infrastructure primitives
- `internal/shared/auth`, `internal/shared/postgres`, `internal/shared/outbox`: auth context, tx helpers, and reliable integration primitives
- `internal/modules/<name>`: bounded contexts with vertical ownership
- `migrations`: operational schema changes
- `tests/integration`: transport and wiring verification
- `deploy`: local deployment and container bootstrap examples

## Composition Root

`internal/app` is the only place that should know the full dependency graph.

It should:

- load and validate config
- construct shared dependencies
- construct modules
- register routes
- start workers or module lifecycle hooks
- own server startup and shutdown

It should not:

- contain domain logic
- know SQL details for a single module
- become a giant switchboard of special cases

## Module Contract

Each module should expose one constructor from `module.go` and keep the rest internal.

The module constructor should:

- receive shared dependencies from `internal/app`
- build infrastructure adapters needed by the module
- build application services or use cases
- register HTTP routes
- optionally register workers or background runners
- optionally wire storage helpers such as module-local postgres store, redis cache, and outbox recorder

Prefer one public constructor with a `Deps` struct. Keep the rest of the module internal.

## Cross-Module Interaction

Default to one of these:

- sync call into another module's public application API
- event-based handoff when consistency can be asynchronous

Avoid:

- importing another module's infrastructure package
- sharing repositories across bounded contexts
- putting business code into `internal/shared` to avoid a dependency

## Structural Rules

- Do not create one global `repository/` or `service/` folder for the whole monolith.
- Grow the codebase by bounded context, not by technical layer.
- Keep `internal/shared` small. Shared is for infrastructure, not business convenience.

## Anti-Patterns

- `main.go` contains most wiring and transport setup
- handlers call repositories directly
- `domain` imports transport or storage packages
- one module reaches into another module's database adapter
- `shared` becomes a dumping ground for unrelated business helpers
