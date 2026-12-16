// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// A roll is the same sum the inline rolls did, and only a roll about the
// player is noted, with the people in it by name.
func TestChanceIsTheSameSumAndNotesThePlayersRolls(t *testing.T) {
	b := fullTownCoordinator(t, 42).town
	other := workerID(t, b, 0)
	var notes []TraceNote
	Note = func(n TraceNote) { notes = append(notes, n) }
	defer func() { Note = nil }()
	for i := range uint64(50) {
		stream := "chat/warm/" + other + "/" + b.playerID()
		if got, want := b.chance(stream, i, 100, 40), seededSample(b.Seed, stream, i)%100 < 40; got != want {
			t.Fatal(i, got, want)
		}
	}
	b.chance("chat/warm/"+other+"/"+other, 1, 100, 40)
	if len(notes) != 50 {
		t.Fatal("expected only the player's rolls noted:", len(notes))
	}
	if n := notes[0]; n.Kind != "roll" || !strings.HasPrefix(n.Text, "chat/warm · "+b.theName(other)+" → you: 40 in 100, rolled ") {
		t.Fatal(n)
	}
}
