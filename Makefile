.PHONY: test-integration help fmt fmt-check vet test cover build run docker-build up down fe-install fe-dev fe-check fe-test fe-build fe-docker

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

test-integration: ## Schema + permission tests against a throwaway Hasura (needs Docker)
	./hasura/test-integration.sh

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

# ---- frontend (Vue) ----
FRONTEND := frontend

fe-install: ## Install frontend dependencies
	cd $(FRONTEND) && npm ci

fe-dev: ## Frontend dev server on :3000 (needs Hasura on :8080)
	cd $(FRONTEND) && npm run dev

fe-check: ## Frontend codegen is current, typecheck and lint
	cd $(FRONTEND) && npm run codegen && git diff --exit-code -- src/gql && npm run typecheck && npm run lint

fe-test: ## Frontend tests (fast unit tests, then the Nuxt-environment tests)
	cd $(FRONTEND) && npm test

fe-build: ## Production build of the frontend
	cd $(FRONTEND) && npm run build

fe-docker: ## Build the frontend image
	docker build -t food-recipe-frontend $(FRONTEND)
