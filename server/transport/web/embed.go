// Package web holds the built web app, embed frame and console (web/), copied in by
// ci/copy-web.sh. It serves nothing: each surface's story mounts what it needs.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:static
var static embed.FS

// Static is the built site, rooted at the build's output directory.
func Static() fs.FS {
	sub, err := fs.Sub(static, "static")
	if err != nil {
		panic(err) // the directive above names the directory, so this cannot fail
	}
	return sub
}
