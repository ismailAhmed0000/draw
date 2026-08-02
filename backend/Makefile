.PHONY: run build test test-integration sqlc-generate migrate-up migrate-down docker-up docker-down

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

test:
	go test ./...

test-integration:
	go test -tags=integration ./...

sqlc-generate:
	sqlc generate

migrate-up:
	migrate -path migrations -database "$$DATABASE_URL" up

migrate-down:
	migrate -path migrations -database "$$DATABASE_URL" down 1

docker-up:
	docker compose up --build

docker-down:
	docker compose down
