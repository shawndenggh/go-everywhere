IMAGE ?= go-everywhere:dev

-include .env
export PORT

.PHONY: dev build-image

dev:
	go run .

build-image:
	docker build --tag $(IMAGE) .
