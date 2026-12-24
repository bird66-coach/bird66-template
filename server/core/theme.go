package core

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// The default theme's colours, the pairs it uses them in, and an operator's own over them.
//
// web/theme/tokens.css is what a browser reads, and DESIGN.md what both are held to. The
// values stand here too because a save measures an operator's colours laid over the
// defaults, and nothing of the instance reads the stylesheet. A test holds every value
// here equal to tokens.css, and another holds tokens.css equal to DESIGN.md. A pair
// DESIGN.md adds is added to themePairs by hand.

// Ground is the ground a role stands on: DESIGN.md's three sets of semantic roles.
type Ground string

const (
	GroundLight    Ground = "light"
	GroundDark     Ground = "dark"
	GroundDarkCard Ground = "dark_card"
)

// ThemeRole is one semantic role an operator may set, with its ground and the default
// theme's value for it, aliases followed.
type ThemeRole struct {
	Name   string
	Ground Ground
	Value  string
}

// themePrimitives are the ramp steps the roles are drawn from. An operator sets none of
// them; three pairs below measure one against a ground an operator can move.
var themePrimitives = map[string]string{
	"accent-50":         "#f4e6d6",
	"accent-100":        "#dec0a2",
	"accent-200":        "#c29878",
	"accent-300":        "#a87868",
	"accent-400":        "#8e5e4e",
	"accent-500":        "#6e4242",
	"accent-600":        "#4a2e30",
	"accent-700":        "#2e1c1e",
	"neutral-white":     "#fdf9f1",
	"neutral-surface":   "#f9f3e8",
	"neutral-card":      "#f3ecdd",
	"neutral-border":    "#e7decb",
	"neutral-muted":     "#7d6f60",
	"neutral-secondary": "#54473a",
	"neutral-primary":   "#3a2d22",
	"neutral-heading":   "#4a2e30",
	"dark-alt":          "#3a2326",
	"dark-card":         "#5a3a3c",
	"muted-on-dark":     "#b8a999",
}

// themeRoles are the semantic roles, in DESIGN.md's order, which is the order the console
// lists them in and the override writes them in.
var themeRoles = []ThemeRole{
	{"bg", GroundLight, "#fdf9f1"},
	{"bg-alt", GroundLight, "#f9f3e8"},
	{"bg-card", GroundLight, "#f3ecdd"},
	{"fg-1", GroundLight, "#4a2e30"},
	{"fg-2", GroundLight, "#3a2d22"},
	{"fg-3", GroundLight, "#54473a"},
	{"fg-muted", GroundLight, "#7d6f60"},
	{"border", GroundLight, "#e7decb"},
	{"border-control", GroundLight, "#a87868"},
	{"focus-ring", GroundLight, "#6e4242"},
	{"link", GroundLight, "#6e4242"},
	{"link-hover", GroundLight, "#4a2e30"},
	{"btn-primary-bg", GroundLight, "#6e4242"},
	{"btn-primary-fg", GroundLight, "#fdf9f1"},
	{"btn-primary-hover", GroundLight, "#4a2e30"},
	{"bg-dark", GroundDark, "#4a2e30"},
	{"fg-1-dark", GroundDark, "#f4e6d6"},
	{"fg-2-dark", GroundDark, "#c29878"},
	{"fg-muted-dark", GroundDark, "#b8a999"},
	{"border-dark", GroundDark, "#6e4242"},
	{"border-control-dark", GroundDark, "#c29878"},
	{"focus-ring-dark", GroundDark, "#dec0a2"},
	{"bg-card-dark", GroundDarkCard, "#5a3a3c"},
	{"fg-1-card-dark", GroundDarkCard, "#f4e6d6"},
	{"fg-muted-card-dark", GroundDarkCard, "#dec0a2"},
	{"btn-primary-bg-dark", GroundDarkCard, "#c29878"},
	{"btn-primary-fg-dark", GroundDarkCard, "#4a2e30"},
	{"btn-primary-hover-dark", GroundDarkCard, "#dec0a2"},
}

// ThemeRoles returns the roles an operator may set, in order, each with its default.
func ThemeRoles() []ThemeRole { return slices.Clone(themeRoles) }

// pair is two tokens the theme sets one on the other, the minimum their ratio must reach,
// and the success criterion that sets it. The criterion is written down and never read off
// the minimum: a large-text pair at 3 would be SC 1.4.3 too.
type pair struct {
	fg, bg string
	min    float64
	rule   string
}

// themePairs are the pairs the theme uses for text and controls, as DESIGN.md prescribes
// them: text at 4.5:1, control edges, focus rings and icons at 3:1.
var themePairs = []pair{
	{"fg-1", "bg", MinTextContrast, ruleTextContrast},
	{"fg-2", "bg", MinTextContrast, ruleTextContrast},
	{"fg-3", "bg", MinTextContrast, ruleTextContrast},
	{"fg-muted", "bg", MinTextContrast, ruleTextContrast},
	{"link", "bg", MinTextContrast, ruleTextContrast},
	{"link-hover", "bg", MinTextContrast, ruleTextContrast},
	{"border-control", "bg", MinNonTextContrast, ruleNonTextContrast},
	{"focus-ring", "bg", MinNonTextContrast, ruleNonTextContrast},
	{"accent-400", "bg", MinNonTextContrast, ruleNonTextContrast}, // row icons

	{"fg-1", "bg-alt", MinTextContrast, ruleTextContrast},
	{"fg-2", "bg-alt", MinTextContrast, ruleTextContrast},
	{"fg-3", "bg-alt", MinTextContrast, ruleTextContrast},
	{"link", "bg-alt", MinTextContrast, ruleTextContrast},
	{"border-control", "bg-alt", MinNonTextContrast, ruleNonTextContrast},
	{"focus-ring", "bg-alt", MinNonTextContrast, ruleNonTextContrast},

	{"fg-1", "bg-card", MinTextContrast, ruleTextContrast},
	{"fg-2", "bg-card", MinTextContrast, ruleTextContrast},
	{"fg-3", "bg-card", MinTextContrast, ruleTextContrast},
	{"link", "bg-card", MinTextContrast, ruleTextContrast},
	{"border-control", "bg-card", MinNonTextContrast, ruleNonTextContrast},
	{"focus-ring", "bg-card", MinNonTextContrast, ruleNonTextContrast},

	{"btn-primary-fg", "btn-primary-bg", MinTextContrast, ruleTextContrast},
	{"btn-primary-fg", "btn-primary-hover", MinTextContrast, ruleTextContrast},

	{"fg-1-dark", "bg-dark", MinTextContrast, ruleTextContrast},
	{"fg-2-dark", "bg-dark", MinTextContrast, ruleTextContrast},
	{"fg-muted-dark", "bg-dark", MinTextContrast, ruleTextContrast},
	{"border-control-dark", "bg-dark", MinNonTextContrast, ruleNonTextContrast},
	{"focus-ring-dark", "bg-dark", MinNonTextContrast, ruleNonTextContrast},
	{"accent-200", "bg-dark", MinNonTextContrast, ruleNonTextContrast}, // the session button's fill

	{"btn-primary-fg-dark", "btn-primary-bg-dark", MinTextContrast, ruleTextContrast},
	{"btn-primary-fg-dark", "btn-primary-hover-dark", MinTextContrast, ruleTextContrast},

	{"fg-1-card-dark", "bg-card-dark", MinTextContrast, ruleTextContrast},
	{"fg-muted-card-dark", "bg-card-dark", MinTextContrast, ruleTextContrast},
	{"border-control-dark", "bg-card-dark", MinNonTextContrast, ruleNonTextContrast},
	{"focus-ring-dark", "bg-card-dark", MinNonTextContrast, ruleNonTextContrast},
	{"accent-200", "bg-card-dark", MinNonTextContrast, ruleNonTextContrast}, // icons
}

// colourForm is a colour as it is stored: # and six lower-case hex digits.
var colourForm = regexp.MustCompile(`^#[0-9a-f]{6}$`)

// StoredColours holds an operator's colours to their shape and returns them as they are
// stored, lower case, in a map that is never nil. The roles are read in the byte order of
// their names and each role before its value, so of several faults the answer is always the
// same one.
func StoredColours(colours map[string]string) (map[string]string, error) {
	out := make(map[string]string, len(colours))
	for _, name := range slices.Sorted(maps.Keys(colours)) {
		if !isThemeRole(name) {
			return nil, FaultUnknownRole
		}
		value := asciiLower(colours[name])
		if !colourForm.MatchString(value) {
			return nil, FaultNotAColour
		}
		out[name] = value
	}
	return out, nil
}

func isThemeRole(name string) bool {
	return slices.ContainsFunc(themeRoles, func(r ThemeRole) bool { return r.Name == name })
}

// CheckColours lays an operator's colours over the default theme and measures every pair.
// It returns one finding for each pair that falls below its minimum, whether or not the
// operator set both of its colours. An unknown role or a value that is not in the stored
// form is an error: nothing was measured.
func CheckColours(colours map[string]string) ([]Finding, error) {
	merged := maps.Clone(themePrimitives)
	for _, r := range themeRoles {
		merged[r.Name] = r.Value
	}
	for name, value := range colours {
		if !isThemeRole(name) {
			return nil, FaultUnknownRole
		}
		if !colourForm.MatchString(value) {
			return nil, FaultNotAColour
		}
		merged[name] = value
	}
	var out []Finding
	for _, p := range themePairs {
		fg, bg := merged[p.fg], merged[p.bg]
		ratio, err := ContrastRatio(fg, bg)
		if err != nil {
			return nil, err
		}
		if MeetsContrast(ratio, p.min) {
			continue
		}
		out = append(out, Finding{
			Rule:    p.rule,
			Term:    p.fg + " on " + p.bg,
			Passage: fmt.Sprintf("%s %s on %s %s: %s to 1, under %s to 1", p.fg, fg, p.bg, bg, cutRatio(ratio), minimumText(p.min)),
			Field:   FieldColours,
		})
	}
	return out, nil
}

// cutRatio writes a ratio to two places and cuts the rest: 4.499 is written 4.49, since a
// ratio shown as 4.50 beside a refusal at 4.5 would contradict it.
func cutRatio(ratio float64) string {
	whole, rest, _ := strings.Cut(strconv.FormatFloat(ratio, 'f', -1, 64), ".")
	return whole + "." + (rest + "00")[:2]
}

func minimumText(min float64) string { return strconv.FormatFloat(min, 'f', -1, 64) }

// ThemeCSS writes an operator's colours as the one rule that overrides the default theme,
// and nothing when no colour is set. Its selector outranks tokens.css's :root, so the order
// of the two stylesheets does not matter. It writes only names from its own table and only
// values it has itself held to the stored form, so no text of a caller's reaches a
// stylesheet.
func ThemeCSS(colours map[string]string) (string, error) {
	for name, value := range colours {
		if !isThemeRole(name) {
			return "", FaultUnknownRole
		}
		if !colourForm.MatchString(value) {
			return "", FaultNotAColour
		}
	}
	if len(colours) == 0 {
		return "", nil
	}
	var b strings.Builder
	b.WriteString("html:root{")
	for _, r := range themeRoles {
		if value, ok := colours[r.Name]; ok {
			b.WriteString("--" + r.Name + ":" + value + ";")
		}
	}
	b.WriteString("}\n")
	return b.String(), nil
}
