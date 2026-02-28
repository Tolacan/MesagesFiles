.PHONY: run build test lint clean docker-up docker-down

run:
	go run cmd/server/main.go

build:
	go build -o bin/lab-api cmd/server/main.go

test:
	go test ./... -v -cover

lint:
	golangci-lint run ./...

clean:
	rm -rf bin/

docker-up:
	docker compose up -d

docker-down:
	docker compose down

deps:
	go mod tidy
	go mod download
