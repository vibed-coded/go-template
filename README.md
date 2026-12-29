# Go service template

A starting point for Go services using `net/http`, `database/sql`, `log/slog`, and versioned gRPC contracts. It includes a working HTTP API and optional examples for PostgreSQL, gRPC, and OpenTelemetry. Use the examples as patterns to replace, not production-ready features.

## How it fits together

```text
HTTP  ──> http.ServeMux ──> greetings/controller ──> greetings/service
                       └─> notes/controller ──────> notes/service ──> PostgreSQL repository

gRPC (optional) ────> gRPC adapter ───────────────> greetings/service
```

Controllers translate requests; services own business logic; repositories own SQL. HTTP tracing is opt-in. The default HTTP service needs **no database or collector**; `/notes` returns 503 until a database is configured.

## New repository setup

Create a repository from this template, then clone it. You need Git, Make, curl, and Go 1.26 or newer; Docker is optional. From your checkout:

```sh
go mod download
make check
make run
```

In another terminal:

```sh
curl -fsS http://127.0.0.1:8000/greetings/Ada  # {"greeting":"Hello, Ada!"}
curl -fsS http://127.0.0.1:8000/healthz       # {"status":"ok"}
```

Stop the server with Ctrl-C. `make check` skips the PostgreSQL integration test unless `TEST_DATABASE_URL` is set; CI runs it against PostgreSQL.

## Try the database

With Docker Compose installed and port 8000 free:

```sh
docker compose run --rm --build app /usr/local/bin/migrate up
docker compose up -d
curl -fsS --retry 5 --retry-all-errors http://127.0.0.1:8000/readyz
curl -fsS -H 'Content-Type: application/json' -d '{"text":"Hello, PostgreSQL"}' \
  http://127.0.0.1:8000/notes
# Use the returned ID in a GET to /notes/{id}.
docker compose down  # keeps data
```

Compose uses **local-only credentials**, binds HTTP to localhost, and keeps PostgreSQL data in a named volume. `docker compose down --volumes` deletes that data. The notes API has no authentication; replace or protect it before deployment. See [database setup, migrations, and testing](docs/REFERENCE.md#database).

## Find your way around

| Want to… | Start here |
| --- | --- |
| Change the sample HTTP feature | `internal/domains/greetings/{controller,service}.go` |
| Add a domain | Add its guide, controller, and service under `internal/domains/`; register it in `internal/app/router.go` |
| Add an HTTP entry point | `cmd/app/main.go` |
| Use SQL without an ORM | `internal/domains/notes/repository.go` and `migrations/` |
| Run the optional gRPC example | [gRPC reference](docs/REFERENCE.md#grpc) |
| Enable tracing and find request logs | [Telemetry and logging](docs/REFERENCE.md#telemetry-and-logging) |
| Build or publish the image | [Containers and CI](docs/REFERENCE.md#containers-and-ci) |
| Run tests or profile a workload | `make check`, `make report`, and [profiling](docs/PROFILING.md) |

For architecture boundaries and the agent workflow, read [AGENTS.md](AGENTS.md) and the relevant domain's `AGENTS.md`. The [reference](docs/REFERENCE.md) covers configuration, commands, and operational caveats.

## Make it yours

1. Change the module path in `go.mod` and all imports with `go mod edit -module=...` and a repository-wide replacement. Update the API descriptions and this README. Run `go mod tidy` after changing dependencies.
2. Replace `greetings` with your domain; update its route registration, tests, gRPC adapter, and profiling workload. Keep generated protobuf stubs in sync with `make generate`.
3. Replace or remove `notes` and its migrations if you don't need persistence. Keep `core` and the health probes; add readiness dependencies appropriate to your service.
