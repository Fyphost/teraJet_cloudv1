SHELL := /bin/bash

GO ?= go
BIN_DIR := bin
API_BIN := $(BIN_DIR)/fyphost-api
WORKER_BIN := $(BIN_DIR)/fyphost-worker

LDFLAGS := -s -w
BUILD_FLAGS := -trimpath -ldflags="$(LDFLAGS)"

.PHONY: help tidy build build-api build-worker run-api run-worker test vet fmt migrate

help:
	@echo "Backend make targets:"
	@echo "  tidy         go mod tidy"
	@echo "  build        build api + worker binaries into $(BIN_DIR)/"
	@echo "  run-api      go run ./cmd/api"
	@echo "  run-worker   go run ./cmd/worker"
	@echo "  test         go test ./..."
	@echo "  vet          go vet ./..."
	@echo "  fmt          gofmt -w ."
	@echo "  migrate      apply SQL migrations (requires golang-migrate)"

tidy:
	$(GO) mod tidy

build: build-api build-worker

build-api:
	@mkdir -p $(BIN_DIR)
	$(GO) build $(BUILD_FLAGS) -o $(API_BIN) ./cmd/api

build-worker:
	@mkdir -p $(BIN_DIR)
	$(GO) build $(BUILD_FLAGS) -o $(WORKER_BIN) ./cmd/worker

run-api:
	$(GO) run ./cmd/api

run-worker:
	$(GO) run ./cmd/worker

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

fmt:
	gofmt -w .

# Requires: go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
# DATABASE_URL must be exported (read from .env via dotenv).
migrate:
	@set -a; [ -f .env ] && . ./.env; set +a; \
		migrate -path ./migrations -database "$$DATABASE_URL" up
