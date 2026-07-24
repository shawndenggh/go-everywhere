# Initial Architecture Decision

Status: Accepted

## Context

Go Everywhere needs a small production-oriented base for HTTP services. The
first release must be easy to understand, run in a container, and extend without
committing the project to database, authentication, or observability products
before those requirements are defined.

## Decision

- Build an application scaffold, not a reusable web framework library.
- Use the Go standard library and `net/http`; the first release has no third-party
  Go dependencies.
- Keep process startup in `cmd/api`, application lifecycle orchestration in
  `internal/app`, environment parsing in `internal/config`, and HTTP concerns in
  `internal/httpapi`.
- Expose only liveness, readiness, and a versioned ping endpoint.
- Use structured JSON logs, request IDs, panic recovery, server timeouts, and
  graceful shutdown as the default operational behavior.
- Package the service as a non-root container and run the same format, vet, test,
  build, and image checks in continuous integration.

## Consequences

- Business code can be added behind versioned HTTP routes without changing the
  process lifecycle.
- Internal packages cannot become accidental public APIs for other repositories.
- Readiness currently reports process readiness because there are no external
  dependencies. Future persistence or messaging work must extend it with real
  dependency checks.
- PostgreSQL, migrations, authentication, metrics, tracing, CORS, OpenAPI, and
  Kubernetes remain separate decisions and are outside this release.
