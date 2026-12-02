# M2 audit — first remediation pass

Reviewed execution, registry, OAuth persistence and CLI against the Go layout guide in engineering-knowledge.

Fixed:
- Git commands must resolve to the registered repository root, not an ancestor repository.
- Recheck branch and clean status after fetch before fast-forward merge.
- Disable Git fsmonitor and pager overrides in fixed execution.
- Reject duplicate filesystem directory identities during registration.
- Prune expired persisted OAuth sessions at startup.
- Repeated session binding is idempotent.

Open acceptance blockers:
- Trusted Go and Git execution is not a sandbox; repository configuration and code can execute with owner privileges.
- External processes can race Git checks; root identity is not durably pinned and nested aliases on case-insensitive filesystems require further review.
- Revocation does not cancel already admitted operations.
- OAuth and registry migrations are inline rather than versioned; raw SQL and persisted models need standards alignment.
- Formatting and exact-head CI plus local acceptance remain required.
