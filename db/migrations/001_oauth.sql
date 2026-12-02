CREATE TABLE IF NOT EXISTS oauth_clients(id TEXT PRIMARY KEY, redirect_uris TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS oauth_sessions(refresh_hash BLOB PRIMARY KEY, client_id TEXT NOT NULL, access_hash BLOB NOT NULL, access_expires_at INTEGER NOT NULL, session_expires_at INTEGER NOT NULL);
