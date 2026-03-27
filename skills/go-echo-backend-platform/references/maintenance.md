# Adaptive Maintenance

For existing projects, improve the service without forcing a rewrite.

## Default Approach

1. inspect the current shape
2. identify the smallest high-value improvement
3. preserve existing working patterns where reasonable
4. introduce stronger boundaries locally

## Good Maintenance Targets

- move new code into module-oriented structure
- add config validation
- centralize lifecycle and shutdown
- isolate handlers from repositories
- separate domain logic from transport logic
- add health or readiness endpoints
- improve tests around touched behavior
- replace ad-hoc globals with explicit DI
- add metrics and structured logs before large feature growth

## Avoid

- large folder migrations without user intent
- cross-repo architecture churn for a small feature
- abstracting everything into shared packages too early

## Practical Upgrade Order

When inheriting a weak service, usually improve in this order:

1. config loading and validation
2. lifecycle and graceful shutdown
3. HTTP boundary cleanup
4. domain/application separation in touched modules
5. observability
6. storage and worker cleanup
