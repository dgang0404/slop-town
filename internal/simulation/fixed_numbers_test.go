// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestEveryConstantHasAReason checks the list of fixed numbers in
// docs/plans/fixed-numbers.md against the code: each constant that isn't a
// word stands there once, and nothing stands there that the code has lost.
func TestEveryConstantHasAReason(t *testing.T) {
	t.Parallel()
	page, err := os.ReadFile("../../docs/plans/fixed-numbers.md")
	if err != nil {
		t.Fatal(err)
	}
	listed := map[string]int{}
	for _, section := range strings.Split(string(page), "\n## ")[1:] {
		if strings.HasPrefix(section, "Structural") || strings.HasPrefix(section, "Seeded ranges") {
			for _, name := range regexp.MustCompile("`([A-Za-z]+)`").FindAllStringSubmatch(section, -1) {
				listed[name[1]]++
			}
		}
	}
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		tree, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range tree.Decls {
			group, ok := d.(*ast.GenDecl)
			if !ok || group.Tok != token.CONST {
				continue
			}
			var values []ast.Expr // A constant without one repeats the last.
			for _, s := range group.Specs {
				spec := s.(*ast.ValueSpec)
				if len(spec.Values) > 0 {
					values = spec.Values
				}
				for i, name := range spec.Names {
					if name.Name == "_" || i < len(values) && isWord(values[i]) {
						continue
					}
					found++
					if listed[name.Name] != 1 {
						t.Errorf("%s: the constant %s stands %d times in docs/plans/fixed-numbers.md; make it a seededNumber, or list it with its reason", file, name.Name, listed[name.Name])
					}
					delete(listed, name.Name)
				}
			}
		}
	}
	for name := range listed {
		t.Errorf("docs/plans/fixed-numbers.md lists %s, which the code no longer has", name)
	}
	if found < 100 {
		t.Fatal("only", found, "constants found")
	}
}

// isWord reports whether a constant is text: an action's name, a line's ID.
func isWord(value ast.Expr) bool {
	lit, ok := value.(*ast.BasicLit)
	return ok && lit.Kind == token.STRING
}

// Two towns draw different numbers, one town always draws the same, and every
// draw falls in its range.
func TestSeededNumbersVary(t *testing.T) {
	t.Parallel()
	n := seededNumber{"a test", 10, 30}
	towns, people := map[int]bool{}, map[int]bool{}
	for seed := range int64(40) {
		b := &Town{Seed: seed}
		got, theirs := b.number(n), b.numberOf("town/resident-3", n)
		if got < 10 || got > 30 || theirs < 10 || theirs > 30 || got != b.number(n) || int64(theirs) != b.minutesOf("town/resident-3", n) {
			t.Fatal(seed, got, theirs)
		}
		towns[got], people[theirs] = true, true
	}
	if len(towns) < 8 || len(people) < 8 {
		t.Fatal("hardly varies", len(towns), len(people))
	}
}
