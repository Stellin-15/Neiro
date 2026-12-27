// Package migrations holds the SQL files, built into the program.
package migrations

import "embed"

// Files contains every migration.
//
//go:embed *.sql
var Files embed.FS
