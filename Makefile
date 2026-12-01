.PHONY: build test check
build:
	go build -o agent-dock ./cmd

test:
	go test -race ./...

check:
	go vet ./...
	go test -race ./...

.PHONY: run-http
WORKSPACE ?= $(HOME)/agent-dock-sandbox
LISTEN ?= 127.0.0.1:8080
run-http: build
	./agent-dock server --transport=http --listen="$(LISTEN)" --workspace="$(WORKSPACE)"
