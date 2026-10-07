package pack

import (
	"bytes"
	"errors"
	"maps"
	"testing"
	"time"

	"mentor.example/server/core"
)

func TestSignedPacksLoad(t *testing.T) {
	priv := testKey("sign")
	issuedAt := day(2026, 10, 4).Add(3 * time.Hour)
	files := signed(t, priv, issuedAt)
	if len(files) != 7 {
		t.Fatalf("Sign wrote %d files, want 7", len(files))
	}
	p, err := load(files, keysFor(priv))
	if err != nil {
		t.Fatalf("Load of Sign's output: %v", err)
	}
	if p.Version != versionFor(issuedAt) || !p.Draft || !p.IssuedAt.Equal(issuedAt) || len(p.Hash) != 64 {
		t.Errorf("the pack's head is %q %v %v %q", p.Version, p.Draft, p.IssuedAt, p.Hash)
	}
	if len(p.Statements) != 10 || p.Statements[0].KeyID != KeyID(pub(priv)) || len(p.Statements[0].Signature) != 128 {
		t.Errorf("the statements were not signed: %+v", p.Statements[0])
	}

	final, err := Sign(testData(t), priv, versionFor(issuedAt), "final", issuedAt)
	if err != nil {
		t.Fatal(err)
	}
	if p, err := load(final, keysFor(priv)); err != nil || p.Draft {
		t.Errorf("a final pack loaded as draft %v, err %v", p.Draft, err)
	}
}

func TestSignWritesOneCanonicalForm(t *testing.T) {
	priv := testKey("canonical")
	issuedAt := day(2026, 10, 4)
	data := testData(t)
	data[fileJurisdictions] = bytes.Replace(data[fileJurisdictions], []byte(`"an act"`), []byte(`"an act <b> & more"`), 1)
	first, err := Sign(data, priv, versionFor(issuedAt), "draft", issuedAt)
	if err != nil {
		t.Fatal(err)
	}
	again := map[string][]byte{}
	for _, name := range DataFiles {
		again[name] = first[name]
	}
	second, err := Sign(again, priv, versionFor(issuedAt), "draft", issuedAt)
	if err != nil {
		t.Fatal(err)
	}
	if !maps.EqualFunc(first, second, bytes.Equal) {
		t.Error("re-signing Sign's own output changed its bytes")
	}
	if !bytes.Contains(first[fileJurisdictions], []byte(`"an act <b> & more"`)) {
		t.Error("Sign escaped HTML")
	}
	if !bytes.HasPrefix(first[fileManifest], []byte("{\n  \"schema_version\": 1,\n  \"pack_version\"")) || !bytes.HasSuffix(first[fileManifest], []byte("}\n")) {
		t.Errorf("the manifest is not in canonical order and form:\n%s", first[fileManifest])
	}
}

func TestSignRefusesBadInputs(t *testing.T) {
	priv := testKey("refuse")
	issuedAt := day(2026, 10, 4).Add(3 * time.Hour)
	cases := map[string]func() (map[string][]byte, string, string, time.Time){
		"malformed version": func() (map[string][]byte, string, string, time.Time) {
			return testData(t), "2026-10-04", "draft", issuedAt
		},
		"version dated another day": func() (map[string][]byte, string, string, time.Time) {
			return testData(t), "2026-10-03.1", "draft", issuedAt
		},
		"unknown status": func() (map[string][]byte, string, string, time.Time) {
			return testData(t), versionFor(issuedAt), "DRAFT", issuedAt
		},
		"a fraction of a second": func() (map[string][]byte, string, string, time.Time) {
			return testData(t), versionFor(issuedAt), "draft", issuedAt.Add(time.Millisecond)
		},
		"a missing data file": func() (map[string][]byte, string, string, time.Time) {
			d := testData(t)
			delete(d, fileRouting)
			return d, versionFor(issuedAt), "draft", issuedAt
		},
		"an extra data file": func() (map[string][]byte, string, string, time.Time) {
			d := testData(t)
			d["fixtures.json"] = []byte("{}")
			return d, versionFor(issuedAt), "draft", issuedAt
		},
		"a table the loader would refuse": func() (map[string][]byte, string, string, time.Time) {
			d := testData(t)
			d[fileRouting] = bytes.Replace(d[fileRouting], []byte(`"model":"none"`), []byte(`"model":"coach"`), 1)
			return d, versionFor(issuedAt), "draft", issuedAt
		},
		"a repeated key": func() (map[string][]byte, string, string, time.Time) {
			d := testData(t)
			d[fileRouting] = bytes.Replace(d[fileRouting], []byte(`{"classifier":"classifier",`), []byte(`{"classifier":"coach","classifier":"classifier",`), 1)
			return d, versionFor(issuedAt), "draft", issuedAt
		},
		"data after the value": func() (map[string][]byte, string, string, time.Time) {
			d := testData(t)
			d[fileLexicon] = append(d[fileLexicon], " {}"...)
			return d, versionFor(issuedAt), "draft", issuedAt
		},
		"a statement that is not valid UTF-8": func() (map[string][]byte, string, string, time.Time) {
			d := testData(t)
			d[fileStatements] = bytes.Replace(d[fileStatements], []byte("Test words"), []byte("T\xe9st words"), 1)
			return d, versionFor(issuedAt), "draft", issuedAt
		},
		"a counter of zero": func() (map[string][]byte, string, string, time.Time) {
			return testData(t), "2026-10-04.0", "draft", issuedAt
		},
		"an unknown field": func() (map[string][]byte, string, string, time.Time) {
			d := testData(t)
			d[fileRouting] = []byte(`{"classifier":"classifier","routes":[],"vendor":"x"}`)
			return d, versionFor(issuedAt), "draft", issuedAt
		},
	}
	// Each edit below must find its bytes, or the case would pass for the wrong reason.
	base := testData(t)
	for _, want := range [][2]string{{fileRouting, `"model":"none"`}, {fileRouting, `{"classifier":"classifier",`}, {fileStatements, "Test words"}} {
		if !bytes.Contains(base[want[0]], []byte(want[1])) {
			t.Fatalf("%s does not hold %q", want[0], want[1])
		}
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			data, version, status, at := c()
			if _, err := Sign(data, priv, version, status, at); !errors.Is(err, ErrSign) {
				t.Fatalf("Sign = %v, want ErrSign", err)
			}
		})
	}
}

func TestLoadPresentsTheTables(t *testing.T) {
	priv := testKey("tables")
	p, err := load(signed(t, priv, day(2026, 10, 4)), keysFor(priv))
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Resources) != 2 || p.Resources[0].Country != "US" || p.Resources[0].Resources[0].VerifiedOn != day(2000, 1, 1) {
		t.Errorf("resources: %+v", p.Resources)
	}
	if len(p.Register) != 1 || p.Register[0].Decision != "do_not_enter" {
		t.Errorf("register: %+v", p.Register)
	}
	if len(p.Lexicon) != 1 || p.Lexicon[0].Terms[0].Term != "cure" {
		t.Errorf("lexicon: %+v", p.Lexicon)
	}
	if len(p.Routing) != 7 || p.Classifier != core.ClassifierRole {
		t.Errorf("routing: %+v", p.Routing)
	}
}
