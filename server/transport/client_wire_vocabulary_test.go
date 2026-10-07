package transport_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"mentor.example/server/transport"
)

// braceBody returns the brace-matched body that follows anchor, so a declaration which
// grows a second case is still read whole.
func braceBody(source, anchor string) (string, bool) {
	start := strings.Index(source, anchor)
	if start < 0 {
		return "", false
	}
	open := strings.Index(source[start:], "{")
	if open < 0 {
		return "", false
	}
	open += start

	depth := 0
	for i := open; i < len(source); i++ {
		switch source[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return source[open+1 : i], true
			}
		}
	}
	return "", false
}

// repoRootForClient walks up to the directory holding ci/forbidden-dependencies.tsv, the
// same anchor denyscan's client scan uses, so the test behaves the same wherever it runs.
func repoRootForClient(t *testing.T) string {
	t.Helper()

	dir, err := filepath.Abs(".")
	if err != nil {
		t.Fatalf("cannot resolve the working directory: %v", err)
	}
	for dir != "/" {
		if _, err := os.Stat(filepath.Join(dir, "ci", "forbidden-dependencies.tsv")); err == nil {
			return dir
		}
		dir = filepath.Dir(dir)
	}
	t.Fatal("repository root not found (looking for ci/forbidden-dependencies.tsv)")
	return ""
}

// TestClientEngineStateVocabulary pins the engine-state words both clients read against
// the ones the server writes.
//
// This shape has appeared before: a client once sent
// `open-mic` while the database wanted `open_mic`; both suites were green for days because
// each side asserted its own spelling, and every member turn from the phone failed its
// INSERT. The engine state is the same shape with a worse consequence: a client that did
// not recognise the server's word for "hold" would fall through to OPEN and keep the
// microphone live on somebody the classifier had just placed at dial 3.
//
// The rule that nothing is left listening would be silently broken, and nothing on either side would
// look wrong — the server would have written the safety log, raised the dial and sent the
// header, and the client would simply not have understood it.
//
// This lives on the server side because the vocabulary belongs to the engine, and because
// a Go test can read a Swift and a Kotlin file while the reverse needs Xcode on the
// machine.
func TestClientEngineStateVocabulary(t *testing.T) {
	root := repoRootForClient(t)

	accepted := map[string]bool{
		string(transport.EngineOpen): true,
		string(transport.EngineHold): true,
		string(transport.EngineEnd):  true,
	}

	clients := []struct {
		platform string
		path     string
		anchor   string
		missing  string
	}{
		{
			platform: "ios",
			path:     filepath.Join(root, "ios", "Mentor", "Transport", "TurnTransport.swift"),
			anchor:   "enum EngineState: String",
			missing: "no `enum EngineState: String` found in TurnTransport.swift — the iOS " +
				"client no longer declares the engine states it understands, so this pin " +
				"cannot see what it would do with a hold. Restore it rather than deleting " +
				"this test.",
		},
		{
			platform: "android",
			path: filepath.Join(root, "android", "app", "src", "main", "kotlin", "example",
				"mentor", "transport", "TurnTransport.kt"),
			anchor: "enum class EngineState(",
			missing: "no `enum class EngineState(` found in TurnTransport.kt — the Android " +
				"client no longer declares the engine states it understands with the word " +
				"each carries on the wire. Restore it rather than deleting this test.",
		},
	}

	for _, client := range clients {
		t.Run(client.platform, func(t *testing.T) {
			source, err := os.ReadFile(client.path)
			if err != nil {
				t.Fatalf("cannot read the client wire file: %v", err)
			}

			body, ok := braceBody(string(source), client.anchor)
			if !ok {
				t.Fatal(client.missing)
			}

			// Only the raw values matter: Swift's `case hold` and Kotlin's `HOLD("hold")`
			// both put the quoted or lowercased word on the wire, and the enum case name
			// is the client's own business.
			words := regexp.MustCompile(`"([a-z_]+)"`).FindAllStringSubmatch(body, -1)
			seen := map[string]bool{}
			for _, match := range words {
				word := match[1]
				if !accepted[word] {
					t.Errorf("the %s client reads engine state %q, which the server never "+
						"sends; the server's words are %q, %q and %q",
						client.platform, word,
						transport.EngineOpen, transport.EngineHold, transport.EngineEnd)
				}
				seen[word] = true
			}

			// Every state the server can send must be understood. A client missing "hold"
			// is the dangerous direction: it would fall through to open and keep listening.
			for word := range accepted {
				if !seen[word] {
					t.Errorf("the %s client does not recognise engine state %q; "+
						"an unrecognised state falls through to open, which at %q would "+
						"leave the microphone live at dial 2 or 3",
						client.platform, word, transport.EngineHold)
				}
			}
		})
	}
}

// TestClientHeaderVocabulary pins the header NAMES both clients read, in both directions.
//
// Two headers were added to the turn route with a second route. The lesson this test
// applies was paid for earlier: several days went on a client and a server that disagreed
// about one word while every test on each side asserted its own spelling.
//
// The missing direction is the dangerous one here, and it is dangerous in a different way
// for each header:
//
//   - X-Coach-Statement absent from a client means the member sees no statement TEXT while
//     the audio plays. The text equivalent is a SAFETY rule before an
//     accessibility one, and its whole purpose is a deaf member at the worst possible
//     moment. Nothing would look broken: the turn succeeds, the header is simply ignored.
//   - X-Coach-Caps absent means the client cannot tell that caps are suspended after a
//     medical referral, because 5a and 5b move no dial and leave the engine state "open".
//     The abandoned-session timeout would then run on somebody who has just been told to
//     see a doctor while the coach is still talking to them.
//
// Both are silent failures that no other test would catch, which is exactly what a pin is
// for.
func TestClientHeaderVocabulary(t *testing.T) {
	root := repoRootForClient(t)

	// What each client must literally contain. Header names and the dismissal path are wire
	// vocabulary the same way the engine words are: the server owns the spelling.
	required := []string{
		transport.StatementHeader,
		transport.CapsHeader,
		transport.CapsSuspended,
		transport.PointerNumberHeader,
		"v1/pointer/dismiss",
		// The practice directive is two headers marking one
		// frame. A client that did not read them would play the script and then reopen
		// capture at once, and nothing would look broken.
		transport.PracticeHeader,
		transport.PracticeHoldHeader,
	}

	clients := map[string]string{
		"ios": filepath.Join(root, "ios", "Mentor", "Transport", "TurnTransport.swift"),
		"android": filepath.Join(root, "android", "app", "src", "main", "kotlin", "example",
			"mentor", "transport", "TurnTransport.kt"),
	}

	for platform, path := range clients {
		t.Run(platform, func(t *testing.T) {
			source, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("cannot read the client wire file: %v", err)
			}
			body := string(source)
			for _, want := range required {
				if !strings.Contains(body, want) {
					t.Errorf("the %s client does not mention %q. The server sends it and this "+
						"client would silently ignore it — nothing would look broken, which is "+
						"why this is pinned rather than trusted", platform, want)
				}
			}
		})
	}
}
