-- Existing registrations require explicit removal and re-registration.
ALTER TABLE workspaces ADD COLUMN root_identity TEXT NOT NULL DEFAULT '';
ALTER TABLE execution_audit ADD COLUMN session_id TEXT NOT NULL DEFAULT '';
