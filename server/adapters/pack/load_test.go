package pack

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

// unlistable is a pack whose files read but whose directory does not list.
type unlistable struct{ fstest.MapFS }

func (u unlistable) ReadDir(string) ([]fs.DirEntry, error) { return nil, fs.ErrPermission }

func (u unlistable) Open(name string) (fs.File, error) {
	if name == "." {
		return nil, fs.ErrPermission
	}
	return u.MapFS.Open(name)
}

// What Load does that TestPackSignature does not name.
func TestLoadRefusesWhatTheRequiredCheckDoesNotName(t *testing.T) {
	trusted, other := testKey("trusted"), testKey("other")
	keys := keysFor(trusted)
	issuedAt := day(2026, 10, 4).Add(3 * time.Hour)
	good := func() map[string][]byte { return signed(t, trusted, issuedAt) }

	cases := []struct {
		name  string
		files func(t *testing.T) map[string][]byte
		want  error
	}{
		{"manifest signed by another key under a known key_id", func(t *testing.T) map[string][]byte {
			f := good()
			return signRaw(f, other, f[fileManifest])
		}, ErrAltered},
		{"manifest.sig without its newline", func(t *testing.T) map[string][]byte {
			f := good()
			f[fileSignature] = bytes.TrimSuffix(f[fileSignature], []byte("\n"))
			return f
		}, ErrMalformed},
		{"manifest.sig in upper case", func(t *testing.T) map[string][]byte {
			f := good()
			f[fileSignature] = append(bytes.ToUpper(bytes.TrimSuffix(f[fileSignature], []byte("\n"))), '\n')
			return f
		}, ErrMalformed},
		{"key_id not hex", func(t *testing.T) map[string][]byte {
			return resign(t, good(), trusted, nil, func(m map[string]any) { m["key_id"] = "not-a-key-id" })
		}, ErrMalformed},
		{"schema version written as 1.0", func(t *testing.T) map[string][]byte {
			f := good()
			return signRaw(f, trusted, bytes.Replace(f[fileManifest], []byte(`"schema_version": 1,`), []byte(`"schema_version": 1.0,`), 1))
		}, ErrUnknownSchema},
		{"a null field", func(t *testing.T) map[string][]byte {
			return resign(t, good(), trusted, nil, func(m map[string]any) { m["status"] = nil })
		}, ErrMalformed},
		{"issued_at with an offset", func(t *testing.T) map[string][]byte {
			return resign(t, good(), trusted, nil, func(m map[string]any) { m["issued_at"] = "2026-10-04T13:00:00" + "+10" + ":00" })
		}, ErrMalformed},
		{"pack_version dated another day", func(t *testing.T) map[string][]byte {
			return resign(t, good(), trusted, nil, func(m map[string]any) { m["pack_version"] = "2026-10-03.1" })
		}, ErrMalformed},
		{"a sixth listed file", func(t *testing.T) map[string][]byte {
			return resign(t, good(), trusted, func(f map[string][]byte) { f["fixtures.json"] = []byte("{}") }, func(m map[string]any) {
				m["files"] = append(m["files"].([]any), map[string]any{"path": "fixtures.json", "sha256": "00"})
			})
		}, ErrMalformed},
		{"a table core refuses", func(t *testing.T) map[string][]byte {
			return resign(t, good(), trusted, func(f map[string][]byte) {
				f[fileRouting] = bytes.Replace(f[fileRouting], []byte(`"model": "none"`), []byte(`"model": "coach"`), 1)
			}, nil)
		}, ErrMalformed},
		{"a resource date that is not a date", func(t *testing.T) map[string][]byte {
			return resign(t, good(), trusted, func(f map[string][]byte) {
				f[fileResources] = bytes.Replace(f[fileResources], []byte(`"2000-01-01"`), []byte(`"2000-13-01"`), 1)
			}, nil)
		}, ErrMalformed},
		{"a data file that is not valid UTF-8", func(t *testing.T) map[string][]byte {
			return resign(t, good(), trusted, func(f map[string][]byte) {
				f[fileJurisdictions] = bytes.Replace(f[fileJurisdictions], []byte("an act"), []byte("an \xe9ct"), 1)
			}, nil)
		}, ErrMalformed},
		{"a manifest nested beyond the bound", func(t *testing.T) map[string][]byte {
			deep := strings.Repeat("[", maxDepth+2) + strings.Repeat("]", maxDepth+2)
			return resign(t, good(), trusted, nil, func(m map[string]any) { m["files"] = json.RawMessage(deep) })
		}, ErrMalformed},
		{"a manifest larger than the bound", func(t *testing.T) map[string][]byte {
			f := good()
			return signRaw(f, trusted, append(bytes.Clone(f[fileManifest]), bytes.Repeat([]byte(" "), maxManifest)...))
		}, ErrMalformed},
		{"a counter of zero", func(t *testing.T) map[string][]byte {
			return resign(t, good(), trusted, nil, func(m map[string]any) { m["pack_version"] = "2026-10-04.0" })
		}, ErrMalformed},
		{"a zero-padded counter", func(t *testing.T) map[string][]byte {
			return resign(t, good(), trusted, nil, func(m map[string]any) { m["pack_version"] = "2026-10-04.01" })
		}, ErrMalformed},
		{"a resource verified after the pack was issued", func(t *testing.T) map[string][]byte {
			return resign(t, good(), trusted, func(f map[string][]byte) {
				f[fileResources] = bytes.Replace(f[fileResources], []byte(`"2000-01-01"`), []byte(`"2026-10-05"`), 1)
			}, nil)
		}, ErrMalformed},
		{"a statement with an empty signature", func(t *testing.T) map[string][]byte {
			return resign(t, good(), trusted, editStatements(t, func(s []map[string]any) { s[0]["signature"] = "" }), nil)
		}, ErrMalformed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := load(c.files(t), keys)
			if !errors.Is(err, c.want) {
				t.Fatalf("Load = %v, want %v", err, c.want)
			}
		})
	}

	t.Run("a listed name that is a symbolic link", func(t *testing.T) {
		fsys := mapFS(good())
		fsys[fileLexicon].Mode = fs.ModeSymlink | 0o644
		if _, err := (Loader{FS: fsys, Keys: keys}).Load(); !errors.Is(err, ErrExtraFile) {
			t.Fatalf("Load = %v, want ErrExtraFile", err)
		}
	})

	t.Run("a key table holding one id twice", func(t *testing.T) {
		twice := append(keysFor(trusted), keysFor(trusted)...)
		twice[0].Retired = day(2020, 1, 1)
		if _, err := load(good(), twice); !errors.Is(err, ErrUnknownKey) {
			t.Fatalf("Load = %v, want ErrUnknownKey", err)
		}
	})

	t.Run("a directory that cannot be listed", func(t *testing.T) {
		if _, err := (Loader{FS: unlistable{mapFS(good())}, Keys: keys}).Load(); !errors.Is(err, ErrMalformed) {
			t.Fatalf("Load = %v, want ErrMalformed", err)
		}
	})

	t.Run("a key whose public half is unusable", func(t *testing.T) {
		broken := keysFor(trusted)
		broken[0].Public = "zz"
		if _, err := load(good(), broken); !errors.Is(err, ErrUnknownKey) {
			t.Fatalf("Load = %v, want ErrUnknownKey", err)
		}
	})
}
