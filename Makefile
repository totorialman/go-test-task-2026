.PHONY: up test-unit test-integration test

DB_USER=myuser
DB_PASS=mypassword
DB_NAME=test_db
PORT_WALLET=5433
PORT_EXCHANGER=5432
MIGRATIONS_WALLET=gw-currency-wallet/migrations
MIGRATIONS_EXCHANGER=gw-exchanger/migrations

up:
	docker compose up --build -d
	@until docker exec my-postgres-wallet pg_isready -U $(DB_USER) -d $(DB_NAME) > /dev/null 2>&1; do \
		sleep 1; \
	done
	@until docker exec my-postgres-exchanger pg_isready -U $(DB_USER) -d $(DB_NAME) > /dev/null 2>&1; do \
		sleep 1; \
	done
	goose -dir $(MIGRATIONS_WALLET) postgres "host=localhost port=$(PORT_WALLET) user=$(DB_USER) password=$(DB_PASS) dbname=$(DB_NAME) sslmode=disable" up
	goose -dir $(MIGRATIONS_EXCHANGER) postgres "host=localhost port=$(PORT_EXCHANGER) user=$(DB_USER) password=$(DB_PASS) dbname=$(DB_NAME) sslmode=disable" up

test-unit:
	go test -v ./gw-currency-wallet/internal/service/... -tags=unit
	go test -v ./gw-currency-wallet/internal/handler/... -tags=unit

test-integration:
	RUN_INTEGRATION=1 go test -v ./gw-currency-wallet/internal/storage/... -tags=integration -timeout 10m
