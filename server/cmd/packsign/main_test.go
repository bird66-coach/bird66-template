package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"mentor.example/server/adapters/pack"
)

// fixedNow is the clock the tests pass, in UTC. It is far ahead, so the root pack's
// verified-on dates are always before the test's issue date.
var fixedNow = time.Date(2099, 1, 1, 3, 0, 0, 0, time.UTC)

const todayVersion = "2099-01-01.1"

func clock() time.Time { return fixedNow }

// phraseRandom makes keygen's key from a fixed phrase, so no key is a literal.
func phraseRandom(phrase string) *bytes.Reader {
	seed := sha256.Sum256([]byte(phrase))
	return bytes.NewReader(seed[:])
}

func runCmd(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := run(args, &out, &errOut, clock, phraseRandom("packsign test"))
	return code, out.String(), errOut.String()
}

// keyFile makes a key file in a directory outside any work tree.
func keyFile(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "supplier.key")
	if code, _, stderr := runCmd(t, "keygen", "-out", path); code != 0 {
		t.Fatalf("keygen exited %d: %s", code, stderr)
	}
	return path
}

// packCopy copies the root pack's five data files into a temporary directory.
func packCopy(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range pack.DataFiles {
		b, err := os.ReadFile(filepath.Join("..", "..", "..", "pack", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

var publicLine = regexp.MustCompile(`(?m)^Public: ([0-9a-f]{64})$`)

func TestKeygen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "supplier.key")
	code, stdout, stderr := runCmd(t, "keygen", "-out", path)
	if code != 0 {
		t.Fatalf("keygen exited %d: %s", code, stderr)
	}
	if !regexp.MustCompile(`(?m)^ID: [0-9a-f]{16}$`).MatchString(stdout) || !publicLine.MatchString(stdout) {
		t.Errorf("keygen printed %q", stdout)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("the key file's mode is %04o, want 0600", info.Mode().Perm())
	}
	if b, _ := os.ReadFile(path); !regexp.MustCompile(`^[0-9a-f]{64}\n$`).Match(b) {
		t.Error("the key file is not 64 lowercase hex characters and a newline")
	}
	if code, _, _ := runCmd(t, "keygen", "-out", path); code != 1 {
		t.Errorf("keygen over an existing file exited %d, want 1", code)
	}
}

func TestSignThenVerify(t *testing.T) {
	key := keyFile(t)
	keyHex := publicOf(t, key)
	dir := packCopy(t)

	code, stdout, stderr := runCmd(t, "sign", "-key", key, "-pack", dir, "-version", todayVersion, "-status", "draft")
	if code != 0 || !strings.Contains(stdout, "signed and verified") {
		t.Fatalf("sign exited %d: %s%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "is not in the compiled key table") {
		t.Errorf("sign under a key outside the compiled table did not say so: %q", stdout)
	}
	if left, _ := filepath.Glob(filepath.Join(dir, ".packsign-*")); len(left) != 0 {
		t.Errorf("sign left temporary files: %q", left)
	}
	code, stdout, stderr = runCmd(t, "verify", "-pack", dir, "-key-hex", keyHex)
	if code != 0 || !regexp.MustCompile(`^packsign: `+regexp.QuoteMeta(todayVersion)+` [0-9a-f]{64} verified\npacksign: under the given key [0-9a-f]{16}, not the compiled keys\n$`).MatchString(stdout) {
		t.Fatalf("verify exited %d: %q %s", code, stdout, stderr)
	}

	t.Run("a re-sign replaces the manifest", func(t *testing.T) {
		before, _ := os.ReadFile(filepath.Join(dir, "manifest.json"))
		code, stdout, stderr := runCmd(t, "sign", "-key", key, "-pack", dir, "-version", "2099-01-01.2", "-status", "final")
		if code != 0 {
			t.Fatalf("a re-sign exited %d: %s%s", code, stdout, stderr)
		}
		after, _ := os.ReadFile(filepath.Join(dir, "manifest.json"))
		if bytes.Equal(before, after) || !bytes.Contains(after, []byte(`"2099-01-01.2"`)) {
			t.Fatal("the re-sign did not replace manifest.json")
		}
		if code, _, stderr := runCmd(t, "verify", "-pack", dir, "-key-hex", keyHex); code != 0 {
			t.Fatalf("the re-signed pack does not verify: %s", stderr)
		}
	})

	t.Run("under the compiled keys", func(t *testing.T) {
		code, _, stderr := runCmd(t, "verify", "-pack", dir)
		if code != 1 || !strings.Contains(stderr, "pack: signed by an unknown key") {
			t.Fatalf("a pack signed by a test key under the compiled keys: exit %d, %q; want 1 and the unknown-key sentinel", code, stderr)
		}
	})

	t.Run("a changed signature digit", func(t *testing.T) {
		sigPath := filepath.Join(dir, "manifest.sig")
		sig, _ := os.ReadFile(sigPath)
		i := bytes.IndexAny(sig, "0123456789")
		sig[i] = '0' + (sig[i]-'0'+1)%10
		if err := os.WriteFile(sigPath, sig, 0o644); err != nil {
			t.Fatal(err)
		}
		code, _, stderr := runCmd(t, "verify", "-pack", dir, "-key-hex", keyHex)
		if code != 1 || !strings.Contains(stderr, "pack: altered") {
			t.Fatalf("verify exited %d with %q, want 1 and the altered sentinel", code, stderr)
		}
	})

	t.Run("the same version again, and a lower counter", func(t *testing.T) {
		before, _ := os.ReadFile(filepath.Join(dir, "manifest.json"))
		for _, v := range []string{"2099-01-01.2", "2099-01-01.1"} {
			code, _, stderr := runCmd(t, "sign", "-key", key, "-pack", dir, "-version", v, "-status", "draft")
			if code != 1 || !strings.Contains(stderr, "is not after the pack's current 2099-01-01.2") {
				t.Fatalf("a re-sign as %s exited %d with %q", v, code, stderr)
			}
		}
		if after, _ := os.ReadFile(filepath.Join(dir, "manifest.json")); !bytes.Equal(before, after) {
			t.Fatal("a refused re-sign changed manifest.json")
		}
	})

	t.Run("a table the loader would refuse changes nothing on disk", func(t *testing.T) {
		snapshot := func() map[string][]byte {
			out := map[string][]byte{}
			for _, name := range packFiles {
				b, err := os.ReadFile(filepath.Join(dir, name))
				if err != nil {
					t.Fatal(err)
				}
				out[name] = b
			}
			return out
		}
		routing := filepath.Join(dir, "routing.json")
		b, _ := os.ReadFile(routing)
		edited := bytes.Replace(b, []byte(`"model": "none"`), []byte(`"model": "coach"`), 1)
		if bytes.Equal(b, edited) {
			t.Fatal("routing.json holds no crisis rule to break")
		}
		if err := os.WriteFile(routing, edited, 0o644); err != nil {
			t.Fatal(err)
		}
		before := snapshot()
		code, _, stderr := runCmd(t, "sign", "-key", key, "-pack", dir, "-version", "2099-01-01.3", "-status", "draft")
		if code != 1 || !strings.Contains(stderr, "nothing was written") || !strings.Contains(stderr, "crisis route") {
			t.Fatalf("sign of a refused table exited %d with %q", code, stderr)
		}
		if after := snapshot(); !maps.EqualFunc(before, after, bytes.Equal) {
			t.Fatal("a refused sign changed the pack on disk")
		}
		if err := os.WriteFile(routing, b, 0o644); err != nil {
			t.Fatal(err)
		}
	})
}

func publicOf(t *testing.T, key string) string {
	t.Helper()
	priv, err := readKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(priv.Public().(ed25519.PublicKey))
}

// inTree is the in-work-tree refusal's own words. "cannot tell whether … is inside a git
// work tree" is a different refusal and must not satisfy these cases.
const inTree = "keep it outside every repository"

func TestSignRefuses(t *testing.T) {
	t.Run("a key file of mode 0644", func(t *testing.T) {
		key := keyFile(t)
		if err := os.Chmod(key, 0o644); err != nil {
			t.Fatal(err)
		}
		code, _, stderr := runCmd(t, "sign", "-key", key, "-pack", packCopy(t), "-version", todayVersion, "-status", "draft")
		if code != 1 || !strings.Contains(stderr, "mode") {
			t.Fatalf("sign exited %d with %q", code, stderr)
		}
	})

	t.Run("a key inside a git work tree", func(t *testing.T) {
		repo := t.TempDir()
		if out, err := exec.Command("git", "init", "-q", repo).CombinedOutput(); err != nil {
			t.Fatalf("git init: %v %s", err, out)
		}
		inside := filepath.Join(repo, "deep", "er")
		if err := os.MkdirAll(inside, 0o700); err != nil {
			t.Fatal(err)
		}
		key := filepath.Join(inside, "supplier.key")
		if code, _, stderr := runCmd(t, "keygen", "-out", key); code != 1 || !strings.Contains(stderr, inTree) {
			t.Fatalf("keygen in a work tree exited %d with %q", code, stderr)
		}
		// A key made outside and moved in is refused by sign too.
		outside := keyFile(t)
		b, _ := os.ReadFile(outside)
		if err := os.WriteFile(key, b, 0o600); err != nil {
			t.Fatal(err)
		}
		code, _, stderr := runCmd(t, "sign", "-key", key, "-pack", packCopy(t), "-version", todayVersion, "-status", "draft")
		if code != 1 || !strings.Contains(stderr, inTree) {
			t.Fatalf("sign with a key in a work tree exited %d with %q", code, stderr)
		}
	})

	t.Run("a key file that is a link into a git work tree", func(t *testing.T) {
		repo := t.TempDir()
		if out, err := exec.Command("git", "init", "-q", repo).CombinedOutput(); err != nil {
			t.Fatalf("git init: %v %s", err, out)
		}
		outside := keyFile(t)
		b, _ := os.ReadFile(outside)
		inside := filepath.Join(repo, "supplier.key")
		if err := os.WriteFile(inside, b, 0o600); err != nil {
			t.Fatal(err)
		}
		link := filepath.Join(t.TempDir(), "link.key")
		if err := os.Symlink(inside, link); err != nil {
			t.Fatal(err)
		}
		code, _, stderr := runCmd(t, "sign", "-key", link, "-pack", packCopy(t), "-version", todayVersion, "-status", "draft")
		if code != 1 || !strings.Contains(stderr, inTree) {
			t.Fatalf("sign with a linked key exited %d with %q", code, stderr)
		}
	})

	t.Run("a key file that is a directory", func(t *testing.T) {
		code, _, stderr := runCmd(t, "sign", "-key", t.TempDir(), "-pack", packCopy(t), "-version", todayVersion, "-status", "draft")
		if code != 1 || !strings.Contains(stderr, "not a regular file") {
			t.Fatalf("sign with a directory as the key exited %d with %q", code, stderr)
		}
	})

	t.Run("a listed name that is a symbolic link", func(t *testing.T) {
		dir := packCopy(t)
		elsewhere := filepath.Join(t.TempDir(), "s.json")
		b, _ := os.ReadFile(filepath.Join(dir, "statements.json"))
		if err := os.WriteFile(elsewhere, b, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(filepath.Join(dir, "statements.json")); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(elsewhere, filepath.Join(dir, "statements.json")); err != nil {
			t.Fatal(err)
		}
		code, _, stderr := runCmd(t, "sign", "-key", keyFile(t), "-pack", dir, "-version", todayVersion, "-status", "draft")
		if code != 1 || !strings.Contains(stderr, "not a regular file") {
			t.Fatalf("sign over a linked data file exited %d with %q", code, stderr)
		}
		if after, _ := os.ReadFile(elsewhere); !bytes.Equal(after, b) {
			t.Fatal("sign wrote through the link")
		}
	})

	for name, version := range map[string]string{
		"a malformed version":           "2099-01-01",
		"a version not dated today UTC": "2098-12-31.1",
	} {
		t.Run(name, func(t *testing.T) {
			code, _, stderr := runCmd(t, "sign", "-key", keyFile(t), "-pack", packCopy(t), "-version", version, "-status", "draft")
			if code != 1 || !strings.Contains(stderr, "pack_version") {
				t.Fatalf("sign exited %d with %q", code, stderr)
			}
		})
	}

	t.Run("a .DS_Store in the pack folder", func(t *testing.T) {
		dir := packCopy(t)
		if err := os.WriteFile(filepath.Join(dir, ".DS_Store"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		code, _, stderr := runCmd(t, "sign", "-key", keyFile(t), "-pack", dir, "-version", todayVersion, "-status", "draft")
		if code != 1 || !strings.Contains(stderr, ".DS_Store") {
			t.Fatalf("sign exited %d with %q", code, stderr)
		}
	})
}

// A directory that cannot be examined is not taken to be outside a work tree. A regular
// file stands in for one here: looking for an entry under it fails, and not with "does not
// exist".
func TestInWorkTreeRefusesWhatItCannotExamine(t *testing.T) {
	file := filepath.Join(t.TempDir(), "plain")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	err := inWorkTree(file)
	if err == nil || errors.Is(err, ErrKeyInTree) || !strings.Contains(err.Error(), "cannot tell") {
		t.Fatalf("inWorkTree = %v, want a refusal that says it cannot tell", err)
	}
	if err := inWorkTree(filepath.Dir(file)); err != nil {
		t.Fatalf("control: a plain temporary directory was refused: %v", err)
	}
}

func TestVerifyNamesAMissingDirectory(t *testing.T) {
	code, _, stderr := runCmd(t, "verify", "-pack", filepath.Join(t.TempDir(), "nope"))
	if code != 1 || !strings.Contains(stderr, "is not a directory") {
		t.Fatalf("verify of a missing directory exited %d with %q", code, stderr)
	}
}

func TestAFlagErrorIsNamed(t *testing.T) {
	code, _, stderr := runCmd(t, "sign", "-key", "k", "-pack", "d", "-version", "v", "-status", "draft", "-force")
	if code != 2 || !strings.Contains(stderr, "-force") {
		t.Fatalf("an unknown flag exited %d with %q; want 2 and the flag named", code, stderr)
	}
}

func TestUsageErrorsExitTwo(t *testing.T) {
	for _, args := range [][]string{nil, {"bless"}, {"keygen"}, {"sign", "-key", "k"}, {"verify"}, {"verify", "-pack", "d", "-key-hex", "zz"}} {
		if code, _, _ := runCmd(t, args...); code != 2 {
			t.Errorf("packsign %q exited %d, want 2", args, code)
		}
	}
}
