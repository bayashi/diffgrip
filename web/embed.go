package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

// Run "make web" to create these files.
func Assets() fs.FS {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err) // "dist" is a constant, valid path
	}
	return sub
}
