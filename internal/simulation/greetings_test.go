// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func TestGreetingsValidateVisibleReachableActors(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, 0, nil)
	for _, args := range []ActionArgs{
		{}, {Target: "town/door"}, {Target: "absent"},
		{Target: c.town.firstWorker("porter"), Speech: greetingLine},
	} {
		if r := submitUnchanged(t, c, player, spatialProposal(c, "bad-greeting", ActionGreet, args)); r.Status != "rejected" {
			t.Fatal(r)
		}
	}
	const guest = "town/guest"
	far := Placement{Cell: c.town.streetEnd()} // Whichever end is out of reach of the workplace's doorstep.
	if at := c.town.Entities[player].Placement.Cell; manhattanDistance(at, far.Cell) < 4 {
		far = c.town.Entities[guest].Placement
	}
	moveTo(c.town, guest, far)
	if r := submitUnchanged(t, c, player, spatialProposal(c, "too-far", ActionGreet, ActionArgs{Target: guest})); r.Status != "rejected" {
		t.Fatal(r)
	}

}

func TestQuickGreetingDoesNotChooseSympathy(t *testing.T) {
	t.Parallel()
	c, found := untilFound(t, 28)
	if !found {
		t.Fatal("no bereaved household")
	}
	b := c.town
	b.Difficulty = Easy
	b.startKnown()
	for _, id := range b.sortedActors() {
		if b.mourns(id) == "" || !b.Entities[id].aware() {
			continue
		}
		moveTo(b, player, b.Entities[id].Placement)
		if r := c.Submit(player, spatialProposal(c, "plain-hello", ActionGreet, ActionArgs{Target: id})); r.Status != "accepted" || !b.saidAs("talk-greet", saidIn(r.Message)) || strings.Contains(r.Message, "You say, “I'm so sorry") {
			t.Fatal(r)
		}
		return
	}
	t.Fatal("no mourner to greet")
}

// saidIn is the words in a message's first "You say, “…”".
func saidIn(message string) string {
	_, rest, _ := strings.Cut(message, "You say, “")
	words, _, _ := strings.Cut(rest, "”")
	return words
}
