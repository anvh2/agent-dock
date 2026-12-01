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

Agent Dock does not manage agents, issues, knowledge, or orchestration. Remote HTTP access is a target, not an enabled feature until authentication and execution isolation are verified. Local command execution is not a security sandbox.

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

Endpoint: http://127.0.0.1:8080/mcp. Clients must send Authorization: Bearer with the configured token. Browser Origin headers are rejected. A future Cloudflare tunnel must preserve authentication and rewrite the origin Host to 127.0.0.1:8080. OAuth, remote writes, command execution, and ChatGPT acceptance are not enabled or verified in Phase A.
