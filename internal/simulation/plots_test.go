// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// TestAPlotThroughItsSeason: player and townsperson alike take a plot, sow
// one of the town's own crops in its season, look after it, pick it in its
// harvest and carry off food; one left too long goes over (plots.go).
func TestAPlotThroughItsSeason(t *testing.T) {
	t.Parallel()
	for _, seed := range []int64{1, 2, 3} {
		c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, seed)
		if err != nil {
			t.Fatal(err)
		}
		b := c.town
		bz := b.ownPlotPlace(false)
		if bz == nil {
			t.Fatal(seed, "no allotments")
		}
		if len(b.plotOptions(b.playerID())) != 0 {
			t.Error(seed, "a plot from home")
		}
		var people []string
		for _, id := range append([]string{b.playerID()}, b.townsfolkIDs()...) {
			if len(people) < 2 && !b.isChild(id) {
				people = append(people, id)
			}
		}
		spring := b.now
		for _, id := range people {
			b.now = spring
			moveTo(b, id, Placement{Cell: bz.Entry})
			do := func(move string) spatialEffect {
				t.Helper()
				effect, fail := b.plotAction(id, move)
				if fail != nil || effect.message == "" || strings.ContainsAny(effect.message, "{}") {
					t.Fatal(seed, id, move, fail, effect.message)
				}
				if err := b.applySpatial(&Event{Scope: Scope{"town", "main"}, Tick: b.now, Kind: effect.kind, ActorID: id, Payload: effect.payload}, effect, c.clock); err != nil {
					t.Fatal(err)
				}
				return effect
			}
			do("take")
			moves := b.plotOptions(id)
			sow := slices.IndexFunc(moves, func(m string) bool { return strings.HasPrefix(m, "sow ") })
			if sow < 0 {
				t.Fatal(seed, "nothing to sow in spring", moves)
			}
			do(moves[sow])
			crop, _ := b.plotCrop(b.Entities[id].Plot.Crop)
			if crop.Kind == "grain" || crop.Sown != "spring" {
				t.Error(seed, "sowed", crop.ID)
			}
			picked, weeded, seen := 0, false, map[string]bool{}
			for ; b.now < spring+4*daysPerSeason*minutesPerDay; b.now++ {
				b.growOnPlot(id, b.Entities[id], b.now)
				if b.now%20 != 0 {
					continue
				}
				moves = b.plotOptions(id)
				season := calendarDay(townDay(b.now) - 1).Season
				if b.now%600 == 0 {
					seen[strings.TrimSpace(do("check").message)] = true
				}
				switch {
				case slices.Contains(moves, "weed"):
					do("weed")
					weeded = true
				case slices.Contains(moves, "water"):
					do("water")
				case slices.Contains(moves, "pick"):
					if !strings.Contains(crop.Harvest, season) {
						t.Error(seed, crop.ID, "picked in", season)
					}
					item := do("pick").payload.ItemID
					if e := b.Entities[item]; !e.Food || e.Placement.HolderID != id || !strings.Contains(e.Name, crop.cropName()) {
						t.Fatal(seed, "picked", e)
					}
					b.makeGone(item)
					picked++
				}
				if b.Entities[id].Plot.Crop == "" {
					break
				}
			}
			if picked < 2 || picked > 4 || !weeded || len(seen) < 3 {
				t.Error(seed, crop.ID, "picked", picked, "weeded", weeded, seen)
			}
			// Kept whole in a save.
			state := b.Entities[id].Plot
			data, _ := json.Marshal(state)
			var again AllotmentPlot
			if json.Unmarshal(data, &again) != nil || again != *state {
				t.Error(seed, "save", string(data))
			}
			// Left too long, a crop goes over and is cleared.
			e := b.Entities[id]
			p := *e.Plot
			p.HomeGarden, p.Left = HomeGarden{Crop: crop.ID, Sown: spring, Watered: spring, Ready: 100, Growth: 100}, 0
			e.Plot = &p
			b.Entities[id] = e
			if b.now = spring + 4*daysPerSeason*minutesPerDay; !slices.Contains(b.plotOptions(id), "clear") {
				t.Error(seed, crop.ID, "never goes over", b.plotOptions(id))
			}
			do("clear")
			if err := b.validPlot(id, b.Entities[id]); err != nil {
				t.Error(err)
			}
		}
		if a, z := b.Entities[people[0]].Plot.Number, b.Entities[people[1]].Plot.Number; a == z {
			t.Error(seed, "both have plot", a)
		}
	}
}

// TestABenchUnderGlass: in the greenhouse any of the plots' crops is sown in
// any season, winter too, and picked as soon as it's grown, whatever the
// weather; a bench is besides a plot (plots.go).
func TestABenchUnderGlass(t *testing.T) {
	t.Parallel()
	for _, seed := range []int64{1, 2} {
		c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, seed)
		if err != nil {
			t.Fatal(err)
		}
		b, id := c.town, c.town.playerID()
		b.now = tickAt(3*daysPerSeason+1, 9*60)
		if season := calendarDay(townDay(b.now) - 1).Season; season != "winter" {
			t.Fatal("not winter:", season)
		}
		do := func(move string) spatialEffect {
			t.Helper()
			effect, fail := b.plotAction(id, move)
			if fail != nil || effect.message == "" || strings.ContainsAny(effect.message, "{}") {
				t.Fatal(seed, move, fail, effect.message)
			}
			if err := b.applySpatial(&Event{Scope: Scope{"town", "main"}, Tick: b.now, Kind: effect.kind, ActorID: id, Payload: effect.payload}, effect, c.clock); err != nil {
				t.Fatal(err)
			}
			return effect
		}
		moveTo(b, id, Placement{Cell: b.ownPlotPlace(false).Entry})
		do("take")
		moveTo(b, id, Placement{Cell: b.ownPlotPlace(true).Entry})
		do("take")
		sows := 0
		for _, m := range b.plotOptions(id) {
			if strings.HasPrefix(m, "sow ") {
				sows++
			}
		}
		if sows != len(b.plotCrops()) {
			t.Error(seed, sows, "to sow in winter, not", len(b.plotCrops()))
		}
		crop := b.plotCrops()[0]
		do("sow " + crop.Name)
		if e := b.Entities[id]; e.Plot.Crop != "" || e.Bench.Crop != crop.ID {
			t.Error(seed, "sown in the wrong place")
		}
		start, picked := b.now, 0
		for ; b.now < start+7*minutesPerDay && b.Entities[id].Bench.Crop != ""; b.now++ {
			b.growOnPlot(id, b.Entities[id], b.now)
			if b.now%30 != 0 {
				continue
			}
			for _, m := range []string{"weed", "water", "pick"} {
				if slices.Contains(b.plotOptions(id), m) {
					if item := do(m).payload.ItemID; item != "" {
						b.makeGone(item)
						picked++
					}
					break
				}
			}
		}
		if picked < 2 {
			t.Error(seed, "picked", picked, b.Entities[id].Bench)
		}
		if err := b.validPlot(id, b.Entities[id]); err != nil {
			t.Error(err)
		}
	}
}

// TestKeenTownsfolkKeepPlots: some townsfolk, never most of them, are ones
// to keep a plot, and they walk there of their own accord on a free day.
func TestKeenTownsfolkKeepPlots(t *testing.T) {
	t.Parallel()
	c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, 1)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	keen, all := 0, 0
	for _, id := range b.townsfolkIDs() {
		if b.isChild(id) {
			continue
		}
		all++
		if b.keepsPlot(id) {
			keen++
		}
	}
	t.Log(keen, "of", all, "keen,", b.number(plotCount), "plots")
	if keen < 5 || keen > all/2 {
		t.Error(keen, "of", all, "are keen")
	}
}
