package pack

import (
	"embed"
	"io/fs"
)

// The pack copied into this package by ci/copy-pack.sh. go:embed cannot reach the
// repository root, and leaves out dot-files, so the copy holds only the seven named files.
//
//go:embed pack
var embedded embed.FS

// Embedded is the pack copied into this package by ci/copy-pack.sh.
func Embedded() fs.FS {
	sub, err := fs.Sub(embedded, "pack")
	if err != nil {
		panic(err) // the directive above names the directory, so this cannot fail
	}
	return sub
}
