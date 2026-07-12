-include .env

MIGRATIONS_DIR=./migrations

.PHONY: db-up db-down run fmt tidy test migrate-up migrate-down migrate-status migrate-reset

db-up:
	docker compose -f ../../deployments/docker-compose.yaml up -d wallet-postgres

db-down:
	docker compose -f ../../deployments/docker-compose.yaml stop wallet-postgres

# db-reset:
# 	docker compose -f ../../deployments/docker-compose.yaml down -v wallet-postgres
# 	docker compose -f ../../deployments/docker-compose.yaml up -d wallet-postgres


migrate-up:
	goose -dir $(MIGRATIONS_DIR) postgres "$(DB_URL)" up

migrate-down:
	goose -dir $(MIGRATIONS_DIR) postgres "$(DB_URL)" down

migrate-status:
	goose -dir $(MIGRATIONS_DIR) postgres "$(DB_URL)" status

migrate-reset:
	goose -dir $(MIGRATIONS_DIR) postgres "$(DB_URL)" reset

run:
	go run ./cmd

fmt:
	go fmt ./...

tidy:
	go mod tidy

test:
	go test ./...
