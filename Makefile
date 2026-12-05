.PHONY: up down logs test lint

up:
	docker compose up --build -d

down:
	docker compose down -v

logs:
	docker compose logs -f

test:
	cd backend && go test ./... -race
	cd simulator && go test ./... -race
	cd frontend && npm test -- --run

lint:
	cd backend && golangci-lint run ./...
	cd simulator && golangci-lint run ./...
	cd frontend && npm run lint
