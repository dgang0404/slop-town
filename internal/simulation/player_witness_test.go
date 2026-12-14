// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func namingThePlayer(c *Coordinator) (named, passed []Event) {
	for _, e := range c.History() {
		x := e.Payload.Dialogue
		if e.Kind != "actors_conversed" || x.RumorWitness != "town/player" {
			continue
		}
		if x.RumorFrom == "" {
			named = append(named, e)
		} else {
			passed = append(passed, e)
		}
	}
	return named, passed
}

// A resident can now name the player in a made-up rumor. Nobody can ask the
// player. On seed 2 the clerk tells the guest at 7:35 that the player saw them sit down.
func TestResidentsNameThePlayer(t *testing.T) {
	t.Parallel()
	const player, guest, clerk = "town/player", "town/guest", "town/clerk"
	c := feelingsTown(t, 2)
	c.town.ContentVersion = workerOutgoingVersion // Before a curious baker heard farther.
	waitUntilTick(t, c, 660)
	named, _ := namingThePlayer(c)
	if len(named) == 0 || named[0].Tick != 35 || named[0].ActorID != clerk || named[0].Payload.Target != guest ||
		named[0].Payload.Dialogue.Words != "The player told me they saw you sit down." {
		t.Fatal(named)
	}
	b := c.town
	for _, e := range c.History() {
		if e.Payload.Dialogue.Statement.Intent == "ask_witness" && e.Payload.Target == player {
			t.Fatal("a resident asked the player", e)
		}
	}
	if err := b.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
	if !restores(t, b, c) {
		t.Fatal("rejected the save")
	}
	// Before version 54 nobody names the player.
	old := feelingsTown(t, 2)
	old.town.ContentVersion = passRumorVersion
	waitUntilTick(t, old, 660)
	if named, passed := namingThePlayer(old); len(named)+len(passed) != 0 {
		t.Fatal("a version 53 town named the player", named, passed)
	}
}

// A player who overhears a rumor naming them knows they saw no such thing,
// and trusts the teller less, by the same rule as any named witness. It isn't
// a lead for them to follow up.
func TestThePlayerHearsTheirNameInARumor(t *testing.T) {
	t.Parallel()
	const player, guest, clerk = "town/player", "town/guest", "town/clerk"
	c := rumorDay(t, 7, latestTableVersion)
	named, _ := namingThePlayer(c)
	if len(named) < 1 || named[0].Tick != 184 || named[0].ActorID != guest || named[0].Payload.Target != clerk {
		t.Fatal(named)
	}
	b := c.town
	if b.Entities[player].Trust[guest] != -2*lieCost {
		t.Fatal(b.Entities[player].Trust)
	}
	for _, e := range b.openRumors(player) {
		if e.Witness == player {
			t.Fatal("a rumor naming the player is a lead for them", e)
		}
	}
	if !restores(t, b, c) {
		t.Fatal("rejected the save")
	}
}
