// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"strings"
	"testing"
)

// A long wait tells where people ended up, at most once for each stretch of
// waiting, not every step through the doorway on the way.
func TestALongWaitTellsWherePeopleEndedUp(t *testing.T) {
	out := playSave(t, t.TempDir()+"/wait.sqlite", "go into the bakery\n"+strings.Repeat("wait an hour\n", 12), "-seed", "7", "-town", "village")
	// Seed 7 starts at a restaurant, so its staff aren't a baker: each named
	// person in the cast is counted on their own.
	names := castNames(t, "-seed", "7", "-town", "village")
	told := map[string]int{}
	waits := 0
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "You wait.") || strings.HasPrefix(line, "You stop waiting.") {
			waits++
		}
		for _, name := range names {
			told[name] += strings.Count(line, name+" is in the restaurant doorway.") + strings.Count(line, name+" is now here.") +
				strings.Count(line, name+" is now outside on the street.")
		}
	}
	moved := 0
	for name, n := range told {
		moved += n
		if waits == 0 || n > waits+1 {
			t.Fatalf("%s's whereabouts were told %d times in %d stretches of waiting:\n%s", name, n, waits, out)
		}
	}
	if moved == 0 {
		t.Fatal("nobody's whereabouts were told:\n", out)
	}
}

// Every wait that stops says why: someone coming into view, or voices; the
// bakery's own people stepping in and out don't stop it.
func TestEveryStopSaysWhy(t *testing.T) {
	out := playSave(t, t.TempDir()+"/why.sqlite", "go into the bakery\n"+strings.Repeat("wait an hour\n", 30), "-seed", "42", "-town", "village")
	stops := 0
	for _, line := range strings.Split(out, "\n") {
		if !strings.HasPrefix(line, "You stop waiting.") {
			continue
		}
		stops++
		if line == "You stop waiting." || !(strings.Contains(line, "You see ") || strings.Contains(line, "You notice ") || strings.Contains(line, " comes up to you") || strings.Contains(line, " passes close by") || strings.Contains(line, " comes in") || strings.Contains(line, "You hear ") || strings.Contains(line, "You catch ") || strings.Contains(line, "says") || strings.Contains(line, "“")) {
			t.Fatal("a wait stopped without a reason:", line)
		}
	}
	if stops == 0 {
		t.Fatal("no wait stopped in thirty hours")
	}
}
