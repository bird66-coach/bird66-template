package core

import (
	"context"
	"errors"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
	"testing"
)

func TestRespondRequiresAMemberIdentifier(t *testing.T) {
	_, err := Respond(context.Background(), Turn{Text: "hello"})
	if !errors.Is(err, ErrNoMember) {
		t.Fatalf("a turn with no member identifier must be refused (seam 1); got %v", err)
	}
}

func TestRespondRequiresText(t *testing.T) {
	_, err := Respond(context.Background(), Turn{Member: "m1", Text: "   "})
	if !errors.Is(err, ErrEmptyTurn) {
		t.Fatalf("an empty turn must be refused; got %v", err)
	}
}

// TestRespondHonoursCancellation is the core's half of "nothing is left listening". When the member
// leaves, work started for them stops.
func TestRespondHonoursCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Respond(ctx, Turn{Member: "m1", Text: "hello"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("a cancelled context must stop the turn; got %v", err)
	}
}

// Respond admits the turn and says nothing itself. Story 1.1's skeleton returned a canned
// string here; story 1.7's review removed it, because a stub reachable from the turn path
// is a stub that can reach production. The coach's words come only from the assembled
// prompt through seam 6.
func TestRespondReturnsPlainData(t *testing.T) {
	reply, err := Respond(context.Background(), Turn{Member: "m1", Text: "hello"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if reply.Text != "" || reply.Hold {
		t.Fatalf("Respond produced %+v; it admits a turn and never speaks for the coach", reply)
	}
}

// TestCoreImportsOnlyTheStandardLibrary is seam 3 asserted at the package's own level,
// in addition to the CI assertion in cmd/seamcheck.
//
// Seam 3: "The coaching core imports nothing from storage, transport or any
// provider." This is the layer that must survive everything around it being replaced, so
// the test lives with the package it protects as well as in CI.
func TestCoreImportsOnlyTheStandardLibrary(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "core.go", nil, parser.ImportsOnly)
	if err != nil {
		t.Fatalf("parse core.go: %v", err)
	}
	for _, imp := range f.Imports {
		path, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			t.Fatalf("bad import: %v", err)
		}
		if strings.Contains(path, ".") {
			t.Fatalf("core imports %q; only the standard library is permitted (seam 3)", path)
		}
	}
}
