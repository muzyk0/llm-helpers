# Testing

Every structural or behavior change should come with tests.

## Baseline

- unit tests for domain and application logic
- handler tests for transport mapping
- integration tests for HTTP and storage wiring where behavior matters
- readiness and lifecycle tests for startup-sensitive services
- shutdown tests for long-lived workers when module background processing exists

## Priorities

Test these first:

- domain invariants
- application use cases
- HTTP error mapping
- repository behavior around edge cases
- readiness or lifecycle behavior when infrastructure is involved

## Rules

- keep tests close to the owning module
- prefer table-driven tests where they improve coverage
- mock ports at the application boundary, not everything everywhere
- use integration tests for PostgreSQL and Redis wiring instead of over-mocking
- scaffold new modules with at least one domain test, one application test, and one HTTP handler test

## Minimum Coverage Expectations

For each new module or feature, try to cover:

- one domain invariant test
- one application behavior test
- one HTTP-level success path
- one HTTP-level failure path

## When To Add Integration Tests

Add them when:

- middleware order matters
- readiness depends on infra state
- storage wiring or migrations are part of the feature
- the handler/application boundary is easy to break
- worker startup or shutdown behavior can deadlock or leak goroutines
