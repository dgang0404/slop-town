// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"github.com/dgang0404/slop-town/internal/simulation/catalog"
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
	"testing"
)

func TestJobAssignmentUsesShiftAndEquipment(t *testing.T) {
	t.Parallel()
	setup := townCatalog(TownSetup{SecondTable: true, MinuteClock: true, Difficulty: Hard, Town: TownCustom, Population: 12,
		Furnishings: lexicon.Furnishings, FoodCatalog: lexicon.Food,
		Workplace: func(draw func(string) uint64) (catalog.Workplace, error) {
			w, err := lexicon.Workplace(draw)
			if err != nil {
				return w, err
			}
			cook := w.Jobs["baker"]
			cook.Start = 8 * 60
			cook.End = 9 * 60
			w.Jobs = map[string]catalog.Job{"cook": cook, "steward": w.Jobs["porter"]}
			w.Staff[0].Role = "cook"
			w.Staff[1].Role = "steward"
			return w, nil
		}})
	c, err := setup.NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	id := b.firstWorker("cook")
	other := b.firstWorker("steward")
	if b.Entities[id].BakingBouts != 1 || b.Entities[other].BakingBouts != 0 || !b.isBaker(id) {
		t.Fatal("experience did not follow the job")
	}
	// Start a real turn before saving. Neither fixture job title exists.
	if r := c.Submit(b.playerID(), spatialProposal(c, "shift", ActionWait, ActionArgs{})); r.Status != "accepted" {
		t.Fatal(r)
	}
	b = c.town
	data, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	b, err = RestoreTown(data, "town", c.clock)
	if err != nil {
		t.Fatal(err)
	}
	// The town starts at 07:00. Both shift boundaries apply at the minute.
	if _, s := b.shiftStation(id, 59); s != "" {
		t.Fatal("early shift", s)
	}
	if _, s := b.shiftStation(id, 60); s == "" {
		t.Fatal("missed shift start")
	}
	if _, s := b.shiftStation(id, 120); s != "" {
		t.Fatal("worked after closing", s)
	}
	tick := int64(61)
	goal, s := b.shiftStation(id, tick)
	if s != "prep" {
		t.Fatal(goal, s)
	}
	moveTo(b, id, Placement{Cell: goal})
	b.workPractice(tick)
	b.workOutcomes(tick)
	if e := b.Entities[id]; e.BakedDay == 0 || e.CoordinationPractice == 0 {
		t.Fatal("assigned cook missed production or practice")
	}
	benchID := "town/prep-bench"
	delete(b.Entities, benchID)
	if _, s := b.shiftStation(id, tick); s != "shopfront" {
		t.Fatal("expected available entrance duty", s)
	}
	if b.atPrepBench(id) || b.assignedDuty(id, "cook", tick).Action == "bake" {
		t.Fatal("used missing bench")
	}
	moveTo(b, b.playerID(), Placement{Cell: goal})
	if b.atPrepBench(b.playerID()) {
		t.Fatal("player used missing bench")
	}
	if _, s := b.shiftStation(other, tick); s != "prep" {
		t.Fatal("supply duty lost with unrelated equipment", s)
	}
	if !b.startsWithBaking("cook") || b.startsWithBaking("steward") || b.firstBakingWorker() != id {
		t.Fatal("baking still keyed to baker", b.firstBakingWorker())
	}
	if b.addressOf(id) != "Box 2, Town Post" || b.addressOf(other) != "Box 3, Town Post" {
		t.Fatal(b.addressOf(id), b.addressOf(other))
	}
	if n, handset := b.phoneLine(id); n != "201" || handset != "town/bakery-phone" {
		t.Fatal(n, handset)
	}
}

func TestBusinessPracticeNeedsStaffedEntrance(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownTown, 0, 1, nil).town
	shop := &b.Businesses[0]
	worker := shop.Worker
	tick := int64(b.kindOf(shop).Opens*60 - dayStartMinute + 1)
	moveTo(b, worker, Placement{Cell: shop.Entry})
	b.workPractice(tick)
	if b.Entities[worker].CharmTick != tick {
		t.Fatal("shop entrance duty did not train its assigned worker")
	}
	delete(b.Entities, shop.Door)
	b.workPractice(tick + minutesPerDay)
	if b.Entities[worker].CharmTick != tick {
		t.Fatal("worker practiced without the entrance")
	}
}
