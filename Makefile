include .env
export

export PROJECT_ROOT=$(shell pwd)

.PHONY: tidy
tidy:
	@echo "Tidying up the project..." && \
	go mod tidy && \
	echo "✓ Project tidied up successfully."

.PHONY: api-run
api-run:
	@export LOGGER_DIR=$(PROJECT_ROOT)/out/logs && \
	go mod tidy && \
	go run cmd/api/main.go

.PHONY: postgres-up
postgres-up:
	@docker compose up -d postgres

.PHONY: postgres-down
postgres-down:
	@docker compose down postgres

.PHONY: postgres-clean-up
postgres-clean-up: confirm
	@echo "Destroying all containers and wiping database..." && \
	docker-compose down -v --remove-orphans postgres && \
	echo "✓ Clean slate achieved. Run 'make postgres-up' to start fresh."

.PHONY: postgres-migrations-up
postgres-migrations-up:
	@GOOSE_COMMAND="up" docker compose run --rm postgres-migrations

.PHONY: postgres-migrations-down
postgres-migrations-down: confirm
	@echo "Rolling back all migrations..." && \
	GOOSE_COMMAND="down" docker compose run --rm postgres-migrations

.PHONY: postgres-proxy-up
postgres-proxy-up:
	@docker compose --profile debug up -d postgres-proxy

.PHONY: postgres-proxy-down
postgres-proxy-down:
	@docker compose rm -s -v postgres-proxy


.PHONY: confirm
confirm:
	@printf "\033[1;31m  WARNING: This is a destructive action. Are you sure you want to proceed? [y/N]: \033[0m"; \
	read ans; \
	if [ "$$ans" != "y" ] && [ "$$ans" != "Y" ]; then \
		echo "Aborted by user."; \
		exit 1; \
	fi;