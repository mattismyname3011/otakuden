// Package web holds the static files (CSS, JavaScript) that are built into the app.
package web

import (
	"embed"
	"io/fs"
)

//go:embed static
var embedded embed.FS

// Static is the static folder, served at /static/.
var Static, _ = fs.Sub(embedded, "static")
