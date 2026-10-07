package main

import "testing"

// Only a main.go directly in cmd/<name>/ is an entrypoint. A main.go in a package beneath
// it is an ordinary file, and may not root a context.
func TestOnlyAMainGoDirectlyUnderACommandIsAnEntrypoint(t *testing.T) {
	expect(t, "cmd/instance/main.go", checkNoBackgroundContext, nameContext,
		map[string]string{"cmd/instance/main.go": "package main\n\nimport \"context\"\n\nvar _ = context.Background()\n"}, 0)
	expect(t, "cmd/instance/health/main.go", checkNoBackgroundContext, nameContext,
		map[string]string{"cmd/instance/health/main.go": "package health\n\nimport \"context\"\n\nfunc f() { _ = context.Background() }\n"}, 1)
}
