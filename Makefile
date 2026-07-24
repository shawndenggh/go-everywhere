GO ?= go

.PHONY: run format fmt-check vet test build check docker-build up down

run:
	$(GO) run ./cmd/api

format:
	gofmt -w ./cmd ./internal

fmt-check:
	@files="$$(gofmt -l ./cmd ./internal)"; \
	if [ -n "$$files" ]; then \
		echo "The following files need formatting:"; \
		echo "$$files"; \
		exit 1; \
	fi

vet:
	$(GO) vet ./...

test:
	$(GO) test -race ./...

build:
	mkdir -p bin
	$(GO) build -trimpath -o bin/api ./cmd/api

check: fmt-check vet test build

docker-build:
	docker build --tag go-everywhere:local .

up:
	docker compose up --build

down:
	docker compose down
