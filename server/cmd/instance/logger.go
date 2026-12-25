package main

import (
	"io"
	"log"
	"log/slog"
)

// allowedKeys are the attribute keys the logger writes. Every other attribute is dropped,
// and so is every attribute inside a group: an allow-list, because a deny-list would pass a
// banned field under a new key. A new key is added here, or it is silently dropped.
var allowedKeys = map[string]bool{
	"error":  true,
	"addr":   true,
	"vendor": true,
	"voice":  true,
	"hosts":  true,
	"reason": true,
	"method": true,
	"route":  true,
	"status": true,
	"ms":     true,
	// The pack's version, the SHA-256 of its manifest and whether it is a draft: all the
	// supplier's, never a member's.
	"version":   true,
	"pack_hash": true,
	"draft":     true,
	// The SHA-256 of the tree the binary was built from, or "none".
	"build_identity": true,
	// A refused draft's field, one of the write path's own names, and how many findings.
	"field":    true,
	"findings": true,
	// A published revision's identifier and commit, both in the operator's own repository,
	// and the fixed name of a call to GitHub.
	"revision": true,
	"commit":   true,
	"call":     true,
	// A pinned model's identifier, one of core's own list.
	"model": true,
	// Which key was rotated or retired: one of storage's two words.
	"purpose": true,
	// A front-door step, one of core's four words, and what sign-up waits for, app's six.
	"step":    true,
	"missing": true,
}

// fixedMessages are the messages the logger writes. Any other message is replaced with
// "message withheld". A new message is added here, or it is withheld.
var fixedMessages = map[string]bool{
	"configuration refused":            true,
	"listen failed":                    true,
	"build identity refused":           true,
	"adapters refused":                 true,
	"database configuration refused":   true,
	"starting":                         true,
	"ready":                            true,
	"not ready":                        true,
	"stopped":                          true,
	"serving failed":                   true,
	"shutdown timed out":               true,
	"request":                          true,
	"handler panicked":                 true,
	"previous secret in use":           true,
	"previous secret no longer in use": true,
	"standard log output dropped":      true,
	"pack loaded":                      true,
	"pack refused":                     true,
	"pack event failed":                true,
	"console mounted":                  true,
	"console not configured":           true,
	"enrolment code sent":              true,
	"enrolment code not sent":          true,
	"passkey registered":               true,
	"passkey not registered":           true,
	"operator signed in":               true,
	"operator sign-in refused":         true,
	"draft refused":                    true,
	"draft not saved":                  true,
	"revision published":               true,
	"revision passed":                  true,
	"revision failed":                  true,
	"revision served":                  true,
	"revision not served":              true,
	"publish refused":                  true,
	"publish failed":                   true,
	"publish pass failed":              true,
	"github call failed":               true,
	"export cut short":                 true,
	"model_pin_superseded":             true,
	"member app mounted":               true,
	"member app not configured":        true,
	"sign-in code sent":                true,
	"sign-in code not sent":            true,
	"member signed in":                 true,
	"sign-in refused":                  true,
	"sign-in key created":              true,
	"member passkey added":             true,
	"member passkey not added":         true,
	"platform sign-in completed":       true,
	"platform sign-in refused":         true,
	"provider sign-in refused":         true,
	"provider not answering":           true,
	"identity key created":             true,
	"signing key rotated":              true,
	"signing key retired":              true,
	"outbound hosts":                   true,
	"front door step recorded":         true,
	"front door refused":               true,
	"front door declined":              true,
	"member sign-up open":              true,
	"member sign-up closed":            true,
}

// newLogger is the standard library's text handler to w, keeping only the allowed keys and
// the fixed messages.
func newLogger(w io.Writer, level slog.Level) *slog.Logger {
	return slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{Level: level, ReplaceAttr: allowOnly}))
}

// allowOnly drops every attribute inside a group. At the top level it keeps time only when
// its value is a time and level only when its value is a level, since a user attribute
// under either key cannot be told from the built-in by its key; it keeps a message only
// when it is a fixed one; and it keeps the allowed keys and drops every other attribute.
func allowOnly(groups []string, a slog.Attr) slog.Attr {
	if len(groups) > 0 {
		return slog.Attr{}
	}
	switch a.Key {
	case slog.TimeKey:
		if a.Value.Kind() == slog.KindTime {
			return a
		}
		return slog.Attr{}
	case slog.LevelKey:
		if _, ok := a.Value.Any().(slog.Level); ok {
			return a
		}
		return slog.Attr{}
	case slog.MessageKey:
		if a.Value.Kind() == slog.KindString && fixedMessages[a.Value.String()] {
			return a
		}
		return slog.String(slog.MessageKey, "message withheld")
	}
	if allowedKeys[a.Key] {
		return a
	}
	return slog.Attr{}
}

func levelOf(name string) slog.Level {
	switch name {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	}
	return slog.LevelInfo
}

// logWriter takes what the standard log package, or the HTTP server's error log, would
// write past slog, and logs one fixed line in its place. The text is dropped: the server's
// panic line carries the client's address.
type logWriter struct{ log *slog.Logger }

func (w logWriter) Write(p []byte) (int, error) {
	w.log.Error("standard log output dropped")
	return len(p), nil
}

// redirectStandardLog points the standard log package at the stderr writer, and slog's default
// logger at nothing: the identity provider's library writes to that one, and its lines hold a
// platform's request. Setting the default turns the standard log too, so it goes first.
func redirectStandardLog(l *slog.Logger) {
	slog.SetDefault(slog.New(slog.DiscardHandler))
	log.SetFlags(0)
	log.SetOutput(logWriter{l})
}
