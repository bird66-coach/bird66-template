package main

import (
	"fmt"
	"go/ast"
	"path"
	"sort"
	"strconv"
)

// ---------------------------------------------------------------- assertion 19

const nameEnvironment = "the instance and the migrator read the environment only through config (AD-20)"

// environmentReads are the names that read or change the process environment, or look up
// a directory from it. Each is a breach called or taken as a value.
var environmentReads = map[string][]string{
	"os": {"Getenv", "LookupEnv", "Environ", "ExpandEnv", "Setenv", "Unsetenv", "Clearenv",
		"UserHomeDir", "UserConfigDir", "UserCacheDir", "TempDir"},
	"syscall": {"Getenv", "Environ", "Setenv", "Unsetenv", "Clearenv"},
}

// environmentRoots are the commands whose import graphs the assertion follows: the
// instance, and the migrator, which holds the most powerful credential.
var environmentRoots = []string{"cmd/instance", "cmd/migrate"}

// checkEnvironmentOnlyThroughConfig asserts that no non-test file of the instance or the
// migrator, or of a module package either reaches by import, reads the environment,
// config aside.
func checkEnvironmentOnlyThroughConfig(t *sourceTree) []failure {
	byDir := map[string][]file{}
	for _, f := range t.files {
		if f.isTest() {
			continue
		}
		dir := path.Dir(f.rel)
		byDir[dir] = append(byDir[dir], f)
	}
	var out []failure
	reached := map[string]bool{}
	var queue []string
	for _, root := range environmentRoots {
		if len(byDir[root]) == 0 {
			out = append(out, failure{
				assertion: nameEnvironment,
				pos:       root,
				detail:    fmt.Sprintf("there is no %s to follow; the assertion would pass on nothing there", root),
			})
			continue
		}
		reached[root] = true
		queue = append(queue, root)
	}
	for len(queue) > 0 {
		dir := queue[0]
		queue = queue[1:]
		for _, f := range byDir[dir] {
			for _, imp := range f.imports() {
				rel, ok := t.modulePackage(imp)
				if !ok || reached[rel] {
					continue
				}
				reached[rel] = true
				queue = append(queue, rel)
			}
		}
	}

	var dirs []string
	for dir := range reached {
		if dir == "config" {
			continue
		}
		dirs = append(dirs, dir)
	}
	sort.Strings(dirs)

	for _, dir := range dirs {
		for _, f := range byDir[dir] {
			out = append(out, environmentReadsIn(f)...)
		}
	}
	return out
}

func environmentReadsIn(f file) []failure {
	var out []failure
	names := map[string]string{}
	for _, imp := range f.ast.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		if _, watched := environmentReads[p]; !watched {
			continue
		}
		name := p
		if imp.Name != nil {
			name = imp.Name.Name
		}
		switch name {
		case ".":
			out = append(out, failure{
				assertion: nameEnvironment,
				pos:       f.pos(imp),
				detail:    fmt.Sprintf("%s dot-imports %q, so its environment reads cannot be seen; only config reads the environment", f.rel, p),
			})
			continue
		case "_":
			continue
		}
		names[name] = p
	}
	if len(names) == 0 {
		return out
	}
	inspectSelectors(f, func(pkg, sel string, pos string) {
		p, ok := names[pkg]
		if !ok {
			return
		}
		for _, banned := range environmentReads[p] {
			if sel == banned {
				out = append(out, failure{
					assertion: nameEnvironment,
					pos:       pos,
					detail:    fmt.Sprintf("%s uses %s.%s; the instance and the migrator read the environment only through config", f.rel, p, sel),
				})
			}
		}
	})
	return out
}

// inspectSelectors calls fn for every pkg.Name selector in f whose left side is a bare
// identifier, called or not.
func inspectSelectors(f file, fn func(pkg, sel, pos string)) {
	ast.Inspect(f.ast, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		id, ok := sel.X.(*ast.Ident)
		if !ok {
			return true
		}
		fn(id.Name, sel.Sel.Name, f.pos(sel))
		return true
	})
}
