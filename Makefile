.PHONY: help build run test clean docker-build docker-up docker-down migrate

help:
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build:
	go build -o server cmd/server/main.go

run:
	go run cmd/server/main.go

test:
	go test -v -cover ./...

test-coverage:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

clean:
	rm -f server
	rm -f coverage.out coverage.html
	go clean

deps:
	go mod download
	go mod tidy

docker-build:
	docker build -t pt-xyz-backend:latest -f docker/Dockerfile .

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f backend

migrate:
	psql -h localhost -U postgres -d pt_xyz_db -f migrations/001_init_schema.sql

lint:
	golangci-lint run

fmt
	go fmt ./...

vet:
	go vet ./...

security-check:
	gosec ./...