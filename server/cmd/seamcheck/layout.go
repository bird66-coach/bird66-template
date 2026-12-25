package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// The layout assertions: the hexagonal shape, the dependency graph, the core's purity, the
// three ports, and where vendor-calling code, routes and store construction may live.

// Registry names for assertions 1 to 11. What -list prints and what a breach names are
// one vocabulary.
const (
	nameLayout       = "the layout exists and nothing sits outside it (AD-1)"
	nameGraph        = "the dependency graph (AD-1)"
	nameStdlibOnly   = "core and config import only the standard library (AD-1)"
	nameNoIO         = "core does no I/O (AD-1)"
	nameThreePorts   = "ports declares exactly Model, Voice and PackLoader (AD-2)"
	nameCoreTypes    = "port signatures use only core types, and Voice reports two capability sets (AD-2, D-9)"
	nameNoVendorName = "no vendor name in a port or a port type (AD-2, FR-9)"
	nameNoInterface  = "no exported interface outside ports (AD-2)"
	nameVendorCode   = "vendor-calling code only under adapters (AD-2)"
	nameRoutes       = "routes are registered only in transport, and they are the named list (AD-1, E-11)"
	nameStores       = "stores are built only by their storage package's constructor, called only in cmd (AD-10)"
)

// ---------------------------------------------------------------- nodes

// node is a package's place in the layout: its directory's first element under the module
// root, or the first two for cmd/<name>. A file directly in the module root, or directly in
// cmd/, has no node.
func node(rel string) string {
	dir := path.Dir(rel)
	if dir == "." {
		return ""
	}
	parts := strings.Split(dir, "/")
	if parts[0] == "cmd" {
		if len(parts) < 2 {
			return ""
		}
		return "cmd/" + parts[1]
	}
	return parts[0]
}

// graphNode folds every cmd/<name> into the one row the graph gives the commands.
func graphNode(n string) string {
	if strings.HasPrefix(n, "cmd/") {
		return "cmd"
	}
	return n
}

// layoutNodes are the nodes a Go file may sit in, beside cmd/<name>.
var layoutNodes = map[string]bool{
	"core": true, "ports": true, "app": true, "config": true, "adapters": true,
	"storage": true, "transport": true, "identity": true, "infra": true,
}

// requiredPackages must each hold a non-test Go file, directly or in a package beneath.
var requiredPackages = []string{
	"core", "ports", "app", "config", "adapters/model", "adapters/voice", "adapters/pack",
	"storage", "transport", "identity", "infra/mail", "infra/github", "infra/geo", "infra/extract",
}

// graph is AD-1's diagram arrow for arrow. The dotted "implement" arrow is read as an
// import. A package may always import its own node. Every command under cmd/ is bound by
// the cmd row, and a command may not import another command.
var graph = map[string][]string{
	"cmd":       {"config", "transport", "app", "adapters", "storage", "identity", "infra", "core"},
	"transport": {"app", "identity"},
	"app":       {"core", "ports", "storage", "infra"},
	"identity":  {"storage", "infra"},
	"adapters":  {"core", "ports"},
	"storage":   {"core"},
	"ports":     {"core"},
	"core":      nil,
	"config":    nil,
	"infra":     nil,
}

// modulePackage reports whether imp is under the module, and its path relative to the
// module root.
func (t *sourceTree) modulePackage(imp string) (string, bool) {
	if imp == t.module {
		return ".", true
	}
	if strings.HasPrefix(imp, t.module+"/") {
		return strings.TrimPrefix(imp, t.module+"/"), true
	}
	return "", false
}

// isStandard reports whether imp is a standard-library import: its first path element
// holds no dot, and it is not under the module path.
func (t *sourceTree) isStandard(imp string) bool {
	if _, ok := t.modulePackage(imp); ok {
		return false
	}
	first := strings.SplitN(imp, "/", 2)[0]
	return !strings.Contains(first, ".")
}

// importNames maps each name a file refers to an import by onto the import path.
func importNames(f file) map[string]string {
	out := map[string]string{}
	for _, imp := range f.ast.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		name := path.Base(p)
		if imp.Name != nil {
			name = imp.Name.Name
		}
		out[name] = p
	}
	return out
}

// ---------------------------------------------------------------- assertion 1

func checkLayout(t *sourceTree) []failure {
	var out []failure
	for _, want := range requiredPackages {
		found := false
		for _, f := range t.files {
			if !f.isTest() && f.inPkg(want) {
				found = true
				break
			}
		}
		if !found {
			out = append(out, failure{
				assertion: nameLayout,
				pos:       want,
				detail:    fmt.Sprintf("%s holds no non-test Go file, directly or in a package beneath it; the layout names it", want),
			})
		}
	}
	reported := map[string]bool{}
	for _, f := range t.files {
		n := node(f.rel)
		if strings.HasPrefix(n, "cmd/") || layoutNodes[n] {
			continue
		}
		dir := path.Dir(f.rel)
		if reported[dir] {
			continue
		}
		reported[dir] = true
		out = append(out, failure{
			assertion: nameLayout,
			pos:       dir,
			detail:    fmt.Sprintf("%s holds Go files and is under no node of the layout", dir),
		})
	}
	return out
}

// ---------------------------------------------------------------- assertion 2

func checkGraph(t *sourceTree) []failure {
	var out []failure
	for _, f := range t.files {
		from := graphNode(node(f.rel))
		for _, imp := range f.imports() {
			rel, ok := t.modulePackage(imp)
			if !ok {
				continue
			}
			to := graphNode(node(rel + "/x.go"))
			if to == from && from != "cmd" {
				continue
			}
			if to == from && node(rel+"/x.go") == node(f.rel) {
				continue
			}
			if permittedEdge(from, to) {
				continue
			}
			out = append(out, failure{
				assertion: nameGraph,
				pos:       f.pos(f.ast),
				detail:    fmt.Sprintf("%s imports %s: %s → %s is not an arrow in AD-1's diagram", f.rel, imp, displayNode(node(f.rel)), displayNode(node(rel+"/x.go"))),
			})
		}
	}
	return out
}

func displayNode(n string) string {
	if n == "" {
		return "(the module root)"
	}
	return n
}

func permittedEdge(from, to string) bool {
	for _, allowed := range graph[from] {
		if allowed == to {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------- assertion 3

func checkStandardLibraryOnly(t *sourceTree) []failure {
	var out []failure
	for _, f := range t.files {
		n := node(f.rel)
		if n != "core" && n != "config" {
			continue
		}
		own := t.module + "/" + path.Dir(f.rel)
		for _, imp := range f.imports() {
			if t.isStandard(imp) {
				continue
			}
			if f.isTest() && imp == own {
				continue // a package importing itself from its external tests
			}
			out = append(out, failure{
				assertion: nameStdlibOnly,
				pos:       f.pos(f.ast),
				detail:    fmt.Sprintf("%s imports %q; %s imports only the standard library", f.rel, imp, n),
			})
		}
	}
	return out
}

// ---------------------------------------------------------------- assertion 4

// coreImports are the standard packages core may import: they read and write nothing.
var coreImports = map[string]bool{
	"bytes": true, "cmp": true, "context": true, "crypto/sha256": true, "embed": true,
	"encoding/base64": true, "encoding/hex": true, "encoding/json": true, "errors": true, "fmt": true,
	"image": true, "image/jpeg": true, "image/png": true, "maps": true, "math": true, "net/netip": true,
	"regexp": true, "slices": true, "sort": true, "strconv": true, "strings": true, "sync": true, "time": true, "unicode": true, "unicode/utf8": true,
}

// clockNames are the names core may not use: the clock, sleeping, timers, the host's zone,
// the zone database, a context that reads the clock to set its deadline, and printing. A
// caller passes core the time.
var clockNames = map[string][]string{
	"time":    {"Now", "Since", "Until", "Sleep", "After", "Tick", "NewTimer", "NewTicker", "AfterFunc", "LoadLocation", "Local"},
	"context": {"WithTimeout", "WithTimeoutCause", "WithDeadline", "WithDeadlineCause"},
	"fmt":     {"Print", "Printf", "Println", "Scan", "Scanf", "Scanln"},
}

var clockBuiltins = map[string]bool{"print": true, "println": true}

func checkCoreDoesNoIO(t *sourceTree) []failure {
	var out []failure
	for _, f := range t.files {
		if node(f.rel) != "core" || f.isTest() {
			continue
		}
		for _, imp := range f.imports() {
			if t.isStandard(imp) && !coreImports[imp] {
				out = append(out, failure{
					assertion: nameNoIO,
					pos:       f.pos(f.ast),
					detail:    fmt.Sprintf("%s imports %q, which is not on core's permitted list", f.rel, imp),
				})
			}
		}
		names := importNames(f)
		ast.Inspect(f.ast, func(n ast.Node) bool {
			switch v := n.(type) {
			case *ast.SelectorExpr:
				pkg, ok := v.X.(*ast.Ident)
				if !ok {
					return true
				}
				imp, ok := names[pkg.Name]
				if !ok {
					return true
				}
				for _, bad := range clockNames[imp] {
					if v.Sel.Name == bad {
						out = append(out, failure{
							assertion: nameNoIO,
							pos:       f.pos(v),
							detail:    fmt.Sprintf("core uses %s.%s; core reads no clock and writes nothing", imp, bad),
						})
					}
				}
			case *ast.CallExpr:
				if id, ok := v.Fun.(*ast.Ident); ok && clockBuiltins[id.Name] {
					out = append(out, failure{
						assertion: nameNoIO,
						pos:       f.pos(v),
						detail:    fmt.Sprintf("core calls the builtin %s; core writes nothing", id.Name),
					})
				}
			}
			return true
		})
	}
	return out
}

// ---------------------------------------------------------------- assertion 5

var portNames = []string{"Model", "Voice", "PackLoader"}

func portFiles(t *sourceTree) []file {
	var out []file
	for _, f := range t.files {
		if node(f.rel) == "ports" && !f.isTest() {
			out = append(out, f)
		}
	}
	return out
}

func checkThreePorts(t *sourceTree) []failure {
	var out []failure
	declared := map[string]bool{}
	for _, f := range portFiles(t) {
		for _, decl := range f.ast.Decls {
			switch d := decl.(type) {
			case *ast.GenDecl:
				if d.Tok == token.IMPORT {
					continue
				}
				if d.Tok != token.TYPE {
					out = append(out, failure{
						assertion: nameThreePorts,
						pos:       f.pos(d),
						detail:    fmt.Sprintf("ports declares a %s; it holds the three interfaces and nothing else", d.Tok),
					})
					continue
				}
				for _, spec := range d.Specs {
					ts := spec.(*ast.TypeSpec)
					if _, ok := ts.Type.(*ast.InterfaceType); !ok || ts.Assign.IsValid() {
						out = append(out, failure{
							assertion: nameThreePorts,
							pos:       f.pos(ts),
							detail:    fmt.Sprintf("ports declares the type %s, which is not an interface; it holds the three interfaces and nothing else", ts.Name.Name),
						})
						continue
					}
					declared[ts.Name.Name] = true
				}
			case *ast.FuncDecl:
				out = append(out, failure{
					assertion: nameThreePorts,
					pos:       f.pos(d),
					detail:    fmt.Sprintf("ports declares the function %s; it holds the three interfaces and nothing else", d.Name.Name),
				})
			}
		}
	}
	for name := range declared {
		if !contains(portNames, name) {
			out = append(out, failure{
				assertion: nameThreePorts,
				pos:       "ports",
				detail:    fmt.Sprintf("ports declares a fourth interface, %s; there are exactly three seams, and recognition, retrieval and every other capability is a capability value, never an interface", name),
			})
		}
	}
	for _, want := range portNames {
		if !declared[want] {
			out = append(out, failure{
				assertion: nameThreePorts,
				pos:       "ports",
				detail:    fmt.Sprintf("ports does not declare the interface %s", want),
			})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].detail < out[j].detail })
	return out
}

// ---------------------------------------------------------------- assertion 6

var predeclaredTypes = map[string]bool{
	"bool": true, "byte": true, "complex64": true, "complex128": true, "error": true,
	"float32": true, "float64": true, "int": true, "int8": true, "int16": true, "int32": true,
	"int64": true, "rune": true, "string": true, "uint": true, "uint8": true, "uint16": true,
	"uint32": true, "uint64": true, "uintptr": true,
}

// coreDecl is one type declaration in core, with the import names of the file it is in.
type coreDecl struct {
	spec    *ast.TypeSpec
	imports map[string]string
}

// coreTypes reads the type declarations of core's non-test files.
func coreTypes(t *sourceTree) map[string]coreDecl {
	out := map[string]coreDecl{}
	for _, f := range t.files {
		if node(f.rel) != "core" || f.isTest() || path.Dir(f.rel) != "core" {
			continue
		}
		names := importNames(f)
		for _, decl := range f.ast.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.TYPE {
				continue
			}
			for _, spec := range gen.Specs {
				ts := spec.(*ast.TypeSpec)
				out[ts.Name.Name] = coreDecl{spec: ts, imports: names}
			}
		}
	}
	return out
}

// coreTypePermitted reports whether the core type named may appear in a port's signature.
// A struct is a core type, whatever it holds. Any other definition, an alias or a defined
// type, is followed to what it is built from, so that a core name over any cannot carry
// any into a port.
func coreTypePermitted(declared map[string]coreDecl, name string, seen map[string]bool) (string, bool) {
	if seen[name] {
		return "", true
	}
	seen[name] = true
	d := declared[name]
	bad := func(what string) (string, bool) { return "core." + name + " (" + what + ")", false }
	var walk func(e ast.Expr) (string, bool)
	walk = func(e ast.Expr) (string, bool) {
		switch v := e.(type) {
		case *ast.StructType, *ast.InterfaceType:
			// An exported interface in core is assertion 8's.
			return "", true
		case *ast.Ident:
			if predeclaredTypes[v.Name] {
				return "", true
			}
			if declared[v.Name].spec != nil {
				return coreTypePermitted(declared, v.Name, seen)
			}
			return bad(v.Name)
		case *ast.SelectorExpr:
			if pkg, ok := v.X.(*ast.Ident); ok && d.imports[pkg.Name] == "context" && v.Sel.Name == "Context" {
				return "", true
			}
			return bad(types.ExprString(v))
		case *ast.StarExpr:
			return walk(v.X)
		case *ast.ArrayType:
			return walk(v.Elt)
		case *ast.MapType:
			if b, ok := walk(v.Key); !ok {
				return b, false
			}
			return walk(v.Value)
		case *ast.ChanType:
			return walk(v.Value)
		case *ast.FuncType:
			for _, fl := range []*ast.FieldList{v.Params, v.Results} {
				if fl == nil {
					continue
				}
				for _, field := range fl.List {
					if b, ok := walk(field.Type); !ok {
						return b, false
					}
				}
			}
			return "", true
		}
		return bad(fmt.Sprintf("%T", e))
	}
	return walk(d.spec.Type)
}

func checkPortSignatures(t *sourceTree) []failure {
	var out []failure
	declared := coreTypes(t)
	corePath := t.module + "/core"
	voiceCaps := false
	for _, f := range portFiles(t) {
		names := importNames(f)
		for _, imp := range f.imports() {
			if imp != "context" && imp != corePath {
				out = append(out, failure{
					assertion: nameCoreTypes,
					pos:       f.pos(f.ast),
					detail:    fmt.Sprintf("ports imports %q; it imports only context and core", imp),
				})
			}
		}
		var permitted func(e ast.Expr) (string, bool)
		permitted = func(e ast.Expr) (string, bool) {
			switch v := e.(type) {
			case *ast.Ident:
				if predeclaredTypes[v.Name] {
					return "", true
				}
				return v.Name, false
			case *ast.SelectorExpr:
				pkg, ok := v.X.(*ast.Ident)
				if !ok {
					return "?", false
				}
				imp := names[pkg.Name]
				if imp == "context" && v.Sel.Name == "Context" {
					return "", true
				}
				if imp == corePath && declared[v.Sel.Name].spec != nil {
					return coreTypePermitted(declared, v.Sel.Name, map[string]bool{})
				}
				return pkg.Name + "." + v.Sel.Name, false
			case *ast.StarExpr:
				return permitted(v.X)
			case *ast.ArrayType:
				return permitted(v.Elt)
			case *ast.MapType:
				if bad, ok := permitted(v.Key); !ok {
					return bad, false
				}
				return permitted(v.Value)
			case *ast.ChanType:
				return permitted(v.Value)
			case *ast.Ellipsis:
				return permitted(v.Elt)
			case *ast.FuncType:
				for _, fl := range []*ast.FieldList{v.Params, v.Results} {
					if fl == nil {
						continue
					}
					for _, field := range fl.List {
						if bad, ok := permitted(field.Type); !ok {
							return bad, false
						}
					}
				}
				return "", true
			}
			return fmt.Sprintf("%T", e), false
		}
		for _, decl := range f.ast.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.TYPE {
				continue
			}
			for _, spec := range gen.Specs {
				ts := spec.(*ast.TypeSpec)
				iface, ok := ts.Type.(*ast.InterfaceType)
				if !ok {
					continue
				}
				for _, m := range iface.Methods.List {
					fn, ok := m.Type.(*ast.FuncType)
					if !ok {
						out = append(out, failure{
							assertion: nameCoreTypes,
							pos:       f.pos(m),
							detail:    fmt.Sprintf("%s embeds another interface; a port's methods are its own", ts.Name.Name),
						})
						continue
					}
					method := ""
					if len(m.Names) > 0 {
						method = m.Names[0].Name
					}
					if bad, ok := permitted(fn); !ok {
						out = append(out, failure{
							assertion: nameCoreTypes,
							pos:       f.pos(m),
							detail:    fmt.Sprintf("%s.%s's signature uses %s; a port's signature uses only core types, context.Context and predeclared types other than any", ts.Name.Name, method, bad),
						})
					}
					if ts.Name.Name == "Voice" && method == "Capabilities" && fn.Results != nil && len(fn.Results.List) == 1 {
						if sel, ok := fn.Results.List[0].Type.(*ast.SelectorExpr); ok && names[identName(sel.X)] == corePath && sel.Sel.Name == "VoiceCapabilities" {
							voiceCaps = true
						}
					}
				}
			}
		}
	}
	if !voiceCaps {
		out = append(out, failure{
			assertion: nameCoreTypes,
			pos:       "ports",
			detail:    "Voice has no Capabilities method returning core.VoiceCapabilities; the voice seam reports a speak and a listen capability set",
		})
	}
	var fields []string
	setTypes := map[string]string{"Speak": "SpeakCapabilities", "Listen": "ListenCapabilities"}
	if d := declared["VoiceCapabilities"]; d.spec != nil {
		if st, ok := d.spec.Type.(*ast.StructType); ok {
			for _, field := range st.Fields.List {
				for _, n := range field.Names {
					fields = append(fields, n.Name)
					if want, ok := setTypes[n.Name]; ok && identName(field.Type) != want {
						out = append(out, failure{
							assertion: nameCoreTypes,
							pos:       "core",
							detail:    fmt.Sprintf("core.VoiceCapabilities.%s is %s; it is a capability set, core.%s", n.Name, types.ExprString(field.Type), want),
						})
					}
				}
				if len(field.Names) == 0 {
					fields = append(fields, "an embedded "+typeName(field.Type))
				}
			}
		}
	}
	sort.Strings(fields)
	if strings.Join(fields, ",") != "Listen,Speak" {
		out = append(out, failure{
			assertion: nameCoreTypes,
			pos:       "core",
			detail:    fmt.Sprintf("core.VoiceCapabilities has the fields %v; it has exactly Speak and Listen", fields),
		})
	}
	return out
}

func identName(e ast.Expr) string {
	if id, ok := e.(*ast.Ident); ok {
		return id.Name
	}
	return ""
}

// ---------------------------------------------------------------- assertion 7

// vendorWords are the vendor names no port or port type may carry: the first model vendor
// and its model family, the second and its model family, the cloud that also serves the
// second's models, the commercial voice vendor, the stock voice engine, the recogniser and
// the GPU host.
//
// An identifier is split into words at camel-case boundaries, underscores and the edges of
// a run of digits, and a vendor word matches a run of adjacent words joined, whole. The
// joining is what catches the names Go spells in two capitalised parts, such as OpenAI and
// ElevenLabs; the digit edge is what catches a model family with its generation on.
//
// The match is whole on purpose. The last word sits inside the ordinary word "modality",
// which a port type may well use.
var vendorWords = []string{
	"anthropic", "claude", "openai", "gpt", "azure", "elevenlabs", "chatterbox", "parakeet", "modal",
}

// identifierWords splits an identifier at camel-case boundaries, underscores and the edges
// of a run of digits, lower-case.
func identifierWords(id string) []string {
	var words []string
	for _, part := range strings.Split(id, "_") {
		runes := []rune(part)
		start := 0
		for i := 1; i < len(runes); i++ {
			prev, cur := runes[i-1], runes[i]
			next := rune(0)
			if i+1 < len(runes) {
				next = runes[i+1]
			}
			boundary := (unicode.IsLower(prev) || unicode.IsDigit(prev)) && unicode.IsUpper(cur) ||
				unicode.IsUpper(prev) && unicode.IsUpper(cur) && next != 0 && unicode.IsLower(next) ||
				unicode.IsLetter(prev) && unicode.IsDigit(cur) ||
				unicode.IsDigit(prev) && unicode.IsLower(cur)
			if boundary {
				words = append(words, strings.ToLower(string(runes[start:i])))
				start = i
			}
		}
		if start < len(runes) {
			words = append(words, strings.ToLower(string(runes[start:])))
		}
	}
	return words
}

// vendorWordsIn returns each vendor word that a run of the identifier's adjacent words
// spells, whole.
func vendorWordsIn(id string) []string {
	words := identifierWords(id)
	var found []string
	for i := range words {
		joined := ""
		for j := i; j < len(words); j++ {
			joined += words[j]
			if contains(vendorWords, joined) && !contains(found, joined) {
				found = append(found, joined)
			}
		}
	}
	return found
}

// portTypesFile is the file that declares the types the ports use.
const portTypesFile = "core/seams.go"

func checkNoVendorNames(t *sourceTree) []failure {
	var out []failure
	seen := false
	for _, f := range t.files {
		if f.isTest() || !(node(f.rel) == "ports" || f.rel == portTypesFile) {
			continue
		}
		if f.rel == portTypesFile {
			seen = true
		}
		for _, id := range declaredIdentifiers(f.ast) {
			for _, w := range vendorWordsIn(id.Name) {
				out = append(out, failure{
					assertion: nameNoVendorName,
					pos:       f.pos(id),
					detail:    fmt.Sprintf("%s names a vendor (%q); a capability a vendor may lack is a capability value, never a vendor-named field", id.Name, w),
				})
			}
		}
	}
	if !seen {
		out = append(out, failure{
			assertion: nameNoVendorName,
			pos:       "core",
			detail:    portTypesFile + " is missing; an assertion that scans a file which no longer exists passes on nothing",
		})
	}
	return out
}

// declaredIdentifiers returns every identifier a file declares: types, fields, methods,
// parameters, results, constants, variables and functions.
func declaredIdentifiers(f *ast.File) []*ast.Ident {
	var out []*ast.Ident
	ast.Inspect(f, func(n ast.Node) bool {
		switch v := n.(type) {
		case *ast.TypeSpec:
			out = append(out, v.Name)
		case *ast.ValueSpec:
			out = append(out, v.Names...)
		case *ast.FuncDecl:
			out = append(out, v.Name)
		case *ast.Field:
			out = append(out, v.Names...)
		}
		return true
	})
	return out
}

// ---------------------------------------------------------------- assertion 8

func checkNoInterfaceOutsidePorts(t *sourceTree) []failure {
	var out []failure
	for _, f := range t.files {
		n := node(f.rel)
		if f.isTest() || n == "ports" || strings.HasPrefix(n, "cmd/") {
			continue
		}
		for _, decl := range f.ast.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.TYPE {
				continue
			}
			for _, spec := range gen.Specs {
				ts := spec.(*ast.TypeSpec)
				if _, ok := ts.Type.(*ast.InterfaceType); ok && ts.Name.IsExported() {
					out = append(out, failure{
						assertion: nameNoInterface,
						pos:       f.pos(ts),
						detail:    fmt.Sprintf("%s declares the exported interface %s; seams are declared in ports, and everything else is a concrete type", f.rel, ts.Name.Name),
					})
				}
			}
		}
	}
	return out
}

// ---------------------------------------------------------------- assertion 9

// vendorSDKs are the import prefixes the two model vendors publish their Go SDKs under.
var vendorSDKs = []string{"github.com/anthropics/", "github.com/openai/"}

// outboundNames are the standard library's outbound-call names. Beside these, any Dial…
// in dialPackages is one.
var outboundNames = map[string][]string{
	"net/http": {"Client", "DefaultClient", "Transport", "DefaultTransport", "NewRequest", "NewRequestWithContext", "Get", "Post", "PostForm", "Head"},
	"net/smtp": {"SendMail"},
}

// dialPackages are the standard packages whose Dial… functions open a connection.
var dialPackages = []string{"net", "crypto/tls", "net/smtp", "net/rpc", "net/rpc/jsonrpc"}

// vendorHosts are the model vendors', the voice vendor's and the GPU host's API hosts.
var vendorHosts = []string{"api.anthropic.com", "api.openai.com", "openai.azure.com", "api.elevenlabs.io", "modal.run"}

func checkVendorCode(t *sourceTree) []failure {
	var out []failure
	for _, f := range t.files {
		n := graphNode(node(f.rel))
		for _, imp := range f.imports() {
			for _, sdk := range vendorSDKs {
				if strings.HasPrefix(imp, sdk) && n != "adapters" {
					out = append(out, failure{
						assertion: nameVendorCode,
						pos:       f.pos(f.ast),
						detail:    fmt.Sprintf("%s imports the vendor SDK %q; only adapters call a vendor", f.rel, imp),
					})
				}
			}
		}
		if f.isTest() {
			continue
		}
		if n != "adapters" && n != "infra" && n != "identity" && n != "cmd" {
			names := importNames(f)
			ast.Inspect(f.ast, func(nd ast.Node) bool {
				sel, ok := nd.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				pkg, ok := sel.X.(*ast.Ident)
				if !ok {
					return true
				}
				imp := names[pkg.Name]
				hit := false
				for _, name := range outboundNames[imp] {
					if sel.Sel.Name == name {
						hit = true
					}
				}
				if contains(dialPackages, imp) && strings.HasPrefix(sel.Sel.Name, "Dial") {
					hit = true
				}
				if hit {
					out = append(out, failure{
						assertion: nameVendorCode,
						pos:       f.pos(sel),
						detail:    fmt.Sprintf("%s uses %s.%s; outbound calls are made only under adapters, infra, identity and cmd", f.rel, pkg.Name, sel.Sel.Name),
					})
				}
				return true
			})
		}
		if n != "adapters" && n != "config" && node(f.rel) != "cmd/seamcheck" {
			ast.Inspect(f.ast, func(nd ast.Node) bool {
				lit, ok := nd.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					return true
				}
				s, err := strconv.Unquote(lit.Value)
				if err != nil {
					return true
				}
				for _, host := range vendorHosts {
					if strings.Contains(strings.ToLower(s), host) {
						out = append(out, failure{
							assertion: nameVendorCode,
							pos:       f.pos(lit),
							detail:    fmt.Sprintf("%s holds the vendor host %q; only adapters and config name a vendor's host", f.rel, host),
						})
					}
				}
				return true
			})
		}
	}
	return out
}

// ---------------------------------------------------------------- assertion 10

// routes are the patterns transport registers, and nothing else. A story that adds or
// removes a route changes this list and records why.
var routes = []string{
	"POST /v1/turn",
	"POST /v1/pointer/dismiss",
	"POST /v1/consent/vendor",
	"GET /v1/settings/transcript",
	"POST /v1/settings/transcript",
	"GET /healthz",
	"GET /readyz",
	// The operator's console, served only on its own origin (AD-17, AD-19).
	"GET /{$}",
	"GET /assets/{file}",
	"GET /licences/{file}",
	"GET /v1/console/state",
	"POST /v1/console/enrolment/code",
	"POST /v1/console/enrolment/verify",
	"POST /v1/console/passkey/begin",
	"POST /v1/console/passkey/finish",
	"POST /v1/console/sign-in/begin",
	"POST /v1/console/sign-in/finish",
	"POST /v1/console/sign-out",
	"GET /v1/console/overview",
	"GET /v1/console/business",
	"POST /v1/console/business",
	"POST /v1/console/business/image",
	"GET /v1/console/business/image/{file}",
	"GET /v1/console/theme.css",
	"GET /v1/console/markets",
	"POST /v1/console/markets",
	"GET /v1/console/knowledge",
	"POST /v1/console/knowledge",
	"POST /v1/console/knowledge/remove",
	"GET /v1/console/knowledge/{file}",
	"GET /v1/console/persona",
	"POST /v1/console/persona",
	"GET /v1/console/processors",
	"POST /v1/console/processors",
	"GET /v1/console/revisions",
	"GET /v1/console/revisions/export",
	"GET /v1/console/publish",
	"POST /v1/console/publish",
	"POST /v1/console/github/begin",
	"POST /v1/console/github/finish",
	"GET /v1/console/hosts",
	"POST /v1/console/hosts",
	"POST /v1/console/keys/rotate",
	"POST /v1/console/keys/retire",
	// The member app, served only on its own origin (AD-17). Its page, assets and licences
	// have the console's three patterns, on another host.
	"GET /v1/member/state",
	"GET /v1/front-door",
	"POST /v1/front-door/pass",
	"POST /v1/front-door/decline",
	"GET /v1/privacy-notice",
	"POST /v1/sign-in/code",
	"POST /v1/sign-in/verify",
	"POST /v1/sign-out",
	// A member's passkeys: used at the door, and added by a signed-in member.
	"POST /v1/sign-in/passkey/begin",
	"POST /v1/sign-in/passkey/finish",
	"POST /v1/member/passkey/begin",
	"POST /v1/member/passkey/finish",
	// A platform's request waiting for the member's answer, the operator's own provider as a
	// way in, and the five addresses a platform calls (AD-17).
	"GET /continue",
	"GET /v1/continue",
	"POST /v1/continue",
	"POST /v1/continue/cancel",
	"GET /sign-in/return",
	"POST /v1/sign-in/provider/begin",
	"POST /v1/sign-in/provider/finish",
	"GET /.well-known/openid-configuration",
	"GET /oidc/keys",
	"GET /oidc/authorize",
	"POST /oidc/token",
	"GET /oidc/userinfo",
	// The served theme's stylesheet, which the member surfaces link.
	"GET /v1/theme.css",
}

func checkRoutes(t *sourceTree) []failure {
	var out []failure
	// Constants are keyed by directory, so a pattern resolves in its own package and a
	// same-named constant in another package under transport cannot stand in for it.
	constants := map[string]map[string]string{}
	for _, f := range t.files {
		if node(f.rel) != "transport" || f.isTest() {
			continue
		}
		dir := path.Dir(f.rel)
		if constants[dir] == nil {
			constants[dir] = map[string]string{}
		}
		for _, decl := range f.ast.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.CONST {
				continue
			}
			for _, spec := range gen.Specs {
				vs := spec.(*ast.ValueSpec)
				for i, name := range vs.Names {
					if i >= len(vs.Values) {
						continue
					}
					if lit, ok := vs.Values[i].(*ast.BasicLit); ok && lit.Kind == token.STRING {
						if s, err := strconv.Unquote(lit.Value); err == nil {
							constants[dir][name.Name] = s
						}
					}
				}
			}
		}
	}
	registered := map[string]string{}
	for _, f := range t.files {
		if f.isTest() {
			continue
		}
		ast.Inspect(f.ast, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || (sel.Sel.Name != "Handle" && sel.Sel.Name != "HandleFunc") || len(call.Args) != 2 {
				return true
			}
			if node(f.rel) != "transport" {
				out = append(out, failure{
					assertion: nameRoutes,
					pos:       f.pos(call),
					detail:    fmt.Sprintf("%s registers a route outside transport; routes are registered in one place", f.rel),
				})
				return true
			}
			pattern, ok := "", false
			switch v := call.Args[0].(type) {
			case *ast.BasicLit:
				if v.Kind == token.STRING {
					if s, err := strconv.Unquote(v.Value); err == nil {
						pattern, ok = s, true
					}
				}
			case *ast.Ident:
				pattern, ok = constants[path.Dir(f.rel)][v.Name]
			}
			if !ok {
				out = append(out, failure{
					assertion: nameRoutes,
					pos:       f.pos(call),
					detail:    "a route's pattern is neither a string literal nor a string constant declared in transport, so it cannot be held to the list",
				})
				return true
			}
			registered[pattern] = f.pos(call)
			return true
		})
	}
	for pattern, pos := range registered {
		if !contains(routes, pattern) {
			out = append(out, failure{
				assertion: nameRoutes,
				pos:       pos,
				detail:    fmt.Sprintf("transport registers %q, which is not on the route list; a new route is added to the list with its reason", pattern),
			})
		}
	}
	for _, want := range routes {
		if _, ok := registered[want]; !ok {
			out = append(out, failure{
				assertion: nameRoutes,
				pos:       "transport",
				detail:    fmt.Sprintf("the route %q is on the list and transport does not register it", want),
			})
		}
	}
	return out
}

// ---------------------------------------------------------------- assertion 11

func checkNoStoreConstruction(t *sourceTree) []failure {
	var out []failure
	for _, f := range t.files {
		if f.isTest() {
			continue
		}
		// The software passkey is for tests alone, in every tree: what is under cmd is what
		// becomes the binary, and storage is read here for this alone.
		for _, imp := range f.imports() {
			if rel, ok := t.modulePackage(imp); ok && rel == "identity/passkey/passkeytest" {
				out = append(out, failure{
					assertion: nameStores,
					pos:       f.pos(f.ast),
					detail:    fmt.Sprintf("%s imports the software passkey, which is for tests alone", f.rel),
				})
			}
		}
		n := graphNode(node(f.rel))
		if n == "storage" {
			continue
		}
		names := importNames(f)
		out = append(out, storeLiterals(t, f, names)...)
		if n == "cmd" {
			continue
		}
		for _, imp := range f.imports() {
			if rel, ok := t.modulePackage(imp); ok && (rel == "storage/dbtest" || strings.HasPrefix(rel, "storage/dbtest/")) {
				out = append(out, failure{
					assertion: nameStores,
					pos:       f.pos(f.ast),
					detail:    fmt.Sprintf("%s imports the test-database helper; stores are constructed only in cmd", f.rel),
				})
			}
		}
		ast.Inspect(f.ast, func(nd ast.Node) bool {
			call, ok := nd.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			pkg, ok := sel.X.(*ast.Ident)
			if !ok {
				return true
			}
			rel, ok := t.modulePackage(names[pkg.Name])
			if !ok || node(rel+"/x.go") != "storage" {
				return true
			}
			if sel.Sel.IsExported() && (strings.HasPrefix(sel.Sel.Name, "New") || strings.HasPrefix(sel.Sel.Name, "Open")) {
				out = append(out, failure{
					assertion: nameStores,
					pos:       f.pos(call),
					detail:    fmt.Sprintf("%s calls %s.%s; a store is constructed only in cmd", f.rel, pkg.Name, sel.Sel.Name),
				})
			}
			return true
		})
	}
	return out
}

// storeLiterals is assertion 11's second limb: outside storage, nothing builds a value of an
// exported storage type whose name ends in Store except that type's constructor. It refuses
// a composite literal of one, written out or elided inside a slice, array or map literal;
// new() of one; a type of the file's own declared over one, as an alias or a definition,
// since a literal of that type would not name the store; and a dot-import of a storage
// package, which would strip the package from the name. A zero-value var is not caught;
// it holds no database and fails on first use. Other storage types, such as a gate's
// options, stay literals.
func storeLiterals(t *sourceTree, f file, names map[string]string) []failure {
	var out []failure
	fail := func(n ast.Node, format string, args ...any) {
		out = append(out, failure{assertion: nameStores, pos: f.pos(n), detail: fmt.Sprintf(format, args...)})
	}
	// unwrap strips parentheses, type arguments and, when through is set, a pointer.
	unwrap := func(e ast.Expr, through bool) ast.Expr {
		for {
			switch x := e.(type) {
			case *ast.ParenExpr:
				e = x.X
			case *ast.IndexExpr:
				e = x.X
			case *ast.IndexListExpr:
				e = x.X
			case *ast.StarExpr:
				if !through {
					return e
				}
				e = x.X
			default:
				return e
			}
		}
	}
	isStore := func(e ast.Expr, through bool) (string, bool) {
		sel, ok := unwrap(e, through).(*ast.SelectorExpr)
		if !ok {
			return "", false
		}
		pkg, ok := sel.X.(*ast.Ident)
		if !ok {
			return "", false
		}
		rel, ok := t.modulePackage(names[pkg.Name])
		if !ok || node(rel+"/x.go") != "storage" {
			return "", false
		}
		if !sel.Sel.IsExported() || !strings.HasSuffix(sel.Sel.Name, "Store") {
			return "", false
		}
		return pkg.Name + "." + sel.Sel.Name, true
	}
	for _, imp := range f.ast.Imports {
		if imp.Name == nil || imp.Name.Name != "." {
			continue
		}
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		if rel, ok := t.modulePackage(p); ok && node(rel+"/x.go") == "storage" {
			fail(imp, "%s dot-imports the storage package %s; a store's type is named with its package", f.rel, rel)
		}
	}
	ast.Inspect(f.ast, func(nd ast.Node) bool {
		switch x := nd.(type) {
		case *ast.TypeSpec:
			if name, ok := isStore(x.Type, false); ok {
				fail(x, "%s declares the type %s over %s; a store is built only by its package's constructor", f.rel, x.Name.Name, name)
			}
		case *ast.CompositeLit:
			if name, ok := isStore(x.Type, false); ok {
				fail(x, "%s builds %s as a literal; a store is built only by its package's constructor", f.rel, name)
				return true
			}
			// A slice, array or map of stores, or of pointers to them, whose elements
			// are literals with the type left out.
			var elem ast.Expr
			switch c := unwrap(x.Type, false).(type) {
			case *ast.ArrayType:
				elem = c.Elt
			case *ast.MapType:
				elem = c.Value
			}
			if elem == nil {
				return true
			}
			name, ok := isStore(elem, true)
			if !ok {
				return true
			}
			for _, e := range x.Elts {
				if kv, isKV := e.(*ast.KeyValueExpr); isKV {
					e = kv.Value
				}
				if lit, isLit := e.(*ast.CompositeLit); isLit && lit.Type == nil {
					fail(lit, "%s builds %s as an elided literal; a store is built only by its package's constructor", f.rel, name)
				}
			}
		case *ast.CallExpr:
			if id, ok := x.Fun.(*ast.Ident); ok && id.Name == "new" && len(x.Args) == 1 {
				if name, ok := isStore(x.Args[0], false); ok {
					fail(x, "%s builds %s with new; a store is built only by its package's constructor", f.rel, name)
				}
			}
		}
		return true
	})
	return out
}
