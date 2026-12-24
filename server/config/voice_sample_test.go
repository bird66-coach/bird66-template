package config

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// TestTheDefaultVoiceHasASample ties the default voice name to the sample the voice service
// clones (Story 1.4's review).
//
// The service clones voice/voices/<STOCK_VOICE>.wav once, while it loads, and speaks in it.
// The licence guard (voice.TestEveryVoiceSampleHasItsLicenceBesideIt) accepts any sample
// name, so renaming stock.wav together with its licence, or missing one rename site, leaves
// every other Go check green while the service cannot load. This holds both limbs: the sample
// exists, and the service's stock voice is the one DefaultTTSVoice names.
func TestTheDefaultVoiceHasASample(t *testing.T) {
	root := voiceRepoRoot(t)

	sample := filepath.Join(root, "voice", "voices", DefaultTTSVoice+".wav")
	if _, err := os.Stat(sample); err != nil {
		t.Fatalf("DefaultTTSVoice is %q, but voice/voices/%s.wav does not exist: the voice service would have nothing to clone", DefaultTTSVoice, DefaultTTSVoice)
	}

	speak, err := os.ReadFile(filepath.Join(root, "voice", "speak.py"))
	if err != nil {
		t.Fatalf("read voice/speak.py: %v", err)
	}
	m := regexp.MustCompile(`(?m)^STOCK_VOICE = "([^"]*)"`).FindSubmatch(speak)
	if m == nil {
		t.Fatalf("voice/speak.py no longer declares `STOCK_VOICE = \"…\"`: this check would pass on nothing")
	}
	if got := string(m[1]); got != DefaultTTSVoice {
		t.Errorf("voice/speak.py speaks in %q, but DefaultTTSVoice is %q", got, DefaultTTSVoice)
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
