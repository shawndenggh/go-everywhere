ATLAS ?= mise exec -- atlas
ENV_FILE ?= .env
LOAD_ENV = set -a; . "$(abspath $(ENV_FILE))"; set +a
LOCAL_COMPOSE = docker compose -f docker-compose.local.yaml
DB_COMPOSE = docker compose -f docker-compose.db.yaml

.PHONY: env install fmt-check db db-down db-diff db-migrate db-migrate-status db-migration-build dev test docker-build docker-run docker-down

env:
	@test -f "$(ENV_FILE)" || cp .env.example "$(ENV_FILE)"

install:
	mise install
	mise exec -- go mod download

fmt-check:
	@unformatted="$$(gofmt -l $$(git ls-files '*.go'))"; \
		if test -n "$$unformatted"; then \
			echo "These Go files need formatting:"; \
			echo "$$unformatted"; \
			exit 1; \
		fi

db: env
	@docker network inspect go-everywhere >/dev/null 2>&1 || docker network create go-everywhere >/dev/null
	$(LOAD_ENV); $(DB_COMPOSE) up --detach --wait

db-down: env
	$(LOAD_ENV); $(DB_COMPOSE) down --volumes

db-diff: env
	@set -e; \
		printf "Migration name: "; \
		read -r name; \
		test -n "$$name" || { echo "migration name is required"; exit 1; }; \
		$(MAKE) --no-print-directory db; \
		$(LOAD_ENV); \
		dev_database="go_everywhere_dev_$$(date +%s)_$$$$"; \
		cleanup() { \
			$(DB_COMPOSE) exec -T postgres sh -ec 'dropdb --if-exists --force -U "$$POSTGRES_USER" "$$1"' -- "$$dev_database" >/dev/null 2>&1 || true; \
		}; \
		trap cleanup EXIT HUP INT TERM; \
		$(DB_COMPOSE) exec -T postgres sh -ec 'createdb -U "$$POSTGRES_USER" "$$1"' -- "$$dev_database"; \
		$(ATLAS) migrate diff "$$name" --env local --var "dev_database=$$dev_database"

db-migrate: env
	$(LOAD_ENV); $(ATLAS) migrate apply --env local

db-migrate-status: env
	$(LOAD_ENV); $(ATLAS) migrate status --env local

db-migration-build:
	docker build --file migrations/Dockerfile --tag db-migration:dev .

dev: db db-migrate
	$(LOAD_ENV); mise exec -- go run .

test: db db-migrate
	$(LOAD_ENV); mise exec -- go test ./...

docker-build:
	docker build --tag go-everywhere:dev .

docker-run: db db-migrate
	$(LOAD_ENV); $(LOCAL_COMPOSE) up --detach api

docker-down: env
	$(LOAD_ENV); $(LOCAL_COMPOSE) down
