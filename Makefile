-include .env
export

DB_URL = postgres://$(DB_USERNAME):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=disable
COMPOSE = docker compose --env-file .env -f deploy/docker-compose.yml

VERSION ?= v0.1.0
BUILD_TIME := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")

.PHONY: up down reset db-up db-down run-api build test

up:
	$(COMPOSE) up -d

down:
	$(COMPOSE) down

# удаляет volume с данными БД
reset:
	$(COMPOSE) down -v

db-up:
	migrate -database "$(DB_URL)" -path sql/migrations up

db-down:
	migrate -database "$(DB_URL)" -path sql/migrations down

run-api:
	go run ./cmd/api

build:
	go build -ldflags "-X main.version=$(VERSION) -X main.buildTime=$(BUILD_TIME)" -o bin/api ./cmd/api

test:
	go vet ./...
	go test ./...
