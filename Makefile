.PHONY: run test test-unit lint proto mocks up down logs migrate

run:
	go run ./cmd/marketplace-integration-service

test:
	go test ./...

test-unit:
	go test -race ./internal/...

lint:
	go vet ./...

proto:
	protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative api/proto/mis/v1/integration.proto

mocks:
	mockery --dir internal/service --name StateRepository --output test/mocks --outpkg mocks
	mockery --dir internal/service --name IdempotencyStore --output test/mocks --outpkg mocks
	mockery --dir internal/service --name EventPublisher --output test/mocks --outpkg mocks

up:
	docker compose up -d

down:
	docker compose down -v

logs:
	docker compose logs -f marketplace-integration-service

migrate:
	psql "$$DATABASE_URL" -f migrations/001_init.sql
