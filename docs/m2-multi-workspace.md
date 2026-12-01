# M2 — Multi-workspace management

## Design
One gateway, multiple owner-registered canonical repository roots. Every scoped request must carry a workspace ID. No mutable global selection. Registry changes are local CLI operations, not remote MCP operations.

SQLite is the durable registry. Separate workspace authorization grants from registration; registering a workspace does not authorize existing OAuth sessions. Bind grants to client/session and explicit capabilities. Reject unknown or unauthorized IDs before opening files or starting processes. Never expose arbitrary command arguments or remote file writes in M2.

## Delivery
- [x] M2-01: Registry foundation and canonical root validation.
- [x] M2-02: Local add/list/remove CLI foundation.
- [ ] M2-03: Authorized MCP discovery.
- [ ] M2-04: Scoped file and Git operations.
- [ ] M2-05: Scoped execution and per-root serialization.
- [ ] M2-06: Explicit OAuth workspace grants and revocation.
- [ ] M2-07: Durable execution audit.
- [ ] M2-08: Integration and live acceptance.

Until authorization is implemented, the registry is not connected to HTTP tools. Existing single-workspace behavior is unchanged. Do not use repository registration as an implicit grant. Remote Git pull acceptance from M1 remains outstanding.

## Authorization foundation

Local CLI grants individual READ, GIT_INSPECT, GIT_PULL or GO_EXECUTE capabilities to an issuer/client pair. No implicit capability inheritance. Removing a workspace deletes grants. Re-registering its ID does not restore them. Session-level binding and authenticated MCP wiring are still pending. The registry rejects roots overlapping the private gateway state directory.

## Scoped read foundation

HTTP middleware now derives client identity from validated OAuth access tokens; static bearer authentication does not receive a workspace principal. Scoped discovery/read/list/search handlers are implemented but not registered in the running server until session authorization is complete. No absolute roots are returned by discovery. Legacy tools remain unchanged.

## Scoped execution foundation

Owner CLI configures trusted Git URL/branch and Go opt-in per workspace. Fixed Git and Go handlers use explicit capability checks and a bounded striped root lock shared by the scoped runner; permissions are rechecked after waiting. This is in-process serialization only, not an OS sandbox or protection against external processes. Scoped execution is not registered in the live server yet. Session binding, durable audit, root identity hardening and integration tests remain pending.

## Session and audit foundation

Stable OAuth session IDs survive refresh and restart. Existing databases receive IDs on startup. Local owner binding requires an existing client capability and explicit session ID. Scoped middleware rejects missing session identity. Execution writes a RUNNING audit row before launching and finalizes status/exit code afterward; interrupted rows remain RUNNING for future reconciliation. No command output or token is stored. Session discovery CLI, server wiring, atomic authorization checks and integration validation remain pending.

## Opt-in integration

Start HTTP with `--multi-workspace` and the same legacy `--workspace` value and OAuth issuer to preserve the existing OAuth database fingerprint. Do not pass legacy Git or Go execution flags. Only scoped tools are registered; static bearer requests are denied. Use `workspace sessions LEGACY_WORKSPACE ISSUER` to list non-secret session identifiers, then grant and bind capabilities locally. Session/client authorization is checked in a single SQL query. Refresh rotation now persists the stable session ID. Live SDK context propagation, build/tests, crash recovery and security review remain pending. Do not deploy this draft as production.

## Recovery hardening

Multi-workspace startup takes a nonblocking OS file lock (macOS/Linux) before reconciling RUNNING audit records to INTERRUPTED. CLI access does not trigger recovery. This records uncertainty, not proof that child processes stopped. SQLite connection DSN enables foreign keys and busy timeout on every connection. Terminal audit rows cannot be overwritten. Build/test and live acceptance remain outstanding.
