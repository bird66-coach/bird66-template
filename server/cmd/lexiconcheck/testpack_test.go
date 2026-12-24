package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"mentor.example/server/adapters/pack"
	"mentor.example/server/core"
)

// The test pack. Until the owner signs the lists as ruled, the tree's own pack holds
// lists that do not compile, so these tests read the prepared lists instead: the root
// pack's other four data files and pack-awaiting-signature/lexicon.json, signed here with
// a key made from a phrase and loaded through the real loader under that key alone. No
// key, seed or signature is a literal. This helper leaves with the prepared file, when
// the signed pack lands and the tests read the embedded pack.

const repoRoot = "../../.."

// testPack is a loader over the pack carrying the prepared lists.
func testPack(t *testing.T) pack.Loader {
	t.Helper()
	data := map[string][]byte{}
	for _, name := range pack.DataFiles {
		b, err := os.ReadFile(filepath.Join(repoRoot, "pack", name))
		if err != nil {
			t.Fatal(err)
		}
		data[name] = b
	}
	prepared, err := os.ReadFile(filepath.Join(repoRoot, "pack-awaiting-signature", "lexicon.json"))
	if err != nil {
		t.Fatal(err)
	}
	data["lexicon.json"] = prepared

	seed := sha256.Sum256([]byte("lexicon check test pack"))
	priv := ed25519.NewKeyFromSeed(seed[:])
	issuedAt := time.Now().UTC().Truncate(time.Second)
	files, err := pack.Sign(data, priv, issuedAt.Format(time.DateOnly)+".1", "draft", issuedAt)
	if err != nil {
		t.Fatalf("pack.Sign: %v", err)
	}
	fsys := fstest.MapFS{}
	for name, b := range files {
		fsys[name] = &fstest.MapFile{Data: b, Mode: 0o644}
	}
	return pack.Loader{FS: fsys, Keys: []pack.Key{pack.PublicKey(priv.Public().(ed25519.PublicKey))}}
}

// testLexicon is the prepared lists, loaded and compiled.
func testLexicon(t *testing.T) *core.CompiledLexicon {
	t.Helper()
	p, err := testPack(t).Load()
	if err != nil {
		t.Fatalf("the test pack does not load: %v", err)
	}
	lex, err := core.NewLexicon(p.Lexicon)
	if err != nil {
		t.Fatalf("the prepared lists do not compile: %v", err)
	}
	return lex
}
