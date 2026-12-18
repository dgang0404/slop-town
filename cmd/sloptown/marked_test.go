package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// A marked copy changes nothing the player sees, and taking its marks out
// gives back exactly what they saw. Not parallel: the simulation's trace is
// shared by the whole program while it's on.
func TestMarkedCopy(t *testing.T) {
	input := "look\nwait\nwalk to the porter\nwait 30\njournal\n"
	args := []string{"-play", "-echo", "-pretty", "-town", "village", "-difficulty", "easy", "-seed", "42"}
	var plain, diag bytes.Buffer
	if code := runTown(args, strings.NewReader(input), &plain, &diag); code != 0 {
		t.Fatalf("exit %d: %s", code, &diag)
	}
	path := filepath.Join(t.TempDir(), "marked.txt")
	var out bytes.Buffer
	if code := runTown(append([]string{"-marked", path}, args...), strings.NewReader(input), &out, &diag); code != 0 {
		t.Fatalf("exit %d: %s", code, &diag)
	}
	if out.String() != plain.String() {
		t.Fatal("marking changed what the player sees")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	marked := string(data)
	if got := unmark(marked); got != plain.String() {
		t.Fatalf("the marks don't come out cleanly:\n%.2000s", got)
	}
	tags := strings.Count(marked, "⟨") - strings.Count(marked, "⟨go⟩")
	turns := strings.Count(marked, "⟦turn ")
	t.Logf("%d catalog tags, %d go lines, %d turns", tags, strings.Count(marked, "⟨go⟩"), turns)
	if tags < 5 || turns < 3 || !strings.Contains(marked, " ← ") {
		t.Fatalf("hardly marked:\n%.2000s", marked)
	}
}

// A filled slot names its slot, and a line a pack told names the pack.
func TestMarkTextNamesSlotsAndPacks(t *testing.T) {
	text := "The pavements of Honeysuckle Row are still rain-dark.\nWell met again, old friend!\n"
	used := []simulation.TraceLine{
		{ID: "sky-wet", Text: "The pavements of {street} are still {~wet}."},
		{ID: "reply-greet-known", Text: "Well met again, old friend!", Pack: "hedge-magic"},
	}
	got := markText(text, used)
	want := "⟨sky-wet⟩The pavements of {Honeysuckle Row ← street} are still {rain-dark ← ~wet}.\n⟨reply-greet-known · hedge-magic⟩Well met again, old friend!\n"
	if got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
	if unmark(got) != text {
		t.Fatal("the marks don't come out:", unmark(got))
	}
}

func TestMarkRoleAndForm(t *testing.T) {
	text := "They were walking along Elm Row."
	got := markText(text, []simulation.TraceLine{{ID: "walk", Text: "They were {verb-ing:walk} along {street}."}})
	if !strings.Contains(got, "{walking ← verb-ing:walk}") || !strings.Contains(got, "{Elm Row ← street}") || unmark(got) != text {
		t.Fatal(got)
	}
}

func TestMarkRoleWithoutLiteralWords(t *testing.T) {
	text := "They say “Oh! That's terrible.”"
	got := markText(text, []simulation.TraceLine{{ID: "voice", Text: "{exclamation}! {phrase:answer}", Values: "Oh\x00That's terrible."}})
	if !strings.Contains(got, "{Oh ← exclamation}! {That's terrible. ← phrase:answer}") || unmark(got) != text {
		t.Fatal(got)
	}
}
