package config

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// lockedPackage is one entry of a lock file: a package, its version and its hashes.
type lockedPackage struct {
	name, version string
	hashes        int
}

var (
	lockEntry = regexp.MustCompile(`^([a-z0-9][a-z0-9._-]*)==([^ ;\\]+) \\$`)
	lockHash  = regexp.MustCompile(`^    --hash=sha256:[0-9a-f]{64}( \\)?$`)
)

// readLock reads a lock file that voice/lock.sh wrote. Every line must be one it knows, so a
// package written another way, with no hash or from an address, is a problem and not a gap.
func readLock(body string) (packages map[string]lockedPackage, problems []string) {
	packages = map[string]lockedPackage{}
	last := ""
	for _, l := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(l)
		switch {
		case trimmed == "", strings.HasPrefix(trimmed, "#"):
		case l == "--index-url https://pypi.org/simple", l == "--extra-index-url https://download.pytorch.org/whl/cpu":
		case lockHash.MatchString(l) && last != "":
			p := packages[last]
			p.hashes++
			packages[last] = p
		default:
			m := lockEntry.FindStringSubmatch(l)
			if m == nil {
				problems = append(problems, "a line that is no pinned package and no hash: "+l)
				last = ""
				continue
			}
			last = m[1]
			packages[last] = lockedPackage{name: m[1], version: m[2]}
		}
	}
	for _, p := range packages {
		if p.hashes == 0 {
			problems = append(problems, p.name+" has no hash")
		}
	}
	return packages, problems
}

// lockProblems holds one lock to the pins the voice service was built on, and to what must
// not be in it.
func lockProblems(body string, pins map[string]string, cuda bool) []string {
	packages, problems := readLock(body)
	for name, version := range pins {
		if got := packages[name].version; got != version {
			problems = append(problems, name+" is "+got+", want "+version)
		}
	}
	nvidia := 0
	for name := range packages {
		if strings.HasPrefix(name, "nvidia-") {
			nvidia++
			if !strings.HasSuffix(name, "-cu12") {
				problems = append(problems, name+" is not a CUDA 12 package")
			}
		}
		if name == "gradio" || name == "gradio-client" || name == "pre-commit" {
			problems = append(problems, name+" is there: voice/overrides.txt leaves it out")
		}
	}
	if cuda != (nvidia > 0) {
		problems = append(problems, "the CUDA packages are in the wrong lock, or missing from the right one")
	}
	return problems
}

// TestTheVoiceLocks holds the voice service's three lock files (AD-28): the pins it was built
// and tried on, a hash for every package, CUDA 12 alone in the GPU's, and neither of the two
// packages the engine declares and the service never uses.
func TestTheVoiceLocks(t *testing.T) {
	root := voiceRepoRoot(t)
	common := map[string]string{
		"chatterbox-tts": "0.1.7", "resemble-perth": "1.0.1", "onnx-asr": "0.10.2", "silero-vad": "6.2.3",
		"websockets": "17.4", "setuptools": "81.0.0", "omegaconf": "2.4.0",
	}
	locks := map[string]struct {
		torch, runtime, absent string
		cuda                   bool
	}{
		"requirements-cpu.txt":   {"2.6.0+cpu", "onnxruntime", "onnxruntime-gpu", false},
		"requirements-gpu.txt":   {"2.6.0", "onnxruntime-gpu", "onnxruntime", true},
		"requirements-macos.txt": {"2.6.0", "onnxruntime", "onnxruntime-gpu", false},
	}
	found, err := filepath.Glob(filepath.Join(root, "voice", "requirements*.txt"))
	if err != nil || len(found) != len(locks) {
		t.Fatalf("voice/ holds the locks %q (%v), want the %d this test knows", found, err, len(locks))
	}
	for file, want := range locks {
		t.Run(file, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join(root, "voice", file))
			if err != nil {
				t.Fatal(err)
			}
			body := string(raw)
			pins := map[string]string{"torch": want.torch, "torchaudio": want.torch, want.runtime: "1.24.4", want.absent: ""}
			for k, v := range common {
				pins[k] = v
			}
			if packages, _ := readLock(body); len(packages) < 50 {
				t.Fatalf("read %d packages: the reading has failed", len(packages))
			}
			for _, p := range lockProblems(body, pins, want.cuda) {
				t.Error(p)
			}

			// Controls: each thing the reading must see, planted in this lock.
			hash := " \\\n    --hash=sha256:" + strings.Repeat("0", 64) + "\n"
			for name, c := range map[string]struct{ body, want string }{
				"another version":        {strings.Replace(body, "onnx-asr==0.10.2 ", "onnx-asr==0.11.0 ", 1), "onnx-asr is 0.11.0"},
				"a package with no hash": {body + "left-out==1.0.0 \\\n", "left-out has no hash"},
				"an unpinned package":    {body + "loose>=1.0\n", "no pinned package"},
				"an address":             {body + "far @ https://example.com/far.whl\n", "no pinned package"},
				"the web interface":      {body + "gradio==6.8.0" + hash, "gradio is there"},
				"another CUDA":           {body + "nvidia-cublas-cu13==13.0.0" + hash, "not a CUDA 12 package"},
			} {
				if got := strings.Join(lockProblems(c.body, pins, want.cuda), "\n"); !strings.Contains(got, c.want) {
					t.Errorf("control: %s: the problems are %q, want one holding %q", name, got, c.want)
				}
			}
		})
	}
}
