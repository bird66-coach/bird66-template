package voice

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestEveryVoiceSampleHasItsLicenceBesideIt holds that every reference clip the voice
// service can clone is a stock sample whose licence is recorded beside it.
//
// Each voice/voices/<name>.wav needs voice/voices/<name>.LICENCE.md, and the licence must
// carry the wav's SHA-256, so a sample swapped for another without its record fails here
// rather than shipping under the old one's licence. An empty directory fails too: the
// service always clones a file (voice/server.py), so a template with no sample cannot speak.
func TestEveryVoiceSampleHasItsLicenceBesideIt(t *testing.T) {
	dir := filepath.Join(voicesRepoRoot(t), "voice", "voices")
	wavs, err := filepath.Glob(filepath.Join(dir, "*.wav"))
	if err != nil {
		t.Fatalf("glob %s: %v", dir, err)
	}
	if len(wavs) == 0 {
		t.Fatalf("voice/voices/ holds no wav: the voice service has nothing to clone and this check would pass on nothing")
	}
	for _, wav := range wavs {
		name := strings.TrimSuffix(filepath.Base(wav), ".wav")
		licence := filepath.Join(dir, name+".LICENCE.md")
		if _, err := os.Stat(licence); err != nil {
			t.Fatalf("voice/voices/%s.wav has no licence beside it: voice/voices/%s.LICENCE.md is missing", name, name)
		}
		audio, err := os.ReadFile(wav)
		if err != nil {
			t.Fatalf("read %s: %v", wav, err)
		}
		text, err := os.ReadFile(licence)
		if err != nil {
			t.Fatalf("read %s: %v", licence, err)
		}
		sum := sha256.Sum256(audio)
		digest := hex.EncodeToString(sum[:])
		if !strings.Contains(string(text), digest) {
			t.Errorf("voice/voices/%s.LICENCE.md does not record the SHA-256 of %s.wav (%s): the sample changed without its record", name, name, digest)
		}
	}
}

// voicesRepoRoot finds the repository root by the marker the Go tools use.
func voicesRepoRoot(t *testing.T) string {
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
