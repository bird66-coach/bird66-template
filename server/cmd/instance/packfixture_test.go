package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"mentor.example/server/adapters/pack"
)

// The tests sign the root pack's five data files with a key made from a fixed phrase, so
// no key, seed or signature is a literal and the instance's tests do not wait on the
// supplier's signature.

func packTestKey(phrase string) ed25519.PrivateKey {
	seed := sha256.Sum256([]byte(phrase))
	return ed25519.NewKeyFromSeed(seed[:])
}

func trustOnly(priv ed25519.PrivateKey) []pack.Key {
	return []pack.Key{pack.PublicKey(priv.Public().(ed25519.PublicKey))}
}

// signedPackFiles signs the root pack's data files with priv, issued now.
func signedPackFiles(t *testing.T, priv ed25519.PrivateKey) map[string][]byte {
	t.Helper()
	data := map[string][]byte{}
	for _, name := range pack.DataFiles {
		b, err := os.ReadFile(filepath.Join("..", "..", "..", "pack", name))
		if err != nil {
			t.Fatal(err)
		}
		data[name] = b
	}
	issuedAt := time.Now().UTC().Truncate(time.Second)
	files, err := pack.Sign(data, priv, issuedAt.Format(time.DateOnly)+".1", "draft", issuedAt)
	if err != nil {
		t.Fatalf("pack.Sign: %v", err)
	}
	return files
}

func packLoaderOver(files map[string][]byte, keys []pack.Key) pack.Loader {
	fsys := fstest.MapFS{}
	for name, b := range files {
		fsys[name] = &fstest.MapFile{Data: b, Mode: 0o644}
	}
	return pack.Loader{FS: fsys, Keys: keys}
}

// goodPack is a loader over a pack signed in the test, under its own key.
func goodPack(t *testing.T) pack.Loader {
	t.Helper()
	priv := packTestKey("instance test pack")
	return packLoaderOver(signedPackFiles(t, priv), trustOnly(priv))
}

// refusedPacks are AC 2's four refusals, each with its reason word.
func refusedPacks(t *testing.T) map[string]pack.Loader {
	t.Helper()
	priv := packTestKey("instance test pack")
	good := signedPackFiles(t, priv)

	unsigned := maps.Clone(good)
	delete(unsigned, "manifest.sig")

	var m map[string]any
	if err := json.Unmarshal(good["manifest.json"], &m); err != nil {
		t.Fatal(err)
	}
	m["schema_version"] = 2
	manifest, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	schema := maps.Clone(good)
	schema["manifest.json"] = manifest
	schema["manifest.sig"] = []byte(hex.EncodeToString(ed25519.Sign(priv, pack.ManifestMessage(manifest))) + "\n")

	altered := maps.Clone(good)
	b := append([]byte(nil), altered["resources.json"]...)
	b[len(b)-1] = ' '
	altered["resources.json"] = b

	return map[string]pack.Loader{
		"pack_unsigned":       packLoaderOver(unsigned, trustOnly(priv)),
		"pack_unknown_key":    packLoaderOver(good, trustOnly(packTestKey("another supplier"))),
		"pack_unknown_schema": packLoaderOver(schema, trustOnly(priv)),
		"pack_altered":        packLoaderOver(altered, trustOnly(priv)),
	}
}
