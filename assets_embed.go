//go:build embed_frontend

package main

import (
	"embed"
	"io/fs"
)

//go:embed all:frontend/dist
var embeddedAssets embed.FS

func getAssets() fs.FS {
	return embeddedAssets
}
