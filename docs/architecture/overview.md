# Qalaim Backend Architecture

## Core Principles

Qalaim Backend is structured as a **Modular Monolith** following:

- **Strict Clean Architecture** and **Dependency Inversion**
- **Feature-first** module organization
- **Domain-Driven Design (DDD)**
- **Lightweight CQRS** (separate command and query use cases sharing one PostgreSQL database)
- **Manual Dependency Injection** (no DI containers, no service locators)
- **KISS, DRY, YAGNI, SOLID** (no Event Sourcing, Command Bus, or Query Bus)

## Future Business Module Layout

All business modules under `internal/modules/<module>/` must follow this layout:

```text
internal/modules/<module>/
├── domain/
│   ├── entity/
│   ├── repository/
│   └── errors.go
├── application/
│   ├── command/
│   ├── query/
│   └── port/
├── infrastructure/
│   └── postgres/
│       ├── queries/
│       ├── sqlc/
│       └── repository.go
├── delivery/
│   └── http/
│       ├── handler.go
│       ├── mapper.go
│       └── routes.go
└── module.go
```

### Dependency Rules

1. `domain` must not depend on `application`, `infrastructure`, or `delivery`.
2. `application` depends only on `domain` and `application/port` contracts.
3. `infrastructure` implements inner-layer contracts (`domain/repository`, `application/port`).
4. `delivery` invokes `application/command` and `application/query` use cases and maps HTTP DTOs to/from domain or application types.
5. Generated `sqlc` structs and `oapi-codegen` models must never become domain entities.
6. Modules communicate with each other only through explicit public contracts.
7. Module wiring happens in `module.go` via manual dependency injection, then composed in `internal/app/`.

## Entity Identifiers

All persistent domain entities use **UUID v7** (`github.com/google/uuid` `uuid.NewV7()`), providing time-ordered, globally unique identifiers suitable for PostgreSQL B-tree indexes.

## Database Migrations

- **Application schemas** are managed explicitly with **Goose** SQL migrations in `migrations/` via `cmd/migrate` (`up`, `down`, `status`).
- **River job queue schemas** are managed separately via `cmd/migrate river-up` using `rivermigrate`.
- Neither `cmd/api` nor `cmd/worker` runs migrations automatically on startup.

### Creating a New Application Migration

```sh
goose -dir migrations create add_example_table sql
```

Never modify a migration that has already been applied.

## Module-Owned `sqlc` Workflow

Each module owns its SQL queries and generated `sqlc` package. Do not place all module queries into a single global package.

When introducing the first business module (e.g. `catalog`):

1. Add its SQL migrations under `migrations/`.
2. Add its `.sql` query files under `internal/modules/catalog/infrastructure/postgres/queries/`.
3. Add a target entry to `sqlc.yaml` pointing `queries` to that module's `queries/` directory, `schema` to `migrations`, `out` to `internal/modules/catalog/infrastructure/postgres/sqlc`, and `sql_package: pgx/v5`.
4. Run `make generate-sql`.

## OpenAPI-First Workflow

`api/openapi.yaml` is the source of truth for HTTP contracts.

1. Update `api/openapi.yaml` (or split into `api/paths/` and `api/components/` bundled into `api/openapi.yaml` as the API grows).
2. Run `make generate-api` to regenerate `internal/platform/http/generated/openapi.gen.go`.
3. Implement the generated `StrictServerInterface` methods in the delivery layer.
4. Never manually edit generated files.

## Background Jobs (River)

- River uses PostgreSQL (`riverpgxv5`) with no external message broker.
- `internal/platform/jobs` initializes the River client and worker lifecycle.
- Future job definitions and workers belong to their owning business module and are registered during application composition.

## Future Object Storage (S3-Compatible)

- Local development provides **MinIO** in `docker-compose.yml` with `S3_*` variables documented in `.env.example`.
- When media or file storage is introduced, define a storage port in the owning module's `application/port/` and implement an S3-compatible adapter in `infrastructure/`, keeping `internal/platform` free of speculative storage abstractions.
