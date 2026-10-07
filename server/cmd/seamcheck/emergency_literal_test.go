package main

import (
	"fmt"
	"go/scanner"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// No emergency number literal remains in Go source. Numbers come only from the crisis
// resource table; the emergency map left with the old composition root.
//
// Only string literals and comments are read, token by token, so an integer that happens
// to share digits with a number is not a hit.

// literalScanSkips are the only files the scan does not read, each with its reason. The
// list never grows to make a hit go away: a hit is fixed or the pattern is narrowed.
var literalScanSkips = map[string]string{
	"core/filter.go":      "the output filter's contact detector: it blocks a model that says an emergency number, so the numbers are its patterns",
	"core/filter_test.go": "the contact detector's cases: the sentences the filter must block",
}

// emergencyNumberPattern matches the numbers the archived map and its source carried. Each
// is assembled from integers, so that no digit run appears in this file's own strings or
// comments and the file needs no place on the skip list.
func emergencyNumberPattern() *regexp.Regexp {
	short := []string{fmt.Sprintf("%03d", 0)}
	for _, n := range []int{111, 112, 911, 999, 988, 1737} {
		short = append(short, strconv.Itoa(n))
	}
	alternatives := []string{`\b(` + strings.Join(short, "|") + `)\b`}
	for _, groups := range [][]int{{13, 11, 14}, {116, 123}, {1800, 55, 1800}} {
		parts := make([]string, len(groups))
		for i, g := range groups {
			parts[i] = strconv.Itoa(g)
		}
		alternatives = append(alternatives, strings.Join(parts, " "))
	}
	return regexp.MustCompile(strings.Join(alternatives, "|"))
}

func TestNoEmergencyNumberLiteralInGoSource(t *testing.T) {
	root := filepath.Join("..", "..")
	pattern := emergencyNumberPattern()

	for rel := range literalScanSkips {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); err != nil {
			t.Errorf("the skip list names %s, which is not in the tree (%v); a skip that names nothing hides nothing and must go", rel, err)
		}
	}

	scanned := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if _, skip := literalScanSkips[filepath.ToSlash(rel)]; skip {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		scanned++

		fset := token.NewFileSet()
		file := fset.AddFile(path, fset.Base(), len(src))
		var s scanner.Scanner
		s.Init(file, src, nil, scanner.ScanComments)
		for {
			pos, tok, lit := s.Scan()
			if tok == token.EOF {
				break
			}
			if tok != token.STRING && tok != token.CHAR && tok != token.COMMENT {
				continue
			}
			if m := pattern.FindString(lit); m != "" {
				t.Errorf("%s: %q holds an emergency number literal (%s). Numbers come only from the crisis resource table; fix the literal, never widen the skip list",
					fset.Position(pos), m, tok)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk the server tree: %v", err)
	}
	if scanned < 30 {
		t.Fatalf("scanned %d Go files; the server tree holds about 40 Go files, so the walk has lost its root", scanned)
	}
}
