.PHONY: help fmt fmt-check vet test cover build run docker-build up down

BACKEND := backend

help: ## List targets
	@grep -E '^[a-z-]+:.*##' $(MAKEFILE_LIST) | sed 's/:.*## /\t/'

fmt: ## Format all Go code
	cd $(BACKEND) && gofmt -w .

fmt-check: ## Fail if any Go file is not formatted
	@cd $(BACKEND) && test -z "$$(gofmt -l .)" || (gofmt -l .; echo "run 'make fmt'"; exit 1)

vet: ## Static checks
	cd $(BACKEND) && go vet ./...

test: ## Unit + end-to-end tests with the race detector
	cd $(BACKEND) && go test -race -count=1 ./...

cover: ## Coverage summary
	cd $(BACKEND) && go test -count=1 -coverprofile=/tmp/coverage.out ./... && go tool cover -func=/tmp/coverage.out | tail -n 1

build: ## Build the server binary into backend/bin
	cd $(BACKEND) && CGO_ENABLED=0 go build -trimpath -o bin/server ./cmd/server

run: ## Run locally (reads backend/.env or the environment)
	cd $(BACKEND) && go run ./cmd/server

docker-build: ## Build the backend image
	docker build -t food-recipe-backend $(BACKEND)

up: ## Start Postgres, Hasura and the backend (needs .env)
	docker compose up --build -d

down: ## Stop the stack
	docker compose down
