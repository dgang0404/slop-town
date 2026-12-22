// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage"
)

func TestParseLongWaits(t *testing.T) {
	for _, tc := range []struct {
		line string
		want simulation.ActionArgs
	}{
		{"wait", simulation.ActionArgs{}},
		{"wait 30", simulation.ActionArgs{Minutes: 30}},
		{"wait 30 minutes", simulation.ActionArgs{Minutes: 30}},
		{"wait for 1 minute", simulation.ActionArgs{Minutes: 1}},
		{"wait an hour", simulation.ActionArgs{Minutes: 60}},
		{"wait for 2 hours", simulation.ActionArgs{Minutes: 120}},
		{"wait 5 turns", simulation.ActionArgs{Minutes: 5}},
		{"wait until noon", simulation.ActionArgs{Until: "around noon"}},
		{"wait till the evening", simulation.ActionArgs{Until: "evening"}},
		{"wait until night", simulation.ActionArgs{Until: "night"}},
		{"wait until late evening", simulation.ActionArgs{Until: "late evening"}},
	} {
		action, args, err := parseTownAction(strings.Fields(tc.line))
		if err != nil || action != simulation.ActionWait || args != tc.want {
			t.Fatal(tc.line, action, args, err)
		}
	}
	for _, line := range []string{"wait a", "wait 0", "wait -3", "wait 3 days", "wait until teatime", "wait for", "wait 2 hours please"} {
		if _, _, err := parseTownAction(strings.Fields(line)); err == nil {
			t.Fatal(line)
		}
	}
}

// Resting takes a quarter hour as one command. The journal keeps one line for
// sitting down, and retrying the batch spends no more time.
func TestRestingAcrossRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "workplace.sqlite")
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	play := func(input string, args ...string) string {
		t.Helper()
		var out, diag bytes.Buffer
		if code := runTown(append([]string{"-play", "-db", path}, args...), strings.NewReader(input), &out, &diag); code != 0 {
			t.Fatalf("exit %d: %s", code, &diag)
		}
		return out.String()
	}
	play("rest\n", "-batch", "sit")
	cp, err := storage.SaveCheckpoint(path, scope)
	if err != nil || cp.Tick != 15 {
		t.Fatal(cp, err)
	}
	play("rest\n", "-batch", "sit")
	if again, err := storage.SaveCheckpoint(path, scope); err != nil || again.Tick != cp.Tick {
		t.Fatal("the retry spent more time", again, err)
	}
	book := play("journal\n")
	if strings.Count(book, "I sat down ") != 1 || strings.Contains(book, "You sit down ") || strings.Contains(book, "keep resting") || strings.Contains(book, "finish resting") {
		t.Fatal(book)
	}
}

// On the minute clock the mint needs hours, not minutes, to put out leaves,
// and a reopened save keeps the growth that is due.
func TestMintGrowsOverHoursAcrossRestart(t *testing.T) {
	scenario(t)
	path := filepath.Join(t.TempDir(), "workplace.sqlite")
	play := func(input string, args ...string) string {
		t.Helper()
		var out, diag bytes.Buffer
		if code := runTown(append([]string{"-play", "-db", path}, args...), strings.NewReader(input), &out, &diag); code != 0 {
			t.Fatalf("exit %d: %s", code, &diag)
		}
		return out.String()
	}
	early := play("walk to the mint planter\nwater mint\nwater mint\nwait 30\nwait 30\nharvest mint\n")
	if !strings.Contains(early, "There are no new leaves to harvest yet.") {
		t.Fatal(early)
	}
	later := play(strings.Repeat("wait 6 hours\n", 25) + "harvest mint\n")
	if !strings.Contains(later, "The mint planter is now putting out new leaves.") || !strings.Contains(later, "You harvest a mint sprig from the mint planter.") {
		t.Fatal(later)
	}
}

func TestTheTownClosesOvernightAcrossRestart(t *testing.T) {
	scenario(t)
	path := filepath.Join(t.TempDir(), "hours.sqlite")
	play := func(input string, args ...string) string {
		t.Helper()
		var out, diag bytes.Buffer
		if code := runTown(append([]string{"-play", "-db", path}, args...), strings.NewReader(input), &out, &diag); code != 0 {
			t.Fatalf("exit %d: %s", code, &diag)
		}
		return out.String()
	}
	// After the shift the workers have their evening and go home
	// (cast_homes.go): late at night the workplace is empty of them.
	names := castNames(t, "-seed", "42")
	evening := play("go into the workplace\n"+strings.Repeat("wait until late evening\n", 40)+"look\n", "-seed", "42")
	scene := lookAfter(evening)
	if !strings.Contains(evening, "It is already late evening.") {
		t.Fatal(evening)
	}
	for role, name := range names {
		if role != "clerk" && role != "guest" && strings.Contains(scene, name) {
			t.Fatal(role, name, "still at work:", scene)
		}
	}
	morning := play(strings.Repeat("wait until morning\n", 10) + "time\nlook\n")
	if !regexp.MustCompile(`Day 2 of spring, year 1, [0-9]+:[0-9]{2} \(morning\)\.`).MatchString(morning) || strings.Contains(lookAfter(morning), "sitting") {
		t.Fatal(morning)
	}
}

// lookAfter returns the last scene the terminal printed.
func lookAfter(out string) string {
	i := max(strings.LastIndex(out, "You are in the workplace."), strings.LastIndex(out, "You are on the street."))
	if i < 0 {
		return ""
	}
	return out[i:]
}

func TestReliefLastsAboutAnHourAcrossRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "relief.sqlite")
	play := func(input string, args ...string) string {
		t.Helper()
		var out, diag bytes.Buffer
		if code := runTown(append([]string{"-play", "-db", path}, args...), strings.NewReader(input), &out, &diag); code != 0 {
			t.Fatalf("exit %d: %s", code, &diag)
		}
		return out.String()
	}
	walk := strings.Repeat(paceLine(t, "-seed", "42"), 10) // Up and down the street from the workplace's doorstep.
	tired := play(walk+"rest\n", "-seed", "42")
	if !saysLine(t, tired, "scene-tired-legs") || !saysLine(t, tired, "scene-feeling-relieved") {
		t.Fatal(tired)
	}
	// Half an hour later a little relief lingers. An hour after it started, it has gone.
	later := play("wait 15\nlook\n")
	if !saysLine(t, lookAfter(later), "scene-lingering-relief") {
		t.Fatal(later)
	}
	// A long wait can stop early at a check-in, so wait more than once.
	gone := play(strings.Repeat("wait 30\n", 4) + "look\n")
	if strings.Contains(lookAfter(gone), "relie") {
		t.Fatal(gone)
	}
}

// Hour-long waits in a village move the clock on and stop for what matters.
// Strangers walking past don't stop them (passing_by.go).
func TestHourWaitsInAVillage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "village.sqlite")
	var out, diag bytes.Buffer
	input := strings.Repeat("wait an hour\n", 6) + "time\njournal\n"
	if code := runTown([]string{"-play", "-db", path}, strings.NewReader(input), &out, &diag); code != 0 {
		t.Fatalf("exit %d: %s", code, &diag)
	}
	got := out.String()
	if n := strings.Count(got, "Keep waiting") + strings.Count(got, "keep waiting"); n > 6 {
		t.Fatal("stopped", n, "times", got)
	}
	cp, err := storage.SaveCheckpoint(path, simulation.Scope{WorldID: "town", TimelineID: "main"})
	if err != nil || cp.Tick < 3*60 {
		t.Fatal(cp, err)
	}
	t.Log("tick", cp.Tick)
}

// saysLine reports whether text holds the catalog line id, with whichever
// words its slots drew.
func saysLine(t *testing.T, text, id string) bool {
	t.Helper()
	body, err := lexicon.Pattern(id)
	if err != nil {
		t.Fatal(id, err)
	}
	var re strings.Builder
	for rest := body; ; {
		i := strings.Index(rest, "{~")
		if i < 0 {
			re.WriteString(regexp.QuoteMeta(rest))
			break
		}
		j := strings.IndexByte(rest[i:], '}')
		words, err := lexicon.Pattern("words-" + rest[i+2:i+j])
		if err != nil {
			t.Fatal(id, err)
		}
		re.WriteString(regexp.QuoteMeta(rest[:i]) + "(?:")
		for k, w := range strings.Split(words, "|") {
			if k > 0 {
				re.WriteString("|")
			}
			re.WriteString(regexp.QuoteMeta(w))
		}
		re.WriteString(")")
		rest = rest[i+j+1:]
	}
	return regexp.MustCompile(re.String()).MatchString(text)
}
