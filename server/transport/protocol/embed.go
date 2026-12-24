// Package protocol holds the session and voice protocols' schemas (protocol/), copied in by
// ci/copy-protocol.sh. The messages as Go types are written from the same schemas, in
// transport/sessionv1 and adapters/voice/voicev1.
package protocol

import (
	"embed"
	"io/fs"
)

//go:embed schemas/*.json
var embedded embed.FS

// Schemas is the copy, one file per protocol and major.
func Schemas() fs.FS {
	sub, err := fs.Sub(embedded, "schemas")
	if err != nil {
		panic(err) // the directive above names the directory, so this cannot fail
	}
	return sub
}
