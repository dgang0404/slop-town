// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"testing"
)

// Townsfolk who share a place out of doors or in a shop on a few different
// days become regulars, who know each other well enough to chat. Sharing a
// home doesn't count, and each day counts once.
func TestRegularsComeToKnowEachOther(t *testing.T) {
	t.Parallel()
	c := townOf(t, 7, TownTown, 0, nil)
	for minute := range 4 * 24 * 60 {
		if r := c.Submit("town/player", spatialProposal(c, fmt.Sprint("r-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(minute, r)
		}
	}
	b := c.town
	day := townDay(c.History()[len(c.History())-1].Tick)
	pairs, strangers := 0, 0
	for i := 1; i <= b.townsfolkCount(); i++ {
		id := b.TownsfolkID(i)
		for other, n := range b.Entities[id].SeenDays {
			if int64(n) > day {
				t.Fatal(id, "saw", other, "on", n, "days in", day)
			}
		}
		for j := i + 1; j <= b.townsfolkCount(); j++ {
			other := b.TownsfolkID(j)
			if !b.regulars(id, other) {
				continue
			}
			pairs++
			if b.regulars(other, id) != true {
				t.Fatal("regulars one way only", id, other)
			}
			if !b.isFamily(id, other) && b.workplaceOf(id) == nil && !b.recognizes(id, other) {
				strangers++
			}
		}
	}
	if pairs == 0 {
		t.Fatal("nobody became regulars in four days")
	}
	data, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreTown(data, "town", c.clock); err != nil {
		t.Fatal("doesn't restore:", err)
	}
	t.Log("regular pairs", pairs, "who had not otherwise met", strangers)
}
