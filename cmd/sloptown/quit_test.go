// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

// Leaving says the game is saved when it is, and doesn't when it isn't.
func TestLeavingSaysItsSaved(t *testing.T) {
	t.Parallel()
	for _, line := range []string{"quit", "Quit game", "save and quit", "act\nquit"} {
		var out, errs bytes.Buffer
		args := []string{"-play", "-db", filepath.Join(t.TempDir(), "town.sqlite")}
		if code := runTown(args, strings.NewReader("wait\n"+line+"\nlook\n"), &out, &errs); code != 0 {
			t.Fatal(code, errs.String())
		}
		if !strings.HasSuffix(strings.TrimSpace(out.String()), savedFarewell) {
			t.Errorf("%q: %s", line, out.String()[max(0, out.Len()-300):])
		}
	}
	var out, errs bytes.Buffer
	if code := runTown([]string{"-play"}, strings.NewReader("begin\nquit\n"), &out, &errs); code != 0 || !strings.HasSuffix(strings.TrimSpace(out.String()), unsavedFarewell) {
		t.Fatal(code, errs.String(), out.String()[max(0, out.Len()-300):])
	}
	if quits("quit", true) || !quits("quit game", true) {
		t.Fatal("quit in the job arcade")
	}
}
