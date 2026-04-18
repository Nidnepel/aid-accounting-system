APP_BIN := ./bin/aid-accounting-system

.PHONY: build run test compose-up compose-down compose-logs

build:
	go build -o $(APP_BIN) ./cmd/server

run:
	go run ./cmd/server

test:
	go test ./...

compose-up:
	docker compose up --build

compose-down:
	docker compose down

compose-logs:
	docker compose logs -f
