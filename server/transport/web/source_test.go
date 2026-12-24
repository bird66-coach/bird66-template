package web

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode"
)

// The web sources: colours only through the theme's roles, no inline style, pinned fonts, a
// host script that imports nothing, and a lockfile that pins every package.

// sourceFiles lists the files under web/ with one of exts, outside node_modules/ and dist/.
// With no ext it lists every file.
func sourceFiles(t *testing.T, exts ...string) map[string]string {
	t.Helper()
	root := os.DirFS(sources)
	out := map[string]string{}
	err := fs.WalkDir(root, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "node_modules" || d.Name() == "dist" {
				return fs.SkipDir
			}
			return nil
		}
		if len(exts) == 0 || slices.Contains(exts, path.Ext(p)) {
			b, err := fs.ReadFile(root, p)
			if err != nil {
				return err
			}
			out[p] = string(b)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(out) == 0 {
		t.Fatalf("no %v file under %s: the scan read nothing", exts, sources)
	}
	return out
}

var literalColour = []*regexp.Regexp{
	regexp.MustCompile(`(?i)#(?:[0-9a-f]{3,4}|[0-9a-f]{6}|[0-9a-f]{8})\b`),
	regexp.MustCompile(`(?i)\b(?:rgba?|hsla?|hwb|lab|lch|oklab|oklch|color|color-mix)\(`),
}

func literalColours(text string) []string {
	var found []string
	for _, re := range literalColour {
		found = append(found, re.FindAllString(text, -1)...)
	}
	return found
}

func TestNoSourceWritesALiteralColour(t *testing.T) {
	t.Run("the scanner finds each form", func(t *testing.T) {
		for _, plant := range []string{"color: #fff;", "color: #ffff;", "color: #fdf9f1;", "color: #fdf9f1ff;", "color: rgb(0 0 0);", "color: rgba(0, 0, 0, 0.5);", "color: hsl(0 0% 0%);", "color: hsla(0, 0%, 0%, 1);",
			"color: hwb(0 0% 0%);", "color: lab(50% 0 0);", "color: lch(50% 0 0);", "color: oklab(0.5 0 0);", "color: oklch(0.5 0 0);", "color: color(srgb 0 0 0);", "color: color-mix(in srgb, var(--bg), var(--fg-1));"} {
			if len(literalColours(plant)) == 0 {
				t.Errorf("the scanner missed %q", plant)
			}
		}
	})
	for name, text := range sourceFiles(t, ".svelte", ".css", ".ts", ".js", ".html") {
		if name == "theme/tokens.css" {
			continue
		}
		if found := literalColours(text); len(found) > 0 {
			t.Errorf("web/%s writes a literal colour %q: read it through a role in theme/tokens.css", name, found)
		}
	}
}

var templateStyle = regexp.MustCompile(`\bstyle\s*=`)

func TestNoTemplateCarriesAStyleAttribute(t *testing.T) {
	t.Run("the scanner finds a style attribute", func(t *testing.T) {
		for _, plant := range []string{`<div style="margin: 0"></div>`, `<div style = "margin: 0"></div>`} {
			if !templateStyle.MatchString(plant) {
				t.Errorf("the scanner missed %q", plant)
			}
		}
	})
	for name, text := range sourceFiles(t, ".svelte", ".html") {
		if templateStyle.MatchString(text) {
			t.Errorf("web/%s carries a style attribute, which is an inline style: use a class or a style: directive", name)
		}
	}
}

func TestEveryFontIsPinnedToItsSource(t *testing.T) {
	want := map[string]string{
		"Fraunces-VF.woff2":                    "e6638ea113d0027354a08f957a4068975c8066395a0d0f7bb7861f6409621be3",
		"SourceSerif4Variable-Roman.ttf.woff2": "940a76eda1388de39d38c8e7a79bf6ea058a387faee0a9f33c8d25c6ba05e1be",
		"SourceSans3VF-Upright.ttf.woff2":      "5f16566f7a40d39b339ad26be151fa5a1ab1f0c2574c7a2e619765584a1acbd8",
	}
	dir := sources + "theme/fonts/"
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range entries {
		if path.Ext(e.Name()) == ".woff2" {
			got = append(got, e.Name())
		}
	}
	names := make([]string, 0, len(want))
	for name := range want {
		names = append(names, name)
	}
	slices.Sort(names)
	if !slices.Equal(got, names) {
		t.Fatalf("web/theme/fonts holds %q, want %q", got, names)
	}
	readme, err := os.ReadFile(dir + "README.md")
	if err != nil {
		t.Fatal(err)
	}
	for name, digest := range want {
		b, err := os.ReadFile(dir + name)
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(b)
		if hex.EncodeToString(sum[:]) != digest {
			t.Errorf("%s is not the upstream file: its SHA-256 is %x, want %s", name, sum, digest)
		}
		if !strings.Contains(string(readme), digest) {
			t.Errorf("web/theme/fonts/README.md does not record %s's digest", name)
		}
	}
}

var hostImport = []*regexp.Regexp{
	regexp.MustCompile(`(?m)(?:^|[;{}])\s*import\b`),
	regexp.MustCompile(`\bimport\s*\(`),
	regexp.MustCompile(`\bimport\.meta\b`),
	regexp.MustCompile(`\brequire\s*\(`),
	regexp.MustCompile(`\bimportScripts\s*\(`),
	regexp.MustCompile(`\bnew\s+(?:Shared)?Worker\s*\(`),
	regexp.MustCompile(`\bexport\b[^;]*\bfrom\s*['"]`),
}

func hostImports(text string) []string {
	var found []string
	for _, re := range hostImport {
		found = append(found, re.FindAllString(text, -1)...)
	}
	return found
}

func TestTheHostScriptImportsNothing(t *testing.T) {
	t.Run("the scanner finds each form", func(t *testing.T) {
		for _, plant := range []string{"import { a } from 'b';", "  import 'b';", "const a = await import('b');", "const a = require('b');", "export { a } from 'b';", "export * from 'b';",
			"x();import 'b';", "const a = await import ('b');", "new Worker(new URL('w.js', import.meta.url));", "importScripts('b');"} {
			if len(hostImports(plant)) == 0 {
				t.Errorf("the scanner missed %q", plant)
			}
		}
		if found := hostImports("// The script imports nothing.\nexport {};\n"); len(found) > 0 {
			t.Errorf("the scanner read a comment as an import: %q", found)
		}
	})
	all := sourceFiles(t)
	seen := 0
	for name, text := range all {
		if !strings.HasPrefix(name, "host/") {
			continue
		}
		seen++
		if found := hostImports(text); len(found) > 0 {
			t.Errorf("web/%s imports %q: the host-page script must carry no dependency", name, found)
		}
	}
	if seen == 0 {
		t.Fatal("no file under web/host/: the scan read nothing")
	}
}

var exactVersion = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)

type packageJSON struct {
	Engines              map[string]string `json:"engines"`
	Dependencies         map[string]string `json:"dependencies"`
	DevDependencies      map[string]string `json:"devDependencies"`
	OptionalDependencies map[string]string `json:"optionalDependencies"`
	PeerDependencies     map[string]string `json:"peerDependencies"`
	Overrides            json.RawMessage   `json:"overrides"`
}

func readPackageJSON(t *testing.T) packageJSON {
	t.Helper()
	raw, err := os.ReadFile(sources + "package.json")
	if err != nil {
		t.Fatal(err)
	}
	var p packageJSON
	if err := json.Unmarshal(raw, &p); err != nil {
		t.Fatalf("web/package.json: %v", err)
	}
	return p
}

func TestTheWebLockfilePinsEveryPackage(t *testing.T) {
	pkg := readPackageJSON(t)
	if len(pkg.DevDependencies) == 0 {
		t.Fatal("web/package.json names no devDependency: the comparison read nothing")
	}
	// Only exact dependencies and devDependencies; a range or an override elsewhere would
	// reach the lockfile unpinned by package.json.
	if len(pkg.OptionalDependencies) > 0 || len(pkg.PeerDependencies) > 0 || len(pkg.Overrides) > 0 {
		t.Errorf("web/package.json names optionalDependencies, peerDependencies or overrides: name every package as an exact dependency or devDependency")
	}
	for _, deps := range []map[string]string{pkg.Dependencies, pkg.DevDependencies} {
		for name, v := range deps {
			if !exactVersion.MatchString(v) {
				t.Errorf("web/package.json: %s is %q, not an exact version", name, v)
			}
		}
	}

	raw, err := os.ReadFile(sources + "package-lock.json")
	if err != nil {
		t.Fatal(err)
	}
	var lock struct {
		LockfileVersion int `json:"lockfileVersion"`
		Packages        map[string]struct {
			Version         string            `json:"version"`
			Resolved        string            `json:"resolved"`
			Integrity       string            `json:"integrity"`
			Link            bool              `json:"link"`
			Dependencies    map[string]string `json:"dependencies"`
			DevDependencies map[string]string `json:"devDependencies"`
		} `json:"packages"`
	}
	if err := json.Unmarshal(raw, &lock); err != nil {
		t.Fatalf("web/package-lock.json: %v", err)
	}
	if lock.LockfileVersion != 3 {
		t.Errorf("web/package-lock.json is lockfile version %d, want 3", lock.LockfileVersion)
	}
	root, ok := lock.Packages[""]
	if !ok {
		t.Fatal("web/package-lock.json has no root entry")
	}
	if !mapsEqual(root.DevDependencies, pkg.DevDependencies) || !mapsEqual(root.Dependencies, pkg.Dependencies) {
		t.Errorf("web/package-lock.json's root entry names %v and %v; web/package.json names %v and %v: run npm install",
			root.Dependencies, root.DevDependencies, pkg.Dependencies, pkg.DevDependencies)
	}
	for name, p := range lock.Packages {
		if name == "" {
			continue
		}
		if p.Link {
			t.Errorf("web/package-lock.json: %s is a link, not a registry package", name)
			continue
		}
		if p.Version == "" {
			t.Errorf("web/package-lock.json: %s has no version", name)
		}
		if !strings.HasPrefix(p.Resolved, "https://registry.npmjs.org/") {
			t.Errorf("web/package-lock.json: %s resolves to %q, not the npm registry", name, p.Resolved)
		}
		if !strings.HasPrefix(p.Integrity, "sha512-") {
			t.Errorf("web/package-lock.json: %s has no sha512 integrity", name)
		}
	}
	// The job builds on Linux and a developer on a Mac. npm can leave other platforms' bindings
	// out of a lockfile written over an existing node_modules.
	for _, binding := range []string{
		"node_modules/@rolldown/binding-linux-x64-gnu", "node_modules/lightningcss-linux-x64-gnu",
		"node_modules/@rolldown/binding-darwin-arm64", "node_modules/lightningcss-darwin-arm64",
	} {
		if _, ok := lock.Packages[binding]; !ok {
			t.Errorf("web/package-lock.json lacks %s: delete node_modules and run npm install", binding)
		}
	}

	npmrc, err := os.ReadFile(sources + ".npmrc")
	if err != nil {
		t.Fatal(err)
	}
	// Exactly the three settings: a later line would override an earlier one.
	var lines []string
	for _, l := range strings.Split(string(npmrc), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			lines = append(lines, l)
		}
	}
	for _, want := range []string{"ignore-scripts=true", "engine-strict=true", "save-exact=true"} {
		if !slices.Contains(lines, want) {
			t.Errorf("web/.npmrc lacks %s", want)
		}
	}
	if len(lines) != 3 {
		t.Errorf("web/.npmrc holds %q; want exactly the three settings", lines)
	}

	nodeVersion, err := os.ReadFile(sources + ".node-version")
	if err != nil {
		t.Fatal(err)
	}
	v := strings.TrimSpace(string(nodeVersion))
	if !exactVersion.MatchString(v) {
		t.Errorf("web/.node-version is %q, not an exact version", v)
	}
	engineMajor := regexp.MustCompile(`[0-9]+`).FindString(pkg.Engines["node"])
	if engineMajor == "" || strings.SplitN(v, ".", 2)[0] != engineMajor {
		t.Errorf("web/.node-version is %s; package.json's engines allow %q", v, pkg.Engines["node"])
	}
}

func mapsEqual(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if w, ok := b[k]; !ok || w != v {
			return false
		}
	}
	return true
}

func TestTheSpinePinsAreThePackageVersions(t *testing.T) {
	deps := readPackageJSON(t).DevDependencies
	for _, c := range []struct{ name, version string }{
		{"svelte", "5.57.1"},
		{"vite", "8.3.1"},
		{"typescript", "6.0.3"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := deps[c.name]; got != c.version {
				t.Errorf("web/package.json pins %s at %q; the spine's Stack table pins %s", c.name, got, c.version)
			}
		})
	}
}

// consoleRoles are the colour tokens the console may read: its ground's text roles, its
// cards, edges and controls, and the active tab's underline. fg-muted and every dark role
// fail AA on the console's ground or are not its, so none is read there (DESIGN.md:145).
var consoleRoles = map[string]bool{
	"fg-1": true, "fg-2": true, "fg-3": true,
	"bg": true, "bg-alt": true, "bg-card": true,
	"border": true, "border-control": true, "focus-ring": true,
	"link": true, "link-hover": true,
	"btn-primary-bg": true, "btn-primary-fg": true, "btn-primary-hover": true,
	"accent-500": true,
}

var tokenUse = regexp.MustCompile(`var\(--([a-z0-9-]+)\)`)

// consoleColours returns every colour token text reads that is not one of the console's.
func consoleColours(text string) []string {
	var found []string
	for _, m := range tokenUse.FindAllStringSubmatch(text, -1) {
		name := m[1]
		if strings.HasPrefix(name, "type-") || strings.HasPrefix(name, "space-") ||
			strings.HasPrefix(name, "radius-") || strings.HasPrefix(name, "motion-") {
			continue
		}
		if !consoleRoles[name] {
			found = append(found, name)
		}
	}
	return found
}

func TestTheConsoleUsesOnlyItsRoles(t *testing.T) {
	t.Run("the scanner finds a role the console may not read", func(t *testing.T) {
		for _, plant := range []string{"color: var(--fg-muted);", "color: var(--fg-1-dark);", "background: var(--neutral-muted);"} {
			if len(consoleColours(plant)) == 0 {
				t.Errorf("the scanner missed %q", plant)
			}
		}
	})
	seen := 0
	for name, text := range sourceFiles(t, ".svelte", ".css", ".ts") {
		if !strings.HasPrefix(name, "console/") {
			continue
		}
		seen++
		if found := consoleColours(text); len(found) > 0 {
			t.Errorf("web/%s reads %q, which the console's ground does not take", name, found)
		}
	}
	if seen == 0 {
		t.Fatal("no file under web/console/: the scan read nothing")
	}
}

// ---------------------------------------------------------------- the copy tables

// Every word a surface shows is a row of its copy table, web/<surface>/copy.json: the
// lexicon check reads the tables, so a word written anywhere else is a word it never reads.
// Three tests hold that: the tables keep a shape the bundler writes out unchanged, no source
// file carries copy of its own, and (site_test.go) the built copy holds every table string.

var copySurfaces = []string{"app", "embed", "console"}

// readCopyTable reads one surface's table as its keys in file order and their values.
func readCopyTable(raw []byte) (keys []string, values map[string]string, faults []string) {
	values = map[string]string{}
	dec := json.NewDecoder(bytes.NewReader(raw))
	tok, err := dec.Token()
	if err != nil || tok != json.Delim('{') {
		return nil, values, []string{"the table is not one JSON object"}
	}
	for dec.More() {
		k, err := dec.Token()
		if err != nil {
			return keys, values, append(faults, "the table does not parse: "+err.Error())
		}
		key, _ := k.(string)
		var v any
		if err := dec.Decode(&v); err != nil {
			return keys, values, append(faults, "the table does not parse: "+err.Error())
		}
		text, isString := v.(string)
		if !isString {
			faults = append(faults, fmt.Sprintf("%s is not a string: the table is flat, one string to a key", key))
			continue
		}
		if _, twice := values[key]; twice {
			faults = append(faults, fmt.Sprintf("%s appears twice", key))
		}
		keys = append(keys, key)
		values[key] = text
	}
	if _, err := dec.Token(); err != nil {
		faults = append(faults, "the table does not parse: "+err.Error())
	}
	if _, err := dec.Token(); err != io.EOF {
		faults = append(faults, "the file holds more than the one table")
	}
	return keys, values, faults
}

// forbiddenInCopy names what a table value may not hold. The bundler rewrites each of these
// when it writes a table into a bundle, so a value holding one would not be found there as
// it was written, and the built-copy test could not hold the table to the bundle. A lone <
// is refused for the sake of a closing script tag. Typographic quotes and the em dash pass.
func forbiddenInCopy(value string) []string {
	var found []string
	for _, c := range []struct{ what, s string }{
		{"an ASCII apostrophe", "'"},
		{"an ASCII double quote", `"`},
		{"a backslash", `\`},
		{"a backtick", "`"},
		{"a dollar sign before a brace", "${"},
		{"a less-than sign", "<"},
		{"a no-break space", "\u00a0"},
		{"a line separator", "\u2028"},
		{"a paragraph separator", "\u2029"},
	} {
		if strings.Contains(value, c.s) {
			found = append(found, c.what)
		}
	}
	if strings.ContainsFunc(value, unicode.IsControl) {
		found = append(found, "a control character")
	}
	return found
}

// copyTableFaults is the table-shape rule: one flat object, its keys sorted, every value a
// string that is not empty and holds nothing the bundler rewrites.
func copyTableFaults(raw []byte) []string {
	keys, values, faults := readCopyTable(raw)
	if len(keys) == 0 && len(faults) == 0 {
		faults = append(faults, "the table is empty")
	}
	if !slices.IsSorted(keys) {
		faults = append(faults, "the keys are not sorted")
	}
	for _, key := range keys {
		if values[key] == "" {
			faults = append(faults, key+" is empty")
		}
		for _, what := range forbiddenInCopy(values[key]) {
			faults = append(faults, key+" holds "+what)
		}
	}
	return faults
}

func TestTheCopyTablesAreWellFormed(t *testing.T) {
	t.Run("the rule finds each fault", func(t *testing.T) {
		table := func(value string) []byte {
			b, err := json.Marshal(map[string]string{"a.key": value})
			if err != nil {
				t.Fatal(err)
			}
			return b
		}
		for _, c := range []struct {
			name string
			raw  []byte
			want string
		}{
			{"an apostrophe", table("the member's page"), "an ASCII apostrophe"},
			{"a double quote", table(`the "page"`), "an ASCII double quote"},
			{"a backslash", table(`a\b`), "a backslash"},
			{"a backtick", table("a`b"), "a backtick"},
			{"a template placeholder", table("a ${b}"), "a dollar sign before a brace"},
			{"a less-than sign", table("a < b"), "a less-than sign"},
			{"a no-break space", table("a\u00a0b"), "a no-break space"},
			{"a line separator", table("a\u2028b"), "a line separator"},
			{"a paragraph separator", table("a\u2029b"), "a paragraph separator"},
			{"a newline", table("a\nb"), "a control character"},
			{"a tab", table("a\tb"), "a control character"},
			{"an empty value", table(""), "a.key is empty"},
			{"unsorted keys", []byte(`{"b.key": "b", "a.key": "a"}`), "the keys are not sorted"},
			{"a key twice", []byte(`{"a.key": "a", "a.key": "b"}`), "a.key appears twice"},
			{"a nested table", []byte(`{"a": {"key": "a"}}`), "a is not a string"},
			{"a number", []byte(`{"a.key": 3}`), "a.key is not a string"},
			{"a list", []byte(`["a"]`), "the table is not one JSON object"},
			{"an empty table", []byte(`{}`), "the table is empty"},
			{"two tables", []byte(`{"a.key": "a"} {"b.key": "b"}`), "the file holds more than the one table"},
		} {
			faults := copyTableFaults(c.raw)
			if !slices.ContainsFunc(faults, func(f string) bool { return strings.Contains(f, c.want) }) {
				t.Errorf("%s: the rule found %q, want a fault naming %q", c.name, faults, c.want)
			}
		}
		// What the copy register needs passes: typographic quotes, the em dash, an ellipsis,
		// an ampersand, a percent sign, a lone dollar sign and a lone brace.
		if faults := copyTableFaults([]byte(`{"a.key": "the member’s “page” — 5% & more… $5 {x} a > b", "b.key": " a run with its own spacing "}`)); len(faults) > 0 {
			t.Errorf("the rule refused a well-formed table: %q", faults)
		}
	})
	for _, surface := range copySurfaces {
		raw, err := os.ReadFile(sources + surface + "/copy.json")
		if err != nil {
			t.Errorf("web/%s/copy.json: %v", surface, err)
			continue
		}
		for _, fault := range copyTableFaults(raw) {
			t.Errorf("web/%s/copy.json: %s", surface, fault)
		}
	}
}

// ---------------------------------------------------------------- literal copy in a source

// The ways a source file can carry copy of its own: four shapes of a literal, and an import
// of a file that is not code and not the surface's table, whose text Vite would inline out
// of every check's sight. A one-word literal outside an expression that renders text is
// read as an identifier ('overview', 'send'), which is the scan's known residual.
const (
	copyInText       = "a text node"
	copyInAttribute  = "a plain copy attribute"
	copyInExpression = "a string in an expression that renders text"
	copyElsewhere    = "a string of several words"
	copyInImport     = "a file imported beside the table"
)

type copyHit struct {
	line int
	kind string
	text string
}

// copyAttributes are the attributes whose value a person reads or hears, whatever it is.
var copyAttributes = map[string]bool{
	"aria-label": true, "aria-description": true, "title": true, "alt": true, "placeholder": true, "label": true,
	"aria-valuetext": true, "aria-roledescription": true, "aria-placeholder": true,
}

// wordyAttributes are the attributes whose value a person reads when it is words and not a
// machine's: a submit button's value, a meta description's content. A value of several
// words with no equals sign in it is copy; "au", "hidden" and "width=device-width,
// initial-scale=1" are not.
var wordyAttributes = map[string]bool{"value": true, "content": true}

func hasLetter(s string) bool { return strings.ContainsFunc(s, unicode.IsLetter) }

func hasLetterAndSpace(s string) bool {
	return hasLetter(s) && strings.ContainsFunc(s, unicode.IsSpace)
}

// jsLiteral is one string literal in a script, or one run of text in a template literal.
type jsLiteral struct {
	off  int
	text string
}

// jsScan walks JavaScript or TypeScript and collects its string literals. Comments and
// regular-expression literals are skipped. It is a tokenizer and not a parser: it tells a
// regular expression from a division by what came before the slash.
type jsScan struct {
	src  string
	lits []jsLiteral
}

var regexAfterWord = map[string]bool{
	"return": true, "typeof": true, "case": true, "in": true, "of": true, "delete": true,
	"void": true, "throw": true, "new": true, "else": true, "do": true, "await": true, "yield": true,
}

func isWordByte(c byte) bool {
	return c == '_' || c == '$' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= 0x80
}

// code scans from i. With inBraces it stops after the brace that closes the one the caller
// opened, and otherwise at the end of the source. It returns where it stopped.
func (s *jsScan) code(i int, inBraces bool) int {
	src := s.src
	depth := 0
	valueBefore := false // whether the last token was a value, so that a slash divides
	for i < len(src) {
		c := src[i]
		switch {
		case c == '/' && i+1 < len(src) && src[i+1] == '/':
			for i < len(src) && src[i] != '\n' {
				i++
			}
		case c == '/' && i+1 < len(src) && src[i+1] == '*':
			end := strings.Index(src[i+2:], "*/")
			if end < 0 {
				return len(src)
			}
			i += end + 4
		case c == '/' && !valueBefore:
			i = skipRegex(src, i)
			valueBefore = true
		case c == '\'' || c == '"':
			j := i + 1
			for j < len(src) && src[j] != c && src[j] != '\n' {
				if src[j] == '\\' {
					j++
				}
				j++
			}
			j = min(j, len(src))
			s.lits = append(s.lits, jsLiteral{off: i, text: src[i+1 : j]})
			i = j + 1
			valueBefore = true
		case c == '`':
			i = s.template(i + 1)
			valueBefore = true
		case c == '{':
			depth++
			i++
			valueBefore = false
		case c == '}':
			if depth == 0 && inBraces {
				return i + 1
			}
			depth--
			i++
			valueBefore = true
		case isWordByte(c):
			j := i
			for j < len(src) && isWordByte(src[j]) {
				j++
			}
			valueBefore = !regexAfterWord[src[i:j]]
			i = j
		case c == ')' || c == ']':
			valueBefore = true
			i++
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			i++
		case c == '!' && valueBefore && !strings.HasPrefix(src[i:], "!="):
			i++ // a non-null assertion: the value before it is still a value
		case strings.HasPrefix(src[i:], "++") || strings.HasPrefix(src[i:], "--"):
			i += 2 // after a value it leaves one, and before one it leaves none
		default:
			valueBefore = false
			i++
		}
	}
	return i
}

// template scans a template literal from just after its opening backtick: each run of text
// is a literal, and each ${…} is scanned as code.
func (s *jsScan) template(i int) int {
	src := s.src
	start := i
	for i < len(src) {
		switch {
		case src[i] == '\\':
			i += 2
		case src[i] == '`':
			s.lits = append(s.lits, jsLiteral{off: start, text: src[start:i]})
			return i + 1
		case src[i] == '$' && i+1 < len(src) && src[i+1] == '{':
			s.lits = append(s.lits, jsLiteral{off: start, text: src[start:i]})
			i = s.code(i+2, true)
			start = i
		default:
			i++
		}
	}
	return len(src)
}

// skipRegex returns the index after the regular-expression literal that opens at i.
func skipRegex(src string, i int) int {
	inClass := false
	for j := i + 1; j < len(src); j++ {
		switch c := src[j]; {
		case c == '\\':
			j++
		case c == '\n':
			return j
		case c == '[':
			inClass = true
		case c == ']':
			inClass = false
		case c == '/' && !inClass:
			j++
			for j < len(src) && isWordByte(src[j]) {
				j++ // the flags
			}
			return j
		}
	}
	return len(src)
}

// scriptCopy reads a script: a string of several words is copy, and so is a file the script
// imports that is not code and not the surface's own table.
func scriptCopy(src string, line func(off int) int) []copyHit {
	s := &jsScan{src: src}
	s.code(0, false)
	var hits []copyHit
	for _, l := range s.lits {
		switch {
		case isImportSpecifier(src, l.off) && importsBesideTheTable(l.text):
			hits = append(hits, copyHit{line(l.off), copyInImport, l.text})
		case hasLetterAndSpace(l.text):
			hits = append(hits, copyHit{line(l.off), copyElsewhere, l.text})
		}
	}
	return hits
}

// isImportSpecifier reports whether the literal that opens at off names what an import
// statement, a re-export or an import() call loads: the word before it is "from" or
// "import", or an opening bracket that "import" precedes and no dot does (a method named
// import is not the call). A template literal's first run begins after its backtick.
func isImportSpecifier(src string, off int) bool {
	before := strings.TrimRight(src[:off], " \t\r\n")
	if strings.HasSuffix(before, "`") {
		before = strings.TrimRight(before[:len(before)-1], " \t\r\n")
	}
	if strings.HasSuffix(before, "(") {
		before = strings.TrimRight(before[:len(before)-1], " \t\r\n")
		w := lastWord(before)
		return w == "import" && !strings.HasSuffix(before[:len(before)-len(w)], ".")
	}
	w := lastWord(before)
	return w == "from" || w == "import"
}

func lastWord(s string) string {
	start := len(s)
	for start > 0 && isWordByte(s[start-1]) {
		start--
	}
	return s[start:]
}

// moduleExts are what a relative import may load: code, style, or a module with no
// extension. Everything else a relative or absolute specifier names is a file whose text
// Vite inlines (a JSON file, a ?raw import), and the scan refuses it unless it is the
// surface's own table, which the lexicon check reads. A bare specifier names a package.
var moduleExts = map[string]bool{".svelte": true, ".ts": true, ".js": true, ".css": true, "": true}

func importsBesideTheTable(spec string) bool {
	if !strings.HasPrefix(spec, "./") && !strings.HasPrefix(spec, "../") && !strings.HasPrefix(spec, "/") {
		return false
	}
	if spec == "./copy.json" {
		return false
	}
	return strings.ContainsAny(spec, "?#") || !moduleExts[strings.ToLower(path.Ext(spec))]
}

// svelteCopy reads a Svelte component: its script as a script, its style not at all, and
// its template by position. A text node, a plain copy attribute and any string in an
// expression that renders text are copy; anywhere else, a string of several words is.
func svelteCopy(src string) []copyHit {
	var hits []copyHit
	line := func(off int) int { return 1 + strings.Count(src[:min(off, len(src))], "\n") }
	lower := asciiLower(src)

	// expression scans the {…} that opens at i and returns where it ends. rendered says
	// whether its value is shown as text.
	expression := func(i int, rendered bool) int {
		j := i + 1
		for j < len(src) && (src[j] == ' ' || src[j] == '\n' || src[j] == '\t') {
			j++
		}
		if j < len(src) {
			tag := false
			switch {
			case src[j] == '/' && j+1 < len(src) && isTagStart(src[j+1]): // a closing block tag, not a comment
				end := strings.IndexByte(src[j:], '}')
				if end < 0 {
					return len(src)
				}
				return j + end + 1
			case src[j] == '#' || src[j] == ':':
				rendered, tag = false, true
			case src[j] == '@':
				rendered, tag = rendered && strings.HasPrefix(src[j:], "@html"), true
			}
			if tag {
				j++
				for j < len(src) && isWordByte(src[j]) {
					j++ // the tag's own word: if, else, each, html, const
				}
			}
		}
		s := &jsScan{src: src}
		end := s.code(j, true)
		for _, l := range s.lits {
			switch {
			case rendered && hasLetter(l.text):
				hits = append(hits, copyHit{line(l.off), copyInExpression, l.text})
			case !rendered && hasLetterAndSpace(l.text):
				hits = append(hits, copyHit{line(l.off), copyElsewhere, l.text})
			}
		}
		return end
	}

	text := func(from, to int) {
		if run := src[from:to]; hasLetter(run) {
			lead := len(run) - len(strings.TrimLeftFunc(run, unicode.IsSpace))
			hits = append(hits, copyHit{line(from + lead), copyInText, strings.TrimSpace(run)})
		}
	}

	i, textFrom := 0, 0
	for i < len(src) {
		switch {
		case strings.HasPrefix(src[i:], "<!--"):
			text(textFrom, i)
			end := strings.Index(src[i:], "-->")
			if end < 0 {
				return hits
			}
			i += end + 3
			textFrom = i
		case src[i] == '{':
			text(textFrom, i)
			i = expression(i, true)
			textFrom = i
		case src[i] == '<' && i+1 < len(src) && (src[i+1] == '/' || isTagStart(src[i+1])):
			text(textFrom, i)
			if src[i+1] == '/' {
				end := strings.IndexByte(src[i:], '>')
				if end < 0 {
					return hits
				}
				i += end + 1
				textFrom = i
				break
			}
			nameEnd := i + 1
			for nameEnd < len(src) && !strings.ContainsRune(" \t\r\n/>", rune(src[nameEnd])) {
				nameEnd++
			}
			name := src[i+1 : nameEnd]
			component := name[0] >= 'A' && name[0] <= 'Z'
			i = nameEnd
			// The attributes, to the tag's closing >.
			for i < len(src) && src[i] != '>' {
				switch {
				case strings.ContainsRune(" \t\r\n/", rune(src[i])):
					i++
				case src[i] == '{': // a shorthand or a spread
					i = expression(i, false)
				default:
					attrEnd := i
					for attrEnd < len(src) && !strings.ContainsRune(" \t\r\n=>", rune(src[attrEnd])) && !strings.HasPrefix(src[attrEnd:], "/>") {
						attrEnd++
					}
					attr := strings.ToLower(src[i:attrEnd])
					isCopy, wordy := copyAttributes[attr], wordyAttributes[attr]
					i = attrEnd
					for i < len(src) && strings.ContainsRune(" \t\r\n", rune(src[i])) {
						i++
					}
					if i >= len(src) || src[i] != '=' {
						break // an attribute with no value
					}
					i++
					for i < len(src) && strings.ContainsRune(" \t\r\n", rune(src[i])) {
						i++
					}
					if i >= len(src) {
						break
					}
					// The value: quoted, an expression, or bare. A quoted or bare value may
					// hold expressions between runs of plain text.
					quote := byte(0)
					if src[i] == '"' || src[i] == '\'' {
						quote = src[i]
						i++
					}
					plainFrom := i
					plain := func(to int) {
						run := src[plainFrom:to]
						switch {
						case isCopy && hasLetter(run):
							hits = append(hits, copyHit{line(plainFrom), copyInAttribute, run})
						case wordy && hasLetterAndSpace(run) && !strings.Contains(run, "="):
							hits = append(hits, copyHit{line(plainFrom), copyInAttribute, run})
						case !isCopy && component && hasLetterAndSpace(run):
							hits = append(hits, copyHit{line(plainFrom), copyElsewhere, run})
						}
					}
					for i < len(src) {
						c := src[i]
						if quote != 0 && c == quote {
							plain(i)
							i++
							break
						}
						if quote == 0 && (strings.ContainsRune(" \t\r\n>", rune(c)) || strings.HasPrefix(src[i:], "/>")) {
							plain(i)
							break
						}
						if c == '{' {
							plain(i)
							i = expression(i, isCopy)
							plainFrom = i
							continue
						}
						i++
					}
				}
			}
			if i < len(src) {
				i++ // the tag's >
			}
			textFrom = i
			// A script is read as a script and a style is not read. The names are lower case: a
			// component may be called Script or Style, and its children are a template.
			switch name {
			case "script":
				end := strings.Index(lower[i:], "</script")
				if end < 0 {
					end = len(src) - i
				}
				base := i
				hits = append(hits, scriptCopy(src[i:i+end], func(off int) int { return line(base + off) })...)
				i += end
				textFrom = i
			case "style":
				end := strings.Index(lower[i:], "</style")
				if end < 0 {
					end = len(src) - i
				}
				i += end
				textFrom = i
			}
		default:
			i++
		}
	}
	text(textFrom, len(src))
	slices.SortStableFunc(hits, func(a, b copyHit) int { return a.line - b.line })
	return hits
}

func isTagStart(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }

// asciiLower folds the ASCII letters alone, so that every offset in the result is the same
// offset in the source. strings.ToLower can change a rune's length (U+0130 grows by a byte
// and the Kelvin sign shrinks by two), and the end of a script would be found in the wrong
// place.
func asciiLower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 'a' - 'A'
		}
	}
	return string(b)
}

// literalCopy reads one source file and returns the copy it carries outside a table.
func literalCopy(name, text string) []copyHit {
	if path.Ext(name) == ".svelte" {
		return svelteCopy(text)
	}
	return scriptCopy(text, func(off int) int { return 1 + strings.Count(text[:min(off, len(text))], "\n") })
}

// copyScanned are the directories whose .svelte and .ts files are scanned: every surface,
// the host-page script and the theme.
var copyScanned = []string{"app/", "embed/", "console/", "host/", "theme/"}

func TestNoSourceCarriesLiteralCopy(t *testing.T) {
	kinds := func(hits []copyHit) []string {
		var out []string
		for _, h := range hits {
			out = append(out, h.kind)
		}
		return out
	}
	say := func(parts ...string) string { return strings.Join(parts, "") } // no source file holds a whole claim

	t.Run("the scan finds each plant", func(t *testing.T) {
		claim := say("Guar", "anteed to cu", "re you")
		word := say("Guar", "anteed")
		for _, c := range []struct {
			name, file, text, want string
		}{
			{"a text node", "x/Plant.svelte", "<p>" + claim + "</p>", copyInText},
			{"a text node beside an expression", "x/Plant.svelte", "<p>{count} " + word + "</p>", copyInText},
			{"a plain aria-label", "x/Plant.svelte", `<nav aria-label="` + claim + `"></nav>`, copyInAttribute},
			{"a plain one-word title", "x/Plant.svelte", `<abbr title=` + word + `></abbr>`, copyInAttribute},
			{"a plain placeholder", "x/Plant.svelte", `<input placeholder='` + claim + `' />`, copyInAttribute},
			{"a one-word literal in an expression that renders text", "x/Plant.svelte", "<p>{ok ? '" + word + "' : ''}</p>", copyInExpression},
			{"a template literal in an expression that renders text", "x/Plant.svelte", "<p>{`" + word + " ${n}`}</p>", copyInExpression},
			{"a literal in an html tag", "x/Plant.svelte", "<p>{@html '" + word + "'}</p>", copyInExpression},
			{"a one-word literal in a copy attribute's expression", "x/Plant.svelte", "<nav aria-label={name + '" + word + "'}></nav>", copyInExpression},
			{"a literal inside a quoted copy attribute", "x/Plant.svelte", `<img alt="{'` + word + `'}" />`, copyInExpression},
			{"a literal with a space in a block tag", "x/Plant.svelte", "{#if state === '" + claim + "'}<i></i>{/if}", copyElsewhere},
			{"a literal with a space in an else-if tag", "x/Plant.svelte", "{#if a}<i></i>{:else if b === '" + claim + "'}<i></i>{/if}", copyElsewhere},
			{"a literal with a space in an event handler", "x/Plant.svelte", "<button onclick={() => (message = '" + claim + "')}></button>", copyElsewhere},
			{"a literal with a space in another attribute's expression", "x/Plant.svelte", "<a href={'#' + id} data-x={'" + claim + "'}></a>", copyElsewhere},
			{"a literal with a space in a component's script", "x/Plant.svelte", "<script lang=\"ts\">\n  let message = '" + claim + "';\n</script>\n<p>{message}</p>", copyElsewhere},
			{"a plain prop of several words on a component", "x/Plant.svelte", `<Card heading="` + claim + `" />`, copyElsewhere},
			{"a literal with a space in a script file", "x/plant.ts", "export const message = '" + claim + "';\n", copyElsewhere},
			{"a double-quoted literal in a script file", "x/plant.ts", "export const message = \"" + claim + "\";\n", copyElsewhere},
			{"a template literal in a script file", "x/plant.ts", "export const message = `" + claim + " ${n}`;\n", copyElsewhere},
			{"a literal after a regular expression", "x/plant.ts", "const id = hash.replace(/^#'/, ''); const m = '" + claim + "';\n", copyElsewhere},
			{"an expression that opens with a comment", "x/Plant.svelte", "<p>{/* a note */ '" + word + "'}</p>", copyInExpression},
			{"a text node in a component named Style", "x/Plant.svelte", "<Style><p>" + claim + "</p></Style>", copyInText},
			{"a text node in a component named Script", "x/Plant.svelte", "<Script><p>" + word + "</p></Script>", copyInText},
			{"a literal after a division of an increment", "x/plant.ts", "const q = i++ / 2; const m = '" + claim + "';\n", copyElsewhere},
			{"a literal after a division of a non-null value", "x/plant.ts", "const q = x! / 2; const m = '" + claim + "';\n", copyElsewhere},
			{"a literal after a division", "x/plant.ts", "const half = (a + b) / 2; const m = '" + claim + "'; const q = half / 2;\n", copyElsewhere},
			{"a JSON file imported beside the table", "x/Plant.svelte", "<script lang=\"ts\">\n  import w from './words.json';\n</script>\n<h1>{w.heading}</h1>", copyInImport},
			{"a JSON file imported in a script file", "x/plant.ts", "import w from '../shared/words.json';\nexport const t = w;\n", copyInImport},
			{"a raw import", "x/plant.ts", "import text from './words.txt?raw';\nexport const t = text;\n", copyInImport},
			{"a dynamic import of a file", "x/plant.ts", "export const load = () => import('./words.json');\n", copyInImport},
			{"a dynamic import of a file in a template literal", "x/plant.ts", "export const load = () => import(`./words.json`);\n", copyInImport},
			{"a re-export of a file", "x/plant.ts", "export { default as w } from \"./words.json\";\n", copyInImport},
			{"a submit button's value", "x/Plant.svelte", `<input type="submit" value="` + claim + `" />`, copyInAttribute},
			{"a meta description's content", "x/Plant.svelte", `<svelte:head><meta name="description" content="` + claim + `" /></svelte:head>`, copyInAttribute},
			{"a plain aria-valuetext", "x/Plant.svelte", `<div role="slider" aria-valuetext="` + word + `"></div>`, copyInAttribute},
			{"a plain aria-roledescription", "x/Plant.svelte", `<div aria-roledescription="` + claim + `"></div>`, copyInAttribute},
			{"a plain aria-placeholder", "x/Plant.svelte", `<input aria-placeholder="` + word + `" />`, copyInAttribute},
		} {
			got := kinds(literalCopy(c.file, c.text))
			if !slices.Equal(got, []string{c.want}) {
				t.Errorf("%s: the scan found %q, want one hit, %s", c.name, got, c.want)
			}
		}
	})

	t.Run("the scan passes what is not copy", func(t *testing.T) {
		claim := say("Guar", "anteed to cu", "re you")
		for _, c := range []struct{ name, file, text string }{
			{"a template comment", "x/Clean.svelte", "<!-- " + claim + " -->\n<div></div>"},
			{"a style block", "x/Clean.svelte", "<div></div>\n<style>\n  .a::after { content: '" + claim + "'; }\n</style>"},
			{"a line comment in a script", "x/Clean.svelte", "<script>\n  // " + claim + "\n  let a = 1;\n</script>\n<div></div>"},
			{"a block comment in a script file", "x/clean.ts", "/* " + claim + " */\nexport {};\n"},
			{"a regular expression", "x/clean.ts", "const re = /" + claim + "/i; const other = /[/'] a b/;\nexport {};\n"},
			{"a one-word literal in a block tag", "x/Clean.svelte", "{#if step === 'send'}<i></i>{:else if step === 'code'}<i></i>{/if}"},
			{"a one-word literal in an event handler", "x/Clean.svelte", "<button onclick={() => ((view = 'enrol'), (step = 'send'), (message = ''))}></button>"},
			{"a one-word literal in aria-current", "x/Clean.svelte", "<a href={'#' + id} aria-current={on ? 'page' : undefined}></a>"},
			{"a pattern with braces in a string", "x/Clean.svelte", "<input pattern={'[0-9]{6}'} class=\"a b\" inputmode=\"numeric\" />"},
			{"words read from the table", "x/Clean.svelte", "<script lang=\"ts\">\n  import copy from './copy.json';\n  const t = { heading: copy['x.door.heading'] };\n</script>\n<h1>{t.heading}</h1>\n<nav aria-label={t.heading}></nav>\n{#each rows as row (row.id)}<p>{row.name}</p>{/each}"},
			{"a class list and an id", "x/Clean.svelte", `<section class="list card" id="code" role="status" aria-live="polite"></section>`},
			{"a one-word literal in a script file", "x/clean.ts", "export const ids = ['overview', 'business'];\nfetch('/v1/console/state', { credentials: 'same-origin' });\n"},
			{"the imports a surface makes", "x/Clean.svelte", "<script lang=\"ts\">\n  import copy from './copy.json';\n  import { tabs } from './tabs';\n  import type { State } from './api';\n  import Door from './Door.svelte';\n  import { onMount } from 'svelte';\n  import gear from '@phosphor-icons/core/assets/light/gear-light.svg?raw';\n  import('./theme.css');\n</script>\n<div></div>"},
			{"a machine value in a wordy attribute", "x/Clean.svelte", `<select><option value="au">{t.au}</option></select><input type="hidden" value="x" /><meta name="viewport" content="width=device-width, initial-scale=1" />`},
			{"a method named import", "x/clean.ts", "export const go = () => client.import('./a.json');\n"},
		} {
			if hits := literalCopy(c.file, c.text); len(hits) > 0 {
				t.Errorf("%s: the scan read %+v as copy", c.name, hits)
			}
		}
	})

	seen := map[string]int{}
	byKind := map[string][]string{}
	for name, text := range sourceFiles(t, ".svelte", ".ts") {
		dir := name[:strings.IndexByte(name, '/')+1]
		if !slices.Contains(copyScanned, dir) {
			continue
		}
		seen[dir]++
		for _, h := range literalCopy(name, text) {
			byKind[h.kind] = append(byKind[h.kind], fmt.Sprintf("web/%s:%d: %q", name, h.line, h.text))
		}
	}
	for _, dir := range copyScanned {
		if seen[dir] == 0 {
			t.Errorf("no .svelte or .ts file under web/%s: the scan read nothing there", dir)
		}
	}
	// One assertion to a kind of hit, so each can be shown to hold on its own.
	if found := byKind[copyInText]; len(found) > 0 {
		t.Errorf("a template carries a text node of its own: %s\nwrite the words in the surface's copy.json and read them from it", strings.Join(found, "\n"))
	}
	if found := byKind[copyInAttribute]; len(found) > 0 {
		t.Errorf("a template carries a label of its own in a plain attribute: %s\nwrite the words in the surface's copy.json and read them from it", strings.Join(found, "\n"))
	}
	if found := byKind[copyInExpression]; len(found) > 0 {
		t.Errorf("an expression that renders text holds a string of its own: %s\nwrite the words in the surface's copy.json and read them from it", strings.Join(found, "\n"))
	}
	if found := byKind[copyElsewhere]; len(found) > 0 {
		t.Errorf("a source file holds a string of several words: %s\nwrite the words in the surface's copy.json and read them from it", strings.Join(found, "\n"))
	}
	if found := byKind[copyInImport]; len(found) > 0 {
		t.Errorf("a source file imports a file beside the table: %s\nwrite the words in the surface's copy.json and read them from it; the lexicon check reads no other file", strings.Join(found, "\n"))
	}
}

// TestTheScanSurvivesATruncatedSource holds the scan to returning on a file cut short at
// any byte: a panic would take every test of the package down with it and hide the report
// (code review of 25 December 2026).
func TestTheScanSurvivesATruncatedSource(t *testing.T) {
	whole := "<script lang=\"ts\">\n  import copy from './copy.json';\n  const t = { a: copy['x.a'], b: `b ${1}` };\n</script>\n<!-- a note -->\n<div class=\"a b\" aria-label={t.a} data-x='y' hidden>{#if t.a}<p>{t.a}</p>{/if}</div>\n<Card heading={t.b} />\n<style>\n  .a { color: red; }\n</style>\n"
	for cut := 0; cut <= len(whole); cut++ {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("the scan panicked on the source cut at byte %d (%q): %v", cut, whole[:cut], r)
				}
			}()
			literalCopy("x/Cut.svelte", whole[:cut])
			literalCopy("x/cut.ts", whole[:cut])
		}()
	}
}

// TestAScriptIsReadToItsEndWhateverItsLetters holds that a script block holding letters
// whose lower-case form is longer or shorter is still read to its closing tag: the end is
// found by an ASCII fold, so an offset in the folded text is an offset in the source (code
// review of 25 December 2026).
func TestAScriptIsReadToItsEndWhateverItsLetters(t *testing.T) {
	claim := strings.Join([]string{"Guar", "anteed to cu", "re you"}, "")
	for name, letters := range map[string]string{"a dotted capital I": "\u0130\u0130\u0130\u0130\u0130", "the Kelvin sign": "\u212a\u212a\u212a\u212a"} {
		src := "<script>\n  const a = '" + letters + "';\n  const m = '" + claim + "';\n</script>\n<p>{t.x}</p>"
		got := literalCopy("x/Letters.svelte", src)
		if len(got) != 1 || got[0].kind != copyElsewhere || got[0].text != claim {
			t.Errorf("%s: the scan found %+v, want one hit, the script's string of several words", name, got)
		}
	}
}
