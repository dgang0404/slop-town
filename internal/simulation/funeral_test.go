// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// Laid out, the dead are buried on a day the seed draws, one to three days
// on, and word goes round when. The body is brought to the graveyard first,
// family and friends gather, and the dead are laid to rest: the grave
// stays, the body is seen no more, and those there remember it. The
// culprit's reckoning comes after the funeral.
func TestTheFuneral(t *testing.T) {
	t.Parallel()
	played, heard := 0, 0
	for seed := range int64(12) {
		if played == 3 {
			break
		}
		c, found := untilFound(t, seed)
		if !found || c.town.station() == nil || c.town.graveyard() == nil {
			continue
		}
		played++
		early := c.town.Mystery.LaidOut != 0 // Laid out, and word gone round, before nine.
		told := waitFor(t, c, "lay-", minutesPerDay, func() bool { return c.town.Mystery.LaidOut != 0 })
		told += waitFor(t, c, "lay2-", 5, func() bool { return false })
		b := c.town
		m := *b.Mystery
		if m.FuneralTick == 0 {
			t.Fatal(seed, "no funeral settled")
		}
		days := townDay(m.FuneralTick) - townDay(m.LaidOut)
		if hour := b.ClockMinute(m.FuneralTick) / 60; days < funeralSoonest || days > funeralLatest || hour < funeralEarliest || hour > funeralLatestAt {
			t.Fatal(seed, "the funeral is outside the range", days, hour)
		}
		if !early {
			if !strings.Contains(told, "Word goes round: "+b.Entities[m.Victim].Name+"'s funeral is to be at the graveyard ") {
				t.Fatal(seed, "no word of the funeral:", told)
			}
			heard++
		}
		var atGraveyard bool
		waitFor(t, c, "fun-", 4*minutesPerDay, func() bool {
			if c.town.Mystery.Buried == 0 && c.town.atGraveyard() {
				atGraveyard = true
			}
			return c.town.Mystery.Buried != 0
		})
		b = c.town
		if b.Mystery.Buried == 0 || b.Mystery.Buried < m.FuneralTick+funeralLength {
			t.Fatal(seed, "not buried, or too soon", b.Mystery.Buried, m.FuneralTick)
		}
		if !atGraveyard {
			t.Fatal(seed, "the body never came to the graveyard")
		}
		grave := b.Entities[b.graveID()]
		if grave.Placement.Cell.FloorID != b.graveyard().FloorID || !strings.Contains(grave.CloseDetail, b.Entities[m.Victim].Name) {
			t.Fatal(seed, "no grave", grave)
		}
		if b.contentsVisible(m.Victim, "town/player") {
			t.Fatal(seed, "the buried are still seen")
		}
		var there []string
		for owner, notes := range b.Notebooks {
			if slices.ContainsFunc(notes, func(n NotebookEntry) bool { return n.Action == SightBurial }) {
				there = append(there, owner)
			}
		}
		family := func(id string) bool {
			return id != m.Victim && b.isTownsfolk(id) && (b.isFamily(id, m.Victim) || b.homeOf(id) == b.homeOf(m.Victim))
		}
		hasFamily := slices.ContainsFunc(b.sortedActors(), family) // Someone living alone, without a partner, has none to come.
		if hasFamily && !slices.ContainsFunc(there, family) {
			t.Fatal(seed, "none of the family was there", there)
		}
		if r := b.reckoningTick(); r < b.Mystery.Buried+reckonSoonest*minutesPerDay || r > b.Mystery.Buried+reckonLatest*minutesPerDay {
			t.Fatal(seed, "the reckoning isn't a few days after the funeral")
		}
		data, err := b.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := RestoreTown(data, "town", c.clock); err != nil {
			t.Fatal(seed, "doesn't restore:", err)
		}
	}
	if played == 0 || heard == 0 {
		t.Fatal("no funeral played, or no word of one heard", played, heard)
	}
}
