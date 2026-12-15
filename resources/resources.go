package resources

import (
	"embed"
	"io/fs"
)

//go:embed views
var files embed.FS

// Views are the HTML templates. In debug mode Laravel reads the same files from disk.
var Views, _ = fs.Sub(files, "views")
