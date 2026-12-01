package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var distFS embed.FS

var Dist fs.FS = func() fs.FS {
	sub, _ := fs.Sub(distFS, "dist")
	return sub
}()
