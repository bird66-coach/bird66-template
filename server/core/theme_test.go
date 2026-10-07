package core

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
)

// The default theme, held to its contract. DESIGN.md's front matter is the source of every
// token; web/theme/tokens.css declares each as a custom property; and every pair the theme
// uses for text and controls meets WCAG 2.2 AA through ContrastRatio.

const (
	designPath = "../../_bmad-output/planning-artifacts/ux-designs/ux-mentor-scaffold-2026-09-27/DESIGN.md"
	tokensPath = "../../web/theme/tokens.css"
)

// tokenBlocks are the front matter's blocks that become custom properties, each with the
// prefix its properties take. components is anatomy, built by each component's story.
var tokenBlocks = map[string]string{
	"colors":     "--",
	"typography": "--type-",
	"rounded":    "--radius-",
	"spacing":    "--space-",
	"motion":     "--motion-",
}

// otherBlocks are the front matter's other blocks, which become no custom property.
var otherBlocks = map[string]bool{"components": true}

var (
	header      = regexp.MustCompile(`^([a-z][a-z-]*):(.*)$`)
	quotedToken = regexp.MustCompile(`^  (?:'([a-z0-9-]+)'|([a-z0-9-]+)): '([^']*)'$`)
	numberToken = regexp.MustCompile(`^  ([a-z0-9-]+): (-?[0-9]+(?:\.[0-9]+)?)$`)
	typeRole    = regexp.MustCompile(`^  ([a-z0-9-]+): \{ (.*) \}$`)
	typeField   = regexp.MustCompile(`^([a-zA-Z]+): (.+)$`)
	colourAlias = regexp.MustCompile(`^\{colors\.([a-z0-9-]+)\}$`)
	upperLetter = regexp.MustCompile(`[A-Z]`)
)

// designTokens reads DESIGN.md's front matter into the custom properties tokens.css must
// declare, each with its value.
func designTokens(t *testing.T) map[string]string {
	t.Helper()
	raw, err := os.ReadFile(designPath)
	if err != nil {
		t.Fatalf("reading the contract: %v", err)
	}
	lines := strings.Split(string(raw), "\n")
	if len(lines) == 0 || lines[0] != "---" {
		t.Fatalf("%s does not open with front matter", designPath)
	}
	want := map[string]string{}
	add := func(n int, name, value string) {
		if _, dup := want[name]; dup {
			t.Fatalf("DESIGN.md:%d declares %s twice", n, name)
		}
		want[name] = value
	}
	block, closed := "", false
	seen := map[string]bool{}
	for i, line := range lines[1:] {
		n := i + 2
		if line == "---" {
			closed = true
			break
		}
		if line != "" && line[0] != ' ' && line[0] != '\t' {
			if line[0] == '#' {
				continue
			}
			h := header.FindStringSubmatch(line)
			if h == nil {
				t.Fatalf("DESIGN.md:%d: a front-matter line this test cannot read: %q", n, line)
			}
			block = h[1]
			_, isToken := tokenBlocks[block]
			if (isToken || otherBlocks[block]) && strings.TrimSpace(h[2]) != "" {
				t.Fatalf("DESIGN.md:%d: the %s block is written on one line; this test reads it only as a block", n, block)
			}
			if !isToken && !otherBlocks[block] && strings.TrimSpace(h[2]) == "" {
				t.Fatalf("DESIGN.md:%d: a block this test does not know, %s: say whether its keys are tokens", n, block)
			}
			if seen[block] {
				t.Fatalf("DESIGN.md:%d: the %s block appears twice", n, block)
			}
			seen[block] = true
			continue
		}
		prefix, inBlock := tokenBlocks[block]
		if !inBlock {
			continue
		}
		if trimmed := strings.TrimSpace(line); trimmed == "" || trimmed[0] == '#' {
			continue
		}
		if block == "typography" {
			if m := typeRole.FindStringSubmatch(line); m != nil {
				for _, field := range splitFields(m[2]) {
					f := typeField.FindStringSubmatch(field)
					if f == nil {
						t.Fatalf("DESIGN.md:%d: the type role %s has a field that is not <name>: <value>: %q", n, m[1], field)
					}
					kebab := upperLetter.ReplaceAllStringFunc(f[1], func(s string) string { return "-" + strings.ToLower(s) })
					add(n, prefix+m[1]+"-"+kebab, unquote(f[2]))
				}
				continue
			}
		} else {
			if m := quotedToken.FindStringSubmatch(line); m != nil {
				value := m[3]
				if a := colourAlias.FindStringSubmatch(value); block == "colors" && a != nil {
					value = "var(--" + a[1] + ")"
				}
				add(n, prefix+m[1]+m[2], value)
				continue
			}
			if m := numberToken.FindStringSubmatch(line); m != nil {
				add(n, prefix+m[1], m[2])
				continue
			}
		}
		t.Fatalf("DESIGN.md:%d in %s: a line this test cannot read; the contract has changed shape: %q", n, block, line)
	}
	if !closed {
		t.Fatalf("%s: the front matter never closes", designPath)
	}
	for b := range tokenBlocks {
		if !seen[b] {
			t.Fatalf("DESIGN.md's front matter has no %s block", b)
		}
	}
	for name, value := range want {
		if a := cssAlias.FindStringSubmatch(value); a != nil {
			if _, ok := want[a[1]]; !ok {
				t.Fatalf("DESIGN.md: %s is an alias of %s, which is not a colour token", name, a[1])
			}
		}
	}
	if len(want) == 0 {
		t.Fatal("DESIGN.md's front matter held no token: the comparison read nothing")
	}
	return want
}

// splitFields splits a type role's fields on the commas outside quotes and parentheses. It
// tracks the character that opened a quote, so "'Fraunces', Georgia, serif" stays whole.
func splitFields(s string) []string {
	var out []string
	var quote rune
	depth, start := 0, 0
	for i, r := range s {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			}
		case r == '\'' || r == '"':
			quote = r
		case r == '(':
			depth++
		case r == ')':
			depth--
		case r == ',' && depth == 0:
			out = append(out, strings.TrimSpace(s[start:i]))
			start = i + 1
		}
	}
	return append(out, strings.TrimSpace(s[start:]))
}

func unquote(v string) string {
	if len(v) >= 2 && (v[0] == '\'' || v[0] == '"') && v[len(v)-1] == v[0] {
		return v[1 : len(v)-1]
	}
	return v
}

var (
	cssAlias    = regexp.MustCompile(`^var\((--[a-z0-9-]+)\)$`)
	cssComment  = regexp.MustCompile(`(?s)/\*.*?\*/`)
	rootBlock   = regexp.MustCompile(`^:root \{\n([^{}]*)\}$`)
	declaration = regexp.MustCompile(`^  (--[A-Za-z0-9_-]+): ([^;]+);$`)
)

// cssTokens reads every custom property tokens.css declares. The file is, comments aside,
// one :root block of one declaration per line, and any other line fails the test, so a
// property cannot be declared where this reader would not see it.
func cssTokens(t *testing.T) map[string]string {
	t.Helper()
	raw, err := os.ReadFile(tokensPath)
	if err != nil {
		t.Fatalf("reading the tokens: %v", err)
	}
	text := strings.TrimSpace(cssComment.ReplaceAllString(strings.ReplaceAll(string(raw), "\r\n", "\n"), ""))
	root := rootBlock.FindStringSubmatch(text)
	if root == nil {
		t.Fatalf("%s holds something other than one :root block", tokensPath)
	}
	got := map[string]string{}
	for i, line := range strings.Split(root[1], "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		m := declaration.FindStringSubmatch(line)
		if m == nil {
			t.Fatalf("%s: line %d of the :root block is not one declaration: %q", tokensPath, i+1, line)
			continue
		}
		if _, dup := got[m[1]]; dup {
			t.Fatalf("%s declares %s twice", tokensPath, m[1])
		}
		got[m[1]] = m[2]
	}
	if len(got) == 0 {
		t.Fatalf("%s declares no custom property", tokensPath)
	}
	return got
}

func TestTheTokensAreDesignMD(t *testing.T) {
	want, got := designTokens(t), cssTokens(t)
	for name, value := range want {
		v, ok := got[name]
		if !ok {
			t.Errorf("tokens.css does not declare %s (DESIGN.md: %s)", name, value)
			continue
		}
		if v != value {
			t.Errorf("tokens.css: %s is %q; DESIGN.md gives %q", name, v, value)
		}
	}
	for name := range got {
		if _, ok := want[name]; !ok {
			t.Errorf("tokens.css declares %s, which is not a DESIGN.md token", name)
		}
	}
}

// resolve follows a colour role through its aliases to the hex value tokens.css gives it.
func resolve(t *testing.T, tokens map[string]string, name string) string {
	t.Helper()
	alias := regexp.MustCompile(`^var\((--[a-z0-9-]+)\)$`)
	key := "--" + name
	for range 10 {
		v, ok := tokens[key]
		if !ok {
			t.Fatalf("tokens.css does not declare %s", key)
		}
		m := alias.FindStringSubmatch(v)
		if m == nil {
			return v
		}
		key = m[1]
	}
	t.Fatalf("%s does not resolve to a colour in ten steps", name)
	return ""
}

type pair struct {
	fg, bg string
	min    float64
}

// themePairs are the pairs the default theme uses for text and controls, as DESIGN.md
// prescribes them: text at 4.5:1, control edges, focus rings and icons at 3:1.
var themePairs = []pair{
	{"fg-1", "bg", MinTextContrast},
	{"fg-2", "bg", MinTextContrast},
	{"fg-3", "bg", MinTextContrast},
	{"fg-muted", "bg", MinTextContrast},
	{"link", "bg", MinTextContrast},
	{"link-hover", "bg", MinTextContrast},
	{"border-control", "bg", MinNonTextContrast},
	{"focus-ring", "bg", MinNonTextContrast},
	{"accent-400", "bg", MinNonTextContrast}, // row icons

	{"fg-1", "bg-alt", MinTextContrast},
	{"fg-2", "bg-alt", MinTextContrast},
	{"fg-3", "bg-alt", MinTextContrast},
	{"link", "bg-alt", MinTextContrast},
	{"border-control", "bg-alt", MinNonTextContrast},
	{"focus-ring", "bg-alt", MinNonTextContrast},

	{"fg-1", "bg-card", MinTextContrast},
	{"fg-2", "bg-card", MinTextContrast},
	{"fg-3", "bg-card", MinTextContrast},
	{"link", "bg-card", MinTextContrast},
	{"border-control", "bg-card", MinNonTextContrast},
	{"focus-ring", "bg-card", MinNonTextContrast},

	{"btn-primary-fg", "btn-primary-bg", MinTextContrast},
	{"btn-primary-fg", "btn-primary-hover", MinTextContrast},

	{"fg-1-dark", "bg-dark", MinTextContrast},
	{"fg-2-dark", "bg-dark", MinTextContrast},
	{"fg-muted-dark", "bg-dark", MinTextContrast},
	{"border-control-dark", "bg-dark", MinNonTextContrast},
	{"focus-ring-dark", "bg-dark", MinNonTextContrast},
	{"accent-200", "bg-dark", MinNonTextContrast}, // the session button's fill

	{"btn-primary-fg-dark", "btn-primary-bg-dark", MinTextContrast},
	{"btn-primary-fg-dark", "btn-primary-hover-dark", MinTextContrast},

	{"fg-1-card-dark", "bg-card-dark", MinTextContrast},
	{"fg-muted-card-dark", "bg-card-dark", MinTextContrast},
	{"border-control-dark", "bg-card-dark", MinNonTextContrast},
	{"focus-ring-dark", "bg-card-dark", MinNonTextContrast},
	{"accent-200", "bg-card-dark", MinNonTextContrast}, // icons
}

// handoffPairs are the source handoff's pairs that fell below AA, which the amended roles
// replace. The check must still refuse each one.
var handoffPairs = []pair{
	{"muted-on-dark", "dark-card", MinTextContrast},         // 4.36:1
	{"neutral-muted", "neutral-surface", MinTextContrast},   // 4.41:1
	{"neutral-border", "neutral-white", MinNonTextContrast}, // 1.27:1, as a control edge
	{"accent-200", "dark-card", MinTextContrast},            // 3.83:1
}

func pairRatio(t *testing.T, tokens map[string]string, p pair) float64 {
	t.Helper()
	r, err := ContrastRatio(resolve(t, tokens, p.fg), resolve(t, tokens, p.bg))
	if err != nil {
		t.Fatalf("%s on %s: %v", p.fg, p.bg, err)
	}
	return r
}

func TestEveryTextAndControlPairMeetsAA(t *testing.T) {
	tokens := cssTokens(t)
	for _, p := range themePairs {
		t.Run(fmt.Sprintf("%s on %s", p.fg, p.bg), func(t *testing.T) {
			if r := pairRatio(t, tokens, p); !MeetsContrast(r, p.min) {
				t.Errorf("%s on %s is %.2f:1, below the %.1f:1 AA minimum", p.fg, p.bg, r, p.min)
			}
		})
	}
}

func TestTheHandoffPairsFailTheCheck(t *testing.T) {
	tokens := cssTokens(t)
	for _, p := range handoffPairs {
		t.Run(fmt.Sprintf("%s on %s", p.fg, p.bg), func(t *testing.T) {
			if r := pairRatio(t, tokens, p); MeetsContrast(r, p.min) {
				t.Errorf("%s on %s is %.2f:1 and passed the %.1f:1 minimum; the check must refuse it", p.fg, p.bg, r, p.min)
			}
		})
	}
}
