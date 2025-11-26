.PHONY: build run test compose-up compose-down migrate

build:
	go build -v ./cmd/server

run:
	go run ./cmd/server

test:
	go test ./... -v

compose-up:
	docker-compose up -d

compose-down:
	docker-compose down -v

migrate:
	go run ./cmd/migrate
