---
name: go-echo-backend-platform
description: Use when building or evolving large Echo-based Go backends, especially modular monoliths with bounded contexts, manual dependency injection, HTTP APIs, repositories, background jobs, PostgreSQL, Redis, health/readiness endpoints, and production service scaffolding.
---

# Go Echo Backend Platform

Build and evolve large Echo-based Go backends as a DDD modular monolith. This skill supports both greenfield scaffolding and adaptive maintenance of existing projects.

## When To Use

Use this skill when the work involves any of the following:

- creating a new Echo backend service
- introducing or refining DDD module boundaries
- adding a bounded context, endpoint, repository, worker, or integration
- improving config, lifecycle, shutdown, observability, or tests
- adapting an existing Go service toward a stronger modular monolith shape without a rewrite

## Operating Modes

### 1. `bootstrap`

Use when the project does not exist yet or when the user explicitly wants a canonical scaffold.

- read `references/architecture.md`
- read `references/module-boundaries.md`
- read `references/manual-di.md`
- read `references/http-echo.md`
- use `assets/template-echo-platform/` as the canonical base
- keep the generated service production-shaped from the start

### 2. `expand`

Use when the project already exists and the user wants to add new capability.

Common cases:

- add a new bounded context
- add a new endpoint or use case
- add PostgreSQL or Redis-backed persistence
- add a domain-specific worker or background job
- add health, readiness, metrics, or other operational features

Before changing code:

- inspect the current project layout first
- prefer the nearest compatible pattern already used in the repo
- preserve existing module boundaries unless they are clearly broken

### 3. `maintain`

Use when the task is about improving or hardening an existing service.

- run `scripts/inspect-project.sh` for a fast structural inventory
- run `scripts/check-architecture.sh` for gap detection
- make local improvements instead of broad rewrites
- tighten boundaries, config, lifecycle, observability, and tests incrementally

## Core Rules

- Prefer a DDD modular monolith under `internal/modules/<bounded-context>/`.
- Use manual DI only. Do not introduce a runtime DI container by default.
- Keep `cmd/service/main.go` thin. Wiring belongs in `internal/app`.
- Each module owns its own `domain/`, `application/`, `infrastructure/`, and `interfaces/http/`.
- New modules should scaffold application-level auth hooks and canonical `401/403` mapping for protected flows by default.
- Handlers call application services or use cases, not repositories directly.
- Application owns ports used by the module's use cases.
- Domain does not depend on Echo, SQL drivers, Redis clients, JSON transport DTOs, or ORM tags.
- Shared code belongs in `internal/shared/` only if it is truly infrastructural and cross-cutting.
- For existing projects, prefer localized improvements over moving the whole codebase to the template.

## Workflow

### Step 1. Inspect

Always inspect the current repository before deciding on structure.

Check for:

- `go.mod`
- Echo usage
- `cmd/`, `internal/`, `internal/modules/`
- config loading and validation
- lifecycle and graceful shutdown
- PostgreSQL or Redis wiring
- migrations
- health/readiness/version endpoints
- Docker and CI files

For repeated inspection work, use:

- `scripts/inspect-project.sh`
- `scripts/check-architecture.sh`

### Step 2. Choose the nearest mode

- no service yet: `bootstrap`
- existing service, new feature: `expand`
- existing service, cleanup or hardening: `maintain`

### Step 3. Load only the relevant references

- structure or new module: `references/architecture.md` and `references/module-boundaries.md`
- wiring or composition root: `references/manual-di.md`
- HTTP routes or middleware: `references/http-echo.md`
- auth hooks and access context: `references/auth-and-access.md`
- persistence or caching: `references/storage-postgres-redis.md`
- transactional writes or integration events: `references/transactions-and-outbox.md`
- background processing: `references/workers-and-jobs.md`
- runtime concerns: `references/observability.md`
- tests: `references/testing.md`
- adaptive changes to existing projects: `references/maintenance.md`

### Step 4. Apply the smallest compatible change

- If the project already has a good module boundary, extend it.
- If the project is flatter, do not force a large migration unless the user asks.
- If a new bounded context is needed, create it with the canonical module shape.

## Canonical Template

The canonical service scaffold lives in `assets/template-echo-platform/`.

Expected top-level shape:

```text
cmd/service/
internal/app/
internal/shared/
internal/modules/
  system/
  example/
migrations/
tests/integration/
configs/
deploy/
docs/
```

The template is a reference implementation, not a mandate to rewrite every existing project.

## Scripts

This skill ships with deterministic helpers:

- `scripts/init-service.sh`
- `scripts/inspect-project.sh`
- `scripts/add-module.sh`
- `scripts/add-endpoint.sh` for `public` and `protected` endpoint scaffolding
- `scripts/add-worker.sh`
- `scripts/add-storage-scaffold.sh`
- `scripts/check-architecture.sh`

Use the scripts when they can safely create repeated structure faster and more consistently than free-form generation.
