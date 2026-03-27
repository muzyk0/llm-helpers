# Storage: PostgreSQL And Redis

Use PostgreSQL as the source of truth when relational consistency matters. Use Redis for cache, ephemeral state, or coordination only when justified.

## Repository Placement

Repository interfaces belong in the application layer of the owning module.

Concrete implementations belong in that module's `infrastructure/`.

## PostgreSQL

Prefer:

- one adapter package per module or aggregate area
- explicit SQL or query builders over hidden ORM magic in complex domains
- transaction boundaries driven by application use cases
- shared transaction primitives that let repositories reuse the current `pgx.Tx` through context
- migrations under `migrations/`
- connection health integrated into readiness checks

Avoid:

- storing SQL in handlers
- creating one giant shared repository package for all modules

## Redis

Use Redis for:

- cache entries
- idempotency keys
- rate-limiting primitives
- short-lived coordination data

Do not hide business invariants in Redis-only state.

Prefer Redis for acceleration and coordination, not as the canonical store for core domain facts.

## Storage Scaffold

When scaffolding a module for production use, add:

- a module-local PostgreSQL store helper
- a Redis cache helper with deterministic key prefixes
- an outbox event recorder for integration events

The scaffold should make SQL, cache keys, and outbox writes explicit instead of hiding them in a magic repository base class.

## Caching Rules

- cache reads, not the domain model itself
- keep cache invalidation close to write use cases
- make the source of truth obvious in code

## Migration Rules

- migrations are operational assets, not business logic
- keep them in `migrations/`
- do not couple handlers directly to schema details

## Transaction Guidance

- keep transactions close to application use cases
- avoid cross-module transactions by default
- prefer eventual consistency or clear module APIs over distributed domain coupling
- pair transactional writes with outbox insertion when the use case must emit follow-up work
