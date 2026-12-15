// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// The bread's quality draws on the baker's strength, coordination and
// intellect, and on whether they've learned the knead.
func TestBreadDrawsOnTheBakersStats(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		strength, coordination, intellect, bouts, want int
	}{
		{2, 3, 2, 0, denseBatch}, {4, 4, 4, 0, plainBatch}, {5, 5, 5, 1, goodBatch}, {8, 7, 6, 1, excellentBatch}, {8, 7, 6, 0, goodBatch},
	} {
		e := SpatialEntity{Strength: tc.strength, Coordination: tc.coordination, Intellect: tc.intellect, BakingBouts: tc.bouts}
		if got := batchQuality(e); got != tc.want {
			t.Fatal(tc, got)
		}
	}
}

// atStation puts a worker on duty at their station of the moment, at the
// first open minute of the first day, and reports the station and the tick.
func atStation(t *testing.T, b *Town, id, want string) int64 {
	t.Helper()
	door := b.Entities[b.streetDoorID()].Placement.Cell
	for tick := int64(1); tick < minutesPerDay; tick++ {
		if !b.workplaceOpen(tick) {
			continue
		}
		goal := workStation(door, tick, b.routineLeg())
		if (goal.X > door.X) != (want == "prep") {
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
func TestTheBakerBakesTheDaysBread(t *testing.T) {
	t.Parallel()
	b := fullFeelingsTown(t, 42).town
	baker := workerID(t, b, 0)
	b.now = 1
	if got := b.breadReply(baker); got != "I haven't baked today's batch yet." {
		t.Fatal(got)
	}
	tick := atStation(t, b, baker, "shopfront")
	b.workOutcomes(tick)
	if b.Entities[baker].BakedDay != 0 {
		t.Fatal("baked at the shopfront")
	}
	tick = atStation(t, b, baker, "prep")
	withTraits(b, baker, func(e *SpatialEntity) {
		e.Strength, e.Coordination, e.Intellect, e.BakingBouts, e.Pleased, e.PleasedFade = 8, 7, 6, 1, 0, 0
	})
	b.workOutcomes(tick)
	e := b.Entities[baker]
	if e.BakedDay != 1 || e.Batch != excellentBatch || e.Pleased != 1 {
		t.Fatal(e.BakedDay, e.Batch, e.Pleased)
	}
	b.now = tick
	if got := b.breadReply(baker); got != "Light and springy today, if I say so myself." {
		t.Fatal(got)
	}
	// Once a day: a weaker baker later the same day doesn't bake again.
	withTraits(b, baker, func(e *SpatialEntity) { e.Strength, e.Coordination, e.Intellect = 2, 2, 2 })
	b.workOutcomes(tick + 1)
	if b.Entities[baker].Batch != excellentBatch {
		t.Fatal("baked twice in a day")
	}
	// The next day's batch is the next day's.
	b.now = tick + minutesPerDay
	if got := b.breadReply(baker); got != "I haven't baked today's batch yet." {
		t.Fatal(got)
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
}

// Asked in play, the baker answers about the bread.
func TestAskTheBakerAboutTheBread(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c := fullFeelingsTown(t, 42)
	b := c.town
	baker, porter := workerID(t, b, 0), workerID(t, b, 1)
	at := b.Entities[baker].Placement.Cell
	for _, step := range []CellPosition{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}} {
		next := at
		next.X, next.Y = at.X+step.X, at.Y+step.Y
		if b.isFloorCell(next) && !b.Cells[next.Y][next.X].Wall {
			moveTo(b, player, Placement{Cell: next})
			break
		}
	}
	r := c.Submit(player, spatialProposal(c, "bread", ActionSpeak, ActionArgs{Target: baker, Speech: BreadLine}))
	if r.Status != "accepted" || !strings.Contains(r.Message, "I haven't baked today's batch yet.") {
		t.Fatal(r)
	}
	if r := c.Submit(player, spatialProposal(c, "bread-guest", ActionSpeak, ActionArgs{Target: porter, Speech: BreadLine})); r.Status == "accepted" {
		t.Fatal("asked the porter about the bread")
	}
}

// A porter strong enough to carry a sack of flour brings one in when the
// crate has none, once a day; a weaker porter can't.
func TestThePorterRestocksFlour(t *testing.T) {
	t.Parallel()
	for strength, restocks := range map[int]bool{flourSackWeight - 1: false, flourSackWeight: true} {
		b := fullFeelingsTown(t, 42).town
		porter := workerID(t, b, 1)
		tick := atStation(t, b, porter, "prep")
		withTraits(b, porter, func(e *SpatialEntity) { e.Strength = strength })
		b.workOutcomes(tick)
		if b.Entities["town/flour-day-1"].Kind != "" {
			t.Fatal("restocked while the crate still had flour")
		}
		holder := b.SupplyHolder
		moveTo(b, "town/flour", Placement{Cell: b.Entities[holder].Placement.Cell})
		b.workOutcomes(tick)
		sack := b.Entities["town/flour-day-1"]
		if (sack.Kind == Item) != restocks || (restocks && (sack.Placement.HolderID != holder || sack.Weight != flourSackWeight)) {
			t.Fatal(strength, sack)
		}
		if restocks {
			moveTo(b, "town/flour-day-1", Placement{Cell: b.Entities[holder].Placement.Cell})
			b.workOutcomes(tick + 1)
			if len(b.Entities) != len(fullFeelingsTown(t, 42).town.Entities)+1 {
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
			b.Entities["town/flour-day-x"] = SpatialEntity{Name: "sack of flour", Kind: Item, Portable: true, Weight: flourSackWeight, Placement: Placement{HolderID: b.SupplyHolder}}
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
