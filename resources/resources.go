// Package resources embeds server-rendered view templates.
package resources

import (
	"embed"
	"io/fs"
)

//go:embed views
var files embed.FS

// Views exposes the embedded views filesystem.
var Views, _ = fs.Sub(files, "views")
