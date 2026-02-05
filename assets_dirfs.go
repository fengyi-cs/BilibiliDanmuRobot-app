//go:build !embed_frontend

package main

import (
	"io/fs"
	"os"
)

func getAssets() fs.FS {
	return os.DirFS("frontend/dist")
}
