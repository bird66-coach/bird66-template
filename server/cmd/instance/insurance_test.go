package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// TestNoFieldHoldsInsurance holds FR-33 and CCR-61: nothing the instance is built, deployed
// or configured from reads whether the operator holds insurance. It reads names, and not
// prose: a report must be able to say that CCR-61 is attested or open.
//
// Its limit is its three words. A field that hides under another one, such as cover_held,
// passes.
func TestNoFieldHoldsInsurance(t *testing.T) {
	word := "insur" + "ance"

	t.Run("the plants", func(t *testing.T) {
		for name, p := range map[string]struct {
			path, body string
			found      bool
		}{
			"a struct field":         {"server/config/x.go", "package config\ntype C struct{ Holds" + strings.ToUpper(word[:1]) + word[1:] + " bool }\n", true},
			"a struct tag":           {"server/config/x.go", "package config\ntype C struct{ Cover bool `json:\"" + word + "_held\"` }\n", true},
			"an environment name":    {"server/config/x.go", "package config\nvar v = get(\"INSTANCE_" + strings.ToUpper(word) + "\")\n", true},
			"a route":                {"server/transport/x.go", "package transport\nconst p = \"GET /v1/console/" + word + "\"\n", true},
			"another of the words":   {"server/core/x.go", "package core\nvar professional" + "Indem" + "nity bool\n", true},
			"a scheduled field":      {schedulePath, `{"tables":[{"name":"` + word + `"}]}`, true},
			"a column":               {"server/storage/schema/sql/0099_x.sql", "ALTER TABLE operator_user ADD COLUMN " + word + "_until date;\n", true},
			"a copy key":             {"web/console/copy.json", `{"console.business.` + word + `.label":"Cover"}`, true},
			"a string's name":        {"android/app/src/main/res/values/strings.xml", `<string name="` + word + `_label">Cover</string>`, true},
			"a pack key":             {"pack/x.json", `{"a":[{"` + word + `":true}]}`, true},
			"a protocol field":       {"protocol/x.json", `{"fields":["` + word + `_held"]}`, true},
			"a workflow line":        {".github/workflows/x.yml", "        if: ${{ vars." + strings.ToUpper(word) + " == 'yes' }}\n", true},
			"an image variable":      {"Dockerfile", "ENV INSTANCE_" + strings.ToUpper(word) + "=no\n", true},
			"a component's binding":  {"web/console/X.svelte", "let " + word + " = $state(false);\n", true},
			"a camel-cased key":      {"server/transport/x.go", "package transport\nvar v = r.FormValue(\"" + word + "Held\")\n", true},
			"a capitalised variable": {"server/config/x.go", "package config\nvar v = get(\"" + strings.ToUpper(word[:1]) + word[1:] + "_Held\")\n", true},

			"a sentence in Go":        {"server/core/x.go", "package core\n// The operator's " + word + " is their own.\nconst s = \"CCR-61: the creator's " + word + " is attested or open.\"\n", false},
			"a sentence in a copy":    {"web/console/copy.json", `{"console.report.ccr_61":"The creator's ` + word + ` is open."}`, false},
			"a migration's comment":   {"server/storage/schema/sql/0099_x.sql", "-- no " + word + "\nSELECT 1; -- nor " + word + " here\n", false},
			"a comment in a workflow": {".github/workflows/x.yml", "# no " + word + "\njobs: {} # nor " + word + " here\n", false},
		} {
			_, names, err := namesIn(p.path, []byte(p.body))
			if err != nil || len(names) == 0 {
				t.Errorf("%s: %d names read, %v: the scan read nothing", name, len(names), err)
				continue
			}
			if got := slices.ContainsFunc(names, insurance.MatchString); got != p.found {
				t.Errorf("%s: found %v, want %v", name, got, p.found)
			}
		}
	})

	root := filepath.Join("..", "..", "..")
	list, err := exec.CommandContext(t.Context(), "git", "-C", root, "ls-files", "-z", "--cached", "--others", "--exclude-standard").Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	read := map[string]int{}
	for _, p := range strings.Split(strings.TrimRight(string(list), "\x00"), "\x00") {
		body, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
		if errors.Is(err, fs.ErrNotExist) {
			continue // removed and not yet committed
		}
		if err != nil {
			t.Fatal(err)
		}
		group, names, err := namesIn(p, body)
		if err != nil {
			t.Errorf("%s: %v", p, err)
		}
		if group != "" {
			read[group] += len(names)
		}
		for _, n := range names {
			if insurance.MatchString(n) {
				t.Errorf("%s names %q: no build, deploy, session or setting reads whether the operator holds it (FR-33; CCR-61)", p, strings.TrimSpace(n))
			}
		}
	}
	for _, group := range nameGroups {
		if read[group] == 0 {
			t.Errorf("the scan read nothing of %s", group)
		}
	}
}

var insurance = regexp.MustCompile(`(?i)insur|underwrit|indemni`)

const schedulePath = "server/storage/schema/sql/schedule.json"

// nameGroups are the places a name can stand that something reads a value by.
var nameGroups = []string{
	"the server's Go", "the schedule", "the migrations", "the copy tables", "the pack", "the protocols",
	"the build and the workflow", "web/", "ios/", "android/", "voice/",
}

// namesIn returns the group a tracked file belongs to and the names in it: single names
// where a file's prose can be told from them, and otherwise its lines whole. A file of no
// group is prose, a picture or a test, and gives none.
func namesIn(p string, body []byte) (group string, names []string, err error) {
	top, _, _ := strings.Cut(p, "/")
	ext := path.Ext(p)
	switch {
	case top == "server" && ext == ".go" && !strings.HasSuffix(p, "_test.go"):
		names, err = goNames(body)
		return "the server's Go", names, err
	case p == schedulePath:
		return "the schedule", lines(body, ""), nil
	case strings.HasPrefix(p, path.Dir(schedulePath)+"/") && ext == ".sql":
		return "the migrations", lines(body, "--"), nil
	case path.Base(p) == "copy.json":
		names, err = jsonNames(body, false)
		return "the copy tables", names, err
	case path.Base(p) == "strings.xml":
		for _, m := range resourceName.FindAllSubmatch(body, -1) {
			names = append(names, string(m[1]))
		}
		return "the copy tables", names, nil
	case top == "pack" && ext == ".json":
		names, err = jsonNames(body, false)
		return "the pack", names, err
	case top == "protocol" && ext == ".json":
		names, err = jsonNames(body, true)
		return "the protocols", names, err
	case p == "Dockerfile" || top == "ci" || strings.HasPrefix(p, ".github/workflows/"):
		return "the build and the workflow", lines(body, "#"), nil
	case top == "web" || top == "ios" || top == "android" || top == "voice":
		if ext == ".md" || strings.HasPrefix(path.Base(p), "LICENSE") || bytes.IndexByte(body, 0) >= 0 {
			return "", nil, nil // a note, a licence's text, a font or a sound
		}
		return top + "/", lines(body, ""), nil
	}
	return "", nil, nil
}

var (
	resourceName = regexp.MustCompile(`\bname="([^"]*)"`)

	// nameShape is a string literal that is a name and not prose: one word of letters, digits,
	// `_`, `.` and `-`, in any case, which takes in a column, a JSON key, an environment
	// variable and a camel-cased key; or a route, with its method or without. Prose has a
	// space in it.
	nameShape = regexp.MustCompile(`^(?:[A-Za-z0-9_.-]+|(?:[A-Z]+ )?/\S*)$`)
)

// goNames returns a Go file's identifiers, struct tags and name-shaped string literals.
func goNames(body []byte) ([]string, error) {
	file, err := parser.ParseFile(token.NewFileSet(), "", body, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	var out []string
	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.Ident:
			out = append(out, n.Name)
		case *ast.Field:
			if n.Tag != nil {
				out = append(out, n.Tag.Value)
			}
		case *ast.BasicLit:
			if n.Kind != token.STRING {
				break
			}
			if s, err := strconv.Unquote(n.Value); err == nil && nameShape.MatchString(s) {
				out = append(out, s)
			}
		}
		return true
	})
	return out, nil
}

// jsonNames returns every key of a JSON file at any depth, and with values its name-shaped
// strings too.
func jsonNames(body []byte, values bool) ([]string, error) {
	var v any
	if err := json.Unmarshal(body, &v); err != nil {
		return nil, fmt.Errorf("not JSON: %w", err)
	}
	var out []string
	var walk func(v any)
	walk = func(v any) {
		switch v := v.(type) {
		case map[string]any:
			for k, inner := range v {
				out = append(out, k)
				walk(inner)
			}
		case []any:
			for _, inner := range v {
				walk(inner)
			}
		case string:
			if values && nameShape.MatchString(v) {
				out = append(out, v)
			}
		}
	}
	walk(v)
	return out, nil
}

// lines returns a file's lines that hold anything, each without its comment. A comment
// starts where mark opens the line or follows a space, so that ${x#y} is none.
func lines(body []byte, mark string) []string {
	var out []string
	for _, line := range strings.Split(string(body), "\n") {
		if mark != "" {
			if strings.HasPrefix(strings.TrimSpace(line), mark) {
				continue
			}
			for _, space := range []string{" ", "\t"} {
				line, _, _ = strings.Cut(line, space+mark)
			}
		}
		if strings.TrimSpace(line) != "" {
			out = append(out, line)
		}
	}
	return out
}
