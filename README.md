# Go Everywhere

> Build web systems that run everywhere.

Go Everywhere is a production-oriented Go HTTP service scaffold. It provides a
small, standard-library-first foundation with validated configuration,
structured logging, health checks, consistent JSON errors, graceful shutdown,
tests, and container tooling.

## Project status

The initial HTTP infrastructure is implemented. The project intentionally has no
business domain, database, or authentication layer yet.

The initial architecture and its boundaries are recorded in
[docs/architecture.md](docs/architecture.md).

## Requirements

Choose either:

- Go 1.26.5 or a compatible Go 1.26 toolchain
- Docker with Docker Compose

## Quick start

Run with Go:

```sh
make run
```

Run with Docker Compose:

```sh
docker compose up --build
```

The API listens on `http://localhost:8080` by default.

```sh
curl -i http://localhost:8080/health/live
curl -i http://localhost:8080/health/ready
curl -i http://localhost:8080/api/v1/ping
```

## HTTP API

| Method | Path | Response |
| --- | --- | --- |
| `GET` | `/health/live` | `{"status":"ok"}` |
| `GET` | `/health/ready` | `{"status":"ok"}` |
| `GET` | `/api/v1/ping` | `{"message":"pong"}` |

Every response includes an `X-Request-ID` header. A client-provided request ID is
retained when it contains 1-128 letters, digits, dots, underscores, or hyphens;
otherwise the service generates one.

Unknown paths, unsupported methods, and recovered panics use one JSON error
shape:

```json
{
  "error": {
    "code": "not_found",
    "message": "resource not found"
  },
  "request_id": "4d1069bd3b9f2a81d628214efe7942f0"
}
```

The current error codes are `not_found`, `method_not_allowed`, and
`internal_error`. Internal errors and panic stacks are logged but never returned
to clients.

## Configuration

Configuration is read from environment variables once during startup. Invalid
addresses, log levels, or non-positive timeouts stop the process before it
starts listening.

| Variable | Default | Description |
| --- | --- | --- |
| `APP_ENV` | `development` | Runtime environment name |
| `HTTP_ADDR` | `:8080` | HTTP listen address in `host:port` form |
| `HTTP_READ_HEADER_TIMEOUT` | `5s` | Maximum time to read request headers |
| `HTTP_READ_TIMEOUT` | `10s` | Maximum time to read a request |
| `HTTP_WRITE_TIMEOUT` | `30s` | Maximum time to write a response |
| `HTTP_IDLE_TIMEOUT` | `120s` | Keep-alive idle timeout |
| `HTTP_SHUTDOWN_TIMEOUT` | `10s` | Graceful shutdown deadline |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn`, or `error` |

Copy `.env.example` when you need a local reference. The application does not
load `.env` files itself; pass variables through your shell, process manager, or
container runtime.

## Project layout

```text
cmd/api/          executable entrypoint
internal/app/     process and HTTP server lifecycle
internal/config/  environment parsing and validation
internal/httpapi/ routes, JSON responses, and middleware
docs/             architecture decisions
```

All application packages are internal by design. This repository is an
application scaffold, not a framework dependency for other projects.

## Development

```sh
make format        # rewrite Go files with gofmt
make fmt-check     # verify formatting without changes
make vet           # run go vet
make test          # run tests with the race detector
make build         # build bin/api
make check         # run formatting, vet, tests, and build
make docker-build  # build go-everywhere:local
```

On `SIGINT` or `SIGTERM`, the service stops accepting new connections and waits
up to `HTTP_SHUTDOWN_TIMEOUT` for in-flight requests before forcing the server
closed.

## Development roadmap

- [x] Define project scope and domain boundaries
- [x] Record the initial architecture decision
- [x] Establish the Go module and directory structure
- [x] Add the minimal HTTP application skeleton
- [x] Add configuration, logging, and health checks
- [ ] Add persistence and migrations
- [ ] Add authentication and authorization
- [x] Add Docker-based local development
- [x] Improve documentation, testing, and contribution workflow

## Contributing

Contributions, ideas, and discussions are welcome. Please open an issue before
making a large change so the direction can be discussed first.

## License

The license has not been selected yet. It will be added before the first code
release.
