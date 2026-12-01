.PHONY: setup build test check run-http tunnel-create tunnel-route tunnel tunnel-check
WORKSPACE ?= $(HOME)/agent-dock-sandbox
LISTEN ?= 127.0.0.1:8080
TUNNEL_NAME ?= agent-dock
TUNNEL_CONFIG ?= $(HOME)/.cloudflared/agent-dock.yml
SERVER_FLAGS ?=
HOSTNAME_MCP ?=

setup:
	go mod download
	@command -v cloudflared >/dev/null || brew install cloudflared

build:
	go build -o agent-dock ./cmd

test:
	go test -race ./...

check:
	go vet ./...
	go test -race ./...

run-http: build
	./agent-dock server --transport=http --listen="$(LISTEN)" --workspace="$(WORKSPACE)" $(SERVER_FLAGS)

tunnel-create:
	cloudflared tunnel create "$(TUNNEL_NAME)"

tunnel-route:
	@test -n "$(HOSTNAME_MCP)" || (echo "Set HOSTNAME_MCP to your Cloudflare-managed hostname"; exit 1)
	cloudflared tunnel route dns "$(TUNNEL_NAME)" "$(HOSTNAME_MCP)"

tunnel:
	cloudflared tunnel --config "$(TUNNEL_CONFIG)" ingress validate
	cloudflared tunnel --config "$(TUNNEL_CONFIG)" run "$(TUNNEL_NAME)"

tunnel-check:
	@test -n "$(HOSTNAME_MCP)" || (echo "Set HOSTNAME_MCP"; exit 1)
	@code=$$(curl --silent --show-error --max-time 15 --output /dev/null --write-out '%{http_code}' "https://$(HOSTNAME_MCP)/mcp") && test "$$code" = 401 && echo "Unauthenticated request rejected (401)"
