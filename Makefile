IMAGE ?= go-everywhere:dev

-include .env
PORT ?= 8080
export PORT

.PHONY: dev docker-build docker-run

dev:
	go run .

docker-build:
	docker build --tag $(IMAGE) .

docker-run:
	docker run --rm --pull=never --publish $(PORT):$(PORT) --env PORT=$(PORT) $(IMAGE)
