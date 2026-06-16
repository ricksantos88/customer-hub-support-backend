# Customer Hub Support — backend
# Local-only Makefile: fixed dev values for infra, no .env / env vars required.
DB_USER     := app
DB_PASSWORD := secret
DB_HOST     := localhost
DB_PORT     := 5432
DB_NAME     := customer_hub
DB_SSLMODE  := disable
DB_URL      := postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)
MIGRATE     := migrate -path migrations -database "$(DB_URL)"

.PHONY: help run build test test-integration cover lint vet fmt vuln \
        db-up db-down db-wait migrate-up migrate-down migrate-force tidy \
        gen-hash bootstrap dev

help: ## List available targets
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN{FS=":.*?## "}{printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}'

run: ## Run the API locally (DB_DSN injected from the fixed local values)
	DB_DSN="$(DB_URL)" go run ./cmd/api

build: ## Build the API binary into ./bin
	go build -o bin/api ./cmd/api

test: ## Unit tests with the race detector
	go test -race ./internal/... ./pkg/...

test-integration: ## Integration tests (build tag: integration)
	go test -race -tags=integration ./tests/...

cover: ## Unit tests with coverage report
	go test -race -coverprofile=cover.out ./internal/... ./pkg/...
	go tool cover -func=cover.out | tail -1

lint: ## Run golangci-lint
	golangci-lint run --timeout 5m

vet: ## go vet
	go vet ./...

fmt: ## gofmt the tree
	gofmt -w .

vuln: ## govulncheck
	govulncheck ./...

tidy: ## go mod tidy
	go mod tidy

db-up: ## Start the Postgres container
	docker compose up -d db

db-down: ## Stop the Postgres container
	docker compose down

db-wait: ## Block until Postgres is accepting connections
	@echo "waiting for postgres..."
	@until docker compose exec -T db pg_isready -U $(DB_USER) -d $(DB_NAME) >/dev/null 2>&1; do sleep 1; done
	@echo "postgres ready"

migrate-up: ## Apply all migrations (schema + master seed 000005)
	$(MIGRATE) up

migrate-down: ## Revert the last migration (dev only)
	$(MIGRATE) down 1

migrate-force: ## Force a migration version (recovery)
	$(MIGRATE) force $(version)

gen-hash: ## Generate a bcrypt hash for a password: make gen-hash password=...
	go run ./cmd/genhash "$(password)"

bootstrap: db-up db-wait ## One-shot local bootstrap: db + schema + seed
	$(MAKE) migrate-up

dev: db-up db-wait migrate-up run ## Up env + apply migrations (schema + seed) + run the API
