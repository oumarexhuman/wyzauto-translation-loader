DATABASE_URL ?= postgres://wyz:wyz@localhost:5433/wyz?sslmode=disable
export DATABASE_URL

.PHONY: test unit up down tidy fmt

unit:
	go test -race ./...

up:
	docker compose up -d --wait

down:
	docker compose down -v

test: up
	go test -race -tags=integration ./...; status=$$?; docker compose down -v; exit $$status

tidy:
	go mod tidy

fmt:
	gofmt -w .
