.PHONY: db-up db-down db-stop db-logs migrate migrate-down api web test build

db-up:
	docker compose --env-file .env -f infra/compose.yaml up -d --wait

db-stop:
	docker compose --env-file .env -f infra/compose.yaml stop

db-down:
	docker compose --env-file .env -f infra/compose.yaml down

db-logs:
	docker compose --env-file .env -f infra/compose.yaml logs -f postgres

migrate:
	cd server && set -a && . ../.env && set +a && go run ./cmd/migrate up

migrate-down:
	cd server && set -a && . ../.env && set +a && go run ./cmd/migrate down

api:
	cd server && set -a && . ../.env && set +a && go run ./cmd/synchub

web:
	cd webapp && npm run dev

test:
	cd server && go test ./...
	cd webapp && npm run build

build:
	cd server && go build ./cmd/synchub ./cmd/migrate
	cd webapp && npm run build
