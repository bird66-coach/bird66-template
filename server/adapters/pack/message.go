package pack

import (
	"strconv"
)

// The two signed messages. Each starts with a fixed prefix naming what it is and its
// version, so a signature over one can never be read as the other. The clients build the
// same bytes, so both are written to be reproduced from UTF-8 bytes alone.

const (
	manifestPrefix  = "mentor-pack-manifest-v1\n"
	statementPrefix = "mentor-pack-statement-v1\n"
)

// ManifestMessage is what the manifest signature covers: the prefix, then the manifest's
// bytes exactly as stored.
func ManifestMessage(manifest []byte) []byte {
	out := make([]byte, 0, len(manifestPrefix)+len(manifest))
	out = append(out, manifestPrefix...)
	return append(out, manifest...)
}

// StatementMessage is what a statement's signature covers: the prefix, then its id,
// locale, decimal revision and text, each as its length in bytes in decimal, a colon, its
// bytes and a newline. A length prefix needs no escaping, and no text is normalised.
func StatementMessage(id, locale string, revision int, text string) []byte {
	out := []byte(statementPrefix)
	for _, f := range []string{id, locale, strconv.Itoa(revision), text} {
		out = strconv.AppendInt(out, int64(len(f)), 10)
		out = append(out, ':')
		out = append(out, f...)
		out = append(out, '\n')
	}
	return out
}
