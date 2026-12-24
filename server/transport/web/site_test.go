package web

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// The committed site, as a policy that forbids inline script and style and every other
// origin would see it. Each check returns what it found, so the same function runs against
// the site and against a planted breach.

const sources = "../../../web/"

// files lists the site's files whose extension is one of exts, skipping licences/: those
// are the upstream texts, and they name their authors' addresses.
func files(t *testing.T, fsys fs.FS, exts ...string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p == "licences" {
				return fs.SkipDir
			}
			return nil
		}
		if slices.Contains(exts, path.Ext(p)) {
			b, err := fs.ReadFile(fsys, p)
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
	return out
}

// markup are the site's files a browser parses as markup, where a script or a style can sit.
var markup = []string{".html", ".svg"}

var (
	// anyTag reads a tag to its closing >, past any > inside a quoted value.
	anyTag        = regexp.MustCompile(`(?is)<[a-z](?:[^>"']|"[^"]*"|'[^']*')*>`)
	quotedValue   = regexp.MustCompile(`"[^"]*"|'[^']*'`)
	scriptTag     = regexp.MustCompile(`(?i)^<script\b`)
	srcAttribute  = regexp.MustCompile(`(?i)[\s/]src\s*=`)
	eventHandler  = regexp.MustCompile(`(?i)[\s/]on[a-z]+\s*=`)
	javascriptURL = regexp.MustCompile(`(?i)javascript:`)
)

// tags returns each tag in text with its quoted values emptied, so an attribute is read only
// where it is an attribute, never inside another attribute's value.
func tags(text string) []string {
	var out []string
	for _, tag := range anyTag.FindAllString(text, -1) {
		out = append(out, quotedValue.ReplaceAllString(tag, `""`))
	}
	return out
}

func checkInlineScript(t *testing.T, fsys fs.FS) []string {
	t.Helper()
	var found []string
	for name, text := range files(t, fsys, markup...) {
		for _, tag := range tags(text) {
			if scriptTag.MatchString(tag) && !srcAttribute.MatchString(tag) {
				found = append(found, name+": a script with no src: "+tag)
			}
			if eventHandler.MatchString(tag) {
				found = append(found, name+": an event-handler attribute: "+tag)
			}
		}
		if javascriptURL.MatchString(text) {
			found = append(found, name+": a javascript: URL")
		}
	}
	return found
}

var (
	styleElement   = regexp.MustCompile(`(?i)<style`)
	styleAttribute = regexp.MustCompile(`(?i)[\s/]style\s*=`)
)

func checkInlineStyle(t *testing.T, fsys fs.FS) []string {
	t.Helper()
	var found []string
	for name, text := range files(t, fsys, markup...) {
		if styleElement.MatchString(text) {
			found = append(found, name+": a <style> element")
		}
		for _, tag := range tags(text) {
			if styleAttribute.MatchString(tag) {
				found = append(found, name+": a style attribute: "+tag)
			}
		}
	}
	return found
}

// dataURI is a data: URI, a media type or the bare comma or parameters after it, in any
// case; a field name ending in "data:" (authenticatorData:) or an object key is not one.
var dataURI = regexp.MustCompile(`(?i)\bdata:(?:[a-z]+/[a-z0-9.+-]+|[,;])`)

func checkInlinedAsset(t *testing.T, fsys fs.FS) []string {
	t.Helper()
	var found []string
	for name, text := range files(t, fsys, ".html", ".svg", ".css", ".js") {
		if dataURI.MatchString(text) {
			found = append(found, name+": a data: URI")
		}
	}
	return found
}

var (
	// absoluteURL matches an absolute web or socket address in any case, written plainly or
	// with its slashes escaped as a JavaScript string writes them.
	absoluteURL    = regexp.MustCompile("(?i)(?:https?|wss?):(?://|\\\\/\\\\/)[^\\s\"'`()<>]*")
	svelteErrorURL = regexp.MustCompile(`^https://svelte\.dev/e/[a-z_]+$`)
	// The namespaces Svelte's runtime names when it creates an element. They are never fetched.
	namespaceURLs = []string{
		"http://www.w3.org/2000/svg",
		"http://www.w3.org/1999/xhtml",
		"http://www.w3.org/1998/Math/MathML",
	}
	protocolRelativeAttr = regexp.MustCompile(`(?i)[\s/](?:src|srcset|href|action|formaction|poster|data)\s*=\s*["']?//`)
	protocolRelativeURL  = regexp.MustCompile(`(?i)(?:url\(\s*|@import\s+)["']?//`)
	protocolRelativeJS   = regexp.MustCompile("[\"'`]//[^/\\s]")
)

func checkOrigins(t *testing.T, fsys fs.FS) []string {
	t.Helper()
	var found []string
	for name, text := range files(t, fsys, ".html", ".svg", ".js", ".css", ".json", ".webmanifest") {
		for _, u := range absoluteURL.FindAllString(text, -1) {
			if !slices.Contains(namespaceURLs, u) && !svelteErrorURL.MatchString(u) {
				found = append(found, name+": "+u)
			}
		}
		if protocolRelativeAttr.MatchString(text) || protocolRelativeURL.MatchString(text) ||
			(path.Ext(name) == ".js" && protocolRelativeJS.MatchString(text)) {
			found = append(found, name+": a protocol-relative address")
		}
	}
	return found
}

func TestTheSiteHoldsTheThreeEntries(t *testing.T) {
	site := Static()
	for _, entry := range []string{"app/index.html", "embed/index.html", "console/index.html"} {
		if _, err := fs.Stat(site, entry); err != nil {
			t.Errorf("the site lacks %s: run npm run build in web/, then ci/copy-web.sh", entry)
		}
	}
	fonts := 0
	err := fs.WalkDir(site, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		switch {
		case strings.HasSuffix(p, ".map"):
			t.Errorf("the site carries a source map: %s", p)
		case strings.HasPrefix(p, "assets/"):
			switch path.Ext(p) {
			case ".woff2":
				fonts++
			case ".js", ".css":
			default:
				t.Errorf("assets/ holds %s, which is not a script, a stylesheet or a font", p)
			}
		case strings.HasPrefix(p, "licences/"):
			if ext := path.Ext(p); ext != ".md" && ext != ".txt" {
				t.Errorf("licences/ holds %s, which is not a licence text", p)
			}
		case p == "app/index.html", p == "embed/index.html", p == "console/index.html":
		default:
			t.Errorf("the site holds %s, outside assets/ and licences/", p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if fonts != 3 {
		t.Errorf("assets/ holds %d .woff2 files, want 3", fonts)
	}
}

// TestTheMemberEntriesLinkTheServedStylesheet holds the operator's colours to the surfaces
// they are for: the served snapshot's on a member's, the draft's in the console alone.
func TestTheMemberEntriesLinkTheServedStylesheet(t *testing.T) {
	site := Static()
	read := func(name string) string {
		t.Helper()
		b, err := fs.ReadFile(site, name)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	const served, draft = "/v1/theme.css", "/v1/console/theme.css"
	for _, entry := range []string{"app/index.html", "embed/index.html"} {
		linked := false
		for _, tag := range anyTag.FindAllString(read(entry), -1) {
			linked = linked || strings.HasPrefix(tag, "<link") && strings.Contains(tag, `rel="stylesheet"`) && strings.Contains(tag, `href="`+served+`"`)
		}
		if !linked {
			t.Errorf("%s does not link %s", entry, served)
		}
		if strings.Contains(read(entry), draft) {
			t.Errorf("%s names the draft's stylesheet", entry)
		}
	}
	if strings.Contains(read("console/index.html"), served) {
		t.Errorf("the console's page links %s, which is the member surfaces'", served)
	}
	consoles, err := fs.Glob(site, "assets/console-*.js")
	if err != nil || len(consoles) != 1 {
		t.Fatalf("the console's scripts are %q, %v", consoles, err)
	}
	if script := read(consoles[0]); !strings.Contains(script, draft) || strings.Contains(script, served) {
		t.Errorf("the console's script does not link %s, or links %s", draft, served)
	}
	for _, surface := range []string{"app", "embed"} {
		scripts, err := fs.Glob(site, "assets/"+surface+"-*.js")
		if err != nil || len(scripts) != 1 {
			t.Fatalf("the %s's scripts are %q, %v", surface, scripts, err)
		}
		if strings.Contains(read(scripts[0]), draft) {
			t.Errorf("the %s's script names the draft's stylesheet", surface)
		}
	}
}

func TestTheSiteRunsNoInlineScript(t *testing.T) {
	if found := checkInlineScript(t, Static()); len(found) > 0 {
		t.Errorf("the site runs inline script:\n%s", strings.Join(found, "\n"))
	}
}

func TestTheSiteCarriesNoInlineStyle(t *testing.T) {
	if found := checkInlineStyle(t, Static()); len(found) > 0 {
		t.Errorf("the site carries inline style:\n%s", strings.Join(found, "\n"))
	}
}

func TestTheSiteInlinesNoAsset(t *testing.T) {
	if found := checkInlinedAsset(t, Static()); len(found) > 0 {
		t.Errorf("the site inlines an asset:\n%s", strings.Join(found, "\n"))
	}
}

func TestTheSiteNamesNoOtherOrigin(t *testing.T) {
	if found := checkOrigins(t, Static()); len(found) > 0 {
		t.Errorf("the site names another origin:\n%s", strings.Join(found, "\n"))
	}
}

func TestTheSiteChecksCatchAPlant(t *testing.T) {
	page := func(body string) fstest.MapFS {
		return fstest.MapFS{"app/index.html": {Data: []byte("<!doctype html><html><head></head><body>" + body + "</body></html>")}}
	}
	cases := []struct {
		name  string
		check func(*testing.T, fs.FS) []string
		plant fstest.MapFS
	}{
		{"inline script", checkInlineScript, page(`<script>window.x = 1</script>`)},
		{"inline script, src inside another value", checkInlineScript, page(`<script nonce="a src=b">window.x = 1</script>`)},
		{"event handler after a quoted >", checkInlineScript, page(`<img alt="x>" onerror="x()">`)},
		{"event handler after a slash", checkInlineScript, page(`<svg/onload="x()"></svg>`)},
		{"script in an svg asset", checkInlineScript, fstest.MapFS{"assets/a.svg": {Data: []byte(`<svg><script>x()</script></svg>`)}}},
		{"inline style", checkInlineStyle, page(`<p style="margin: 0">x</p>`)},
		{"inline style after a slash", checkInlineStyle, page(`<p/style="margin: 0">x</p>`)},
		{"inlined asset", checkInlinedAsset, fstest.MapFS{"assets/a.css": {Data: []byte(`a{background:url(data:image/png;base64,AAAA)}`)}}},
		{"inlined asset in a script", checkInlinedAsset, fstest.MapFS{"assets/a.js": {Data: []byte(`const a = "DATA:image/png;base64,AAAA";`)}}},
		{"origin", checkOrigins, page(`<link rel="stylesheet" href="https://cdn.invalid/x.css">`)},
		{"origin in capitals", checkOrigins, page(`<link rel="stylesheet" href="HTTPS://cdn.invalid/x.css">`)},
		{"socket origin", checkOrigins, fstest.MapFS{"assets/a.js": {Data: []byte(`new WebSocket("wss://other.invalid/x")`)}}},
		{"escaped origin", checkOrigins, fstest.MapFS{"assets/a.js": {Data: []byte(`fetch("https:\/\/other.invalid\/x")`)}}},
		{"protocol-relative srcset", checkOrigins, page(`<img srcset="//cdn.invalid/x.png 2x">`)},
		{"protocol-relative import", checkOrigins, fstest.MapFS{"assets/a.css": {Data: []byte(`@import "//cdn.invalid/x.css";`)}}},
		{"protocol-relative fetch", checkOrigins, fstest.MapFS{"assets/a.js": {Data: []byte(`fetch("//cdn.invalid/x")`)}}},
		{"origin in a manifest", checkOrigins, fstest.MapFS{"app/a.webmanifest": {Data: []byte(`{"start_url": "https://other.invalid/"}`)}}},
	}
	t.Run("a field name is not a data URI", func(t *testing.T) {
		clean := fstest.MapFS{"assets/a.js": {Data: []byte(`x={authenticatorData:a,data:b}`)}}
		if found := checkInlinedAsset(t, clean); len(found) > 0 {
			t.Errorf("the data: check reported %q", found)
		}
	})
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if found := c.check(t, c.plant); len(found) == 0 {
				t.Errorf("the %s check reported nothing on a planted breach", c.name)
			}
		})
	}
}

// reducedMotion are the declarations the reduced-motion block holds, values included, as the
// minifier writes them with whitespace removed: a fade made instant and a press that does
// not scale.
var reducedMotion = []*regexp.Regexp{
	regexp.MustCompile(`transition-duration:0?\.01ms!important`),
	regexp.MustCompile(`animation-duration:0?\.01ms!important`),
	regexp.MustCompile(`--motion-press-scale:1(?:[;}]|$)`),
}

// motionDeclared is a declaration of the standard duration, not a use of it.
var motionDeclared = regexp.MustCompile(`--motion-duration-standard:[^;}]+`)

var stylesheetLink = regexp.MustCompile(`<link rel="stylesheet"[^>]*\shref="(/assets/[^"]+)"`)

// blockAfter returns the brace-delimited block that opens after index i, or "" if none does.
func blockAfter(text string, i int) string {
	open := strings.Index(text[i:], "{")
	if open < 0 {
		return ""
	}
	start := i + open
	depth := 0
	for j := start; j < len(text); j++ {
		switch text[j] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return text[start : j+1]
			}
		}
	}
	return ""
}

func TestEveryEntryCarriesTheReducedMotionRule(t *testing.T) {
	site := Static()
	const media = "@media(prefers-reduced-motion:reduce)"
	for _, entry := range []string{"app/index.html", "embed/index.html", "console/index.html"} {
		html, err := fs.ReadFile(site, entry)
		if err != nil {
			t.Errorf("reading %s: %v", entry, err)
			continue
		}
		var joined strings.Builder
		for _, m := range stylesheetLink.FindAllStringSubmatch(string(html), -1) {
			css, err := fs.ReadFile(site, strings.TrimPrefix(m[1], "/"))
			if err != nil {
				t.Errorf("%s links %s, which the site lacks", entry, m[1])
				continue
			}
			joined.Write(css)
		}
		text := strings.Join(strings.Fields(joined.String()), "")
		idx := strings.Index(text, media)
		if idx < 0 {
			t.Errorf("%s: no stylesheet it links holds %s", entry, media)
		}
		block := ""
		if idx >= 0 {
			block = blockAfter(text, idx)
		}
		for _, want := range reducedMotion {
			if !want.MatchString(block) {
				t.Errorf("%s: the reduced-motion block lacks %s", entry, want)
			}
		}
		if !motionDeclared.MatchString(text) {
			t.Errorf("%s: its stylesheets do not declare the motion tokens", entry)
		}
	}
}

func TestEveryFontAndIconHasItsLicenceInTheSite(t *testing.T) {
	site := Static()
	for _, name := range []string{"LICENSE-Fraunces.txt", "LICENSE-SourceSerif4.md", "LICENSE-SourceSans3.md", "LICENSE-Phosphor.txt"} {
		want, err := os.ReadFile(sources + "public/licences/" + name)
		if err != nil {
			t.Errorf("reading web/public/licences/%s: %v", name, err)
			continue
		}
		got, err := fs.ReadFile(site, "licences/"+name)
		if err != nil {
			t.Errorf("the site lacks licences/%s", name)
			continue
		}
		if !bytes.Equal(got, want) {
			t.Errorf("the site's licences/%s differs from web/public/licences/%s", name, name)
		}
	}
	bundled, err := fs.ReadFile(site, "licences/bundled.md")
	if err != nil {
		t.Errorf("the site lacks licences/bundled.md, the notices of the code it bundles")
	}
	if !slices.Contains(strings.Split(string(bundled), "\n"), "## svelte - 5.57.1 (MIT)") {
		t.Errorf("licences/bundled.md does not carry Svelte's notice")
	}
}

// ---------------------------------------------------------------- the built copy is the table

// entryScript reads the module script a built page loads.
var entryScript = regexp.MustCompile(`<script type="module"[^>]*\ssrc="/(assets/[^"]+\.js)"`)

// holdsWholeString reports whether the bundle holds value as one whole string: written
// out as it is in the table, with a quote of some kind directly before it and after it. A
// value found only inside a longer string is not the table's string.
func holdsWholeString(bundle, value string) bool {
	if value == "" {
		return false // the table-shape rule refuses it; to this check it is not a string the bundle holds
	}
	for from := 0; ; {
		i := strings.Index(bundle[from:], value)
		if i < 0 {
			return false
		}
		i += from
		end := i + len(value)
		if i > 0 && strings.ContainsRune("`\"'", rune(bundle[i-1])) && end < len(bundle) && strings.ContainsRune("`\"'\\", rune(bundle[end])) {
			return true
		}
		from = i + 1
	}
}

// builtCopyFaults holds one surface's copy table to the site: every string of the table is
// in the script the surface's page loads. The table is what the lexicon check reads, and
// this is what makes the table the thing that was built.
func builtCopyFaults(fsys fs.FS, surface string, table []byte) []string {
	page, err := fs.ReadFile(fsys, surface+"/index.html")
	if err != nil {
		return []string{err.Error()}
	}
	m := entryScript.FindSubmatch(page)
	if m == nil {
		return []string{surface + "/index.html loads no module script from assets/"}
	}
	script := string(m[1])
	bundle, err := fs.ReadFile(fsys, script)
	if err != nil {
		return []string{err.Error()}
	}
	keys, values, faults := readCopyTable(table)
	if len(keys) == 0 && len(faults) == 0 {
		faults = append(faults, "the table is empty")
	}
	for _, key := range keys {
		if !holdsWholeString(string(bundle), values[key]) {
			faults = append(faults, fmt.Sprintf("%s: %q is not in %s as one whole string", key, values[key], script))
		}
	}
	return faults
}

func TestTheBuiltCopyIsTheTable(t *testing.T) {
	t.Run("the check finds each plant", func(t *testing.T) {
		site := func(bundle string) fstest.MapFS {
			return fstest.MapFS{
				"console/index.html":  {Data: []byte(`<!doctype html><html><head><script type="module" crossorigin src="/assets/console-x.js"></script></head><body></body></html>`)},
				"assets/console-x.js": {Data: []byte(bundle)},
			}
		}
		table := []byte(`{"console.a": "Sign out", "console.b": "Code"}`)
		for _, c := range []struct {
			name   string
			site   fstest.MapFS
			absent string // the key the check must name, or empty for a clean site
		}{
			{"the table as template literals", site("var c={\"console.a\":`Sign out`,\"console.b\":`Code`};"), ""},
			{"the table as parsed text", site(`var c=JSON.parse("{\"console.a\":\"Sign out\",\"console.b\":\"Code\"}");`), ""},
			{"a string absent from the bundle", site("var c={\"console.a\":`Sign off`,\"console.b\":`Code`};"), "console.a"},
			{"a string found only inside a longer one", site("var c={\"console.a\":`Sign out`,\"console.b\":`Codes`};"), "console.b"},
			{"a string found only as code", site("var c={\"console.a\":`Sign out`};function Code(){}"), "console.b"},
		} {
			faults := builtCopyFaults(c.site, "console", table)
			switch {
			case c.absent == "" && len(faults) > 0:
				t.Errorf("%s: the check refused a site that holds the table: %q", c.name, faults)
			case c.absent != "" && (len(faults) != 1 || !strings.HasPrefix(faults[0], c.absent+":")):
				t.Errorf("%s: the check found %q, want one fault naming %s", c.name, faults, c.absent)
			}
		}
		if faults := builtCopyFaults(fstest.MapFS{"console/index.html": {Data: []byte(`<!doctype html><html><head></head><body></body></html>`)}}, "console", table); len(faults) != 1 {
			t.Errorf("a page that loads no script: the check found %q, want one fault", faults)
		}
		if faults := builtCopyFaults(site("var c={};"), "console", []byte(`{}`)); len(faults) != 1 {
			t.Errorf("an empty table: the check found %q, want one fault", faults)
		}
	})
	for _, surface := range copySurfaces {
		table, err := os.ReadFile(sources + surface + "/copy.json")
		if err != nil {
			t.Errorf("web/%s/copy.json: %v", surface, err)
			continue
		}
		for _, fault := range builtCopyFaults(Static(), surface, table) {
			t.Errorf("web/%s/copy.json: %s: run npm run build in web/, then ci/copy-web.sh", surface, fault)
		}
	}
}

// TestAnEmptyTableValueIsNotInTheBundle holds the bundle check to a fault, and not a panic,
// on a table value that is empty: the table-shape rule refuses it, and this check runs over
// the same table (code review of 25 December 2026).
func TestAnEmptyTableValueIsNotInTheBundle(t *testing.T) {
	if holdsWholeString(`var c={"console.a":"Sign out"};`, "") {
		t.Errorf("an empty value was found in the bundle as a whole string")
	}
	site := fstest.MapFS{
		"console/index.html":  {Data: []byte(`<!doctype html><html><head><script type="module" crossorigin src="/assets/console-x.js"></script></head><body></body></html>`)},
		"assets/console-x.js": {Data: []byte(`var c={"console.a":"Sign out","console.b":""};`)},
	}
	faults := builtCopyFaults(site, "console", []byte(`{"console.a": "Sign out", "console.b": ""}`))
	if len(faults) != 1 || !strings.HasPrefix(faults[0], "console.b:") {
		t.Errorf("the check found %q, want one fault naming console.b", faults)
	}
}
