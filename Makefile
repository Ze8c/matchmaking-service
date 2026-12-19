.PHONY: run smoke build test test-race lint

run:
	go run ./cmd

smoke:
	go test -tags=smoke -v -count=1 -timeout=60s ./cmd/smoke/...

build:
	go build -o bin/server ./cmd

test:
	go test ./...

test-race:
	go test -race -count=1 ./...

lint:
	golangci-lint run
