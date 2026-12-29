# Service template reference

Start with the [quick start](../README.md).

## Configuration

| Variable | Default | Purpose |
| --- | --- | --- |
| `HTTP_BIND` | `127.0.0.1:8000` (`0.0.0.0:8000` in the image) | HTTP listen address |
| `DATABASE_URL` | unset | `postgres://` or `postgresql://` URL; enables notes and database readiness |
| `TEST_DATABASE_URL` | unset | Disposable PostgreSQL database for integration tests |
| `GRPC_BIND` | `127.0.0.1:50051` | gRPC listen address |
| `APP_TRACING_ENABLED` | unset | Set to exactly `true` to enable HTTP tracing |
| `OTEL_SERVICE_NAME` | `go-template` | Trace resource service name |

Secrets belong in the runtime environment, not in `.env` files committed to Git. The HTTP server has header, request, response, and idle timeouts plus graceful SIGINT/SIGTERM shutdown. Startup does not ping PostgreSQL or run migrations.

## Database

For a local PostgreSQL instance managed by Compose, see [Try the database](../README.md#try-the-database).

### Use an existing PostgreSQL instance

Point `DATABASE_URL` at PostgreSQL using the `postgres://` or `postgresql://` scheme. Supply deployment credentials via the environment. Run `make migrate` before `make run`, and after pulling changes with a new migration. The migration command applies pending files embedded from `migrations/`; application startup never applies them.

To add a migration, create the next numeric pair of files:

```text
migrations/0002_describe_change.up.sql
migrations/0002_describe_change.down.sql
```

Keep the repository's SQL queries and migration schema in sync. Test both against a disposable database. The notes example is not an authenticated API; keep it local or replace it before deploying.

To run the migration and integration test against a **disposable** PostgreSQL database:

```sh
export TEST_DATABASE_URL='postgres://postgres:password@127.0.0.1:5432/app_test?sslmode=disable'
make check
```

Without that variable the integration test is skipped; CI sets it and runs against a fresh PostgreSQL service.

### Health probes

```sh
curl -fsS http://127.0.0.1:8000/healthz  # liveness:  {"status":"ok"}
curl -fsS http://127.0.0.1:8000/readyz   # readiness: {"status":"ready"}
```

Liveness tells an orchestrator whether the process is responding. Readiness controls whether the service should receive traffic. With `DATABASE_URL` set, `/readyz` checks PostgreSQL connectivity (not the migration version) and returns 503 when unavailable. With no database configured, readiness stays 200 and only `/notes` returns 503. `/healthz` is always independent of PostgreSQL. Operational notes-store failures return 503; unexpected persistence failures return a generic 500.

Database connections and statements have three-second timeouts. Tune pool limits and timeouts for your deployment before production use.

## Containers and CI

### Build and run locally

```sh
docker build -t go-template .
docker run --rm -p 127.0.0.1:8000:8000 go-template
```

The multi-stage image builds static Go binaries and runs as a non-root user on Alpine. It contains only CA certificates, the HTTP application, and the migration executable. `make generate` is not part of the image build because generated gRPC stubs are checked in.

### Pull the CI image from GHCR

Pull requests build the Dockerfile without registry credentials. After checks pass for a push to `main`, CI publishes to `ghcr.io/<owner>/<repo>` (lowercase). It publishes a full commit-SHA tag, smoke-tests the image by digest, then updates the moving `main` tag. Use the digest from the Actions run summary to pin the exact image.

```sh
image=ghcr.io/your-owner/my-service:main
docker pull "$image"
docker run --rm -p 127.0.0.1:8000:8000 "$image"
```

CI uses the repository's `GITHUB_TOKEN`, not a personal token. GHCR packages are private by default. Make one public only if intended, or authenticate Docker with a credential that has read access. If a package already exists, grant this repository write access under **Manage Actions access**.

## gRPC

The optional process serves `template.greetings.v1.GreetingService/Greet` from `internal/rpc/v1/greetings.proto`. The gRPC adapter and HTTP controller delegate to the same greetings service. `make run` continues to serve HTTP; in a second terminal:

```sh
go run ./cmd/app-grpc
```

With [grpcurl](https://github.com/fullstorydev/grpcurl) installed, call the checked-in contract (reflection is not enabled):

```sh
grpcurl -plaintext -import-path internal/rpc/v1 -proto greetings.proto \
  -d '{"name":"Ada"}' 127.0.0.1:50051 template.greetings.v1.GreetingService/Greet
# {"greeting":"Hello, Ada!"}
```

The default loopback listener uses plaintext for local development only. Use TLS and suitable authentication before exposing it remotely. Missing names return INVALID_ARGUMENT; unexpected service failures return INTERNAL without private diagnostics.

After editing the contract, install `protoc` and regenerate both checked-in stubs with the plugin versions pinned in the Makefile:

```sh
make generate
```

Go plugin executables are installed under the ignored `.bin/` directory. Review generated diffs and run `make check`.

## Telemetry and logging

### Tracing

Tracing is off by default and makes no exporter connections. To see a trace without running a collector:

```sh
APP_TRACING_ENABLED=true OTEL_TRACES_EXPORTER=console make run
# In another terminal:
curl -fsS http://127.0.0.1:8000/greetings/Ada
```

Look for a `GET /greetings/{name}` span on stdout and matching `trace_id` and `span_id` in request and service logs on stderr. Spans are batched, so allow a few seconds or stop gracefully to flush them. Incoming W3C `traceparent` headers link the HTTP span to its upstream parent. Baggage propagation is intentionally not enabled.

To export to an OpenTelemetry Collector listening on port 4318:

```sh
APP_TRACING_ENABLED=true OTEL_SERVICE_NAME=my-service \
  OTEL_EXPORTER_OTLP_PROTOCOL=http/protobuf \
  OTEL_EXPORTER_OTLP_ENDPOINT=http://127.0.0.1:4318 make run
```

`otlp` is the default exporter when tracing is enabled. This example supports OTLP over `http/protobuf` only; a trace-specific endpoint set with `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT` must include `/v1/traces`. HTTP tracing does not capture bodies or arbitrary headers. Paths and query strings can appear in spans; never put secrets in URLs. The gRPC process, metrics, and log export are not instrumented by this example.

### Structured logs

The application uses the standard `log/slog` JSON handler on stderr at INFO and above, with source locations. Always pass the request context so correlation fields are retained:

```go
logger.InfoContext(ctx, "Job started", "job_id", 42, "tags", []string{"batch", "daily"})
logger.ErrorContext(ctx, "Invalid job ID", "error", err, "job_id", "invalid")
```

Each request gets a random UUID and logs its method and path. Logs written with that request context automatically include `request_id`; active spans add `trace_id` and `span_id`. Use the `X-Request-ID` response header to find matching logs. Fields follow slog's normal flat/grouped JSON behavior rather than the Python template's nested `fields` object.

## Checks and reports

```sh
make check            # gofmt check, go vet, and race-enabled tests (default)
make lint             # formatting and go vet only
make test             # go test -race ./... only
make report           # test JSON, native coverage profile + HTML in reports/
make profile          # CPU profile and pprof tables in reports/
make benchmark        # repeated unprofiled greeting benchmark
```

`make report` writes `reports/test.json`, `reports/coverage.out`, and `reports/coverage.html`. The JSON stream can be consumed by Go test tooling; inspect coverage with `go tool cover -func=reports/coverage.out`. Reports are generated on demand; no coverage threshold is enforced. CI uploads these files as the `test-reports` artifact when available, including after test failures.

Colocated tests include architecture checks for domain guides, feature layers, imports, and checked-in protobuf stubs. Go's compiler and package graph enforce most import boundaries at build time.
