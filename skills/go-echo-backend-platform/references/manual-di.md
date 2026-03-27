# Manual DI

Use manual dependency injection only.

## Composition Root

`internal/app` is the composition root.

It is responsible for:

- loading validated config
- constructing shared infrastructure
- creating modules
- registering HTTP routes
- starting background processes
- handling graceful shutdown

## Constructor Style

Prefer explicit constructor input structs:

```go
type Deps struct {
    Logger *slog.Logger
    Clock  clock.Clock
    Repo   OrderRepository
}
```

```go
func NewService(deps Deps) *Service
```

Use config structs when parameters are not dependencies but settings.

Prefer this split:

- `Deps` for collaborators and runtime dependencies
- `Config` for knobs, limits, and behavior settings

## Rules

- No service locator
- No global singletons for runtime dependencies
- No runtime DI container
- Keep wiring in one place per module
- Pass interfaces where the consumer depends on behavior, not on implementation
- Do not pass a giant catch-all dependency bag through the whole app
- Keep constructors explicit even if they get a little longer

## Module Wiring

`internal/app` should pass shared dependencies into `module.New(...)`.

Inside the module:

- build concrete repositories and gateways
- build application services
- build HTTP handlers
- build workers or long-lived runners inside the module constructor
- return a module instance with route registration and lifecycle hooks

## Preferred Injection Shape

Use shared infra from `internal/app`, then narrow dependencies inside the module.

Bad:

- passing the full app struct into a module
- hiding dependencies behind package globals

Good:

- `example.New(example.Deps{Logger: log, Postgres: pg, Redis: rd, Clock: clock.RealClock{}})`
- `workers := []backgroundWorker{infrastructure.NewOutboxWorker(service, deps.Logger)}`
