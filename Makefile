SHELL := /bin/sh

APP_NAME := qalaim-backend
BIN_DIR := bin
OAPI_CODEGEN_VERSION := v2.5.1
SQLC_VERSION := v1.29.0
GOLANGCI_LINT_VERSION := v2.15.0

# Load local .env if present for developer convenience
ifneq (,$(wildcard .env))
	include .env
	export
endif

.PHONY: help dev worker \
	build build-api build-worker build-migrate \
	test test-race test-integration \
	fmt lint vet \
	generate generate-api generate-sql \
	migrate-up migrate-down migrate-status \
	river-migrate-up \
	docker-up docker-down docker-logs

help: ## Show available make targets
	@awk 'BEGIN {FS = ":.*##"; printf "Available targets:\n"} /^[a-zA-Z0-9_-]+:.*?##/ { printf "  %-20s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

dev: ## Run the HTTP API server locally
	go run ./cmd/api

worker: ## Run the River background worker locally
	go run ./cmd/worker

build: build-api build-worker build-migrate ## Build all executables

build-api: ## Build the API binary
	@mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/api ./cmd/api

build-worker: ## Build the worker binary
	@mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/worker ./cmd/worker

build-migrate: ## Build the migration binary
	@mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/migrate ./cmd/migrate

test: ## Run unit tests
	go test ./...

test-race: ## Run unit tests with the race detector
	go test -race ./...

test-integration: ## Run integration tests (requires Docker)
	go test -v -tags=integration ./tests/integration/...

fmt: ## Format Go source files
	gofmt -s -w .

lint: ## Run golangci-lint (uses local binary or go run)
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run ./...; \
	else \
		go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION) run ./...; \
	fi

vet: ## Run go vet
	go vet ./...

generate: generate-api generate-sql ## Run all code generators

generate-api: ## Generate OpenAPI Go server and models
	@mkdir -p internal/platform/http/generated
	@if command -v oapi-codegen >/dev/null 2>&1; then \
		oapi-codegen --config=api/oapi-codegen.yaml api/openapi.yaml; \
	else \
		go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@$(OAPI_CODEGEN_VERSION) --config=api/oapi-codegen.yaml api/openapi.yaml; \
	fi

generate-sql: ## Generate sqlc code when module SQL packages are configured
	@if grep -qE '^[[:space:]]*-[[:space:]]*engine:' sqlc.yaml; then \
		if command -v sqlc >/dev/null 2>&1; then \
			sqlc generate; \
		else \
			go run github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION) generate; \
		fi; \
	else \
		echo "No sqlc targets configured yet in sqlc.yaml (expected until first business module is added)."; \
	fi

migrate-up: ## Apply pending application SQL migrations
	go run ./cmd/migrate up

migrate-down: ## Roll back the latest application SQL migration
	go run ./cmd/migrate down

migrate-status: ## Show application SQL migration status
	go run ./cmd/migrate status

river-migrate-up: ## Apply official River background job schema migrations
	go run ./cmd/migrate river-up

docker-up: ## Start local PostgreSQL and MinIO containers
	docker compose up -d

docker-down: ## Stop local Docker Compose containers
	docker compose down

docker-logs: ## Tail Docker Compose logs
	docker compose logs -f
