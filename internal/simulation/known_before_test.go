// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

func townOn(t *testing.T, level string, secondTable bool) *Coordinator {
	t.Helper()
	c, err := (BakerySetup{Practice: true, SecondTable: secondTable, MinuteClock: secondTable, Difficulty: level}).NewCoordinator(Scope{"bakery", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// On easy the player has a history in town: everyone knows them, and they
// know everyone, without any introductions.
func TestOnEasyEveryoneKnowsThePlayer(t *testing.T) {
	const player, baker, guest = "bakery/player", "bakery/baker", "bakery/guest"
	c := townOn(t, Easy, true)
	b := c.bakery
	var everyone []string
	for id, e := range b.Entities {
		if e.Kind == Actor && id != player {
			everyone = append(everyone, id)
			if !b.recognizes(id, player) || !b.recognizes(player, id) || !b.familiar(id, player) {
				t.Fatal("no history with", id)
			}
		}
	}
	slices.Sort(everyone)
	if !slices.Equal(b.Entities[player].KnownBefore, everyone) || len(everyone) < 4 {
		t.Fatal(b.Entities[player].KnownBefore, everyone)
	}
	scene, err := c.Scene(player)
	if err != nil || len(scene.KnownBefore) != len(everyone) {
		t.Fatal(scene.KnownBefore, err)
	}
	// Someone who knows you greets you as an old acquaintance.
	view, _ := b.Observe(Scope{"bakery", "main"}, baker)
	if x := b.answer(player, view, DialogueChoice{Line: SpeechLine{Topic: "greeting", Intent: "greet", Tone: "warm"}, Words: "Hello."}); x.Reply != "Good to see you again." {
		t.Fatal(x.Reply)
	}
	// The table counts the player as familiar company.
	if b.companyShift(guest, []string{guest, "bakery/clerk", player}) < 1 {
		t.Fatal("the player is a stranger at the table on easy")
	}
	if !restores(t, b, c) {
		t.Fatal("rejected the save")
	}
}

// On the other levels the player starts as a stranger, as before.
func TestElsewhereThePlayerIsAStranger(t *testing.T) {
	for _, level := range []string{Medium, Hard, SuperHard30} {
		b := townOn(t, level, true).bakery
		for id, e := range b.Entities {
			if e.KnownBefore != nil || (e.Kind == Actor && id != "bakery/player" && b.recognizes(id, "bakery/player")) {
				t.Fatal(level, id, e.KnownBefore)
			}
		}
	}
}

// A history is only valid on easy, and only with actors.
func TestHistoryIsValidated(t *testing.T) {
	b := townOn(t, Medium, false).bakery
	p := b.Entities["bakery/player"]
	p.KnownBefore = []string{"bakery/baker"}
	b.Entities["bakery/player"] = p
	if b.Validate() == nil {
		t.Fatal("accepted a history on medium")
	}
	b = townOn(t, Easy, false).bakery
	p = b.Entities["bakery/player"]
	p.KnownBefore = []string{"bakery/spoon"}
	b.Entities["bakery/player"] = p
	if b.Validate() == nil {
		t.Fatal("accepted a history with a spoon")
	}
}
