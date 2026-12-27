// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"testing"
)

// Lunch out (follow-ups.md, part 2): on a working day some workers walk out
// to another place for lunch, eat there what they brought or bought, and are
// back at work afterwards. Anyone on an outing to a shop buys something
// there now and then. And it all saves.
func TestLunchOut(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownLarge, 0, -1, nil)
	me := c.town.playerID()
	went, fed := map[string]bool{}, map[string]bool{}
	errands := 0
	for minute := range 9 * 60 { // From waking to mid-afternoon, or until it's seen.
		c.Submit(me, spatialProposal(c, fmt.Sprint("w-", minute), ActionWait, ActionArgs{}))
		if minute%30 != 0 {
			continue
		}
		b := c.town
		for _, id := range b.Residents() {
			e := b.Entities[id]
			if e.LunchAt != "" {
				went[id] = true
			}
			own, _, _, _, _ := b.workShiftOf(id)
			if went[id] && e.LunchAt == "" && e.Placement.Cell.FloorID == own && e.Attendance.MealDay == townDay(c.clock.Tick()) {
				fed[id] = true // Fed, and back at work.
			}
		}
		// On an outing to a shop, people buy something there now and then.
		errands = 0
		for _, e := range c.History() {
			if e.Kind == "item_bought" && !went[e.ActorID] && e.ActorID != me && b.Entities[e.ActorID].ErrandDay > 0 {
				errands++
			}
		}
		if len(went) >= 3 && len(fed) >= 1 && errands > 0 {
			break
		}
	}
	if len(went) < 3 || len(fed) == 0 {
		t.Fatal("hardly anyone goes out for lunch:", len(went), "went,", len(fed), "fed and back at work")
	}
	if errands == 0 {
		t.Fatal("nobody buys anything on an outing")
	}
	if !restores(t, c.town, c) {
		t.Fatal("not saved")
	}
}
