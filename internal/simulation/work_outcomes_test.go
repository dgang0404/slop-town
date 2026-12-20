// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"testing"
)

// Compare identical rolls before and after training, including natural misses.
func TestTheBatchDrawsOnTheWorkersStats(t *testing.T) {
	b := villageAt(t, Easy, stockedSeed(t)).town
	id := workerID(t, b, 0)
	d := b.WorkJobs[b.role(id)].Prep
	totals := []int{}
	for _, level := range []int{2, 5, 8} {
		e := b.Entities[id]
		e.Strength, e.Coordination, e.Intellect = level, level, level
		b.Entities[id] = e
		total := 0
		for tick := int64(1); tick < 300; tick++ {
			total += b.workCheck(id, d, tick, traitMiddle, 0)
		}
		totals = append(totals, total)
	}
	if totals[0] >= totals[1] || totals[1] >= totals[2] {
		t.Fatal(totals)
	}
}

// atStation puts a worker on duty at their station of the moment, at the
// first open minute of their first working day, and reports the station and the tick.
func atStation(t *testing.T, b *Town, id, want string) int64 {
	t.Helper()
	for tick := int64(1); tick < weekLength*minutesPerDay; tick++ {
		if !b.workplaceOpen(tick) || b.offWork(id, townDay(tick)) {
			continue
		}
		goal, station := b.shiftStation(id, tick)
		if station != want {
			continue
		}
		moveTo(b, id, Placement{Cell: goal})
		withTraits(b, id, func(e *SpatialEntity) { e.Seated, e.Fatigue = false, 0 })
		if got := b.onDutyAt(id, tick); got != want {
			t.Fatal(got)
		}
		return tick
	}
	t.Fatal("no open minute at the station")
	return 0
}

// The baker bakes once a town day at the prep bench, an excellent batch
// pleases them, and anyone can ask how it came out.
func TestTheWorkerMakesTheDaysBatch(t *testing.T) {
	t.Parallel()
	b := fullFeelingsTown(t, stockedSeed(t)).town
	baker := workerID(t, b, 0)
	b.now = 1
	if got := b.goodsReply(baker); got != "I haven't finished today's work yet." {
		t.Fatal(got)
	}
	tick := atStation(t, b, baker, "shopfront")
	b.workOutcomes(tick)
	if b.Entities[baker].BakedDay != 0 {
		t.Fatal("baked at the shopfront")
	}
	tick = atStation(t, b, baker, "prep")
	withTraits(b, baker, func(e *SpatialEntity) {
		e.Strength, e.Coordination, e.Intellect, e.MakingBouts, e.Pleased, e.PleasedFade = 8, 7, 6, 1, 0, 0
	})
	duty := b.assignedDuty(baker, b.role(baker), tick)
	want := max(denseBatch, b.workCheck(baker, duty, tick, b.effort(baker, tick, ""), b.focus(baker, tick))-1)
	b.workOutcomes(tick)
	e := b.Entities[baker]
	if e.BakedDay != townDay(tick) || e.Batch != want || (e.Pleased == 1) != (want == excellentBatch) {
		t.Fatal(e.BakedDay, e.Batch, e.Pleased)
	}
	b.now = tick
	if got := b.goodsReply(baker); got == "" || (got == "My best work in ages, if I say so myself.") != (want == excellentBatch) {
		t.Fatal(got)
	}
	// Once a day: a weaker baker later the same day doesn't bake again.
	withTraits(b, baker, func(e *SpatialEntity) { e.Strength, e.Coordination, e.Intellect = 2, 2, 2 })
	b.workOutcomes(tick + 1)
	if b.Entities[baker].Batch != want {
		t.Fatal("baked twice in a day")
	}
	// The next day's batch is the next day's.
	b.now = tick + minutesPerDay
	if got := b.goodsReply(baker); got != "I haven't finished today's work yet." {
		t.Fatal(got)
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
}

// A porter strong enough to carry a sack of flour brings one in when the
// crate has none, once a day; a weaker porter can't.
func TestThePorterRestocksFlour(t *testing.T) {
	t.Parallel()
	weight := fullFeelingsTown(t, stockedSeed(t)).town.stockWeight()
	for strength, restocks := range map[int]bool{weight - 1: false, weight: true} {
		b := fullFeelingsTown(t, stockedSeed(t)).town
		porter := workerID(t, b, 1)
		tick := atStation(t, b, porter, "prep")
		withTraits(b, porter, func(e *SpatialEntity) { e.Strength = strength })
		b.workOutcomes(tick)
		if b.Entities["town/stock-day-1"].Kind != "" {
			t.Fatal("restocked while the crate still had flour")
		}
		holder := b.SupplyHolder
		moveTo(b, "town/stock", Placement{Cell: b.Entities[holder].Placement.Cell})
		b.workOutcomes(tick)
		sack := b.Entities["town/stock-day-1"]
		if (sack.Kind == Item) != restocks || (restocks && (sack.Placement.HolderID != holder || sack.Weight != weight)) {
			t.Fatal(strength, sack)
		}
		if restocks {
			moveTo(b, "town/stock-day-1", Placement{Cell: b.Entities[holder].Placement.Cell})
			b.workOutcomes(tick + 1)
			if len(b.Entities) != len(fullFeelingsTown(t, stockedSeed(t)).town.Entities)+1 {
				t.Fatal("restocked twice in a day")
			}
		}
		if err := b.Validate(); err != nil {
			t.Fatal(err)
		}
	}
}

// A save with impossible work is rejected.
func TestBrokenWorkIsRejected(t *testing.T) {
	t.Parallel()
	for name, breakIt := range map[string]func(*Town){
		"batch without a day": func(b *Town) { withTraits(b, workerID(t, b, 0), func(e *SpatialEntity) { e.Batch = goodBatch }) },
		"batch too good":      func(b *Town) { withTraits(b, workerID(t, b, 0), func(e *SpatialEntity) { e.BakedDay, e.Batch = 1, 5 }) },
		"baking spoon": func(b *Town) {
			withTraits(b, b.startingUtensilID(), func(e *SpatialEntity) { e.BakedDay, e.Batch = 1, 2 })
		},
		"odd sack": func(b *Town) {
			b.Entities["town/stock-day-x"] = SpatialEntity{Name: b.Stock.Name, Kind: Item, Portable: true, Weight: b.stockWeight(), Placement: Placement{HolderID: b.SupplyHolder}}
		},
	} {
		b := fullFeelingsTown(t, 42).town
		if err := b.Validate(); err != nil {
			t.Fatal("the unbroken town was refused:", err)
		}
		breakIt(b)
		if err := b.Validate(); err == nil {
			t.Fatal(name, "was accepted")
		}
	}
}
