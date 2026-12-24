package core

import (
	"errors"
	"fmt"
	"strings"
)

// The assembled prompt hash (AD-13). It names, in one value, everything a served prompt is
// made of that is not a member's: the snapshot's content, the pack, the prompt template and
// the build. A session records it, the revision_served event records it, and the message of
// the tag on the commit the snapshot was served from holds it, so a session can be traced
// to a commit.

// ErrAssembledPart is returned, wrapped with the part's name and never its value, for a part
// that is not in its form.
var ErrAssembledPart = errors.New("core: a part of the assembled prompt hash is malformed")

// AssembledPromptHash is the SHA-256, in lowercase hex, of five lines: the form's own name
// and version, the content hash, the pack's hash, the template's version line and the build
// identity. Two revisions that hold the same files have the same one under the same build:
// it takes the content hash and not the revision's identifier.
func AssembledPromptHash(contentHash, packHash, template, buildIdentity string) (string, error) {
	for _, p := range []struct{ name, value string }{
		{"content", contentHash}, {"pack", packHash}, {"build", buildIdentity},
	} {
		if !isHash(p.value) {
			return "", fmt.Errorf("%w: %s", ErrAssembledPart, p.name)
		}
	}
	if template == "" || strings.ContainsAny(template, "\r\n") {
		return "", fmt.Errorf("%w: template", ErrAssembledPart)
	}
	return HashOf([]byte("assembled-prompt 1\n" +
		"content " + contentHash + "\n" +
		"pack " + packHash + "\n" +
		"template " + template + "\n" +
		"build " + buildIdentity + "\n")), nil
}

// isHash reports whether s is a SHA-256 in lowercase hex.
func isHash(s string) bool {
	if len(s) != 64 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if (s[i] < '0' || s[i] > '9') && (s[i] < 'a' || s[i] > 'f') {
			return false
		}
	}
	return true
}
