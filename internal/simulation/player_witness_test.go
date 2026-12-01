// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func namingThePlayer(c *Coordinator) (named, passed []Event) {
	for _, e := range c.History() {
		x := e.Payload.Dialogue
		if e.Kind != "actors_conversed" || x.RumorWitness != "bakery/player" {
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
// player, so a worker who overhears it passes it on instead. On seed 2 the
// clerk tells the guest at 7:35 that the player saw them sit down, and at
// 8:35 the porter tells the baker.
func TestResidentsNameThePlayer(t *testing.T) {
	const player, guest, clerk, baker, porter = "bakery/player", "bakery/guest", "bakery/clerk", "bakery/baker", "bakery/porter"
	c := feelingsTown(t, 2)
	c.bakery.ContentVersion = workerOutgoingVersion // Before a curious baker heard farther.
	waitUntilTick(t, c, 660)
	named, passed := namingThePlayer(c)
	if len(named) != 1 || named[0].Tick != 35 || named[0].ActorID != clerk || named[0].Payload.Target != guest ||
		named[0].Payload.Dialogue.Words != "The player told me they saw you sit down." {
		t.Fatal(named)
	}
	if len(passed) != 1 || passed[0].Tick != 95 || passed[0].ActorID != porter || passed[0].Payload.Target != baker ||
		passed[0].Payload.Dialogue.Words != "The clerk told me the player saw the guest sit down." {
		t.Fatal(passed)
	}
	b := c.bakery
	open := b.openRumors(baker)
	if len(open) != 1 || open[0].Subject != porter || open[0].From != clerk || open[0].Witness != player || open[0].About != guest {
		t.Fatal(open)
	}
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
	old.bakery.ContentVersion = passRumorVersion
	waitUntilTick(t, old, 660)
	if named, passed := namingThePlayer(old); len(named)+len(passed) != 0 {
		t.Fatal("a version 53 town named the player", named, passed)
	}
}

// A player who overhears a rumor naming them knows they saw no such thing,
// and trusts the teller less, by the same rule as any named witness. It isn't
// a lead for them to follow up.
func TestThePlayerHearsTheirNameInARumor(t *testing.T) {
	const player, guest, clerk = "bakery/player", "bakery/guest", "bakery/clerk"
	c := rumorDay(t, 7, latestTableVersion)
	named, _ := namingThePlayer(c)
	if len(named) != 1 || named[0].Tick != 214 || named[0].ActorID != clerk || named[0].Payload.Target != guest {
		t.Fatal(named)
	}
	b := c.bakery
	if b.Entities[player].Trust[clerk] != -lieCost {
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
