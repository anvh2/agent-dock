# Agent Dock

Connect. Execute. Verify.

A provider-agnostic engineering execution gateway for AI agents. Enable fast, evidence-based development without consuming another agent's quota or waiting for remote CI.

## Architecture

```mermaid
flowchart TD
    C["MCP Clients: ChatGPT · Claude · Codex · Cursor"] --> T
    subgraph D[Agent Dock]
        T[MCP Transport: stdio / HTTP] --> A[Authentication]
        A --> W[Workspace]
        W --> P[Policy Engine]
        P --> M[Process Manager]
        P --> U[Audit]
        M --> U
    end
    M --> F[Files]
    M --> G[Git]
    M --> S[Shell]
    M --> X[Tests]
```

## Goals

- Provider-neutral MCP integration.
- Explicit workspace authorization and default-deny execution policy.
- Fast local feedback with reproducible test results and Git diffs.
- Minimal dependencies and a single Go binary.

## Boundaries

Agent Dock does not manage agents, issues, knowledge, or orchestration. Experimental HTTP access is authenticated and read-only; remote execution remains disabled. Local command execution is not a security sandbox.

## Delivery checklist

- [x] Architecture and scope
- [ ] Local stdio MCP vertical slice
- [ ] Workspace file access and patching
- [ ] Policy-controlled commands and execution evidence
- [ ] Security and integration tests
- [ ] Authenticated remote transport and isolation
- [ ] ChatGPT and independent MCP client acceptance

Engineering standards: [engineering-knowledge](https://github.com/anvh2/engineering-knowledge).

## Experimental HTTP transport (Phase A)

HTTP is loopback-only and exposes read-only tools. Set a strong token in the environment. Do not expose a workspace containing secrets. Read-only access is not a confidentiality sandbox.

```sh
export AGENT_DOCK_TOKEN="$(openssl rand -hex 32)"
go mod tidy
make check
make run-http WORKSPACE="$HOME/agent-dock-sandbox"
```

Endpoint: http://127.0.0.1:8080/mcp. Clients must send Authorization: Bearer with the configured token. Browser Origin headers are rejected. Cloudflare Tunnel must preserve authentication and rewrite the origin Host to 127.0.0.1:8080. OAuth, remote writes, command execution, and ChatGPT acceptance are not enabled or verified in Phase A.

## Cloudflare named tunnel (Phase B)

Prerequisites: Go toolchain compatible with go.mod, Homebrew on macOS (or install cloudflared separately), a Cloudflare account and a DNS zone managed by Cloudflare. Use a dedicated hostname, e.g. dock.example.com. No inbound port forwarding is needed.

### One-time setup

```sh
make setup
cloudflared tunnel login
make tunnel-create
```

Copy the tunnel UUID printed by cloudflared. Create ~/.cloudflared/agent-dock.yml using the example below, replacing UUID, absolute home directory and hostname. Keep credentials outside the repository.

```yaml
tunnel: YOUR_TUNNEL_UUID
credentials-file: /Users/YOUR_USER/.cloudflared/YOUR_TUNNEL_UUID.json
ingress:
  - hostname: dock.example.com
    path: ^/mcp$
    service: http://127.0.0.1:8080
    originRequest:
      httpHostHeader: 127.0.0.1:8080
  - service: http_status:404
```

```sh
chmod 600 ~/.cloudflared/agent-dock.yml
make tunnel-route HOSTNAME_MCP=dock.example.com
```

### Start the server and tunnel

Terminal 1 (use a disposable workspace):

```sh
export AGENT_DOCK_TOKEN="$(openssl rand -hex 32)"
make run-http WORKSPACE="$HOME/agent-dock-sandbox"
```

Terminal 2:

```sh
make tunnel
```

Terminal 3:

```sh
make tunnel-check HOSTNAME_MCP=dock.example.com
```

Expected: HTTP 401. This verifies routing and rejection only, not an authenticated MCP session. For a trusted MCP client configure the Streamable HTTP endpoint https://dock.example.com/mcp and Authorization: Bearer <token>. Transfer the token securely from the server environment; never paste it into chat or commit it. Restarting with a new token requires updating the client.

ChatGPT custom MCP compatibility is not yet established: if the client cannot send a static Bearer token, implement MCP-compatible OAuth before connecting. Do not choose No Auth or disable the middleware to work around this. Cloudflare Access service tokens are not a substitute for MCP client authentication.

Troubleshooting: 403 indicates Host/Origin rejection; verify httpHostHeader matches LISTEN. 401 indicates missing/invalid token. 502 usually indicates the local server is not reachable. If using a different LISTEN, update both service and httpHostHeader. Stop the tunnel with Ctrl-C when not needed. Do not expose company repositories, credentials or private data; HTTP currently allows reading files within the selected workspace. Named tunnel provisioning and live ChatGPT acceptance require the owner's account and machine.

Cloudflare documentation: https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/

## Git-backed local execution (experimental)

HTTP defaults to file and Git inspection. Opt in to synchronization and Go execution only for a trusted checkout and trusted commits. These operations are not a sandbox. Start with OAuth configured:

```sh
make run-http WORKSPACE="$PWD" SERVER_FLAGS='--git-url=https://github.com/anvh2/agent-dock.git --git-branch=feat/local-mcp --enable-go-tests'
```

The configured branch must be checked out and the working tree clean. Synchronization fetches the configured HTTPS URL and fast-forwards only; no automatic stash or reset. Go commands use cached dependencies with GOPROXY=off. OAuth client registrations and hashed access/refresh sessions persist in SQLite outside the authorized workspace (in the user config directory, scoped by workspace and public URL). Pending approval requests and authorization codes remain in memory. The first upgrade from the in-memory version requires one new OAuth registration; subsequent restarts preserve clients and unexpired tokens. Changing the public URL creates an independent OAuth store. Do not expose sensitive or untrusted repositories. Static bearer credentials also authorize enabled tools; protect them accordingly. No direct file editing or arbitrary shell is exposed over HTTP.

### SQLite dependency bootstrap

The OAuth persistence implementation uses the pure-Go `modernc.org/sqlite` driver, pinned for Go 1.25. Update module checksums with `go mod tidy` before rebuilding; this requires network access once. Commit the generated `go.sum` as part of the dependency lockfile. Do not put the OAuth database inside the authorized workspace.

**Important:** The local checkout must be clean for the remote `git_pull` tool. Do not automatically discard locally modified `go.mod`, `go.sum`, or `.sandbox/`. Resolve or save these files before synchronizing.
