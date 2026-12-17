// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// -town makes a new game with the town size the player chose; difficulty
// says what it is, and the census developer tool lists who lives there.
func TestPlayInAChosenTown(t *testing.T) {
	save := filepath.Join(t.TempDir(), "village.sqlite")
	out := playSave(t, save, "difficulty\n", "-seed", "42", "-town", "9")
	if !strings.Contains(out, "Your town: a town of your own size, with 9 residents, on ") {
		t.Fatal(out)
	}
	if again := playSave(t, save, "difficulty\n"); !strings.Contains(again, "with 9 residents, on ") {
		t.Fatal(again)
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"census", "-db", save}, &stdout, &stderr); code != 0 {
		t.Fatal(code, stderr.String())
	}
	census := stdout.String()
	if !strings.Contains(census, "a town of your own size, with 9 residents") || !regexp.MustCompile(`town/townsfolk-[0-9]+: `+regexp.QuoteMeta(castNames(t, "-seed", "42", "-town", "9")["baker"])+`, lives in (an apartment|a flat over the [^,]+) at `).MatchString(census) || // A townsperson, hired (staff.go); some flats are over shops (flats.go).
		!strings.Contains(census, "town/townsfolk-5: ") || strings.Count(census, "lives in an apartment at ")+strings.Count(census, "lives in a flat over the ") != 9 {
		t.Fatal(census)
	}
	stdout.Reset()
	stderr.Reset()
	if code := runTown([]string{"-play", "-db", filepath.Join(t.TempDir(), "big.sqlite"), "-town", "421"}, strings.NewReader(""), &stdout, &stderr); code == 0 || !strings.Contains(stderr.String(), "7 to 420 residents") {
		t.Fatal(code, stderr.String())
	}
}

// The measure developer tool times towns of the sizes asked for, beyond the
// players' limit, and puts the limit back afterwards.
func TestMeasureTowns(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"measure", "-sizes", "7,430", "-minutes", "2", "-saved-minutes", "1"}, &stdout, &stderr); code != 0 {
		t.Fatal(code, stderr.String())
	}
	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	if len(lines) != 4 || !strings.HasPrefix(lines[1], "residents") || !strings.HasPrefix(strings.TrimSpace(lines[2]), "7 ") || !strings.HasPrefix(strings.TrimSpace(lines[3]), "430 ") {
		t.Fatal(stdout.String())
	}
	if _, err := measureSetup(430).NewCoordinator(simulation.Scope{WorldID: "town", TimelineID: "main"}, 42); err == nil {
		t.Fatal("measuring raised the players' limit")
	}
	if code := run([]string{"measure", "-sizes", "3"}, &stdout, &stderr); code == 0 {
		t.Fatal("a town of 3 was measured")
	}
}

// The balance tool reports a town's balance each day.
func TestBalanceTool(t *testing.T) {
	var out, errs strings.Builder
	if code := runBalance([]string{"-town", "40", "-days", "1"}, &out, &errs); code != 0 || strings.Count(out.String(), "\n") != 4 || errs.Len() != 0 {
		t.Fatal(code, out.String(), errs.String())
	}
}
