.PHONY: help build run stop clean test docker-up docker-down docker-logs load-test

help:
	@echo "Money Transfer Service - Available Commands"
	@echo "============================================"
	@echo "make build          - Build the project"
	@echo "make run            - Run API and Worker locally"
	@echo "make run-api        - Run API server only"
	@echo "make run-worker     - Run Worker only"
	@echo "make stop           - Stop all running services"
	@echo "make clean          - Clean build artifacts"
	@echo "make docker-up      - Start services with Docker Compose"
	@echo "make docker-down    - Stop Docker Compose services"
	@echo "make docker-logs    - View Docker Compose logs"
	@echo "make load-test      - Run load test (requires 'hey' tool)"
	@echo "make test           - Run tests"

build:
	@echo "Building project..."
	go build -o bin/api ./cmd/api
	go build -o bin/worker ./cmd/worker
	@echo "Build complete"

run: build
	@echo "Starting services..."
	@echo "Make sure PostgreSQL and Redis are running"
	@echo "Starting API on :8080..."
	./bin/api &
	@echo "Starting Worker..."
	./bin/worker &

run-api: build
	@echo "Starting API on :8080..."
	./bin/api

run-worker: build
	@echo "Starting Worker..."
	./bin/worker

stop:
	@echo "Stopping services..."
	pkill -f "./bin/api" || true
	pkill -f "./bin/worker" || true
	@echo "Services stopped"

clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	go clean
	@echo "Clean complete"

docker-up:
	@echo "Starting Docker Compose services..."
	docker-compose up -d
	@echo "Services started. API available at http://localhost:8080"
	@echo "Waiting for services to be ready..."
	sleep 5

docker-down:
	@echo "Stopping Docker Compose services..."
	docker-compose down

docker-logs:
	docker-compose logs -f

docker-rebuild:
	@echo "Rebuilding Docker images..."
	docker-compose down
	docker-compose build --no-cache
	docker-compose up -d

load-test:
	@echo "Running load test (100 requests, 10 concurrent)..."
	@echo "Make sure API is running on :8080"
	@command -v hey >/dev/null 2>&1 || { echo "Installing 'hey' tool..."; go install github.com/rakyll/hey@latest; }
	hey -n 100 -c 10 -m POST -d '{"amount":1000}' http://localhost:8080/transfer

test:
	@echo "Running tests..."
	go test -v ./...

fmt:
	@echo "Formatting code..."
	go fmt ./...

lint:
	@echo "Running linter..."
	@command -v golangci-lint >/dev/null 2>&1 || { echo "Installing golangci-lint..."; go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest; }
	golangci-lint run ./...
