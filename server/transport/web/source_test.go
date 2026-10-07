package web

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"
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
