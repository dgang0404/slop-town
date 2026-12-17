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
	if !strings.Contains(census, "a town of your own size, with 9 residents") || !regexp.MustCompile(`town/townsfolk-[0-9]+: `+regexp.QuoteMeta(castNames(t, "-seed", "42", "-town", "9")["baker"])+`, lives in an apartment at `).MatchString(census) || // A townsperson, hired (staff.go).
		!strings.Contains(census, "town/townsfolk-5: ") || strings.Count(census, "lives in an apartment at ") != 9 {
		t.Fatal(census)
	}
	stdout.Reset()
	stderr.Reset()
	if code := runTown([]string{"-play", "-db", filepath.Join(t.TempDir(), "big.sqlite"), "-town", "421"}, strings.NewReader(""), &stdout, &stderr); code == 0 || !strings.Contains(stderr.String(), "7 to 420 residents") {
		t.Fatal(code, stderr.String())
	}
}

// Out and about, a townsperson is written by name: “You notice Lina
// Rossi”, never “the Lina Rossi”.
func TestTownsfolkAreWrittenByName(t *testing.T) {
	var stdout, stderr bytes.Buffer
	walk := toTable(t, "-town", "village", "-seed", "42") // Where people come and sit, from the workplace's doorstep.
	if code := runTown([]string{"-play", "-town", "village", "-seed", "42"}, strings.NewReader(walk+strings.Repeat("wait\n", 160)), &stdout, &stderr); code != 0 {
		t.Fatal(code, stderr.String())
	}
	out := stdout.String()
	noticed := regexp.MustCompile(`You notice ([A-Z][a-z]+ [A-Z][a-z]+) `).FindAllStringSubmatch(out, -1)
	if len(noticed) == 0 || !regexp.MustCompile(`[A-Z][a-z]+ [A-Z][a-z]+ sits down\.`).MatchString(out) {
		t.Fatal(out)
	}
	for _, m := range noticed {
		if first, _, _ := strings.Cut(m[1], " "); strings.Contains(out, "the "+first) || strings.Contains(out, "The "+first) {
			t.Fatal(m[1], "written with a “the”:", out)
		}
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

// -businesses sets how many businesses a town has; difficulty lists them,
// census gives each worker's career, and the player goes into one by name.
func TestPlayInATownWithBusinesses(t *testing.T) {
	// The seed picks a smaller town's places from its setting (full-town
	// clean-up, step 4), so the test reads them from the town's own list.
	listed := regexp.MustCompile(`Besides the [^,]+, the town has an? ([^,]+), an? ([^,]+) and a police station\.`)
	first := listed.FindStringSubmatch(playSave(t, filepath.Join(t.TempDir(), "look.sqlite"), "difficulty\n", "-seed", "42", "-town", "town", "-businesses", "2"))
	if first == nil {
		t.Fatal("the town's places aren't listed")
	}
	place := first[1]
	save := filepath.Join(t.TempDir(), "shops.sqlite")
	input := "difficulty\n" + strings.Repeat("wait\n", 140) + strings.Repeat("go into the "+place+"\n", 12) + "look\n"
	out := playSave(t, save, input, "-seed", "42", "-town", "town", "-businesses", "2")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"census", "-db", save}, &stdout, &stderr); code != 0 || !strings.Contains(stdout.String(), " at the "+place) ||
		!strings.Contains(stdout.String(), " at the "+first[2]) || !strings.Contains(stdout.String(), "; married to ") {
		t.Fatal(code, place, first[2], stdout.String(), stderr.String())
	}
	keeper := regexp.MustCompile(`: ([^,]+), [^\n]*works as an? [^\n]* at the ` + regexp.QuoteMeta(place) + `\b`).FindStringSubmatch(stdout.String())
	if !strings.Contains(out, "You go into the "+place+".") || keeper == nil || !strings.Contains(out, "You see "+keeper[1]+" here.") {
		t.Fatal(place, out)
	}
	if code := runTown([]string{"-play", "-db", filepath.Join(t.TempDir(), "many.sqlite"), "-town", "9", "-businesses", "9"}, strings.NewReader(""), &stdout, &stderr); code == 0 ||
		!strings.Contains(stderr.String(), "at most 4 businesses") {
		t.Fatal(code, stderr.String())
	}
}

// The journal quotes no Shakespeare: the plays give the story its shape, not
// its lines (owner, 14 December 2026). The chronicle developer tool tells the
// town's day.
func TestTheNarrator(t *testing.T) {
	save := filepath.Join(t.TempDir(), "told.sqlite")
	out := playSave(t, save, strings.Repeat("wait\n", 120)+"journal\n", "-seed", "42", "-town", "village")
	if strings.Contains(out, "— As You Like It") || strings.Contains(out, ", Act ") {
		t.Fatal(out)
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"chronicle", "-db", save, "-sources"}, &stdout, &stderr); code != 0 {
		t.Fatal(code, stderr.String())
	}
	chronicle := stdout.String()
	if !strings.HasPrefix(chronicle, "Before the story\n") || !strings.Contains(chronicle, "\n\nDay 1 of spring, year 1\n") || strings.Contains(chronicle, "“The fool doth think") || !regexp.MustCompile(`\n7:01  [A-Z][a-z]+ [A-Z][a-z]+ sets off from [0-9]+ Honeysuckle Row\. \[event [0-9]+\]`).MatchString(chronicle) ||
		strings.Count(chronicle, " sets off from ") < 2 {
		t.Fatal(chronicle)
	}
	if plain := playSave(t, filepath.Join(t.TempDir(), "plain.sqlite"), "wait\njournal\n", "-seed", "42"); strings.Contains(plain, "— As You Like It") || strings.Contains(plain, "Act ") {
		t.Fatal(plain)
	}
}

// The balance tool reports a town's balance each day.
func TestBalanceTool(t *testing.T) {
	var out, errs strings.Builder
	if code := runBalance([]string{"-town", "40", "-days", "1"}, &out, &errs); code != 0 || strings.Count(out.String(), "\n") != 4 || errs.Len() != 0 {
		t.Fatal(code, out.String(), errs.String())
	}
}
