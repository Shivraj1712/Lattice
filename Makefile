.PHONY: tidy backend frontend vet build mocks up down

tidy:
	cd backend && go mod tidy

backend:
	cd backend && go run ./cmd/api/main.go

frontend:
	cd frontend && npm run dev

vet:
	cd backend && go vet ./...

build:
	cd backend && go build -o bin/api ./cmd/api
	cd frontend && npm run build

mocks:
	cd backend && mockery

up:
	docker compose up --build

down:
	docker compose down

