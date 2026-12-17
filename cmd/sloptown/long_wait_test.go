// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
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

// A long wait is one command. The save keeps every minute, and retrying the
// batch replays it without spending more time.
func TestLongWaitAcrossRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bakery.sqlite")
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	play := func(input string, args ...string) string {
		t.Helper()
		var out, diag bytes.Buffer
		if code := runTown(append([]string{"-play", "-db", path}, args...), strings.NewReader(input), &out, &diag); code != 0 {
			t.Fatalf("exit %d: %s", code, &diag)
		}
		return out.String()
	}
	const input = "wait 45\nwait until morning\ntime\n"
	first := play(input, "-batch", "day")
	if !strings.Contains(first, "It is morning now.") || !strings.Contains(first, " (morning).\n") {
		t.Fatal(first)
	}
	cp, err := storage.SaveCheckpoint(path, scope)
	if err != nil || cp.Tick != 60 {
		t.Fatal(cp, err)
	}
	if retry := play(input, "-batch", "day"); strings.Count(retry, "This action was already completed.") != 2 || !strings.Contains(retry, " (morning).\n") {
		t.Fatal(retry)
	}
	if cp, err := storage.SaveCheckpoint(path, scope); err != nil || cp.Tick != 60 {
		t.Fatal("the retry spent more time", cp, err)
	}
	if again := play("time\nwait until morning\n"); !strings.Contains(again, " (morning).\n") || !strings.Contains(again, "It is already morning.") {
		t.Fatal(again)
	}
}

// With the workers' routine on town time, hour-long waits in a village move
// the clock on, stopping for the check-ins on the way. Strangers walking past
// don't stop them (passing_by.go), so five waits run to about noon.
func TestHourWaitsInAVillage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bakery.sqlite")
	var out, diag bytes.Buffer
	input := "go into the bakery\n" + strings.Repeat("wait an hour\n", 5) + "time\njournal\n" // In with the workers (workplace_floor.go).
	if code := runTown([]string{"-play", "-db", path}, strings.NewReader(input), &out, &diag); code != 0 {
		t.Fatalf("exit %d: %s", code, &diag)
	}
	got := out.String()
	names := castNames(t)
	checkIns := strings.Count(got, withCastNames("I heard the baker check in on the porter.", names)) + // Either may ask (check_in.go).
		strings.Count(got, withCastNames("I heard the porter check in on the baker.", names))
	if checkIns < 2 {
		t.Fatal(got)
	}
	cp, err := storage.SaveCheckpoint(path, simulation.Scope{WorldID: "town", TimelineID: "main"})
	if err != nil || cp.Tick < 60 {
		t.Fatal(cp, err)
	}
	t.Log("tick", cp.Tick, "check-ins", checkIns)
}

// Resting takes a quarter hour as one command. The journal keeps one line for
// sitting down, and retrying the batch spends no more time.
func TestRestingAcrossRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bakery.sqlite")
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
	if strings.Count(book, "I sat down to rest.") != 1 || strings.Contains(book, "keep resting") || strings.Contains(book, "finish resting") {
		t.Fatal(book)
	}
}

// On the minute clock the mint needs hours, not minutes, to put out leaves,
// and a reopened save keeps the growth that is due.
func TestMintGrowsOverHoursAcrossRestart(t *testing.T) {
	scenario(t)
	path := filepath.Join(t.TempDir(), "bakery.sqlite")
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
	// (cast_homes.go): late at night the bakery is empty of them.
	names := castNames(t, "-seed", "42")
	evening := play("go into the bakery\n"+strings.Repeat("wait until late evening\n", 40)+"look\n", "-seed", "42")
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
	i := max(strings.LastIndex(out, "You are in the bakery."), strings.LastIndex(out, "You are on the street."))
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
	if !strings.Contains(tired, "Your legs feel tired.") || !strings.Contains(tired, "You feel relieved.") {
		t.Fatal(tired)
	}
	// Half an hour later a little relief lingers. An hour after it started, it has gone.
	later := play("wait 15\nlook\n")
	if !strings.Contains(lookAfter(later), "A little of that relief lingers.") {
		t.Fatal(later)
	}
	// A long wait can stop early at a check-in, so wait more than once.
	gone := play(strings.Repeat("wait 30\n", 4) + "look\n")
	if strings.Contains(lookAfter(gone), "relie") {
		t.Fatal(gone)
	}
}
