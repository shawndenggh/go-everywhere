IMAGE ?= go-everywhere:dev

-include .env
PORT ?= 8080
export IMAGE PORT

.PHONY: env install dev test docker-build docker-run docker-down

env:
	@test -f .env || cp .env.example .env

install:
	mise install
	mise exec -- go mod download

dev:
	mise exec -- go run .

test:
	mise exec -- go test ./...

docker-build:
	docker build --tag $(IMAGE) .

docker-run:
	docker compose -f docker-compose.local.yaml up --detach

docker-down:
	docker compose -f docker-compose.local.yaml down
