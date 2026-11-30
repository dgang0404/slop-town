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

// On medium the workers know the player and the player knows them; the
// guest and the clerk are strangers.
func TestOnMediumTheWorkersKnowThePlayer(t *testing.T) {
	const player = "bakery/player"
	b := townOn(t, Medium, true).bakery
	workers := []string{"bakery/baker", "bakery/porter"}
	if !slices.Equal(b.Entities[player].KnownBefore, workers) {
		t.Fatal(b.Entities[player].KnownBefore)
	}
	for _, id := range workers {
		if !b.recognizes(id, player) || !b.recognizes(player, id) {
			t.Fatal("no history with", id)
		}
	}
	for _, id := range tableRoles {
		if b.recognizes("bakery/"+id, player) || b.recognizes(player, "bakery/"+id) || b.Entities["bakery/"+id].KnownBefore != nil {
			t.Fatal("the", id, "knows the player on medium")
		}
	}
}

// From hard up the player starts as a stranger, except on super hard to the
// resident whose basement they stay in.
func TestFromHardThePlayerIsAStranger(t *testing.T) {
	for _, level := range []string{Hard, SuperHard, SuperDuperDuperDuperHard} {
		b := townOn(t, level, true).bakery
		host := ""
		if b.Home != nil {
			host = b.Home.Host
		}
		for id, e := range b.Entities {
			if id == host || id == "bakery/player" {
				continue
			}
			if e.KnownBefore != nil || (e.Kind == Actor && b.recognizes(id, "bakery/player")) {
				t.Fatal(level, id, e.KnownBefore)
			}
		}
		if (level == Hard) != (host == "") {
			t.Fatal(level, "host", host)
		}
	}
}

// A history is only valid with the people the level allows, and only with actors.
func TestHistoryIsValidated(t *testing.T) {
	b := townOn(t, Hard, false).bakery
	p := b.Entities["bakery/player"]
	p.KnownBefore = []string{"bakery/baker"}
	b.Entities["bakery/player"] = p
	if b.Validate() == nil {
		t.Fatal("accepted a history on hard")
	}
	b = townOn(t, Medium, true).bakery
	p = b.Entities["bakery/player"]
	p.KnownBefore = []string{"bakery/baker", "bakery/guest", "bakery/porter"}
	b.Entities["bakery/player"] = p
	if b.Validate() == nil {
		t.Fatal("accepted the guest in a medium history")
	}
	b = townOn(t, Easy, false).bakery
	p = b.Entities["bakery/player"]
	p.KnownBefore = []string{"bakery/spoon"}
	b.Entities["bakery/player"] = p
	if b.Validate() == nil {
		t.Fatal("accepted a history with a spoon")
	}
}
