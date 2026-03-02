.PHONY: dev backend frontend qdrant seed build clean help

## Start everything: Qdrant + Go backend + React frontend
dev:
	@echo "🚀 Starting IT Trends RAG..."
	@make qdrant &
	@sleep 3
	@make backend &
	@make frontend

## Start Qdrant via Docker Compose
qdrant:
	docker compose up -d

## Start Go backend
backend:
	@echo "🐹 Starting Go backend on :8080..."
	cd backend && go run ./cmd/server/main.go

## Start React frontend
frontend:
	@echo "⚛️  Starting React frontend on :5173..."
	cd frontend && npm run dev

## Install frontend dependencies
install:
	cd frontend && npm install

## Re-seed documents into Qdrant (wipes existing data)
seed:
	cd backend && FORCE_SEED=true go run ./cmd/server/main.go

## Build Go backend binary
build-backend:
	cd backend && go build -o bin/server ./cmd/server/main.go
	@echo "✅ Backend binary at backend/bin/server"

## Build React frontend for production
build-frontend:
	cd frontend && npm run build
	@echo "✅ Frontend built at frontend/dist/"

## Build everything
build: build-backend build-frontend

## Run Go static analysis
vet:
	cd backend && go vet ./...

## Stop Qdrant
stop:
	docker compose down

## Clean build artifacts
clean:
	rm -rf backend/bin frontend/dist

## Help
help:
	@grep -E '^##' Makefile | sed 's/## //'
