.PHONY: up down dev test lint fmt migrate seed refresh

up:
	docker compose up -d postgres

down:
	docker compose down

dev:
	laravel dev

test:
	go test -race ./...
	npm run types:check

lint:
	go vet ./...
	golangci-lint run
	npm run check

fmt:
	gofmt -w .
	npm run check:fix

migrate:
	go run . migrate

seed:
	go run . db:seed

refresh:
	go run . weather:refresh
