// Package cloudflare serves the shared public Network Overview assets at the origin.
package cloudflare

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed public
var assets embed.FS

func Handler() http.Handler {
	root, err := fs.Sub(assets, "public")
	if err != nil {
		panic(err)
	}
	return http.FileServer(http.FS(root))
}
