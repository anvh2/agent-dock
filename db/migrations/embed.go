package migrations

import _ "embed"

//go:embed 001_workspace.sql
var WorkspaceV1 string

//go:embed 001_oauth.sql
var OAuthV1 string

//go:embed 002_oauth.sql
var OAuthV2 string

//go:embed 002_workspace.sql
var WorkspaceV2 string
