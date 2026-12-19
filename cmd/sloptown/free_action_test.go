// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"io"
	"strings"
	"testing"
	"time"
)

// One free action a turn on hard and above, kinda levels too, and as many as
// the player likes on easy and medium. Doing something gives the next one.
func TestOneFreeActionATurn(t *testing.T) {
	const spent = "already had your one free action"
	for level, want := range map[string]int{"easy": 0, "medium": 0, "hard": 2, "kinda-hard": 2} {
		var out, diag bytes.Buffer
		lines := "job seed\nlook\njournal\nactions\nhelp\nwait\nhelp\nquit\n"
		if code := runTown([]string{"-play", "-seed", "42", "-town", "village", "-difficulty", level}, strings.NewReader(lines), &out, &diag); code != 0 {
			t.Fatal(level, code, &diag)
		}
		if got := strings.Count(out.String(), spent); got != want {
			t.Errorf("%s: refused %d times, want %d\n%s", level, got, want, &out)
		}
		if !strings.Contains(out.String(), "quit") {
			t.Errorf("%s: no help after the turn", level)
		}
	}
}

// A free action leaves the countdown running; a question gets its own once.
func TestTheCountdownRunsOn(t *testing.T) {
	var turn turnLeft
	first := turn.left(time.Hour)
	end := turn.deadline
	turn.usedFree = true
	if again := turn.left(time.Hour); again > first || turn.deadline != end {
		t.Fatal("the countdown started again")
	}
	turn.deadline = time.Now().Add(-time.Second)
	if turn.left(time.Hour) > time.Millisecond {
		t.Fatal("time that ran out came back")
	}
	turn.asked()
	if turn.left(time.Hour) < time.Minute {
		t.Fatal("a question has no time to answer it")
	}
	turn.deadline = end
	turn.asked()
	if turn.deadline != end {
		t.Fatal("a second question bought more time")
	}
	if turn.left(0) != 0 {
		t.Fatal("a countdown on a level without one")
	}

	old := responseLimit
	responseLimit = func(string) time.Duration { return 3 * time.Second }
	defer func() { responseLimit = old }()
	in, typing := io.Pipe()
	out := &lockedBuffer{}
	done := make(chan int, 1)
	go func() {
		done <- runTown([]string{"-play", "-echo", "-seed", "42", "-town", "village", "-difficulty", "super-hard"}, in, out, io.Discard)
	}()
	waitFor := func(text string) {
		t.Helper()
		for deadline := time.Now().Add(2 * time.Minute); !strings.Contains(out.String(), text); time.Sleep(5 * time.Millisecond) {
			if time.Now().After(deadline) {
				t.Fatal("never said", text, out.String())
			}
		}
	}
	go io.WriteString(typing, "job seed\n") // Never waits on a game that ended early.
	waitFor("Enter one command per line")
	go io.WriteString(typing, "time\n")
	waitFor("> time")
	waitFor("Time's up.") // Without another word typed.
	typing.Close()
	if code := <-done; code != 0 {
		t.Fatal(code)
	}
}
