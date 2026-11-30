.PHONY: build test check
build:
	go build -o agent-dock ./cmd

test:
	go test -race ./...

check:
	go vet ./...
	go test -race ./...
