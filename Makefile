# Kratos Fiber Layout Backend Makefile


# Default target
.PHONY: help
help: ## Show this help message
	@echo "Available commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'

.PHONY: run
# Development
run: ## Run the application
	go run ./cmd -conf ./configs/config.yaml

.PHONY: build
build: ## Build the application
	mkdir -p bin/ && \
	cd cmd && \
	go generate ./... && \
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o ../bin/server .

.PHONY: clean
clean: ## Clean build artifacts
	rm -rf bin/
	rm -rf uploads/
	go clean


.PHONY: deps
# Dependencies
deps: ## Download dependencies
	go mod download
	go mod tidy

.PHONY: install-tools
# Development tools
install-tools: ## Install development tools
	go install entgo.io/ent/cmd/ent@latest

.PHONY: docker-dev-up
docker-dev-up: ## Run Docker container
	docker compose -f docker-compose.dev.yml up -d

.PHONY: docker-dev-down
docker-dev-down: ## Stop Docker container
	docker compose -f docker-compose.dev.yml down


.PHONY: lint
# Linting (optional - install golangci-lint first)
lint: ## Run linter
	golangci-lint run

.PHONY: lint-install-linux
lint-install-linux: ## Install golangci-lint for linux
	curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/HEAD/install.sh | sh -s -- -b $(go env GOPATH)/bin v2.3.1
	@echo "golangci-lint version: $(shell golangci-lint --version)"
	
.PHONY: lint-install-mac
lint-install-mac: ## Install golangci-lint for mac
	brew install golangci-lint
	brew upgrade golangci-lint
	@echo "golangci-lint version: $(shell golangci-lint --version)"


.PHONY: fmt
# Format code
fmt: ## Format Go code
	go fmt ./...

.PHONY: ent-gen
ent-gen: ## Generate Ent code, example: make ent-gen init=true(default is false)
	# Run go mod tidy unless 'init' is explicitly set to 'true'.
	@if [ "$(init)" != "true" ]; then \
		echo "tidying dependencies..."; \
		go mod tidy; \
	fi
	@echo "generating ent code..."
	@cd internal/domain/entity && go generate ./ent
	@echo "ent code generated successfully"
	@if [ "$(init)" = "true" ]; then \
		echo "tidying dependencies..."; \
		go mod tidy; \
	fi

.PHONY: ent-new
ent-new: ## Generate new Ent code, example: make ent-new name=TestEntity
	cd internal/domain/entity && \
	ent new $(name)
	@echo "file generated: internal/domain/entity/ent/schema/$(shell echo $(name) | tr '[:upper:]' '[:lower:]').go"

.PHONY: wire
wire: ## Generate Wire code
	cd cmd && wire


.PHONY: migrate-diff
migrate-diff: ## Generate migration diff, example: make migrate-diff name=create_user_table
	@if [ -z "$(name)" ]; then \
		echo "Usage: make migrate-diff name=<migration_name>"; \
		exit 1; \
	fi
	cd internal/domain/entity && \
	atlas migrate diff $(name) \
      --dir "file://ent/migrate/migrations" \
      --to "ent://ent/schema" \
      --dev-url "docker://postgres/15/test?search_path=public"

.PHONY: migrate-apply
migrate-apply: ## Apply migration, example: make migrate-apply url=docker://postgres/15/test?search_path=public
	@if [ -z "$(url)" ]; then \
		echo "Usage: make migrate-apply url=<database_url>"; \
		exit 1; \
	fi
	cd internal/domain/entity && \
	atlas migrate apply \
      --dir "file://ent/migrate/migrations" \
      --url "$(url)"

.PHONY: migrate-status
migrate-status: ## Show migration status, example: make migrate-status url=docker://postgres/15/test?search_path=public
	@if [ -z "$(url)" ]; then \
		echo "Usage: make migrate-status url=<database_url>"; \
		exit 1; \
	fi
	cd internal/domain/entity && \
	atlas migrate status \
      --dir "file://ent/migrate/migrations" \
      --url "$(url)"

.PHONY: migrate-hash
migrate-hash: ## Show migration hash, example: make migrate-hash url=docker://postgres/15/test?search_path=public
	@cd internal/domain/entity && \
	atlas migrate hash \
      --dir "file://ent/migrate/migrations"
	@echo "migration hash applied successfully"

.PHONY: migrate-validate
migrate-validate: ## Validate migration, example: make migrate-validate url=docker://postgres/15/test?search_path=public
	cd internal/domain/entity && \
	atlas migrate validate \
		--dir "file://ent/migrate/migrations" \
		--dev-url "docker://postgres/15/test?search_path=public"
