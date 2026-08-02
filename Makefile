IMAGE ?= go-everywhere:dev
ATLAS ?= mise exec -- atlas
ENV_FILE ?= .env
LOCAL_COMPOSE = docker compose -f docker-compose.local.yaml
DB_COMPOSE = docker compose -f docker-compose.db.yaml

-include $(ENV_FILE)
ATLAS_DEV_DATABASE_URL ?= postgres://go_everywhere:go_everywhere@localhost:5432/go_everywhere_dev?sslmode=disable
COOKIE_SECURE ?= false
CORS_ALLOWED_ORIGINS ?= http://localhost:3000
DATABASE_URL ?= postgres://go_everywhere:go_everywhere@localhost:5432/go_everywhere?sslmode=disable
DOCKER_NETWORK ?= go-everywhere-local-network
NAME ?= schema_change
PORT ?= 8080
POSTGRES_PORT ?= 5432
TEST_DATABASE_URL ?= $(DATABASE_URL)
export ATLAS_DEV_DATABASE_URL COOKIE_SECURE CORS_ALLOWED_ORIGINS DATABASE_URL DOCKER_NETWORK IMAGE PORT POSTGRES_PORT TEST_DATABASE_URL

.PHONY: env install db db-down db-diff db-migrate atlas-diff migrate dev test docker-build docker-run docker-down

env:
	@test -f "$(ENV_FILE)" || cp .env.example "$(ENV_FILE)"

install:
	mise install
	mise exec -- go mod download

db: env
	@docker network inspect "$(DOCKER_NETWORK)" >/dev/null 2>&1 || docker network create "$(DOCKER_NETWORK)" >/dev/null
	$(DB_COMPOSE) up --detach --wait

db-down:
	$(DB_COMPOSE) down --volumes

db-diff: db
	$(ATLAS) migrate diff $(NAME) --env gorm

db-migrate: env
	$(ATLAS) migrate apply --env gorm

atlas-diff: db-diff

migrate: db-migrate

dev: db db-migrate
	mise exec -- go run .

test: db db-migrate
	TEST_DATABASE_URL="$(DATABASE_URL)" mise exec -- go test ./...

docker-build:
	docker build --tag $(IMAGE) .

docker-run: db db-migrate
	$(LOCAL_COMPOSE) up --detach api

docker-down:
	$(LOCAL_COMPOSE) down
