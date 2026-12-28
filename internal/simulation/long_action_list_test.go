// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Anything that keeps somebody busy for minutes is on the list of long
// actions: a save with one that isn't would be refused when it's loaded.
func TestEveryLongActionIsListed(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	sets := regexp.MustCompile(`BusyUntil = (Action\w+),`)
	kinds := regexp.MustCompile(`(?m)^\s*(Action\w+)\s+(?:ActionKind\s+)?= (?:ActionKind\()?"([^"]+)"`)
	used, named := map[string]string{}, map[string]ActionKind{}
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		text, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range sets.FindAllStringSubmatch(string(text), -1) {
			used[m[1]] = file
		}
		for _, m := range kinds.FindAllStringSubmatch(string(text), -1) {
			named[m[1]] = ActionKind(m[2])
		}
	}
	if len(used) < 10 {
		t.Fatal("found only", len(used))
	}
	for name, file := range used {
		if kind := named[name]; kind == "" || longActionMinutes[kind] == 0 || longActionVerb[kind] == "" {
			t.Error(file, "keeps somebody busy with", name, "but it isn't a long action", kind)
		}
	}
}
