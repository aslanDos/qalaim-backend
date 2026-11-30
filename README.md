# Qalaim Backend

Backend service for **Qalaim**, a Personal Shopping Hub application.

## Technology Stack

- **Language:** Go
- **HTTP:** `net/http`, `chi/v5`, OpenAPI 3 + `oapi-codegen` (Strict Server Interface)
- **Database:** PostgreSQL, `pgx/v5` (`pgxpool`), `sqlc` (module-owned), `Goose` migrations
- **Background Jobs:** River (PostgreSQL-backed)
- **Object Storage:** S3-compatible (MinIO for local development)
- **Logging & Errors:** `log/slog`, RFC 9457 Problem Details (`application/problem+json`)
- **Testing & Quality:** `testing`, `testify`, `httptest`, `testcontainers-go`, `golangci-lint`
- **Containers & CI:** Docker (multi-stage), Docker Compose, GitHub Actions

## Architecture Summary

`qalaim-backend` is a **Modular Monolith** built with **Strict Clean Architecture**, **Feature-first** modules, **Domain-Driven Design**, **Lightweight CQRS**, and **Manual Dependency Injection**.

See [docs/architecture/overview.md](docs/architecture/overview.md) for module layout, dependency rules, and workflows.

## Repository Structure

```text
qalaim-backend/
├── api/                         # OpenAPI 3 specification and oapi-codegen config
├── cmd/
│   ├── api/                     # HTTP API entrypoint
│   ├── worker/                  # River background worker entrypoint
│   └── migrate/                 # Explicit Goose & River migration CLI
├── docs/architecture/           # Architecture guidelines and workflows
├── internal/
│   ├── app/                     # Application composition and lifecycle
│   ├── config/                  # Typed environment variable configuration
│   └── platform/
│       ├── database/            # pgxpool initialization and Goose migrator
│       ├── http/                # chi router, server, middleware, health, problem, generated
│       ├── jobs/                # River client, worker lifecycle, River migrator
│       └── logger/              # log/slog setup
├── migrations/                  # Versioned Goose SQL migrations
├── tests/integration/           # Docker-backed integration tests (build tag: integration)
├── .github/workflows/ci.yml     # GitHub Actions CI pipeline
├── Dockerfile                   # Multi-stage production container image
├── docker-compose.yml           # Local PostgreSQL & MinIO (+ optional app profile)
├── Makefile                     # Development, generation, migration, and test commands
└── sqlc.yaml                    # Module-owned sqlc configuration
```

## Prerequisites

- Go 1.27+
- Docker & Docker Compose
- `goose` (optional CLI for creating new SQL migration files)
- `golangci-lint` (optional local install; `make lint` falls back to `go run`)
- `oapi-codegen` (optional local install; `make generate-api` falls back to `go run`)

## Environment Configuration

Copy `.env.example` to `.env` for local development:

```sh
cp .env.example .env
```

`Makefile` automatically loads `.env` if present. In production, configure all settings via environment variables directly.

## Local Infrastructure (Docker Compose)

Start PostgreSQL and MinIO:

```sh
make docker-up
```

To also run `api` and `worker` inside containers:

```sh
docker compose --profile app up -d --build
```

Stop containers or inspect logs:

```sh
make docker-down
make docker-logs
```

## Database & River Migrations

Application migrations (Goose) and River schema migrations are executed explicitly:

```sh
# Application SQL migrations
make migrate-up
make migrate-status
make migrate-down

# River background job schema migrations
make river-migrate-up
```

Create a new application migration:

```sh
goose -dir migrations create <migration_name> sql
```

## Running the Services

Start the HTTP API server:

```sh
make dev
```

Start the River background worker:

```sh
make worker
```

Health endpoints:

- `GET /health/live` — returns `200 OK` (`{"status":"ok"}`) when the process is running (no DB check).
- `GET /health/ready` — returns `200 OK` (`{"status":"ready"}`) when PostgreSQL is reachable, or `503 Service Unavailable` (`application/problem+json`).

## OpenAPI Code Generation & Swagger UI

Regenerate HTTP models and strict server interfaces from `api/openapi.yaml`:

```sh
make generate-api
```

In development (`HTTP_SWAGGER_ENABLED=true`, default when `APP_ENV=development`), Swagger UI and the OpenAPI JSON spec are available at:

- `http://localhost:8080/docs`
- `http://localhost:8080/openapi.json`

Swagger UI is disabled by default when `APP_ENV=production`.

## Testing & Verification

```sh
make test              # Run unit tests
make test-race         # Run unit tests with race detector
make test-integration  # Run Testcontainers integration tests (requires Docker)
make fmt               # Format Go files with gofmt -s
make vet               # Run go vet
make lint              # Run golangci-lint
make build             # Build api, worker, and migrate binaries into bin/
```

## Troubleshooting

- **Readiness returns `503`:** Ensure PostgreSQL is running (`make docker-up`) and `DATABASE_URL` in `.env` matches your container port and credentials.
- **Integration tests fail to start containers:** Verify the Docker daemon (Docker Desktop / OrbStack) is running before executing `make test-integration`.
- **OpenAPI CI check fails:** Run `make generate-api` and commit the updated `internal/platform/http/generated/openapi.gen.go`.
