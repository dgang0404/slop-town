// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

// The developer profile shows a character's personality, the player's in
// the middle of every trait and a worker's without an outgoing level yet.
func TestProfileShowsPersonality(t *testing.T) {
	town := filepath.Join(t.TempDir(), "town.sqlite")
	playSave(t, town, "wait\n", "-second-table", "-seed", "42")
	profile := func(actor string) string {
		t.Helper()
		var out, diag bytes.Buffer
		if code := runActorInspection("profile", []string{"-db", town, "-actor", actor}, &out, &diag); code != 0 {
			t.Fatalf("exit %d: %s", code, &diag)
		}
		return out.String()
	}
	if out := profile("bakery/player"); !strings.Contains(out, "Personality: outgoing 5, curious 5, steady 5, warm 5, nerves 5 (out of 10).") {
		t.Fatal(out)
	}
	if out := profile("bakery/baker"); !strings.Contains(out, "Personality: curious ") || strings.Contains(out, "outgoing") {
		t.Fatal(out)
	}
	if out := profile("bakery/guest"); !strings.Contains(out, "Personality: outgoing ") {
		t.Fatal(out)
	}
}
