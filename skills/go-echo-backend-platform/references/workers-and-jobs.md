# Workers And Jobs

Background processing belongs to the owning bounded context unless it is truly platform-wide.

## Placement

Use one of these patterns:

- `internal/modules/<name>/application` for job orchestration
- `internal/modules/<name>/infrastructure` for worker implementation details
- `internal/shared` only for generic runner primitives

## Rules

- keep worker logic idempotent
- make retry behavior explicit
- keep scheduling separate from domain rules
- log enough state to debug job execution
- shut workers down gracefully with context cancellation
- wire workers through the owning module instead of starting them from package globals
- let `module.go` own worker construction so the lifecycle stays visible in manual DI
- keep application job methods small and orchestration-focused; retries and cadence belong in infrastructure

## Module Wiring

For this scaffold, background jobs should be wired like this:

- `application`: expose `RunX(ctx)` or a narrow runner interface
- `infrastructure`: implement `XWorker` with `Start(ctx)` and `Close(ctx)`
- `module.go`: construct workers in the module constructor and keep them in a `workers []backgroundWorker` slice
- `Start` and `Close`: start workers in order and stop them in reverse order

Do not hide goroutines behind `init()` or package-level singletons.

## Good Candidates

- sync jobs
- fan-out integration delivery
- outbox publishers
- cleanup and retention tasks
- domain-specific projections
