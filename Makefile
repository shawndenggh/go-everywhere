ATLAS ?= mise exec -- atlas
ENV_FILE ?= .env
LOCAL_COMPOSE = docker compose -f docker-compose.local.yaml
DB_COMPOSE = docker compose -f docker-compose.db.yaml

-include $(ENV_FILE)
.EXPORT_ALL_VARIABLES:

.PHONY: env install db db-down db-diff db-migrate dev test docker-build docker-run docker-down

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
