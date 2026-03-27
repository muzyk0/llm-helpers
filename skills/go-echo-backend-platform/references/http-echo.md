# HTTP With Echo

Use Echo only as the transport layer.

## Recommended HTTP Shape

- create the Echo server in `internal/shared/httpx` or `internal/app`
- let each module register its own routes
- keep platform routes in a dedicated `system` module
- prefer explicit route groups per bounded context, e.g. `/api/v1/orders`

## Route Ownership

- `/health`, `/ready`, `/version`, `/metrics`: `system` module
- domain routes: the owning bounded context
- default new routes to protected unless the use case is explicitly public
- allow public reads intentionally, not accidentally

## Handler Rules

Handlers should:

- bind request input
- validate request shape
- call one application use case
- map result or error to HTTP response

Handlers should not:

- talk to the database directly
- orchestrate transactions
- contain core business rules

## Middleware Baseline

Start with:

- request ID
- structured request logging
- panic recovery
- timeout or body-size protection where appropriate
- CORS only when the service actually needs it
- security headers where safe by default
- auth subject injection when the service participates in authenticated flows
- metrics middleware when the service is non-trivial

## Request And Response DTOs

- keep DTOs in `interfaces/http`
- do not put transport tags on domain entities unless there is a strong reason
- map domain objects to response DTOs when the public API differs from the domain shape

## Error Mapping

Keep transport mapping close to handlers.

Examples:

- validation error -> `400`
- not found -> `404`
- conflict -> `409`
- unauthorized -> `401`
- forbidden -> `403`
- unexpected internal failure -> `500`

For `5xx`, prefer a generic message in the response and put details in logs with request ID correlation.
