package main

import (
	"fmt"
	"go/ast"
	"go/token"
)

// ---------------------------------------------------------------- assertion 16

// Assertion 16: the output filter never asks a model, a database or the network anything.
//
// A prompt is a request; a filter is a control. The filter is code that runs outside the
// model and does not ask its opinion, and that is the whole point of it.
//
// # The failure this prevents, which will not look wrong in review
//
// The filter's coverage of hedged attribution, internal-state disclosure and outcome
// promises is a floor: it catches the enumerable forms and cannot catch every paraphrase.
// That gap is real and carried deliberately. The tempting fix is to ask a model whether
// the output is really a breach. It would improve recall. It would also destroy the thing:
// the control would depend on a model's judgement, and the one component whose entire
// value is having no failure mode would acquire one.
//
// Every import in core is held to the standard library by assertion 3, and to the standard
// packages that read and write nothing by assertion 4, which is what keeps the network and
// the database out of the filter's package. This is narrower and sharper: the filter file
// itself may not NAME the moving parts of a model call, so the gap cannot be closed by a
// helper somebody adds to core later. And the file must be found: an assertion that scans
// a filename which no longer exists passes on nothing.
const filterFile = "core/filter.go"

// modelCallNames are the calls that would mean the filter had started asking something else.
//
// It carries only names that cannot be innocent. An earlier list also held Do, Get, Post,
// QueryRow, QueryContext and ExecContext, and it FAILED THE BUILD on
// `lexiconOnce.Do(loadLexicon)`: a sync.Once, not an HTTP client. A guard broad enough to
// catch a hypothetical is also broad enough to fire on ordinary code, and a guard that
// cries wolf is a guard somebody eventually deletes. Every one of those names needs an
// import this file cannot have, so dropping them loses nothing.
var modelCallNames = []string{
	"Complete", // the model call's old name
	"Stream",   // the model port's one call
	"Adapter",  // holding one is enough to call it
	"Speak",    // the synthesiser
}

func checkFilterNeverAsksAModel(t *sourceTree) []failure {
	var out []failure
	found := false
	for _, f := range t.files {
		if f.rel != filterFile {
			continue
		}
		found = true
		ast.Inspect(f.ast, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			for _, name := range modelCallNames {
				if sel.Sel.Name == name {
					out = append(out, failure{
						assertion: nameFilter,
						pos:       f.pos(sel),
						detail: fmt.Sprintf(
							"%s calls .%s. The filter takes text and returns a verdict; it "+
								"makes no model call, no network call and no database read. "+
								"A filter that asked a model would collapse the distinction "+
								"between a request and a control", filterFile, name),
					})
				}
			}
			return true
		})
	}
	if !found {
		out = append(out, failure{
			assertion: nameFilter,
			pos:       filterFile,
			detail: "the output filter's file was not found in the tree. An assertion that " +
				"scans a filename which no longer exists passes on nothing; if the file moved, " +
				"move filterFile with it",
		})
	}
	return out
}

// ---------------------------------------------------------------- assertion 17

// Assertion 17: the fixed prompt block cannot be configured off the path.
//
// A test asserts that neither enforcement point, the prompt or the filter, can be disabled
// by configuration. The filter's half returns with the session path. This is the prompt
// half.
//
// # What is checked, and why it is structural rather than textual
//
//  1. `core.Assemble` puts `methodBlock` in the assembly UNCONDITIONALLY: no flag, no
//     parameter, no branch that could omit or substitute it. "In the assembly" means
//     inside a composite literal in Assemble's body, outside any if, switch, loop, select
//     or function literal. A bare `_ = methodBlock` is a reference and is not an
//     assembly, and the first version of this check accepted one.
//  2. `methodBlock` is a NON-EMPTY CONSTANT. A function could vary its output per call; a
//     constant cannot, which is also what makes the block's byte-identity checkable. And
//     `const methodBlock = ""` is a constant that enforces nothing.
//
// It does NOT grep the prompt for rule identifiers. A textual check would pass on a prompt
// that named every rule and instructed none of them, and would fail on a correct prompt
// that phrased a rule differently. The words are for a person to review. The STRUCTURE is
// what CI can hold.
const (
	assemblyFile = "core/prompt.go"
	methodConst  = "methodBlock"
)

func checkPromptHalfCannotBeConfiguredOff(t *sourceTree) []failure {
	var out []failure

	var isConst, usedInAssemble bool
	for _, f := range t.files {
		switch f.rel {
		case assemblyFile:
			// The method block must be a constant, not a function or a variable.
			for _, decl := range f.ast.Decls {
				gen, ok := decl.(*ast.GenDecl)
				if !ok || gen.Tok != token.CONST {
					continue
				}
				for _, spec := range gen.Specs {
					value, ok := spec.(*ast.ValueSpec)
					if !ok {
						continue
					}
					for i, name := range value.Names {
						if name.Name != methodConst || i >= len(value.Values) {
							continue
						}
						// A string literal with something between its quotes.
						if lit, ok := value.Values[i].(*ast.BasicLit); ok &&
							lit.Kind == token.STRING && len(lit.Value) > 2 {
							isConst = true
						}
					}
				}
			}
			// And it must be referenced inside Assemble, unconditionally.
			ast.Inspect(f.ast, func(n ast.Node) bool {
				fn, ok := n.(*ast.FuncDecl)
				if !ok || fn.Name.Name != "Assemble" || fn.Recv != nil {
					return true
				}
				ast.Inspect(fn.Body, func(inner ast.Node) bool {
					// A reference under anything that can be skipped, repeated zero times
					// or deferred to another call is a reference that can be skipped.
					switch inner.(type) {
					case *ast.IfStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt,
						*ast.ForStmt, *ast.RangeStmt, *ast.SelectStmt, *ast.FuncLit:
						return false
					}
					// And it must sit inside a composite literal — the assembly itself —
					// not merely appear somewhere in the body.
					lit, ok := inner.(*ast.CompositeLit)
					if !ok {
						return true
					}
					ast.Inspect(lit, func(n ast.Node) bool {
						if id, ok := n.(*ast.Ident); ok && id.Name == methodConst {
							usedInAssemble = true
						}
						return true
					})
					return false
				})
				return false
			})
		}
	}

	const assertion = namePrompt
	if !isConst {
		out = append(out, failure{
			assertion: assertion,
			pos:       assemblyFile,
			detail: fmt.Sprintf("%s is not a non-empty string constant. The fixed block must be "+
				"byte-identical every time, for every member, forever, and it carries the "+
				"output rules as the request half of dual enforcement. "+
				"A function or a variable could vary it per call and nothing in the type "+
				"system would notice; an empty constant enforces nothing", methodConst),
		})
	}
	if !usedInAssemble {
		out = append(out, failure{
			assertion: assertion,
			pos:       assemblyFile,
			detail: fmt.Sprintf("core.Assemble does not place %s in the assembly "+
				"unconditionally. Every output rule is present in the system prompt or it is "+
				"not enforced there at all, and the prompt half may not be removed on the "+
				"grounds that the filter exists. A reference behind a condition, inside a "+
				"loop or a function literal, "+
				"or outside the block literal is a reference that can be skipped", methodConst),
		})
	}
	return out
}

// ---------------------------------------------------------------- assertion 18

// Assertion 18: the statement-selection path can never read the time-of-day band.
//
// The safety country is learned in ordinary conversation and never from a form, a
// timezone or an IP address. The band ("morning", "evening") is derived from the member's
// own clock. It carries no timezone identifier and no offset, so it is a poor location
// signal, and that is exactly why it is dangerous: it is a plausible-looking one. A path
// that read it to guess a country would produce a wrong emergency number, and a wrong
// emergency number is worse than none.
//
// Structural: no file on the statement path may mention the field at all. And every file
// on the path must be FOUND: the first version of this check scanned one filename and
// would have passed, silently, on a tree where that file had been renamed.
func checkTimeBandCannotReachStatementSelection(t *sourceTree) []failure {
	var out []failure
	const (
		assertion = nameTimeBand
		bandField = "TimeOfDay"
	)
	statementPath := map[string]bool{
		"core/safety.go": false,
	}

	for _, f := range t.files {
		if _, listed := statementPath[f.rel]; !listed {
			continue
		}
		statementPath[f.rel] = true
		ast.Inspect(f.ast, func(n ast.Node) bool {
			if node, ok := n.(*ast.SelectorExpr); ok {
				if node.Sel.Name == bandField {
					out = append(out, failure{
						assertion: assertion,
						pos:       f.pos(node),
						detail: "the statement path reads the time-of-day band (" + node.Sel.Name + "). The " +
							"safety country is learned in conversation and never from a clock; a " +
							"band derived from the member's device is a forbidden source, and a " +
							"wrong emergency number is worse than none",
					})
				}
			}
			return true
		})
	}
	for rel, seen := range statementPath {
		if !seen {
			out = append(out, failure{
				assertion: assertion,
				pos:       rel,
				detail: "this file is on the statement path and was not found in the tree. " +
					"An assertion that scans a filename which no longer exists passes on " +
					"nothing; if the file moved, move this list with it",
			})
		}
	}
	return out
}
