package main

import (
	"fmt"
	"go/ast"
	"path"
	"slices"
	"strconv"
	"strings"
)

// ---------------------------------------------------------------- assertion 20

const nameModelCalls = "a model request is built only in core, and a member is answered only through MemberModel (AD-16, AD-18)"

var (
	// requestFiles are core's own files that name the request: its declaration, and the one
	// place it is built, where addresses are taken out of what a member said.
	requestFiles = []string{"core/seams.go", "core/request.go"}

	// requestCarriers are the packages that hand a request on.
	requestCarriers = []string{"ports", "adapters/model"}

	// memberModelFile is the way to a model for a member. A judge that calls the bare port
	// on fixtures joins it here, by name, in the story that builds it.
	memberModelFile = "app/membermodel.go"
)

// checkModelCalls asserts three things over the files that are not tests: core.ModelRequest
// is named only in ports and the model adapter, and built in neither; ports.Model is named
// only in the model adapter and app/membermodel.go, where alone a prompt is made into a
// request; and nothing selects the vendor's batch interface, by its field or by a service
// of its own.
func checkModelCalls(t *sourceTree) []failure {
	var out []failure
	carried := false
	for _, f := range t.files {
		if f.isTest() {
			continue
		}
		breach := func(n ast.Node, format string, args ...any) {
			out = append(out, failure{assertion: nameModelCalls, pos: f.pos(n), detail: fmt.Sprintf(format, args...)})
		}
		for _, imp := range f.ast.Imports {
			p, _ := strconv.Unquote(imp.Path.Value)
			if rel, ok := t.modulePackage(p); ok && (rel == "core" || rel == "ports") && imp.Name != nil && imp.Name.Name == "." {
				breach(imp, "%s dot-imports %s, so what it names of it cannot be seen", f.rel, rel)
			}
		}

		if node(f.rel) == "core" && !slices.Contains(requestFiles, f.rel) {
			ast.Inspect(f.ast, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok && id.Name == "ModelRequest" {
					breach(id, "%s names ModelRequest; a request is built in core/request.go alone", f.rel)
				}
				return true
			})
		}

		names, dir := importNames(f), path.Dir(f.rel)
		carrier := slices.Contains(requestCarriers, dir)
		handedOn := passedTypes(f.ast)
		ast.Inspect(f.ast, func(n ast.Node) bool {
			// Prompt.Request takes two: whoever holds an adapter could hand it what that
			// returns and name no type at all.
			if call, ok := n.(*ast.CallExpr); ok && len(call.Args) == 2 && f.rel != memberModelFile {
				if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Request" {
					breach(sel, "%s makes a prompt into a request; only %s does", f.rel, memberModelFile)
				}
			}
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if sel.Sel.Name == "Batches" || strings.Contains(sel.Sel.Name, "MessageBatch") {
				breach(sel, "%s selects the batch interface; a reply is waited for on its own connection, and no call goes to a batch", f.rel)
			}
			pkg, ok := sel.X.(*ast.Ident)
			if !ok {
				return true
			}
			rel, _ := t.modulePackage(names[pkg.Name])
			switch {
			case rel == "core" && sel.Sel.Name == "ModelRequest":
				switch {
				case !carrier:
					breach(sel, "%s names core.ModelRequest; a call is made of a prompt, through app.MemberModel", f.rel)
				case !handedOn[sel]:
					breach(sel, "%s names core.ModelRequest where one can be made; ports and the model adapter only take one and hand it on", f.rel)
				case dir == "ports":
					carried = true
				}
			case rel == "ports" && sel.Sel.Name == "Model" && dir != "adapters/model" && f.rel != memberModelFile:
				breach(sel, "%s names ports.Model; the bare port is held by the model adapter and %s", f.rel, memberModelFile)
			}
			return true
		})
	}
	if !carried {
		out = append(out, failure{assertion: nameModelCalls, pos: "ports",
			detail: "ports takes no core.ModelRequest, so the assertion would pass on nothing"})
	}
	return out
}

// passedTypes are the types a file's functions take, and the ones they return without a
// name. In no other place can a type stand that makes no value of it: a literal, new, a
// variable, a field, a named result and an alias all do, or lead to one.
func passedTypes(f *ast.File) map[ast.Expr]bool {
	out := map[ast.Expr]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		fn, ok := n.(*ast.FuncType)
		if !ok {
			return true
		}
		for _, p := range fn.Params.List {
			out[p.Type] = true
		}
		if fn.Results != nil {
			for _, r := range fn.Results.List {
				if len(r.Names) == 0 {
					out[r.Type] = true
				}
			}
		}
		return true
	})
	return out
}
