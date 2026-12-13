// Package frontend embeds the built React app (npm run build → dist/) into
// the Go binary, so the server is still a single file to deploy.
package frontend

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

// App returns the built app, rooted at dist/.
func App() fs.FS {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err)
	}
	return sub
}
