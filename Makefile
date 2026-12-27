.PHONY: generate test test-unit test-integration api web migrate-up migrate-down docker-up docker-down docs erd walkthrough

export PATH := $(HOME)/go/bin:/opt/homebrew/bin:$(PATH)

DATABASE_URL ?= postgres://bikeup:bikeup@127.0.0.1:5433/bikeup?sslmode=disable
JWT_SECRET ?= local-dev-secret-change-me

generate:
	buf generate
	sqlc generate

test-unit:
	go test ./internal/auth ./internal/maintenance ./internal/seed ./internal/rpcvalidate ./internal/logging ./internal/config

test-integration:
	DATABASE_URL=$(DATABASE_URL) go test ./internal/service -count=1

test: test-unit test-integration
	cd web && npm test

migrate-up:
	DATABASE_URL=$(DATABASE_URL) go run ./cmd/migrate up

migrate-down:
	DATABASE_URL=$(DATABASE_URL) go run ./cmd/migrate down

api:
	DATABASE_URL=$(DATABASE_URL) JWT_SECRET=$(JWT_SECRET) GOOGLE_DEV_MODE=1 LOG_LEVEL=$${LOG_LEVEL:-debug} LOG_FORMAT=$${LOG_FORMAT:-text} go run ./cmd/api

web:
	cd web && GRPC_ADDR=127.0.0.1:9090 PROTO_DIR=$(PWD)/proto npm run dev

docker-up:
	docker compose up --build -d

docker-down:
	docker compose down

docs:
	./scripts/generate-api-docs.sh

erd:
	./scripts/generate-erd.sh

walkthrough:
	cd web && node scripts/walkthrough.mjs
