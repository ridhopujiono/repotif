.PHONY: dev seed seed-1000 seed-clean build test vet lint sqlc migrate-up migrate-down db-up db-down web-dev web-build

APP_NAME := repotif-api
MIGRATIONS_DIR := ./migrations
DATABASE_URL ?= postgres://repotif:repotif_dev_password@localhost:5432/repotif?sslmode=disable

dev:
	go run ./cmd/api

seed:
	go run ./cmd/seed

seed-1000:
	go run ./cmd/seed -count=1000

seed-clean:
	go run ./cmd/seed -clean

build:
	go build -o bin/$(APP_NAME) ./cmd/api

test:
	go test -v -race ./...

vet:
	go vet ./...

lint:
	golangci-lint run

sqlc:
	sqlc generate

migrate-up:
	migrate -path $(MIGRATIONS_DIR) -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path $(MIGRATIONS_DIR) -database "$(DATABASE_URL)" down 1

db-up:
	docker compose up -d postgres

db-down:
	docker compose down

web-dev:
	cd web && npm run dev

web-build:
	cd web && npx tsc --noEmit && npm run build
