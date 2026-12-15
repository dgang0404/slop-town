// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

func townOn(t *testing.T, level string, secondTable bool) *Coordinator {
	t.Helper()
	c, err := (TownSetup{PreviousPracticeStaff: true, Practice: true, SecondTable: secondTable, MinuteClock: secondTable, Difficulty: level}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// fullTownOn is townOn on a full town (full-town-cleanup.md); townOn keeps the
// practice town for the tests not moved yet.
func fullTownOn(t *testing.T, level string, secondTable bool) *Coordinator {
	t.Helper()
	c, err := fullTown(TownSetup{Difficulty: level}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// On easy the player has a history in town: everyone knows them, and they
// know everyone, without any introductions.
func TestOnEasyEveryoneKnowsThePlayer(t *testing.T) {
	t.Parallel()
	const player, guest = "town/player", "town/guest"
	c := fullTownOn(t, Easy, true)
	b := c.town
	baker := workerID(t, b, 0)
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
	view, _ := b.Observe(Scope{"town", "main"}, baker)
	if x := b.answer(player, view, DialogueChoice{Line: SpeechLine{Topic: "greeting", Intent: "greet", Tone: "warm"}, Words: "Hello."}); x.Reply != "Good to see you again." {
		t.Fatal(x.Reply)
	}
	// The table counts the player as familiar company.
	if b.companyShift(guest, []string{guest, "town/clerk", player}) < 1 {
		t.Fatal("the player is a stranger at the table on easy")
	}
	if !restores(t, b, c) {
		t.Fatal("rejected the save")
	}
}

// On medium the workers know the player and the player knows them; the
// guest and the clerk are strangers.
func TestOnMediumTheWorkersKnowThePlayer(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	b := fullTownOn(t, Medium, true).town
	workers := []string{workerID(t, b, 0), workerID(t, b, 1)}
	if !slices.Equal(b.Entities[player].KnownBefore, workers) {
		t.Fatal(b.Entities[player].KnownBefore)
	}
	for _, id := range workers {
		if !b.recognizes(id, player) || !b.recognizes(player, id) {
			t.Fatal("no history with", id)
		}
	}
	for _, id := range tableRoles {
		if b.recognizes("town/"+id, player) || b.recognizes(player, "town/"+id) || b.Entities["town/"+id].KnownBefore != nil {
			t.Fatal("the", id, "knows the player on medium")
		}
	}
}

// From hard up the player starts as a stranger, except on super hard to the
// resident whose basement they stay in.
func TestFromHardThePlayerIsAStranger(t *testing.T) {
	t.Parallel()
	for _, level := range []string{Hard, SuperHard, SuperDuperDuperDuperHard} {
		b := fullTownOn(t, level, true).town
		host := ""
		if b.Home != nil {
			host = b.Home.Host
		}
		for id, e := range b.Entities {
			if id == host || id == "town/player" {
				continue
			}
			if e.KnownBefore != nil || (e.Kind == Actor && b.recognizes(id, "town/player")) {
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
	t.Parallel()
	b := fullTownOn(t, Hard, false).town
	p := b.Entities["town/player"]
	p.KnownBefore = []string{"town/baker"}
	b.Entities["town/player"] = p
	if b.Validate() == nil {
		t.Fatal("accepted a history on hard")
	}
	b = fullTownOn(t, Medium, true).town
	p = b.Entities["town/player"]
	p.KnownBefore = []string{"town/baker", "town/guest", "town/porter"}
	b.Entities["town/player"] = p
	if b.Validate() == nil {
		t.Fatal("accepted the guest in a medium history")
	}
	b = fullTownOn(t, Easy, false).town
	p = b.Entities["town/player"]
	p.KnownBefore = []string{"town/object-2"}
	b.Entities["town/player"] = p
	if b.Validate() == nil {
		t.Fatal("accepted a history with a spoon")
	}
}
