# AGENTS.md

Permanent instructions for AI coding agents working in `qalaim-backend`.

## Architecture & Reference Docs

- Read [docs/architecture/overview.md](docs/architecture/overview.md) before implementing any new module or platform change.
- Follow **Modular Monolith**, **Strict Clean Architecture**, **Feature-first**, **DDD**, **Lightweight CQRS**, and **Manual Dependency Injection**.
- Do not introduce ORMs, DI frameworks, service locators, Event Sourcing, Command/Query Buses, or external message brokers (Redis, Kafka, RabbitMQ).

## Strict Rules

1. **Language**: Write all source code, comments, documentation, configuration names, and OpenAPI contracts in **English**.
2. **Module Boundaries**:
   - Place business features under `internal/modules/<module>/` using `domain/`, `application/`, `infrastructure/`, `delivery/`, and `module.go`.
   - `domain` must never import `infrastructure`, `delivery`, `sqlc` models, or `oapi-codegen` models.
   - Cross-module communication must go through explicit public contracts.
3. **OpenAPI-first**:
   - Update `api/openapi.yaml` first, then run `make generate-api`.
   - Never manually edit `internal/platform/http/generated/openapi.gen.go`.
4. **Database & Migrations**:
   - Use `pgx/v5` + `pgxpool` + module-owned `sqlc` (`pgx/v5` driver).
   - Use Goose SQL migrations in `migrations/` via `cmd/migrate`. Never auto-migrate on API/Worker startup, and never modify already-applied migrations.
   - Keep River schema migrations separate (`make river-migrate-up`).
5. **Errors & Logging**:
   - Return RFC 9457 Problem Details (`application/problem+json`) via `internal/platform/http/problem` for HTTP errors.
   - Use `log/slog` directly; never log secrets, tokens, passwords, or sensitive request bodies.
6. **Verification**:
   - Before finishing any change, run `make fmt`, `make vet`, `make lint`, `make test-race`, and `make build` (plus `make test-integration` when Docker is available).
