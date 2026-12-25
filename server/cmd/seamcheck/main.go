// Command seamcheck asserts the server's shape statically over the source tree and fails
// the build when it drifts.
//
// A seam that is only a convention is not a seam, so each rule of the layout that can be
// checked mechanically is checked here rather than at review time: the layout itself, the
// dependency graph in AD-1's diagram, a core that imports only the standard library and
// does no I/O, exactly three ports whose signatures use only core types, vendor-calling
// code only under adapters, routes registered only in transport, and stores constructed
// only by the commands. Seven older assertions guard the storage module, the member
// identifier, the request context, capture isolation, the output filter, the fixed prompt
// block and the time-of-day band.
//
// `assertions` at the foot of this file is the one registry, and `seamcheck -list` prints
// it.
package main

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"mentor.example/server/storage/schedule"
)

type failure struct {
	assertion string
	pos       string
	detail    string
}

func main() {
	root := "."
	args := os.Args[1:]
	list := false
	if len(args) > 0 && args[0] == "-list" {
		list = true
		args = args[1:]
	}
	if len(args) > 0 {
		root = args[0]
	}

	// THE COUNT IS THE CONTROL: the registry is one list, and its length is pinned. A removed entry fails here before
	// anything is checked, and fails TestTheRegistryCountIsPinned under go test, so a
	// registry that quietly lost an assertion cannot go on reporting "all pass".
	if len(assertions) != registeredAssertions {
		fmt.Fprintf(os.Stderr, "seamcheck: %d assertions are registered but %d are pinned; "+
			"an assertion was added or removed without recording it (registeredAssertions)\n",
			len(assertions), registeredAssertions)
		os.Exit(2)
	}

	if list {
		// A report that enumerates the assertions derives its list from this output rather
		// than keeping its own: a second list is the drift allSourceAssertions was written
		// to remove.
		fmt.Printf("seamcheck: %d registered assertions\n", len(assertions))
		for i, a := range assertions {
			fmt.Printf("%2d. %s\n", i+1, a.name)
		}
		return
	}

	tree, err := load(root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "seamcheck:", err)
		os.Exit(2)
	}

	failures := allSourceAssertions(tree)

	if len(failures) == 0 {
		fmt.Printf("seamcheck: all %d seam assertions pass\n", len(assertions))
		return
	}
	for _, f := range failures {
		fmt.Fprintf(os.Stderr, "SEAM BREACH [%s] %s: %s\n", f.assertion, f.pos, f.detail)
	}
	fmt.Fprintf(os.Stderr, "seamcheck: %d seam assertion(s) failed\n", len(failures))
	os.Exit(1)
}

// ---------------------------------------------------------------- loading

type file struct {
	rel  string // path relative to the module root, slash-separated
	fset *token.FileSet
	ast  *ast.File
}

type sourceTree struct {
	root   string
	module string // the module path, from go.mod's module line
	files  []file

	// The schedule beside the migrations, which classes every table (AD-9). scheduleErr
	// says why there is none: the file is absent, or it is not a schedule.
	schedule    *schedule.Schedule
	scheduleErr error
}

// scheduleFile is the schedule's path under the module root.
const scheduleFile = "storage/schema/sql/schedule.json"

func load(root string) (*sourceTree, error) {
	module, err := modulePath(root)
	if err != nil {
		return nil, err
	}
	t := &sourceTree{root: root, module: module}
	err = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path == root {
				return nil
			}
			if d.Name() == "testdata" || d.Name() == "vendor" || strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		fset := token.NewFileSet()
		parsed, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if err != nil {
			return fmt.Errorf("parse %s: %w", path, err)
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		t.files = append(t.files, file{rel: filepath.ToSlash(rel), fset: fset, ast: parsed})
		return nil
	})
	if err != nil {
		return t, err
	}
	body, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(scheduleFile)))
	switch {
	case errors.Is(err, fs.ErrNotExist):
		t.scheduleErr = errors.New("there is no schedule")
	case err != nil:
		return t, fmt.Errorf("read %s: %w", scheduleFile, err)
	default:
		s, perr := schedule.Parse(body)
		if perr != nil {
			t.scheduleErr = errors.New("the schedule is not a schedule")
			break
		}
		// A row of no known class, or a table whose row is unknown, would leave a
		// member-linked table unlisted and its reads identifier-free, so the schedule's
		// name and class rules are held here too; the schema gate holds the rest.
		for _, b := range schedule.Validate(s) {
			if b.Rule == "name" || b.Rule == "class" {
				t.scheduleErr = errors.New("the schedule breaks its " + b.Rule + " rule")
				break
			}
		}
		if t.scheduleErr == nil {
			t.schedule = &s
		}
	}
	return t, nil
}

// modulePath reads the module path from root's go.mod. A missing go.mod or module line is
// an error: no assertion matches on a fragment of a module path, so without it none can run.
func modulePath(root string) (string, error) {
	body, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return "", fmt.Errorf("read go.mod: %w", err)
	}
	for _, line := range strings.Split(string(body), "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[0] == "module" {
			return strings.Trim(fields[1], `"`), nil
		}
	}
	return "", fmt.Errorf("go.mod in %s has no module line", root)
}

func (f file) pos(n ast.Node) string {
	p := f.fset.Position(n.Pos())
	return fmt.Sprintf("%s:%d", f.rel, p.Line)
}

func (f file) imports() []string {
	var out []string
	for _, imp := range f.ast.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		out = append(out, p)
	}
	return out
}

func (f file) isTest() bool { return strings.HasSuffix(f.rel, "_test.go") }

// isEntrypoint reports whether f is a process entrypoint: a main.go directly in
// cmd/<name>/. A main.go deeper down is an ordinary package's file, whatever it is called.
//
// Being under cmd/ is not the same thing as being an entrypoint. A handler builder beside
// main.go, such as a composition root's, builds the per-request
// handler, which is request-scoped by definition. Exempting a whole directory would exempt
// it too, which is why the test for this is written against app.go and not only against
// main.go.
func (f file) isEntrypoint() bool {
	parts := strings.Split(f.rel, "/")
	return len(parts) == 3 && parts[0] == "cmd" && parts[2] == "main.go"
}

func (f file) inPkg(dir string) bool {
	return f.rel == dir || strings.HasPrefix(f.rel, dir+"/")
}

// ---------------------------------------------------------------- assertion 12

// postgresDrivers are driver import paths. Only the storage module touches the database.
var postgresDrivers = []string{
	"github.com/jackc/pgx",
	"github.com/lib/pq",
	"github.com/go-pg/pg",
	"gorm.io/driver/postgres",
}

func checkStorageExclusivity(t *sourceTree) []failure {
	var out []failure
	for _, f := range t.files {
		if f.inPkg("storage") {
			continue
		}
		// Tests inside the storage tree are covered by the branch above. Tests
		// elsewhere may not reach for a driver either.
		for _, imp := range f.imports() {
			for _, drv := range postgresDrivers {
				if strings.HasPrefix(imp, drv) {
					out = append(out, failure{
						assertion: nameDriver,
						pos:       f.pos(f.ast),
						detail:    fmt.Sprintf("%s imports the Postgres driver %q; only server/storage/... may", f.rel, imp),
					})
				}
			}
		}
	}
	return out
}

// ---------------------------------------------------------------- assertion 13

var sqlExecutors = map[string]bool{
	"ExecContext":     true,
	"QueryContext":    true,
	"QueryRowContext": true,
	"Exec":            true,
	"Query":           true,
	"QueryRow":        true,
	"PrepareContext":  true,
}

// checkSeamOne asserts that every member-data read and write takes the member's
// identifier.
//
// The check is scoped to STATEMENTS, not to functions, deliberately. Connection
// management (Open, Close, Handle) reads and writes nothing and takes no identifier;
// scoping to statements makes that distinction mechanical instead of a matter of taste,
// and leaves no room to add an identifier-free read by calling it a helper.
func checkSeamOne(t *sourceTree) []failure {
	var out []failure
	memberLinked := t.memberLinkedTables()
	runsSQL := false
	for _, f := range t.files {
		if f.isTest() {
			continue
		}
		// DB.Handle() is the raw pool the schema runner applies plain SQL through. Outside
		// the storage module it may appear only as schema.Apply's argument: held in a
		// variable or given a query, it is an identifier-free member-data call by another
		// door — the route around the statement scan that an entrypoint file, exempt from
		// it, would otherwise have.
		if !f.inPkg("storage") {
			out = append(out, checkHandleHeldToSchemaRunner(f)...)
			continue
		}
		ast.Inspect(f.ast, func(n ast.Node) bool {
			if fn, ok := n.(*ast.FuncDecl); ok && containsSQL(fn) {
				runsSQL = true
			}
			return true
		})
		// Six packages inside the storage module execute SQL that is not a member-data
		// read or write at all: the schema runner (plain SQL files plus its own
		// tracking table), the test-database helper (schema and role statements only),
		// the instance's lifetime connection (its advisory lock), the migrator (role,
		// schema and catalogue statements), the schema gate and the isolation gate
		// (catalogue statements and their plants). None may open a member-data read path,
		// so each carries the stronger assertion instead: it may not name a member-linked
		// table in any statement.
		if f.inPkg("storage/schema") || f.inPkg("storage/dbtest") || f.inPkg("storage/lifetime") ||
			f.inPkg("storage/migrate") || f.inPkg("storage/schemagate") || f.inPkg("storage/isolationgate") {
			out = append(out, checkHoldsNoMemberData(f, memberLinked)...)
			continue
		}
		// Any other function that runs SQL takes a member identifier, unless every table
		// its statements name is a scheduled table that is not member-linked. SQL naming
		// no table this check can read, or a table the schedule lacks, still needs one: the
		// rule fails closed.
		//
		// One exception (AD-9): at sign-in the member's identifier is what is being looked
		// for. In storage/member alone, a function handed a LoginIdentifier may look in the
		// member row, and one handed a HostIdentity in the host link, and neither in any
		// other member-linked table.
		ast.Inspect(f.ast, func(n ast.Node) bool {
			fn, ok := n.(*ast.FuncDecl)
			if !ok {
				return true
			}
			if !containsSQL(fn) || hasParam(fn, "MemberID") || t.namesOnlyUnlinkedTables(fn, memberLinked) {
				return true
			}
			if path.Dir(f.rel) == lookupPackage && isALookup(fn, memberLinked) {
				return true
			}
			out = append(out, failure{
				assertion: nameMemberID,
				pos:       f.pos(fn),
				detail:    fmt.Sprintf("%s executes SQL on the member surface without a MemberID parameter; there is no identifier-free member-data call", fn.Name.Name),
			})
			return true
		})
	}
	if runsSQL && t.schedule == nil {
		out = append(out, failure{
			assertion: nameMemberID,
			pos:       scheduleFile,
			detail:    fmt.Sprintf("the storage module runs SQL but %s, so no table can be told member-linked: %v", scheduleFile, t.scheduleErr),
		})
	}
	return out
}

// memberLinkedTables is the schedule's member-linked tables; none without a schedule.
func (t *sourceTree) memberLinkedTables() []string {
	if t.schedule == nil {
		return nil
	}
	return t.schedule.MemberLinkedTables()
}

// namesOnlyUnlinkedTables reports whether every SQL-executing call in fn is given a string
// literal that names at least one table, and every table named is scheduled and not
// member-linked. A call whose query is held in a variable, or built from pieces, has no
// literal to read and fails closed, whatever the other calls name.
func (t *sourceTree) namesOnlyUnlinkedTables(fn *ast.FuncDecl, memberLinked []string) bool {
	if t.schedule == nil {
		return false
	}
	calls := 0
	ok := true
	ast.Inspect(fn, func(n ast.Node) bool {
		call, isCall := n.(*ast.CallExpr)
		if !isCall {
			return true
		}
		sel, isSel := call.Fun.(*ast.SelectorExpr)
		if !isSel || !sqlExecutors[sel.Sel.Name] {
			return true
		}
		calls++
		named := 0
		for _, arg := range call.Args {
			bl, isLit := arg.(*ast.BasicLit)
			if !isLit || bl.Kind != token.STRING {
				continue
			}
			text, err := strconv.Unquote(bl.Value)
			if err != nil {
				continue
			}
			for _, table := range bareTablesNamed(text) {
				named++
				if t.schedule.ClassOf(table) == "" || contains(memberLinked, table) {
					ok = false
				}
			}
		}
		if named == 0 {
			ok = false
		}
		return true
	})
	return ok && calls > 0
}

// The one package of AD-9's exception, and what each type that stands for a person before the
// member is known may be looked up in.
const lookupPackage = "storage/member"

var lookupTables = map[string]string{
	"LoginIdentifier": "member",
	"HostIdentity":    "host_link",
}

// isALookup reports whether fn is handed one of those types and names that type's table alone.
func isALookup(fn *ast.FuncDecl, memberLinked []string) bool {
	for param, table := range lookupTables {
		if hasParam(fn, param) && namesOnlyTheTable(fn, table, memberLinked) {
			return true
		}
	}
	return false
}

// namesOnlyTheTable reports whether every SQL-executing call in fn is given a string
// literal that names the table, and none names another member-linked table anywhere in
// its text: a second table after a comma is one tableRef does not read. A call with no
// literal to read fails closed.
//
// It reads the parameter's type name and not that the statement filters by it, which the
// store's own test holds.
func namesOnlyTheTable(fn *ast.FuncDecl, table string, memberLinked []string) bool {
	calls := 0
	ok := true
	ast.Inspect(fn, func(n ast.Node) bool {
		call, isCall := n.(*ast.CallExpr)
		if !isCall {
			return true
		}
		sel, isSel := call.Fun.(*ast.SelectorExpr)
		if !isSel || !sqlExecutors[sel.Sel.Name] {
			return true
		}
		calls++
		named := false
		for _, arg := range call.Args {
			bl, isLit := arg.(*ast.BasicLit)
			if !isLit || bl.Kind != token.STRING {
				continue
			}
			text, err := strconv.Unquote(bl.Value)
			if err != nil {
				continue
			}
			named = named || contains(bareTablesNamed(text), table)
			for _, word := range identifiers.FindAllString(strings.ToLower(text), -1) {
				if word != table && contains(memberLinked, word) {
					ok = false
				}
			}
		}
		if !named {
			ok = false
		}
		return true
	})
	return ok && calls > 0
}

var identifiers = regexp.MustCompile(`[a-z_][a-z0-9_]*`)

// checkHandleHeldToSchemaRunner asserts that every call of a .Handle() selector outside
// the storage module sits directly as the argument of schema.Apply.
func checkHandleHeldToSchemaRunner(f file) []failure {
	var out []failure
	permitted := map[*ast.CallExpr]bool{}
	ast.Inspect(f.ast, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Apply" {
			return true
		}
		if pkg, ok := sel.X.(*ast.Ident); !ok || pkg.Name != "schema" {
			return true
		}
		for _, arg := range call.Args {
			if inner, ok := arg.(*ast.CallExpr); ok {
				if s, ok := inner.Fun.(*ast.SelectorExpr); ok && s.Sel.Name == "Handle" {
					permitted[inner] = true
				}
			}
		}
		return true
	})
	// Every selector that is the function of a call, so a .Handle selector that is NOT one
	// — a method value, h := db.Handle, called later through h() — is seen as well as a
	// call.
	calledThrough := map[*ast.SelectorExpr]*ast.CallExpr{}
	ast.Inspect(f.ast, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
				calledThrough[sel] = call
			}
		}
		return true
	})
	ast.Inspect(f.ast, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Handle" {
			return true
		}
		call, isCall := calledThrough[sel]
		switch {
		case !isCall:
			out = append(out, failure{
				assertion: nameMemberID,
				pos:       f.pos(sel),
				detail:    "db.Handle is taken as a method value; the raw pool is not a member-data surface and may be called only as schema.Apply's argument",
			})
		case len(call.Args) == 0 && !permitted[call]:
			out = append(out, failure{
				assertion: nameMemberID,
				pos:       f.pos(call),
				detail:    "db.Handle() is called other than as schema.Apply's argument; the raw pool is not a member-data surface",
			})
		}
		return true
	})
	return out
}

func containsSQL(fn *ast.FuncDecl) bool {
	found := false
	ast.Inspect(fn, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if sqlExecutors[sel.Sel.Name] {
			found = true
			return false
		}
		return true
	})
	return found
}

// hasParam reports whether fn takes a parameter whose type is called name.
func hasParam(fn *ast.FuncDecl, name string) bool {
	if fn.Type.Params == nil {
		return false
	}
	for _, p := range fn.Type.Params.List {
		if typeName(p.Type) == name {
			return true
		}
	}
	return false
}

func typeName(e ast.Expr) string {
	switch v := e.(type) {
	case *ast.Ident:
		return v.Name
	case *ast.SelectorExpr:
		return v.Sel.Name
	case *ast.StarExpr:
		return typeName(v.X)
	}
	return ""
}

func checkHoldsNoMemberData(f file, memberLinked []string) []failure {
	var out []failure
	for _, lit := range sqlLiterals(f) {
		for _, table := range memberLinked {
			if contains(bareTablesNamed(lit.text), table) {
				out = append(out, failure{
					assertion: nameMemberID,
					pos:       f.pos(lit.node),
					detail:    fmt.Sprintf("%s queries the member-linked table %q; a member-data read must go through the member surface with an identifier", f.rel, table),
				})
			}
		}
	}
	return out
}

type sqlLit struct {
	node ast.Node
	text string
}

var sqlKeyword = regexp.MustCompile(`(?is)\b(select|insert\s+into|update|delete\s+from|create\s+table|alter\s+table|drop\s+table|truncate|copy|merge\s+into|lock\s+table)\b`)

func sqlLiterals(f file) []sqlLit {
	return sqlLiteralsUnder(f.ast)
}

func sqlLiteralsIn(fn *ast.FuncDecl) []sqlLit {
	return sqlLiteralsUnder(fn)
}

func sqlLiteralsUnder(root ast.Node) []sqlLit {
	var out []sqlLit
	ast.Inspect(root, func(n ast.Node) bool {
		bl, ok := n.(*ast.BasicLit)
		if !ok || bl.Kind != token.STRING {
			return true
		}
		s, err := strconv.Unquote(bl.Value)
		if err != nil {
			return true
		}
		if sqlKeyword.MatchString(s) {
			out = append(out, sqlLit{node: bl, text: s})
		}
		return true
	})
	return out
}

// appendCall is a call of a log's append function, append_<table>(, which writes the table
// it names: a store that appends through it is held by the table's class, as an INSERT
// INTO would be (dw:232).
var appendCall = regexp.MustCompile(`(?is)\bappend_([a-z_][a-z0-9_]*)\s*\(`)

var tableRef = regexp.MustCompile(`(?is)\b(?:from|join|into|update|table|truncate(?:\s+table)?(?:\s+only)?|copy|lock(?:\s+table)?(?:\s+only)?)\s+(?:if\s+not\s+exists\s+)?([a-z_][a-z0-9_.]*)`)

// tablesNamed lists the tables a statement names, a call of append_<table>( naming
// <table>. Double quotes are stripped first, so a quoted identifier names the same table
// as a bare one.
func tablesNamed(sql string) []string {
	var out []string
	sql = strings.ReplaceAll(strings.ToLower(sql), `"`, "")
	for _, m := range appendCall.FindAllStringSubmatch(sql, -1) {
		if !contains(out, m[1]) {
			out = append(out, m[1])
		}
	}
	for _, m := range tableRef.FindAllStringSubmatch(sql, -1) {
		name := strings.Trim(m[1], ".")
		if name == "" || name == "exists" || name == "select" {
			continue
		}
		if !contains(out, name) {
			out = append(out, name)
		}
	}
	return out
}

// bareTablesNamed is tablesNamed with any schema qualifier stripped, so that
// instance.member_turn is member_turn.
func bareTablesNamed(sql string) []string {
	var out []string
	for _, name := range tablesNamed(sql) {
		if i := strings.LastIndex(name, "."); i >= 0 {
			name = name[i+1:]
		}
		if name != "" && !contains(out, name) {
			out = append(out, name)
		}
	}
	return out
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------- assertion 14

// checkNoBackgroundContext keeps the request context threaded.
//
// When the member leaves, nothing may be left listening. A
// goroutine that survives a disconnect while holding a capture or stream context IS
// something left listening. Context cancellation on disconnect is how that is honoured
// in code, and a context.Background() substituted anywhere on a request-scoped path
// silently severs it. No amount of review catches that by reading, so it is checked.
//
// Permitted only in process entrypoints under cmd/, where the context is process-scoped
// by definition, and in tests. Permitted uses are printed so they stay visible.
func checkNoBackgroundContext(t *sourceTree) []failure {
	var out []failure
	for _, f := range t.files {
		// Exempt: process entrypoints, where the context is process-scoped by
		// definition; tests; and the test-database helper, which is test support
		// compiled into no binary. Nothing else, ever.
		//
		// The exemption is by file role, not by directory. Exempting everything under
		// cmd/ would exempt a handler builder beside main.go, such as the composition
		// root's, which builds the request-scoped handler — the one
		// place on this path where a substituted context.Background() would sever
		// cancellation and leave something listening after the member leaves. That is
		// precisely what this assertion exists to catch.
		exempt := f.isTest() || f.isEntrypoint() || f.inPkg("storage/dbtest")
		ast.Inspect(f.ast, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			pkg, ok := sel.X.(*ast.Ident)
			if !ok || pkg.Name != "context" {
				return true
			}
			// context.WithoutCancel severs cancellation just as surely as substituting
			// a fresh root does, so it cannot be invisible to this assertion. It is not
			// banned: one use may record what the mentor already said
			// after the member has gone, which is closing the book rather than
			// continuing to listen. Every use is printed on every CI run so that a
			// second one has to be noticed and argued for rather than merely compiling.
			if sel.Sel.Name == "WithoutCancel" {
				fmt.Printf("seamcheck: context.WithoutCancel at %s — cancellation deliberately severed here; confirm this is bookkeeping and not work\n", f.pos(call))
				return true
			}
			if sel.Sel.Name != "Background" && sel.Sel.Name != "TODO" {
				return true
			}
			if exempt {
				fmt.Printf("seamcheck: process-scoped context.%s permitted at %s\n", sel.Sel.Name, f.pos(call))
				return true
			}
			out = append(out, failure{
				assertion: nameContext,
				pos:       f.pos(call),
				detail:    fmt.Sprintf("context.%s() on a request-scoped path; the request context must be threaded so that a disconnect cancels everything started for the member — nothing is left listening", sel.Sel.Name),
			})
			return true
		})
	}
	return out
}

// assertion is one registered entry: the name its SEAM BREACH lines print, and the check.
//
// Every check takes the parsed tree. Capture isolation reads the client trees as text from
// the repository root rather than the parsed Go source, so its entry hands the tree's root
// on; it is in the one list all the same, which is what puts it in TestTheRealTreePasses.
type assertion struct {
	name string
	fn   func(*sourceTree) []failure
}

// Registry names for assertions 12 to 18.
const (
	nameDriver   = "only storage imports a Postgres driver (AD-1)"
	nameMemberID = "every member-data statement takes a member identifier (AD-9)"
	nameContext  = "no background context on a request path"
	nameCapture  = "capture isolation"
	nameFilter   = "the output filter never asks a model"
	namePrompt   = "the fixed prompt block cannot be configured off the path"
	nameTimeBand = "the statement selector never reads the time-of-day band"
)

// registeredAssertions is how many entries the registry holds. THE COUNT IS THE CONTROL:
// raising or lowering it is a deliberate, recorded act in the change that adds or retires
// an assertion, and main refuses to run on a mismatch.
//
// Numbered as -list prints them, which is their position in the list. Records cite these
// numbers, so the concordance from the numbering before the layout assertions is kept here:
//
//	before  after
//	 1      replaced by 3 and 4 (a deny list became "standard library only" and "no I/O")
//	 2      12 (storage exclusivity)
//	 3      13 (member identifier)
//	 4      14 (request context)
//	 5      replaced by 10 (a route count became a named route list)
//	 6      replaced by 5 (one model signature became exactly three ports)
//	 7      15 (capture isolation)
//	 8      16 (the output filter never asks a model)
//	 9      17 (the fixed prompt block)
//	10      18 (the time-of-day band)
//
// 19 is new: the instance and the migrator read the environment only through config.
// 20 is new (Story 5.3): a model request is built in core alone, the bare model port is held
// by its adapter and the way in for members, and nothing calls the vendor's batch interface.
const registeredAssertions = 20

// assertions is THE registry: the one list main, TestTheRealTreePasses and -list all read.
//
// It exists as ONE list because there were two: main enumerated the assertions, and
// TestTheRealTreePasses enumerated them again. An assertion was once added to the first
// list and not the second, and the test went on passing while never running the new check.
// A check that did not run and a check that found nothing are indistinguishable from their
// output.
//
// The names are the strings the checks print in their SEAM BREACH lines, so what -list
// enumerates and what a breach names are one vocabulary.
var assertions = []assertion{
	{nameLayout, checkLayout},
	{nameGraph, checkGraph},
	{nameStdlibOnly, checkStandardLibraryOnly},
	{nameNoIO, checkCoreDoesNoIO},
	{nameThreePorts, checkThreePorts},
	{nameCoreTypes, checkPortSignatures},
	{nameNoVendorName, checkNoVendorNames},
	{nameNoInterface, checkNoInterfaceOutsidePorts},
	{nameVendorCode, checkVendorCode},
	{nameRoutes, checkRoutes},
	{nameStores, checkNoStoreConstruction},
	{nameDriver, checkStorageExclusivity},
	{nameMemberID, checkSeamOne},
	{nameContext, checkNoBackgroundContext},
	{nameCapture, func(t *sourceTree) []failure { return checkCaptureIsolation(t.root) }},
	{nameFilter, checkFilterNeverAsksAModel},
	{namePrompt, checkPromptHalfCannotBeConfiguredOff},
	{nameTimeBand, checkTimeBandCannotReachStatementSelection},
	{nameEnvironment, checkEnvironmentOnlyThroughConfig},
	{nameModelCalls, checkModelCalls},
}

// allSourceAssertions runs every registered assertion over the tree and concatenates
// what they found. It is the only way the registry is run.
func allSourceAssertions(t *sourceTree) []failure {
	var out []failure
	for _, a := range assertions {
		out = append(out, a.fn(t)...)
	}
	return out
}
