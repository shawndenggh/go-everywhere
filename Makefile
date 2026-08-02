IMAGE ?= go-everywhere:dev

-include .env
ATLAS_DEV_DATABASE_URL ?= postgres://go_everywhere:go_everywhere@localhost:5432/go_everywhere_dev?sslmode=disable
COOKIE_SECURE ?= false
CORS_ALLOWED_ORIGINS ?= http://localhost:3000
DATABASE_URL ?= postgres://go_everywhere:go_everywhere@localhost:5432/go_everywhere?sslmode=disable
NAME ?= schema_change
PORT ?= 8080
POSTGRES_PORT ?= 5432
export ATLAS_DEV_DATABASE_URL COOKIE_SECURE CORS_ALLOWED_ORIGINS DATABASE_URL IMAGE PORT POSTGRES_PORT

.PHONY: env install db-up atlas-diff migrate dev test docker-build docker-run docker-down

env:
	@test -f .env || cp .env.example .env

install:
	mise install
	mise exec -- go mod download

db-up:
	docker compose -f docker-compose.local.yaml up --detach --wait postgres

atlas-diff: db-up
	mise exec -- atlas migrate diff $(NAME) --env gorm

migrate:
	mise exec -- atlas migrate apply --env gorm

dev: db-up migrate
	mise exec -- go run .

test: db-up migrate
	TEST_DATABASE_URL="$(DATABASE_URL)" mise exec -- go test ./...

docker-build:
	docker build --tag $(IMAGE) .

docker-run: db-up migrate
	docker compose -f docker-compose.local.yaml up --detach api

docker-down:
	docker compose -f docker-compose.local.yaml down
