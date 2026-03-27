# Observability

Production shape should be built in from the first scaffold.

## Minimum Runtime Baseline

- structured logs
- request ID in logs
- health endpoint
- readiness endpoint
- version endpoint
- metrics endpoint when the service is non-trivial
- graceful shutdown with bounded timeout
- startup failure when required dependencies cannot initialize

## Logging

- use structured logging
- keep transport logs and business logs distinguishable
- avoid logging secrets, tokens, or raw credentials
- prefer JSON logs in containers unless the team explicitly wants text locally

## Readiness

Readiness should reflect critical dependencies when the service cannot operate without them.

Typical checks:

- PostgreSQL connectivity
- Redis connectivity when Redis is required for serving traffic
- internal initialization state
- downstream clients only when the service truly cannot operate without them

## Shutdown

Shutdown should:

- stop accepting new traffic
- drain active requests within a timeout
- stop workers
- close shared clients cleanly

## Metrics

Track at least:

- request count
- request latency
- in-flight requests
- build or version info

Prefer route-pattern labels over raw path labels to avoid cardinality explosions.
