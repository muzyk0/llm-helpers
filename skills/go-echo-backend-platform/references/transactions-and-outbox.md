# Transactions And Outbox

Use a local database transaction for state changes inside one module. Use an outbox record when the same use case must emit integration work reliably.

## Transaction Boundary

- start transactions from the application use case
- pass the transactional context down into repositories
- keep the transaction scoped to one bounded context by default

Prefer a transactor interface like:

```go
type Transactor interface {
    WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}
```

## Outbox Guidance

- write domain state and outbox messages in the same transaction
- do not publish to Kafka, NATS, or webhooks inline before the transaction commits
- keep outbox payloads explicit and versionable

## Good Flow

1. authorize use case
2. open transaction
3. persist domain changes
4. insert outbox message
5. commit
6. let a separate worker dispatch the outbox later

## Avoid

- cross-module transactions as a default integration strategy
- publishing integration events straight from HTTP handlers
- hiding outbox writes in random shared helper packages with no module ownership
