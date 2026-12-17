// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"testing"
)

func tableTalkOvers(c *Coordinator) []Event {
	var over []Event
	for _, e := range c.History() {
		if e.Kind == "actors_conversed" && e.Payload.Dialogue.Statement.Intent == "aside" && e.Payload.Dialogue.CutIn != "" {
			over = append(over, e)
		}
	}
	return over
}

// irritatedDay runs seed 42 from 7:00 to closing with the guest irritated at
// the start, and records both people's irritation after each minute.
func irritatedDay(t *testing.T, seed int64) (*Coordinator, map[int64][2]int) {
	t.Helper()
	const player, guest, clerk = "town/player", "town/guest", "town/clerk"
	c := fullFeelingsTown(t, seed)
	g := c.town.Entities[guest]
	g.Irritated, g.IrritatedFade = 1, 6*60
	c.town.Entities[guest] = g
	irritated := map[int64][2]int{}
	for c.clock.Tick() < 660 {
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", c.clock.Tick()), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
		irritated[c.clock.Tick()] = [2]int{c.town.Entities[guest].Irritated, c.town.Entities[clerk].Irritated}
	}
	return c, irritated
}
