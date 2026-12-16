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

// A resident can name the player in a made-up rumor. Nobody can ask the
// player. On seed 41 the clerk tells the guest at 7:06 that the player saw them sit down
// (seed 61, at 11:04, until the workplace had its own floor).
func TestResidentsNameThePlayer(t *testing.T) {
	t.Parallel()
	const player, guest, clerk = "town/player", "town/guest", "town/clerk"
	c := rumorDay(t, 41)
	named, _ := namingThePlayer(c)
	if len(named) == 0 || named[0].Tick != 6 || named[0].ActorID != clerk || named[0].Payload.Target != guest ||
		named[0].Payload.Dialogue.Words != "The player told me "+c.town.pronounSubject(player)+" saw you sit down." {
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
}

// A player who overhears a rumor naming them knows they saw no such thing,
// and trusts the teller less, by the same rule as any named witness. It isn't
// a lead for them to follow up.
func TestThePlayerHearsTheirNameInARumor(t *testing.T) {
	t.Parallel()
	const player, guest, clerk = "town/player", "town/guest", "town/clerk"
	c := rumorDay(t, 41)
	named, _ := namingThePlayer(c)
	if len(named) < 1 || named[0].Tick != 6 || named[0].ActorID != clerk || named[0].Payload.Target != guest {
		t.Fatal(named)
	}
	b := c.town
	if b.Entities[player].Trust[clerk] != -b.lieCost(player, "") {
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
