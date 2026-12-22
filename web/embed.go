// Package web embeds the built React app in the Go binary.
package web

import (
	"embed"
	"io/fs"
)

// dist is created by "npm run build". A .gitkeep is committed there so the Go
// code compiles before the first front end build.
//
//go:embed all:dist
var dist embed.FS

// Files returns the built front end.
func Files() fs.FS {
	files, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err) // only possible if the embed path above is wrong
	}
	return files
}
