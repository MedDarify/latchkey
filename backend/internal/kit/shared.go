package kit

import (
	"embed"
	"io/fs"
)

//go:embed shared/*.sql
var sharedFiles embed.FS

func shared() fs.FS { f, _ := fs.Sub(sharedFiles, "shared"); return f }
