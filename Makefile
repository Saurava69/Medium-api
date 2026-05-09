.PHONY: build run clean

build:
	go build -o bin/medium-api ./cmd/server/

run:
	API_KEYS=dev-key go run ./cmd/server/

clean:
	rm -rf bin/
