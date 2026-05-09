.PHONY: build run clean

build:
	go build -o bin/medium-api ./cmd/server/

run:
	ADMIN_TOKEN=dev-admin-token go run ./cmd/server/

clean:
	rm -rf bin/ medium-api.db
