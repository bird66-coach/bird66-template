// Command packsign is the supplier's offline signing command for the pack.
//
//	packsign keygen -out FILE
//	packsign sign -key FILE -pack DIR -version V -status draft|final
//	packsign verify -pack DIR [-key-hex HEX]
//
// keygen writes a new key's 32-byte seed as hex to FILE, mode 0600, and prints the key's
// id and public half for the compiled key table. sign holds the pack's five data files to
// the loader's checks, signs them with the key in FILE, writes all seven files, each
// replaced whole and the signature last, and verifies what it wrote. verify runs the
// instance's loader on DIR and says which keys it verified under. The key file never enters a git work tree: keygen and sign
// refuse one there. The command reads no environment and makes no network call.
//
// It exits 0 on success, 1 on a refusal and 2 on a usage error.
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	iofs "io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"mentor.example/server/adapters/pack"
)

// ErrKeyInTree is returned when a key file is inside a git work tree.
var ErrKeyInTree = errors.New("packsign: the key file is inside a git work tree; keep it outside every repository")

// errUsage marks a usage error, which exits 2.
var errUsage = errors.New("usage")

// packFiles are the seven files a pack directory may hold, in the order sign writes them:
// the data files, then the manifest, and its signature last, so a write that stops
// part-way never leaves a new manifest under a signature that verifies it.
var packFiles = append(append([]string{}, pack.DataFiles...), pack.ManifestFile, pack.SignatureFile)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, time.Now, rand.Reader))
}

const usage = `usage:
  packsign keygen -out FILE
  packsign sign -key FILE -pack DIR -version V -status draft|final
  packsign verify -pack DIR [-key-hex HEX]`

// run is the command, with its clock and randomness passed in.
func run(args []string, stdout, stderr io.Writer, now func() time.Time, random io.Reader) int {
	err := dispatch(args, stdout, now, random)
	switch {
	case err == nil:
		return 0
	case errors.Is(err, errUsage):
		fmt.Fprintf(stderr, "packsign: %v\n%s\n", err, usage)
		return 2
	default:
		fmt.Fprintln(stderr, err)
		return 1
	}
}

func dispatch(args []string, stdout io.Writer, now func() time.Time, random io.Reader) error {
	if len(args) == 0 {
		return fmt.Errorf("%w: no subcommand", errUsage)
	}
	fs := flag.NewFlagSet("packsign "+args[0], flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	switch args[0] {
	case "keygen":
		out := fs.String("out", "", "the key file to create")
		if err := parse(fs, args[1:]); err != nil {
			return fmt.Errorf("%w: %v", errUsage, err)
		}
		if *out == "" {
			return fmt.Errorf("%w: keygen needs -out", errUsage)
		}
		return keygen(*out, stdout, random)
	case "sign":
		key := fs.String("key", "", "the key file")
		dir := fs.String("pack", "", "the pack directory")
		version := fs.String("version", "", "the pack version, YYYY-MM-DD.N with today's UTC date")
		status := fs.String("status", "", "draft or final")
		if err := parse(fs, args[1:]); err != nil {
			return fmt.Errorf("%w: %v", errUsage, err)
		}
		if *key == "" || *dir == "" || *version == "" || *status == "" {
			return fmt.Errorf("%w: sign needs -key, -pack, -version and -status", errUsage)
		}
		return sign(*key, *dir, *version, *status, stdout, now)
	case "verify":
		dir := fs.String("pack", "", "the pack directory")
		keyHex := fs.String("key-hex", "", "a public key to verify under instead of the compiled keys")
		if err := parse(fs, args[1:]); err != nil {
			return fmt.Errorf("%w: %v", errUsage, err)
		}
		if *dir == "" {
			return fmt.Errorf("%w: verify needs -pack", errUsage)
		}
		return verify(*dir, *keyHex, stdout)
	}
	return fmt.Errorf("%w: unknown subcommand %q", errUsage, args[0])
}

func parse(fs *flag.FlagSet, args []string) error {
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	return nil
}

// inWorkTree refuses a directory that is inside a git work tree: dir, or any directory
// above it, holds a .git entry. dir is absolute with its symbolic links resolved. A
// directory that cannot be examined is refused too: not knowing is not "outside".
func inWorkTree(dir string) error {
	for {
		_, err := os.Lstat(filepath.Join(dir, ".git"))
		switch {
		case err == nil:
			return fmt.Errorf("%w (%s)", ErrKeyInTree, dir)
		case !errors.Is(err, iofs.ErrNotExist):
			return fmt.Errorf("packsign: cannot tell whether %s is inside a git work tree: %v", dir, err)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return nil
		}
		dir = parent
	}
}

// realDir is a directory's absolute path with its symbolic links resolved.
func realDir(dir string) (string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", fmt.Errorf("packsign: %v", err)
	}
	real, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", fmt.Errorf("packsign: the key file's directory: %v", err)
	}
	return real, nil
}

func keygen(out string, stdout io.Writer, random io.Reader) error {
	dir, err := realDir(filepath.Dir(out))
	if err != nil {
		return err
	}
	if err := inWorkTree(dir); err != nil {
		return err
	}
	pub, priv, err := ed25519.GenerateKey(random)
	if err != nil {
		return fmt.Errorf("packsign: keygen: %v", err)
	}
	// O_EXCL refuses an existing file, and a symbolic link in its place.
	path := filepath.Join(dir, filepath.Base(out))
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("packsign: keygen: %v", err)
	}
	_, err = f.WriteString(hex.EncodeToString(priv.Seed()) + "\n")
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		// A partial key file would refuse the next keygen and sign nothing.
		_ = os.Remove(path)
		return fmt.Errorf("packsign: keygen: %v", err)
	}
	k := pack.PublicKey(pub)
	fmt.Fprintf(stdout, "packsign: key written\nID: %s\nPublic: %s\n", k.ID, k.Public)
	return nil
}

// readKey reads a key file, refusing one inside a work tree, one that is not a regular
// file, or one readable by anyone else. A symbolic link is resolved first, so a link from
// outside a work tree to a key inside one is refused. The file is opened once, and its
// mode is read from the open file.
func readKey(path string) (ed25519.PrivateKey, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("packsign: %v", err)
	}
	real, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return nil, fmt.Errorf("packsign: the key file: %v", err)
	}
	if err := inWorkTree(filepath.Dir(real)); err != nil {
		return nil, err
	}
	f, err := os.Open(real)
	if err != nil {
		return nil, fmt.Errorf("packsign: the key file: %v", err)
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("packsign: the key file: %v", err)
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("packsign: the key file is not a regular file")
	}
	if info.Mode().Perm()&0o077 != 0 {
		return nil, fmt.Errorf("packsign: the key file's mode is %04o; it must be readable by its owner only (0600)", info.Mode().Perm())
	}
	b, err := io.ReadAll(io.LimitReader(f, 1024))
	if err != nil {
		return nil, fmt.Errorf("packsign: the key file: %v", err)
	}
	seed, err := hex.DecodeString(strings.TrimSuffix(string(b), "\n"))
	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, errors.New("packsign: the key file does not hold a 32-byte seed in hex")
	}
	return ed25519.NewKeyFromSeed(seed), nil
}

var versionRE = regexp.MustCompile(`^([0-9]{4}-[0-9]{2}-[0-9]{2})\.([1-9][0-9]{0,5})$`)

// laterVersion refuses a version that is not after the one the directory's manifest
// carries: a re-sign takes a new counter, so that a version names one pack. A manifest
// that is missing or unreadable carries no version to compare with.
func laterVersion(dir, version string) error {
	b, err := os.ReadFile(filepath.Join(dir, pack.ManifestFile))
	if err != nil {
		return nil
	}
	var m struct {
		PackVersion string `json:"pack_version"`
	}
	if json.Unmarshal(b, &m) != nil {
		return nil
	}
	old, next := versionRE.FindStringSubmatch(m.PackVersion), versionRE.FindStringSubmatch(version)
	if old == nil || next == nil {
		return nil // Sign refuses a malformed -version itself
	}
	oldN, _ := strconv.Atoi(old[2])
	nextN, _ := strconv.Atoi(next[2])
	if next[1] < old[1] || (next[1] == old[1] && nextN <= oldN) {
		return fmt.Errorf("packsign: -version %s is not after the pack's current %s; a re-sign takes a new counter", version, m.PackVersion)
	}
	return nil
}

func sign(keyPath, dir, version, status string, stdout io.Writer, now func() time.Time) error {
	priv, err := readKey(keyPath)
	if err != nil {
		return err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("packsign: the pack directory: %v", err)
	}
	for _, e := range entries {
		if !slices.Contains(packFiles, e.Name()) {
			return fmt.Errorf("packsign: %s holds %s, which is not one of the pack's seven files; remove it", dir, e.Name())
		}
		// A symbolic link would be read and written through, outside the directory.
		if !e.Type().IsRegular() {
			return fmt.Errorf("packsign: %s in %s is not a regular file", e.Name(), dir)
		}
	}
	if err := laterVersion(dir, version); err != nil {
		return err
	}
	data := map[string][]byte{}
	for _, name := range pack.DataFiles {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return fmt.Errorf("packsign: %v", err)
		}
		data[name] = b
	}
	// Sign holds the files to the loader's checks, so nothing is written unless the
	// result would load.
	files, err := pack.Sign(data, priv, version, status, now().UTC().Truncate(time.Second))
	if err != nil {
		return fmt.Errorf("packsign: nothing was written: %v", err)
	}
	for _, name := range packFiles {
		if err := replaceFile(filepath.Join(dir, name), files[name]); err != nil {
			return fmt.Errorf("packsign: writing %s; the pack does not verify until a sign succeeds: %v", name, err)
		}
	}
	own := pack.PublicKey(priv.Public().(ed25519.PublicKey))
	p, err := pack.Loader{FS: os.DirFS(dir), Keys: []pack.Key{own}}.Load()
	if err != nil {
		return fmt.Errorf("packsign: what was written does not verify: %v", err)
	}
	fmt.Fprintf(stdout, "packsign: %s %s signed and verified\n", p.Version, p.Hash)
	if !slices.ContainsFunc(pack.SupplierKeys, func(k pack.Key) bool { return k.ID == own.ID }) {
		fmt.Fprintf(stdout, "packsign: note: key %s is not in the compiled key table; an instance refuses this pack until it is\n", own.ID)
	}
	return nil
}

// replaceFile writes b beside path and renames it into place, so a file is either its old
// bytes or its new ones.
func replaceFile(path string, b []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".packsign-*")
	if err != nil {
		return err
	}
	_, err = tmp.Write(b)
	if err == nil {
		err = tmp.Chmod(0o644)
	}
	if err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), path)
	}
	if err != nil {
		_ = os.Remove(tmp.Name())
	}
	return err
}

func verify(dir, keyHex string, stdout io.Writer) error {
	keys, under := pack.SupplierKeys, "the compiled keys"
	if keyHex != "" {
		b, err := hex.DecodeString(keyHex)
		if err != nil || len(b) != ed25519.PublicKeySize || hex.EncodeToString(b) != keyHex {
			return fmt.Errorf("%w: -key-hex is not 64 lowercase hex characters", errUsage)
		}
		given := pack.PublicKey(ed25519.PublicKey(b))
		keys, under = []pack.Key{given}, "the given key "+given.ID+", not the compiled keys"
	}
	// A path that is not a directory would otherwise read as an unsigned pack.
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return fmt.Errorf("packsign: %s is not a directory", dir)
	}
	p, err := pack.Loader{FS: os.DirFS(dir), Keys: keys}.Load()
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "packsign: %s %s verified\npacksign: under %s\n", p.Version, p.Hash, under)
	return nil
}
