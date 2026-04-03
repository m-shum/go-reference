.PHONY: start start-backend stop build logs test-backend test-integration test-all test-frontend

COMPOSE_ENV_FILE := --env-file backend/.env

# Start containers; rebuild images so backend matches this repo (needed after route/handler changes)
start:
	docker compose $(COMPOSE_ENV_FILE) up -d --build

# Start backend and db only (no frontend, adminer, or backend-test)
start-backend:
	docker compose $(COMPOSE_ENV_FILE) up -d --build backend

# Stop and remove containers
stop:
	docker compose $(COMPOSE_ENV_FILE) down

# Rebuild and start (Use this after changing Go code)
build:
	docker compose $(COMPOSE_ENV_FILE) up --build -d

# View real-time logs for the backend
logs:
	docker compose $(COMPOSE_ENV_FILE) logs -f backend

# Run all Go unit tests locally
test-backend:
	cd backend && go test -v ./...

# Run repository integration tests locally (requires Docker Desktop to be running; testcontainers spins up a Postgres container automatically)
test-integration:
	cd backend && go test -tags integration -v ./internal/repository/...

# Run all backend tests (unit + integration)
test-all: test-backend test-integration

# Run Vitest/Nuxt tests (if you add them later)
test-frontend:
	docker exec -it classifieds-app-frontend-1 npm test