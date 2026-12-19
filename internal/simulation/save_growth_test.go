// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// Anyone who speaks up in a group, or gardens alone, leans a little one way.
// A save with a townsperson who has must open again: only the player's and
// the table's two were once let, and such a town was lost.
func TestAnyoneMayGrowAndTheSaveOpens(t *testing.T) {
	t.Parallel()
	for _, size := range []string{TownVillage, TownTown} {
		c := townWith(t, 3, size, 0, -1, nil)
		b := c.town
		for n := 1; n <= b.townsfolkCount(); n++ {
			b.lean(b.TownsfolkID(n), 1+n%9)
		}
		b.lean(b.TownsfolkID(1), -40)
		if !restores(t, b, c) {
			t.Fatal(size, "a town whose people grew doesn't open again")
		}
		e := b.Entities[b.TownsfolkID(2)]
		e.Grown++ // Grown without their level moving.
		b.Entities[b.TownsfolkID(2)] = e
		if restores(t, b, c) {
			t.Fatal(size, "a level that doesn't match its growth was let in")
		}
	}
}

// Every kind of workplace has work to lend a hand with, told in whole words,
// and doing it counts as the help.
func TestEveryWorkplaceHasWorkToLendAHandWith(t *testing.T) {
	t.Parallel()
	kinds, making := map[string]bool{}, map[bool]int{}
	for seed := int64(1); seed <= 60; seed++ {
		c := villageAt(t, Easy, seed)
		b := c.town
		if kinds[b.InteriorKind] {
			continue
		}
		kinds[b.InteriorKind] = true
		making[b.makingAction() != ""]++
		worker := workerID(t, b, 0)
		b.now = 1
		withTraits(b, worker, func(e *SpatialEntity) { e.Warm = traitMiddle })
		withTraits(b, player, func(e *SpatialEntity) {
			e.Strength, e.Coordination, e.Intellect, e.Perception, e.Charm = 9, 9, 9, 9, 9
		})
		words, given := b.workReply(player, worker)
		task := b.Tasks[b.handTask()]
		if !given || task.Verb == "" || !strings.Contains(words, task.Verb+" "+task.Thing) || strings.Contains(words, "  ") || strings.Contains(words, "{") {
			t.Fatal(seed, b.InteriorKind, given, words)
		}
		withTraits(b, player, func(e *SpatialEntity) { e.HelpingFor, e.HelpingDay = worker, townDay(b.now) })
		d, ok := b.workplaceTask(b.handTask())
		if !ok {
			t.Fatal(seed, b.InteriorKind, "no such task", b.handTask())
		}
		moveTo(b, player, Placement{Cell: b.dutySpot(d.Equipment)})
		moveTo(b, worker, b.Entities[player].Placement)
		// Their own shift takes them to that station, too.
		there := false
		for tick := int64(1); tick < minutesPerDay && !there; tick++ {
			at, _ := b.shiftStation(worker, tick)
			there = at.FloorID != "" && at == b.dutySpot(b.WorkJobs[b.role(worker)].Prep.Equipment)
		}
		if !there {
			t.Fatal(seed, b.InteriorKind, "never at the station for", b.WorkJobs[b.role(worker)].Prep)
		}
		if open := b.openWork(player, 1); len(open) != 1 || strings.Contains(open[0], "  ") {
			t.Fatal(seed, b.InteriorKind, open)
		}
		effect, fail := b.doWork(b.Entities[player], mustObserve(t, b, player), ActionArgs{Task: b.handTask()})
		if fail != nil || effect.payload.WorkHelped != worker {
			t.Fatal(seed, b.InteriorKind, fail, effect.payload.WorkHelped, effect.message)
		}
	}
	if len(kinds) < 12 || making[false] < 3 {
		t.Fatal("too few kinds of workplace", len(kinds), making)
	}
}
