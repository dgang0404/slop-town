// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"path/filepath"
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
		action, args, err := parseBakeryAction(strings.Fields(tc.line))
		if err != nil || action != simulation.ActionWait || args != tc.want {
			t.Fatal(tc.line, action, args, err)
		}
	}
	for _, line := range []string{"wait a", "wait 0", "wait -3", "wait 3 days", "wait until teatime", "wait for", "wait 2 hours please"} {
		if _, _, err := parseBakeryAction(strings.Fields(line)); err == nil {
			t.Fatal(line)
		}
	}
}

// A long wait is one command. The save keeps every minute, and retrying the
// batch replays it without spending more time.
func TestLongWaitAcrossRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bakery.sqlite")
	scope := simulation.Scope{WorldID: "bakery", TimelineID: "main"}
	play := func(input string, args ...string) string {
		t.Helper()
		var out, diag bytes.Buffer
		if code := runBakery(append([]string{"-play", "-db", path}, args...), strings.NewReader(input), &out, &diag); code != 0 {
			t.Fatalf("exit %d: %s", code, &diag)
		}
		return out.String()
	}
	const input = "wait 45\nwait until morning\ntime\n"
	first := play(input, "-minute-clock", "-batch", "day")
	if !strings.Contains(first, "It is morning now.") || !strings.Contains(first, "Day 1 of spring, year 1, morning.\n") {
		t.Fatal(first)
	}
	cp, err := storage.SaveCheckpoint(path, scope)
	if err != nil || cp.Tick != 60 {
		t.Fatal(cp, err)
	}
	if retry := play(input, "-batch", "day"); strings.Count(retry, "This action was already completed.") != 2 || !strings.Contains(retry, "Day 1 of spring, year 1, morning.\n") {
		t.Fatal(retry)
	}
	if cp, err := storage.SaveCheckpoint(path, scope); err != nil || cp.Tick != 60 {
		t.Fatal("the retry spent more time", cp, err)
	}
	if again := play("time\nwait until morning\n"); !strings.Contains(again, "Day 1 of spring, year 1, morning.\n") || !strings.Contains(again, "It is already morning.") {
		t.Fatal(again)
	}
	// Without the minute clock a time of day can't be waited for.
	path = filepath.Join(t.TempDir(), "hours.sqlite")
	if old := play("wait until noon\nwait 3\n", "-practice", "-minute-clock=false"); !strings.Contains(old, "Without the minute clock, you can only wait a number of turns.") {
		t.Fatal(old)
	}
}

// With the workers' routine on town time, a few hour-long waits in a practice
// bakery reach the morning, stopping at each half-hourly check-in.
func TestHourWaitsInAPracticeBakery(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bakery.sqlite")
	var out, diag bytes.Buffer
	input := strings.Repeat("wait an hour\n", 5) + "time\njournal\n"
	if code := runBakery([]string{"-play", "-db", path, "-practice", "-minute-clock"}, strings.NewReader(input), &out, &diag); code != 0 {
		t.Fatalf("exit %d: %s", code, &diag)
	}
	got := out.String()
	if !strings.Contains(got, "Day 1 of spring, year 1, morning.\n") || strings.Count(got, "I heard the baker check in on the porter.") < 2 {
		t.Fatal(got)
	}
	cp, err := storage.SaveCheckpoint(path, simulation.Scope{WorldID: "bakery", TimelineID: "main"})
	if err != nil || cp.Tick < 60 {
		t.Fatal(cp, err)
	}
}

// Resting takes a quarter hour as one command. The journal keeps one line for
// sitting down, and retrying the batch spends no more time.
func TestRestingAcrossRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bakery.sqlite")
	scope := simulation.Scope{WorldID: "bakery", TimelineID: "main"}
	play := func(input string, args ...string) string {
		t.Helper()
		var out, diag bytes.Buffer
		if code := runBakery(append([]string{"-play", "-db", path}, args...), strings.NewReader(input), &out, &diag); code != 0 {
			t.Fatalf("exit %d: %s", code, &diag)
		}
		return out.String()
	}
	play("rest\n", "-practice", "-minute-clock", "-batch", "sit")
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
		if code := runBakery(append([]string{"-play", "-db", path}, args...), strings.NewReader(input), &out, &diag); code != 0 {
			t.Fatalf("exit %d: %s", code, &diag)
		}
		return out.String()
	}
	early := play("water mint\nwater mint\nwait 30\nwait 30\nharvest mint\n", "-practice", "-minute-clock")
	if !strings.Contains(early, "There are no new leaves to harvest yet.") {
		t.Fatal(early)
	}
	later := play(strings.Repeat("wait 6 hours\n", 25) + "harvest mint\n")
	if !strings.Contains(later, "The mint planter is now putting out new leaves.") || !strings.Contains(later, "You harvest a mint sprig from the mint planter.") {
		t.Fatal(later)
	}
}

// On the minute clock a letter takes three hours each way. The porter's reply
// is not there a few hours after posting, and arrives later in the day.
func TestLettersTakeHoursAcrossRestart(t *testing.T) {
	scenario(t)
	path := filepath.Join(t.TempDir(), "post.sqlite")
	play := func(input string, args ...string) string {
		t.Helper()
		var out, diag bytes.Buffer
		if code := runBakery(append([]string{"-play", "-db", path}, args...), strings.NewReader(input), &out, &diag); code != 0 {
			t.Fatalf("exit %d: %s", code, &diag)
		}
		return out.String()
	}
	const write = "wait\nwait\nintroduce yourself to porter\ntalk to porter\n7\n8\ncancel\nsouth\nsouth\nwrite to porter: Did your shift go well?\n"
	early := play(write+"wait 2 hours\nwait 2 hours\nwait 2 hours\nread letter\n", "-practice", "-difficulty", "hard", "-minute-clock", "-seed", "42")
	if !strings.HasSuffix(early, "You have no unread letters.\n") {
		t.Fatal(early)
	}
	later := play(strings.Repeat("wait 2 hours\n", 30) + "read letter\n")
	if !strings.Contains(later, "A letter arrives for you.") || !strings.Contains(later, "You read a letter from the porter.") {
		t.Fatal(later)
	}
}

func TestTheBakeryClosesOvernightAcrossRestart(t *testing.T) {
	scenario(t)
	path := filepath.Join(t.TempDir(), "hours.sqlite")
	play := func(input string, args ...string) string {
		t.Helper()
		var out, diag bytes.Buffer
		if code := runBakery(append([]string{"-play", "-db", path}, args...), strings.NewReader(input), &out, &diag); code != 0 {
			t.Fatalf("exit %d: %s", code, &diag)
		}
		return out.String()
	}
	evening := play("open door\neast\neast\n"+strings.Repeat("wait until late evening\n", 40)+"look\n", "-practice", "-minute-clock", "-seed", "42")
	if scene := lookAfter(evening); !strings.Contains(evening, "It is already late evening.") ||
		!strings.Contains(scene, "You see the baker sitting") || !strings.Contains(scene, "You see the porter sitting") {
		t.Fatal(evening)
	}
	morning := play(strings.Repeat("wait until morning\n", 10) + "time\nlook\n")
	if !strings.Contains(morning, "Day 2 of spring, year 1, morning.") || strings.Contains(lookAfter(morning), "sitting") {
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
		if code := runBakery(append([]string{"-play", "-db", path}, args...), strings.NewReader(input), &out, &diag); code != 0 {
			t.Fatalf("exit %d: %s", code, &diag)
		}
		return out.String()
	}
	walk := "open door\n" + strings.Repeat("east\neast\neast\nwest\nwest\nwest\n", 10)
	tired := play(walk+"rest\n", "-practice", "-minute-clock", "-seed", "42")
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
