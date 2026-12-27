// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"io"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage"
)

// shortLimits makes super hard's minute last a few milliseconds for a test.
func shortLimits(t *testing.T, limit time.Duration) {
	t.Helper()
	saved := responseLimit
	responseLimit = func(level string) time.Duration {
		if simulation.ResponseSeconds(level) == 0 {
			return 0
		}
		return limit
	}
	t.Cleanup(func() { responseLimit = saved })
}

func timedTick(t *testing.T, path string) int64 {
	t.Helper()
	cp, err := storage.SaveCheckpoint(path, simulation.Scope{WorldID: "town", TimelineID: "main"})
	if err != nil {
		t.Fatal(err)
	}
	return cp.Tick
}

// saidWatch is what's been written, and closes said once the text has been.
type saidWatch struct {
	all  bytes.Buffer // Not embedded: its other ways of writing would go unwatched.
	text string
	said chan struct{}
	done bool
}

func (w *saidWatch) Write(p []byte) (int, error) {
	n, err := w.all.Write(p)
	if !w.done && strings.Contains(w.String(), w.text) {
		w.done = true
		close(w.said)
	}
	return n, err
}

func (w *saidWatch) String() string { return w.all.String() }

// When the time to respond runs out, a wait is entered for the player and saved.
func TestTimeRunsOutOnSuperHard(t *testing.T) {
	shortLimits(t, 20*time.Millisecond)
	path := filepath.Join(t.TempDir(), "timed.sqlite")
	in, typing := io.Pipe()
	out, diag := saidWatch{text: "Time’s up.", said: make(chan struct{})}, bytes.Buffer{}
	go func() {
		select { // However long the town takes to make.
		case <-out.said:
		case <-time.After(time.Minute):
		}
		io.WriteString(typing, "quit\n")
		typing.Close()
	}()
	if code := runTown([]string{"-play", "-seed", "42", "-difficulty", "super-hard", "-db", path}, in, &out, &diag); code != 0 {
		t.Fatal(code, &diag)
	}
	timeouts := strings.Count(out.String(), "Time’s up.")
	if timeouts == 0 {
		t.Fatal(out.String())
	}
	// Each timeout was one saved minute.
	if got := timedTick(t, path); got != int64(timeouts) {
		t.Fatal(got, timeouts)
	}
}

// On a timed level a command that isn't real is entered as a wait. A long
// wait still takes its usual minutes: the limit is only for answering a prompt.
func TestTimedLevelsWaitForUnknownCommands(t *testing.T) {
	shortLimits(t, 10*time.Second)
	path := filepath.Join(t.TempDir(), "timed.sqlite")
	out := playSave(t, path, "juggle a fish\nwait 30\ndifficulty\n", "-seed", "42", "-difficulty", "super-duper-duper-duper-hard")
	if !strings.Contains(out, "That isn’t something you can do, so you wait.") || strings.Contains(out, "Time’s up.") {
		t.Fatal(out)
	}
	if !strings.Contains(out, "Difficulty: super duper duper duper hard. There are no take-backs") || !strings.Contains(out, "You have 30 seconds to answer each prompt, or you wait.") {
		t.Fatal(out)
	}
	if got := timedTick(t, path); got < 2 || got > 31 {
		t.Fatal(got)
	}
	// Without a limit an unknown command costs nothing.
	plain := filepath.Join(t.TempDir(), "plain.sqlite")
	if out := playSave(t, plain, "juggle a fish\n", "-seed", "42", "-difficulty", "hard"); !strings.Contains(out, "I don’t understand that command.") {
		t.Fatal(out)
	}
	if got := timedTick(t, plain); got != 0 {
		t.Fatal(got)
	}
}

// Running out of time while choosing a line drops the choice.
func TestTimeRunsOutDuringAChoice(t *testing.T) {
	scenario(t)
	// Generous enough that each typed line arrives in time, even under the race detector.
	shortLimits(t, 400*time.Millisecond)
	path := filepath.Join(t.TempDir(), "timed.sqlite")
	names := castNames(t, "-seed", "42", "-difficulty", "super-hard")
	in, typing := io.Pipe()
	go func() {
		io.WriteString(typing, withCastNames("go into the workplace\nintroduce yourself to porter\ntalk to porter\n", names))
		time.Sleep(1200 * time.Millisecond)
		io.WriteString(typing, "1\nquit\n")
		typing.Close()
	}()
	var out, diag bytes.Buffer
	if code := runTown([]string{"-play", "-seed", "42", "-difficulty", "super-hard", "-db", path}, in, &out, &diag); code != 0 {
		t.Fatal(code, &diag)
	}
	text := out.String()
	choose := strings.Index(text, "What do you say?")
	up := strings.Index(text, "Time’s up.")
	if choose < 0 || up < choose {
		t.Fatal(text)
	}
	// The late "1" is no longer an answer: it isn't a command, so it is a wait too.
	if !strings.Contains(text[up:], "That isn’t something you can do, so you wait.") {
		t.Fatal(text)
	}
}

func TestClearingOnlyTouchesATerminal(t *testing.T) {
	if clearScreen(&bytes.Buffer{}) != nil {
		t.Fatal("cleared a buffer")
	}
	for _, level := range simulation.Difficulties {
		want := map[string]int{"super-hard": 60, "super-duper-hard": 50, "super-duper-duper-hard": 40, "super-duper-duper-duper-hard": 30}[level]
		if simulation.ResponseSeconds(level) != want || simulation.NoTakeBacks(level) != (level != "easy" && level != "medium") {
			t.Fatal(level)
		}
	}
	// The placeholder names the levels had before still mean the same.
	for old, seconds := range map[string]int{"super-hard-50": 50, "super-hard-40": 40, "super-hard-30": 30} {
		if simulation.ResponseSeconds(old) != seconds || !simulation.NoTakeBacks(old) {
			t.Fatal(old)
		}
	}
}
