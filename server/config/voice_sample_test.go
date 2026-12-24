package config

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// TestTheDefaultVoiceHasASample ties the default voice name to the file the voice service
// clones for it (Story 1.4's review).
//
// The service always clones voice/voices/<name>.wav, and the name travels in each request
// from INSTANCE_TTS_VOICE, defaulting to DefaultTTSVoice. The licence guard
// (voice.TestEveryVoiceSampleHasItsLicenceBesideIt) accepts any sample name, so renaming
// stock.wav together with its licence, or missing one rename site, leaves every other
// check green while every sentence fails at synthesis. This holds both limbs: the sample
// exists, and the service's own request default names the same voice.
func TestTheDefaultVoiceHasASample(t *testing.T) {
	root := voiceRepoRoot(t)

	sample := filepath.Join(root, "voice", "voices", DefaultTTSVoice+".wav")
	if _, err := os.Stat(sample); err != nil {
		t.Fatalf("DefaultTTSVoice is %q, but voice/voices/%s.wav does not exist: the voice service would have nothing to clone", DefaultTTSVoice, DefaultTTSVoice)
	}

	server, err := os.ReadFile(filepath.Join(root, "voice", "server.py"))
	if err != nil {
		t.Fatalf("read voice/server.py: %v", err)
	}
	m := regexp.MustCompile(`(?m)^\s*voice: str = "([^"]*)"`).FindSubmatch(server)
	if m == nil {
		t.Fatalf("voice/server.py no longer declares `voice: str = \"…\"`: this check would pass on nothing")
	}
	if got := string(m[1]); got != DefaultTTSVoice {
		t.Errorf("voice/server.py defaults to voice %q, but DefaultTTSVoice is %q", got, DefaultTTSVoice)
	}
}

// voiceRepoRoot finds the repository root by the marker the Go tools use.
func voiceRepoRoot(t *testing.T) string {
	t.Helper()
	dir, err := filepath.Abs(".")
	if err != nil {
		t.Fatalf("abs: %v", err)
	}
	for i := 0; i < 10; i++ {
		if _, err := os.Stat(filepath.Join(dir, "ci", "forbidden-dependencies.tsv")); err == nil {
			return dir
		}
		dir = filepath.Dir(dir)
	}
	t.Fatal("repository root not found (looking for ci/forbidden-dependencies.tsv)")
	return ""
}
