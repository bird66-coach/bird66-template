package pack

import (
	"bytes"
	"encoding/json"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestPackSignature is the pack's required check. It uses no database, network or
// environment, and never skips.
func TestPackSignature(t *testing.T) {
	start := time.Now().UTC().Truncate(time.Second)

	t.Run("the_tree_pack", func(t *testing.T) {
		p, err := Loader{FS: Embedded(), Keys: SupplierKeys}.Load()
		if err != nil {
			t.Fatalf("the pack in the tree does not verify under the compiled keys: %v", err)
		}
		// The names and the number are read from testdata, kept out of Go source.
		raw, err := os.ReadFile(filepath.Join("testdata", "expected.json"))
		if err != nil {
			t.Fatal(err)
		}
		var want struct {
			Country      string `json:"country"`
			CrisisNumber int    `json:"crisis_number"`
			YouthLine    string `json:"youth_line"`
		}
		if err := json.Unmarshal(raw, &want); err != nil || want.CrisisNumber == 0 || want.YouthLine == "" {
			t.Fatalf("testdata/expected.json is unreadable: %v", err)
		}
		number := strconv.Itoa(want.CrisisNumber)
		for _, band := range []string{"18_24", "25_plus"} {
			var hasNumber, hasYouth, found bool
			for _, e := range p.Resources {
				if e.Country != want.Country || !slices.Contains(e.AgeBands, band) {
					continue
				}
				found = true
				for _, r := range e.Resources {
					hasNumber = hasNumber || r.Phone == number
					hasYouth = hasYouth || r.Name == want.YouthLine
				}
			}
			if !found {
				t.Errorf("the table has no %s entry for band %s", want.Country, band)
			}
			if !hasNumber {
				t.Errorf("band %s lists no resource on the national crisis number", band)
			}
			if band == "18_24" && !hasYouth {
				t.Errorf("band 18_24 does not list %s beside the national crisis number", want.YouthLine)
			}
		}
	})

	t.Run("ten_years_on", func(t *testing.T) {
		priv := testKey("ten years")
		issuedAt := start.AddDate(-10, 0, -1)
		p, err := load(signed(t, priv, issuedAt), keysFor(priv))
		if err != nil {
			t.Fatalf("a pack issued ten years and a day ago was refused: %v", err)
		}
		if !p.IssuedAt.Equal(issuedAt) {
			t.Fatalf("IssuedAt = %v, want %v", p.IssuedAt, issuedAt)
		}
	})

	t.Run("retired_key", func(t *testing.T) {
		retiredKey, liveKey := testKey("retired"), testKey("live")
		retiredOn := day(2030, 1, 1)
		keys := keysFor(retiredKey, liveKey)
		keys[0].Retired = retiredOn
		issues := map[string]time.Time{
			"the day before":       retiredOn.Add(-24 * time.Hour),
			"one second before":    retiredOn.Add(-time.Second),
			"at the date midnight": retiredOn,
			"the day after":        retiredOn.Add(24 * time.Hour),
		}
		// build signs the statements with stmtKey, then the manifest with manKey at issuedAt.
		build := func(t *testing.T, stmtKey, manKey []byte, issuedAt time.Time) map[string][]byte {
			files := signed(t, stmtKey, issuedAt)
			return resign(t, files, manKey, nil, func(m map[string]any) {
				m["key_id"] = KeyID(pub(manKey))
			})
		}
		for half, keysOf := range map[string][2][]byte{
			"manifest key retired":  {liveKey, retiredKey},
			"statement key retired": {retiredKey, liveKey},
		} {
			for when, issuedAt := range issues {
				t.Run(half+"/"+when, func(t *testing.T) {
					_, err := load(build(t, keysOf[0], keysOf[1], issuedAt), keys)
					if issuedAt.Before(retiredOn) {
						if err != nil {
							t.Fatalf("issued before the retirement, refused: %v", err)
						}
						return
					}
					if !errors.Is(err, ErrRetiredKey) {
						t.Fatalf("issued %s, Load = %v, want ErrRetiredKey", when, err)
					}
				})
			}
		}
	})

	t.Run("refusals", func(t *testing.T) {
		trusted := testKey("trusted")
		keys := keysFor(trusted)
		issuedAt := day(2026, 10, 4).Add(3 * time.Hour)
		good := func() map[string][]byte { return signed(t, trusted, issuedAt) }
		if _, err := load(good(), keys); err != nil {
			t.Fatalf("the control pack was refused: %v", err)
		}
		without := func(name string) map[string][]byte {
			f := good()
			delete(f, name)
			return f
		}
		with := func(name string, b []byte) map[string][]byte {
			f := good()
			f[name] = b
			return f
		}
		// replaceOnce edits b, first asserting that old is there.
		replaceOnce := func(t *testing.T, b []byte, old, new string) []byte {
			t.Helper()
			if !bytes.Contains(b, []byte(old)) {
				t.Fatalf("the bytes to edit, %q, are not there", old)
			}
			return bytes.Replace(b, []byte(old), []byte(new), 1)
		}
		lastByteSpace := func(b []byte) []byte {
			out := bytes.Clone(b)
			if out[len(out)-1] != '\n' {
				t.Fatal("the file does not end in a newline")
			}
			out[len(out)-1] = ' '
			return out
		}

		cases := []struct {
			name  string
			files func(t *testing.T) map[string][]byte
			want  error
		}{
			{"no manifest.sig", func(*testing.T) map[string][]byte { return without(fileSignature) }, ErrUnsigned},
			{"empty manifest.sig", func(*testing.T) map[string][]byte { return with(fileSignature, nil) }, ErrUnsigned},
			{"no manifest.json", func(*testing.T) map[string][]byte { return without(fileManifest) }, ErrUnsigned},
			{"unknown key_id", func(t *testing.T) map[string][]byte {
				return resign(t, good(), trusted, nil, func(m map[string]any) { m["key_id"] = "0123456789abcdef" })
			}, ErrUnknownKey},
			{"schema version 2 with an extra field", func(t *testing.T) map[string][]byte {
				return resign(t, good(), trusted, nil, func(m map[string]any) {
					m["schema_version"] = 2
					m["fixtures"] = "fixtures.json"
				})
			}, ErrUnknownSchema},
			{"pack_version digit changed", func(t *testing.T) map[string][]byte {
				f := good()
				f[fileManifest] = replaceOnce(t, f[fileManifest], versionFor(issuedAt)+`"`, strings.TrimSuffix(versionFor(issuedAt), "1")+`2"`)
				return f
			}, ErrAltered},
			{"manifest.sig digit changed", func(t *testing.T) map[string][]byte {
				f := good()
				sig := bytes.Clone(f[fileSignature])
				i := bytes.IndexAny(sig, "0123456789")
				if i < 0 {
					t.Fatal("the signature holds no digit")
				}
				sig[i] = '0' + (sig[i]-'0'+1)%10
				f[fileSignature] = sig
				return f
			}, ErrAltered},
			{"manifest missing a field", func(t *testing.T) map[string][]byte {
				return resign(t, good(), trusted, nil, func(m map[string]any) { delete(m, "status") })
			}, ErrMalformed},
			{"resource missing hours", func(t *testing.T) map[string][]byte {
				return resign(t, good(), trusted, func(f map[string][]byte) {
					f[fileResources] = replaceOnce(t, f[fileResources], `"hours": "",`, "")
				}, nil)
			}, ErrMalformed},
			{"extra file", func(*testing.T) map[string][]byte { return with("notes.txt", []byte("x")) }, ErrExtraFile},
			{"dot-file", func(*testing.T) map[string][]byte { return with(".DS_Store", []byte("x")) }, ErrExtraFile},
			{"subdirectory", func(*testing.T) map[string][]byte { return with("sub/x.json", []byte("{}")) }, ErrExtraFile},
			{"missing listed file", func(*testing.T) map[string][]byte { return without(fileLexicon) }, ErrMissingFile},
			// Signed by a key outside the table under the trusted key's id, so the
			// signature step would answer ErrAltered: only the token pass, which runs
			// before it, refuses this as malformed. The strict parse's presence check also
			// refuses an upper-case key, but only after the signature.
			{"upper-case key", func(t *testing.T) map[string][]byte {
				return resign(t, good(), testKey("outside the table"), nil, func(m map[string]any) {
					m["Status"] = m["status"]
					delete(m, "status")
				})
			}, ErrMalformed},
			{"duplicate key", func(t *testing.T) map[string][]byte {
				f := good()
				return signRaw(f, trusted, replaceOnce(t, f[fileManifest], `"status": "draft",`, `"status": "draft",
  "status": "final",`))
			}, ErrMalformed},
			{"trailing data", func(t *testing.T) map[string][]byte {
				f := good()
				if !bytes.HasSuffix(f[fileManifest], []byte("}\n")) {
					t.Fatal("the manifest does not end in its closing brace")
				}
				return signRaw(f, trusted, append(bytes.Clone(f[fileManifest]), "{}\n"...))
			}, ErrMalformed},
			{"statement signed by an unknown key", func(t *testing.T) map[string][]byte {
				return resign(t, good(), trusted, editStatements(t, func(s []map[string]any) {
					signStatement(testKey("unknown"), s[0])
				}), nil)
			}, ErrUnknownKey},
			{"statement text changed after signing", func(t *testing.T) map[string][]byte {
				return resign(t, good(), trusted, editStatements(t, func(s []map[string]any) {
					s[0]["text"] = s[0]["text"].(string) + " And more."
				}), nil)
			}, ErrAltered},
			{"statement moved to another locale", func(t *testing.T) map[string][]byte {
				return resign(t, good(), trusted, editStatements(t, func(s []map[string]any) {
					s[0]["locale"] = "en-GB"
				}), nil)
			}, ErrAltered},
		}
		for _, name := range DataFiles {
			cases = append(cases, struct {
				name  string
				files func(t *testing.T) map[string][]byte
				want  error
			}{"one byte of " + name, func(*testing.T) map[string][]byte {
				f := good()
				f[name] = lastByteSpace(f[name])
				return f
			}, ErrAltered})
		}

		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				_, err := load(c.files(t), keys)
				if !errors.Is(err, c.want) {
					t.Fatalf("Load = %v, want %v", err, c.want)
				}
			})
		}
	})

	t.Run("no_clock", func(t *testing.T) {
		for name, f := range loaderFiles(t) {
			for _, use := range clockUses(f) {
				t.Errorf("%s names %s: the loader reads no clock", name, use)
			}
		}
		// Control: the check sees a clock under an alias, and refuses a dot import, which
		// would hide one.
		for label, src := range map[string]string{
			"plain":      "package p\n\nimport \"time\"\n\nvar _ = time.Now()\n",
			"alias":      "package p\n\nimport t \"time\"\n\nvar _ = t.Since(t.Time{})\n",
			"dot import": "package p\n\nimport . \"time\"\n\nvar _ = Now()\n",
			"context":    "package p\n\nimport c \"context\"\n\nvar _, _ = c.WithTimeout(nil, 0)\n",
		} {
			f, err := parser.ParseFile(token.NewFileSet(), "p.go", src, 0)
			if err != nil {
				t.Fatal(err)
			}
			if len(clockUses(f)) == 0 {
				t.Errorf("control %q: a planted clock was not seen", label)
			}
		}
	})

	t.Run("no_network", func(t *testing.T) {
		for name, f := range loaderFiles(t) {
			for _, path := range forbiddenImports(f) {
				t.Errorf("%s imports %s: the loader reads only its fs.FS", name, path)
			}
		}
		for _, path := range []string{"net", "net/http", "net/url", "os", "os/exec", "syscall", "crypto/tls"} {
			f, err := parser.ParseFile(token.NewFileSet(), "p.go", "package p\n\nimport _ \""+path+"\"\n", 0)
			if err != nil {
				t.Fatal(err)
			}
			if len(forbiddenImports(f)) != 1 {
				t.Errorf("control: a planted import of %s was not seen", path)
			}
		}
	})
}

// clockNames are the names the loader may not use, by import path: the clock, sleeping,
// timers, the host's zone, and a context that reads the clock to set its deadline.
var clockNames = map[string][]string{
	"time":    {"Now", "Since", "Until", "Sleep", "After", "Tick", "NewTimer", "NewTicker", "AfterFunc", "LoadLocation", "Local"},
	"context": {"WithTimeout", "WithTimeoutCause", "WithDeadline", "WithDeadlineCause"},
}

// clockUses lists each use of a clock name in f, resolving the file's import names. A dot
// import of either package is itself a use: its names would carry no package to match.
func clockUses(f *ast.File) []string {
	var out []string
	names := map[string]string{}
	for _, imp := range f.Imports {
		path, _ := strconv.Unquote(imp.Path.Value)
		if _, ok := clockNames[path]; !ok {
			continue
		}
		name := path
		if imp.Name != nil {
			name = imp.Name.Name
		}
		if name == "." {
			out = append(out, "a dot import of "+path)
			continue
		}
		names[name] = path
	}
	ast.Inspect(f, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if pkg, ok := sel.X.(*ast.Ident); ok && slices.Contains(clockNames[names[pkg.Name]], sel.Sel.Name) {
			out = append(out, names[pkg.Name]+"."+sel.Sel.Name)
		}
		return true
	})
	return out
}

// forbiddenImports lists f's imports that reach the network, the file system outside an
// fs.FS, or the operating system.
func forbiddenImports(f *ast.File) []string {
	var out []string
	for _, imp := range f.Imports {
		path, _ := strconv.Unquote(imp.Path.Value)
		for _, root := range []string{"net", "os", "syscall", "crypto/tls", "plugin"} {
			if path == root || strings.HasPrefix(path, root+"/") {
				out = append(out, path)
			}
		}
	}
	return out
}

// loaderFiles parses the package's non-test files, with a control that it read some.
func loaderFiles(t *testing.T) map[string]*ast.File {
	t.Helper()
	names, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]*ast.File{}
	fset := token.NewFileSet()
	for _, name := range names {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		f, err := parser.ParseFile(fset, name, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		out[name] = f
	}
	if _, ok := out["load.go"]; !ok || len(out) < 3 {
		t.Fatalf("parsed %d of the loader's files, without load.go: the check read nothing", len(out))
	}
	return out
}
