// Package migrations holds the database schema changes, run automatically at startup.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
