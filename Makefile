.PHONY: deps build run docker-up docker-down clean

deps:
	go mod download
	go mod tidy

build:
	CGO_ENABLED=0 go build -o bin/f2-gateway cmd/server/main.go

run:
	go run cmd/server/main.go

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

clean:
	rm -rf bin/ data/
