package main

import (
	"strings"
	"testing"
)

// TestModelCalls plants a breach of each of the three limbs of assertion 20 in a scratch
// tree that holds none, and one in a test file, which is not read.
func TestModelCalls(t *testing.T) {
	const (
		imports = "import (\n\t\"example.test/scratch/core\"\n\t\"example.test/scratch/ports\"\n)\n"
		inCore  = "import \"example.test/scratch/core\"\n"
	)
	base := map[string]string{
		"ports/ports.go":  scratchPorts,
		"core/seams.go":   scratchSeams,
		"core/request.go": "package core\n\nfunc (p Prompt) Request() ModelRequest { return ModelRequest{} }\n",
		"adapters/model/model.go": "package model\n\n" + imports +
			"var _ ports.Model\n\nfunc send(req core.ModelRequest) (core.ModelRequest, error) { return req, nil }\n",
		"app/membermodel.go": "package app\n\nimport \"example.test/scratch/ports\"\n\ntype MemberModel struct{ port ports.Model }\n",
	}
	check := func(label string, want int, overrides map[string]string) {
		t.Helper()
		expect(t, label, checkModelCalls, nameModelCalls, withFiles(base, overrides), want)
	}
	check("the tree as it is meant", 0, nil)

	// The first limb: who names a request, and that no carrier makes one.
	for label, body := range map[string]string{
		"named in app": "package app\n\n" + inCore + "func f(core.ModelRequest) {}\n",
		"built in cmd": "package main\n\n" + inCore + "var r = core.ModelRequest{Model: \"x\"}\n",
		"renamed":      "package app\n\nimport c \"example.test/scratch/core\"\n\nfunc f(c.ModelRequest) {}\n",
		"dot-imported": "package app\n\nimport . \"example.test/scratch/core\"\n\nvar r ModelRequest\n",
	} {
		dir := "app/"
		if strings.HasPrefix(body, "package main") {
			dir = "cmd/instance/"
		}
		check("a request "+label, 1, map[string]string{dir + "planted.go": body})
		check("the same in a test file, "+label, 0, map[string]string{dir + "planted_test.go": body})
	}
	for label, line := range map[string]string{
		"a literal":      "func f() any { return core.ModelRequest{} }",
		"a slice of one": "func f() any { return []core.ModelRequest{{}} }",
		"new":            "func f() any { return new(core.ModelRequest) }",
		"a variable":     "func f() any { var r core.ModelRequest; return r }",
		"a field":        "type holder struct{ r core.ModelRequest }",
		"a named result": "func f() (r core.ModelRequest) { return }",
		"an alias":       "type request = core.ModelRequest",
	} {
		check("built in the adapter by "+label, 1, map[string]string{"adapters/model/planted.go": "package model\n\n" + inCore + line + "\n"})
		check("built in ports by "+label, 1, map[string]string{"ports/planted.go": "package ports\n\n" + inCore + line + "\n"})
	}
	check("built in another file of core", 1, map[string]string{"core/planted.go": "package core\n\nvar r = ModelRequest{}\n"})

	// The second limb: who holds the bare port.
	port := "import \"example.test/scratch/ports\"\n\nvar m ports.Model\n"
	check("the port in app", 1, map[string]string{"app/planted.go": "package app\n\n" + port})
	check("the port in cmd", 1, map[string]string{"cmd/instance/planted.go": "package main\n\n" + port})
	check("the port dot-imported", 1, map[string]string{"app/planted.go": "package app\n\nimport . \"example.test/scratch/ports\"\n\nvar m Model\n"})
	check("another port in app", 0, map[string]string{"app/planted.go": "package app\n\nimport \"example.test/scratch/ports\"\n\nvar v ports.Voice\n"})
	check("the port in a test file", 0, map[string]string{"app/planted_test.go": "package app\n\n" + port})

	// A holder of the adapter itself names no type, and still makes a request.
	past := "\n\nfunc f(m caller, p prompt) { m.Stream(ctx, p.Request(\"x\", with), nil) }\n"
	check("a request made in cmd", 1, map[string]string{"cmd/instance/planted.go": "package main" + past})
	check("a request made in app", 1, map[string]string{"app/planted.go": "package app" + past})
	check("another Request", 0, map[string]string{"cmd/instance/planted.go": "package main\n\nfunc f(h hooks) { h.Request(root) }\n"})
	check("the standard library's Request", 0, map[string]string{"cmd/instance/planted.go": "package main\n\nimport \"net/http\"\n\nfunc f(r *http.Request) *http.Request { return r }\n"})
	// A method value, or the method expression, makes one without a two-argument call.
	check("a method value in cmd", 1, map[string]string{"cmd/instance/planted.go": "package main\n\nfunc f(m caller, p prompt) { build := p.Request; m.Stream(ctx, build(\"x\", with), nil) }\n"})
	check("the method expression in app", 1, map[string]string{"app/planted.go": "package app\n\n" + inCore + "func f(m caller, p core.Prompt) { m.Stream(ctx, core.Prompt.Request(p, \"x\", with), nil) }\n"})
	check("the method in parentheses", 1, map[string]string{"app/planted.go": "package app\n\nfunc f(m caller, p prompt) { m.Stream(ctx, (p.Request)(\"x\", with), nil) }\n"})
	check("a method value in a test file", 0, map[string]string{"app/planted_test.go": "package app\n\nfunc f(p prompt) any { return p.Request }\n"})

	// Who may hold the adapter at all: its wiring, which hands it to MemberModel.
	adapter := "import _ \"example.test/scratch/adapters/model\"\n"
	check("the adapter imported in cmd", 1, map[string]string{"cmd/instance/planted.go": "package main\n\n" + adapter})
	check("the adapter imported in app", 1, map[string]string{"app/planted.go": "package app\n\n" + adapter})
	check("the adapter imported by the wiring", 0, map[string]string{"cmd/instance/wire.go": "package main\n\n" + adapter})
	check("the adapter imported in a test file", 0, map[string]string{"cmd/instance/planted_test.go": "package main\n\n" + adapter})

	// The third: no batch, wherever it is asked for.
	batch := "\n\nfunc f(client struct{ Messages struct{ Batches struct{ New func() } } }) { client.Messages.Batches.New() }\n"
	check("a batch in the adapter", 1, map[string]string{"adapters/model/planted.go": "package model" + batch})
	check("a batch in cmd", 1, map[string]string{"cmd/instance/planted.go": "package main" + batch})
	check("a batch by its own service", 1, map[string]string{"adapters/model/planted.go": "package model\n\nfunc f() { anthropic.NewMessageBatchService() }\n"})
	check("a batch in a test file", 0, map[string]string{"adapters/model/planted_test.go": "package model" + batch})

	check("ports that take no request", 1, map[string]string{"ports/ports.go": "package ports\n"})
}
