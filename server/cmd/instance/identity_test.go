package main

import (
	"context"
	"errors"
	"log/slog"
	"math/rand"
	"net"
	"strings"
	"testing"
	"time"

	"mentor.example/server/storage/secret"
)

var (
	anIdentity    = strings.Repeat("0123456789abcdef", 4)
	badIdentities = map[string]string{
		"63 characters":      anIdentity[:63],
		"65 characters":      anIdentity + "0",
		"capitals":           strings.ToUpper(anIdentity),
		"a letter past f":    strings.Repeat("g", 64),
		"the word none":      noIdentity,
		"a trailing newline": anIdentity + "\n",
		"a leading space":    " " + anIdentity,
		"an unread command":  "$(cat /identity)",
	}
)

func TestTheBuildIdentityIsChecked(t *testing.T) {
	for value, want := range map[string]string{"": "none", anIdentity: anIdentity} {
		if got, err := checkedIdentity(value); err != nil || got != want {
			t.Errorf("%q read as %q, %v; want %q", value, got, err, want)
		}
	}
	for name, value := range badIdentities {
		if got, err := checkedIdentity(value); !errors.Is(err, errIdentity) || got != "" {
			t.Errorf("%s: %q read as %q, %v; want it refused", name, value, got, err)
		}
	}
	// The test binary is built with no linker flag, as a plain build is.
	if buildIdentity != "" {
		t.Errorf("this binary carries the build identity %q; want none", buildIdentity)
	}
}

// startingLines are the log's lines whose message is "starting".
func startingLines(out string) []string {
	var found []string
	for _, l := range strings.Split(out, "\n") {
		if strings.Contains(l, " msg=starting ") {
			found = append(found, l)
		}
	}
	return found
}

func TestTheStartingLineCarriesTheBuildIdentity(t *testing.T) {
	launch := func(t *testing.T, value string) (string, error) {
		t.Helper()
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatalf("listen: %v", err)
		}
		cfg := testConfig(closedDatabase(t), secret.Secrets{Current: newSecret(t)})
		var out safeBuffer
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		done := make(chan error, 1)
		go func() {
			done <- run(ctx, cfg, newLogger(&out, slog.LevelInfo), ln, options{LockKey: rand.Int63(), Prefix: testPrefix, Retry: retry, Shutdown: shutdownBound, Append: appendBound, pack: goodPack(t), identity: value})
		}()
		deadline := time.After(15 * time.Second)
		for {
			select {
			case err := <-done:
				return out.String(), err
			case <-deadline:
				t.Fatalf("run neither started nor returned:\n%s", out.String())
			case <-time.After(retry):
				if len(startingLines(out.String())) > 0 {
					cancel()
				}
			}
		}
	}

	for value, want := range map[string]string{"": " build_identity=none", anIdentity: " build_identity=" + anIdentity} {
		out, err := launch(t, value)
		if err != nil {
			t.Errorf("%q: run ended with %v:\n%s", value, err, out)
		}
		lines := startingLines(out)
		if len(lines) != 1 || !strings.Contains(lines[0]+" ", want+" ") {
			t.Errorf("%q: the starting lines are %q, want one holding %q", value, lines, want)
		}
	}
	for name, value := range badIdentities {
		out, err := launch(t, value)
		if !errors.Is(err, errIdentity) {
			t.Errorf("%s: run ended with %v, want a refusal", name, err)
		}
		if !strings.Contains(out, `msg="build identity refused"`) || len(startingLines(out)) != 0 {
			t.Errorf("%s: want the refusal and no starting line:\n%s", name, out)
		}
	}
}
