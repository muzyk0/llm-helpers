# Module Boundaries

Each bounded context owns four layers:

```text
internal/modules/<name>/
  domain/
  application/
  infrastructure/
  interfaces/http/
```

## `domain/`

Contains:

- entities
- aggregates
- value objects
- domain services
- invariants
- domain errors

Must not depend on:

- Echo
- SQL drivers
- Redis clients
- HTTP DTOs
- JSON serialization details
- ORM annotations

## `application/`

Contains:

- use cases
- command and query handlers
- authorization and orchestration logic
- ports required by the use cases

This layer coordinates work. It should not know about Echo or concrete storage clients.

Typical contents:

- command handlers
- query handlers
- policy checks
- transaction orchestration
- ports for repositories, clocks, IDs, and external gateways

## `infrastructure/`

Contains:

- PostgreSQL repository implementations
- Redis cache implementations
- external HTTP clients
- publishers, consumers, workers

Infrastructure implements ports defined by the application layer.

Good examples:

- PostgreSQL repositories
- Redis-backed caches
- outbound HTTP clients
- worker runners
- outbox or publisher adapters

## `interfaces/http/`

Contains:

- Echo handlers
- request and response DTOs
- validation at the transport boundary
- route registration
- mapping domain or application errors to HTTP responses

## Dependency Direction

- `interfaces/http` -> `application`
- `infrastructure` -> `application`
- `application` -> `domain`
- `domain` -> no infrastructure or transport

## Boundary Checklist

Before merging a feature, check:

- handler imports only application and transport helpers
- application depends on ports, not concrete DB clients
- domain owns validation and invariants
- infrastructure contains I/O and serialization details
- module public API is explicit and small

## Cross-Module Rules

- Prefer calling another module's public application API.
- Do not import another module's infrastructure package.
- Avoid cycles between bounded contexts.
