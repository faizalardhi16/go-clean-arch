.PHONY: run build test clean docker

run:
	go run ./cmd/server

build:
	go build -o bin/server ./cmd/server

test:
	go test ./... -v

clean:
	rm -rf bin/

docker:
	docker compose up -d

docker-down:
	docker compose down
