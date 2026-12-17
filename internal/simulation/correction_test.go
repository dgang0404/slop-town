// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"testing"
)

// correctionLine is the player's line setting the record straight with this listener, if they have one.
func correctionLine(t *testing.T, c *Coordinator, listener string) (DialogueChoice, bool) {
	t.Helper()
	choices, err := c.DialogueChoices("town/player", listener)
	if err != nil {
		t.Fatal(err)
	}
	for _, ch := range choices {
		if ch.Line.Intent == correctIntent {
			return ch, true
		}
	}
	return DialogueChoice{}, false
}

// namedToTheGuest plays seed 41 with the player by the table until the clerk
// has told the guest that the player saw them sit down.
func namedToTheGuest(t *testing.T) *Coordinator {
	t.Helper()
	c := fullFeelingsTown(t, 41)                                           // Seed 61 until the workplace had its own floor.
	moveTo(c.town, "town/player", c.town.Entities["town/guest"].Placement) // At the table, as in rumorDay.
	for c.clock.Tick() < 660 {
		for _, e := range c.town.openRumors("town/guest") {
			if e.Witness == "town/player" && e.Subject == "town/clerk" {
				t.Log("told by", c.clock.Tick())
				return c
			}
		}
		waitUntilTick(t, c, c.clock.Tick()+1)
	}
	t.Fatal(named(c.town, "the clerk never named the player to the guest"))
	return nil
}
