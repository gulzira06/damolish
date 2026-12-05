package migrations

import _ "embed"

// InitSQL contains the SQLite schema migration script.
//
//go:embed 001_init.sql
var InitSQL string
