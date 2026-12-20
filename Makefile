# Go-Ent-Relationships Makefile
# Usage: make <target>

.PHONY: help tidy run test vet generate fmt lint migrate-up migrate-down clean

# Default target
help:
	@echo "Available targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

# Go commands
GO        := go
GOFMT     := gofmt
GOVET     := go vet
GOTEST    := go test
GOMOD     := go mod

# Ent code generator - uses version from go.mod via module cache
# -mod=mod forces module-aware mode (ignores vendor, uses go.mod)
ENTGEN    := $(GO) run -mod=mod entgo.io/ent/cmd/ent

# Directories
ENT_DIR   := ./ent
SCHEMA_DIR:= ./ent/schema

# -----------------------------------------------------------------------------
# Development workflow
# -----------------------------------------------------------------------------

tidy: ## Run go mod tidy
	$(GOMOD) tidy

fmt: ## Format code with gofmt
	$(GOFMT) -w .

vet: ## Run go vet
	$(GOVET) ./...

lint: ## Run golangci-lint (if installed)
	@which golangci-lint > /dev/null && golangci-lint run ./... || echo "golangci-lint not installed, skipping"

# -----------------------------------------------------------------------------
# Ent code generation
# -----------------------------------------------------------------------------

generate: ## Generate Ent code from schema (uses version from go.mod)
	@echo "Generating Ent code..."
	cd $(ENT_DIR) && $(ENTGEN) generate ./schema

generate-watch: ## Watch schema files and regenerate (requires entr)
	@which entr > /dev/null || (echo "Install entr: brew install entr / apt install entr" && exit 1)
	ls $(SCHEMA_DIR)/*.go | entr -c make generate

# -----------------------------------------------------------------------------
# Build & Run
# -----------------------------------------------------------------------------

build: ## Build the binary
	$(GO) build -o bin/ent-relationships .

run: generate ## Run the demo (regenerates first)
	$(GO) run main.go

run-fast: ## Run without regenerating
	$(GO) run main.go

# -----------------------------------------------------------------------------
# Testing
# -----------------------------------------------------------------------------

test: generate ## Run all tests (generates first)
	$(GOTEST) -v ./...

test-short: generate ## Run tests without verbose output
	$(GOTEST) ./...

test-race: generate ## Run tests with race detector
	$(GOTEST) -race ./...

test-cover: generate ## Run tests with coverage
	$(GOTEST) -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

test-bench: generate ## Run benchmarks
	$(GOTEST) -bench=. -benchmem ./...

# -----------------------------------------------------------------------------
# Database / Migration (using Atlas or Ent's built-in)
# -----------------------------------------------------------------------------

migrate-create: ## Create a new migration file (requires atlas)
	@which atlas > /dev/null || (echo "Install Atlas: https://atlasgo.io" && exit 1)
	atlas migrate diff --env local

migrate-up: ## Apply migrations (requires atlas)
	@which atlas > /dev/null || (echo "Install Atlas: https://atlas.go" && exit 1)
	atlas migrate apply --env local

migrate-down: ## Rollback last migration (requires atlas)
	@which atlas > /dev/null || (echo "Install Atlas: https://atlasgo.io" && exit 1)
	atlas migrate down --env local

migrate-status: ## Show migration status (requires atlas)
	@which atlas > /dev/null || (echo "Install Atlas: https://atlasgo.io" && exit 1)
	atlas migrate status --env local

# -----------------------------------------------------------------------------
# Cleanup
# -----------------------------------------------------------------------------

clean: ## Clean generated files and build artifacts
	rm -rf bin/
	rm -f coverage.out coverage.html
	rm -f ent/*.sqlite3
	rm -f ent/*.db
	rm -f *.db *.db-shm *.db-wal
	# Note: Does not remove generated Ent code in ent/*.go

reset-db: ## Remove the SQLite database file for a fresh start
	rm -f *.db *.db-shm *.db-wal
	@echo "Database removed. Run 'make run' to recreate it."

clean-all: clean ## Clean everything including generated Ent code
	# Remove all generated code under ent/ except schema/ (source of truth) and generate.go
	find ent/ -mindepth 1 \( -name schema -o -name generate.go \) -prune -o -exec rm -rf {} +
	# Keep: ent/schema/, ent/generate.go

# -----------------------------------------------------------------------------
# CI / Quality Gates
# -----------------------------------------------------------------------------

ci: tidy generate fmt vet test-race ## Full CI pipeline

check: tidy fmt vet test ## Quick pre-commit check

# -----------------------------------------------------------------------------
# Helpers
# -----------------------------------------------------------------------------

install-tools: ## Install development tools (pins versions in go.mod via tools.go)
	$(GO) get -tool entgo.io/ent/cmd/ent@latest
	$(GO) get -tool github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	$(GO) mod tidy
	@echo "Install Atlas manually: https://atlasgo.io"

schema-graph: ## Generate schema graph (requires graphviz)
	@which dot > /dev/null || (echo "Install graphviz" && exit 1)
	cd $(ENT_DIR) && $(ENTGEN) generate ./schema --feature=graphviz
	@echo "Graph generated in ent/graph.svg"

# -----------------------------------------------------------------------------
# Convenience aliases
# -----------------------------------------------------------------------------

g: generate
t: test
tv: test-race
tc: test-cover
r: run
rf: run-fast
c: check
