# Auth And Access

Treat authentication as transport-adjacent infrastructure and authorization as application/domain policy.

## Baseline

- inject the authenticated subject in shared Echo middleware
- keep the subject in request context, not in package globals
- default to `disabled` or `optional` in local development unless the service truly requires strict auth from the first commit

## Layer Rules

- `interfaces/http`: extracts auth context and maps auth errors to HTTP
- `application`: decides whether the current subject may perform the use case
- `domain`: should not know about HTTP headers or Echo

## Subject Shape

Keep it small:

- subject ID
- roles or coarse grants
- authenticated flag

Do not dump raw JWT payloads through the codebase.

## Authorization Guidance

- check authorization in the application use case before calling repositories
- keep policy decisions close to the command/query handler that owns the action
- log denied access with request ID and subject ID, but do not leak internals in the response

## Scaffold Shape

An auth-aware module scaffold should create:

- `application/errors.go` for `ErrUnauthorized` and `ErrForbidden`
- `application/authz.go` for module-local policy hooks like `CanCreateX`
- service tests for `unauthorized`, `forbidden`, and `allowed`
- HTTP mapping from application auth errors to `401` and `403`
- new endpoint scaffolds should default to protected unless `public` is explicitly requested
- protected endpoint scaffolds that enforce auth in `application`, not in handlers
- public endpoint scaffolds that skip auth checks but keep the same handler/application split

Do not push authorization rules into shared middleware beyond subject extraction.
