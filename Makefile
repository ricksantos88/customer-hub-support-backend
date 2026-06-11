.PHONY: run build test lint migrate-up migrate-down mock setup dev

BINARY=bin/api
MIGRATE_DIR=migrations
DB_DSN?=$(shell grep DB_DSN .env | cut -d= -f2-)

setup:
	go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
	go install go.uber.org/mock/mockgen@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go get github.com/ricksantos88/swaggor
	go mod tidy

run:
	go run ./cmd/api/...

build:
	go build -o $(BINARY) ./cmd/api/...

test:
	go test -race -coverprofile=coverage.out ./internal/domain/... ./internal/application/...
	go tool cover -func=coverage.out | tail -1

lint:
	golangci-lint run --timeout 5m

migrate-up:
	migrate -path $(MIGRATE_DIR) -database "$(DB_DSN)" up

migrate-down:
	migrate -path $(MIGRATE_DIR) -database "$(DB_DSN)" down

mock:
	go generate ./...

docker-up:
	docker compose up -d postgres

docker-down:
	docker compose down

dev:
	@if [ ! -f .env ]; then cp .env.example .env && echo ">>> Created .env from .env.example"; fi
	$(eval DB_DSN := $(shell grep DB_DSN .env | cut -d= -f2-))
	@if ! command -v migrate > /dev/null 2>&1; then \
		echo ">>> Installing migrate CLI (with postgres driver)..."; \
		go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest; \
	else \
		echo ">>> Reinstalling migrate CLI with postgres driver..."; \
		go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest; \
	fi
	@echo ">>> Starting postgres..."
	docker compose up -d postgres
	@echo ">>> Waiting for postgres to be healthy..."
	@until docker compose exec postgres pg_isready -U $$(grep DB_USER .env 2>/dev/null | cut -d= -f2- || echo hub) -d $$(grep DB_NAME .env 2>/dev/null | cut -d= -f2- || echo customer_hub) > /dev/null 2>&1; do sleep 1; done
	@echo ">>> Running migrations..."
	migrate -path $(MIGRATE_DIR) -database "$$(grep DB_DSN .env | cut -d= -f2-)" up
	@echo ">>> Starting API..."
	env $$(cat .env | xargs) go run ./cmd/api/...

.DEFAULT_GOAL := run
