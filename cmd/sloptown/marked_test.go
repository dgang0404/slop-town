package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
	if tags < 5 || turns < 3 || !strings.Contains(marked, "{") {
		t.Fatalf("hardly marked:\n%.2000s", marked)
	}
}
