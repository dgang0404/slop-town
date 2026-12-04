// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestFearWaysDifferByPerson(t *testing.T) {
	modes, tell, shut := map[string]bool{}, map[bool]bool{}, map[bool]bool{}
	var calm, nervous []int
	for seed := range int64(100) {
		b := &Bakery{WorldID: "bakery", Seed: seed, ContentVersion: fearWaysVersion}
		for _, id := range []string{player, "bakery/guest", "bakery/clerk"} {
			w := b.fearWayOf(id)
			modes[w.disposal], tell[w.confides], shut[w.shutsOut] = true, true, true
			if w != b.fearWayOf(id) {
				t.Fatal("fear rerolled")
			}
			pace := map[string]int{fearAtOnce: 0, fearTonight: 1, fearNextNight: 2}[w.disposal]
			n := b.startingTrait(id, "nerves")
			if n <= calmLevel {
				calm = append(calm, pace)
			}
			if n >= focusedLevel {
				nervous = append(nervous, pace)
			}
		}
	}
	if len(modes) != 3 || len(tell) != 2 || len(shut) != 2 || mean(nervous) >= mean(calm) {
		t.Fatal("fear doesn't differ by nature and seed", modes, tell, shut, mean(nervous), mean(calm))
	}
}

func TestFearDisposalUsesTheFirstEncounterAndNight(t *testing.T) {
	const culprit = "bakery/guest"
	first := int64(minutesPerDay + 2*60) // Day two, 9:00.
	night := first + 13*60
	for _, mode := range []string{fearAtOnce, fearTonight, fearNextNight} {
		b := &Bakery{WorldID: "bakery", ContentVersion: fearWaysVersion, MinuteClock: true,
			Mystery:  &Mystery{Culprit: culprit, Weapon: "weapon", Found: true, Feared: []string{player}, FearTick: first},
			Entities: map[string]SpatialEntity{"weapon": {Kind: Item, Placement: Placement{HolderID: culprit}}}}
		for ; b.Seed < 100; b.Seed++ {
			if b.fearWayOf(culprit).disposal == mode {
				break
			}
		}
		if b.Seed == 100 {
			t.Fatal("no disposal mode", mode)
		}
		for _, tc := range []struct {
			tick int64
			want bool
		}{
			{first - 1, false}, {first, mode == fearAtOnce},
			{night - 1, mode == fearAtOnce}, {night, mode != fearNextNight},
			{night + 3*60, mode != fearNextNight}, {night + 10*60, mode == fearAtOnce},
			{night + minutesPerDay - 1, mode == fearAtOnce}, {night + minutesPerDay, true},
		} {
			if got := b.disposing(tc.tick); got != tc.want {
				t.Fatal(mode, tc.tick, got, tc.want)
			}
		}
		// Asked at 3:00, "a night later" means the coming 22:00, not the
		// following date's 22:00. At 23:00, it means tomorrow night.
		b.Mystery.FearTick = night + 5*60
		if b.disposing(b.Mystery.FearTick) != (mode != fearNextNight) {
			t.Fatal(mode, "predawn")
		}
		if !b.disposing(night + minutesPerDay) {
			t.Fatal(mode, "next night")
		}
		b.Mystery.FearTick = night + 60
		if b.disposing(b.Mystery.FearTick) != (mode != fearNextNight) {
			t.Fatal(mode, "late night")
		}
		b.Mystery.Disposed = true
		if b.disposing(night + minutesPerDay) {
			t.Fatal("disposed twice")
		}
		b.Mystery.Disposed = false
		b.Entities["weapon"] = SpatialEntity{Kind: Item, Placement: Placement{HolderID: player}}
		if b.disposing(night + minutesPerDay) {
			t.Fatal("took the investigator's weapon")
		}
	}
}

func TestFearOnsetIsSharedAndSurvivesRestart(t *testing.T) {
	c, found := untilFound(t, 1)
	if !found {
		t.Fatal("no crime")
	}
	b := c.bakery
	culprit := b.Mystery.Culprit
	if r := ask(t, c, culprit, "first-question", LastNightLine); r.Status != "accepted" {
		t.Fatal(r)
	}
	b = c.bakery
	first := b.Mystery.FearTick
	if first != c.clock.Tick() || !slices.Equal(b.Mystery.Feared, []string{player}) {
		t.Fatal(b.Mystery)
	}
	if r := ask(t, c, culprit, "repeat-question", LastNightLine); r.Status != "accepted" {
		t.Fatal(r)
	}
	b = c.bakery
	const resident = "bakery/guest"
	moveTo(b, resident, b.Entities[culprit].Placement)
	if r := c.Submit(resident, spatialProposal(c, "resident-question", ActionSpeak, ActionArgs{Target: culprit, Speech: LastNightLine})); r.Status != "accepted" {
		t.Fatal(r)
	}
	b = c.bakery
	if b.Mystery.FearTick != first || !slices.Equal(b.Mystery.Feared, []string{player, resident}) {
		t.Fatal("fear reset or duplicated", b.Mystery)
	}
	way := b.FearWayOf(culprit)
	withTraits(b, culprit, func(e *SpatialEntity) { e.Nerves, e.Warm, e.Careful = 10, 10, 10 })
	if !reflect.DeepEqual(way, b.FearWayOf(culprit)) {
		t.Fatal("fear rerolled with personality drift")
	}
	if !restores(t, b, c) {
		t.Fatal(b.Validate())
	}
	data, _ := b.Snapshot()
	restored, err := RestoreBakery(data, b.WorldID, c.clock)
	if err != nil || restored.Mystery.FearTick != first || !reflect.DeepEqual(way, restored.FearWayOf(culprit)) {
		t.Fatal("fear changed on reload", err)
	}
	withMystery(b, func(m *Mystery) { m.FearTick = c.clock.Tick() + 1 })
	data, _ = b.Snapshot()
	if _, err := RestoreBakery(data, b.WorldID, c.clock); err == nil {
		t.Fatal("future fear onset restored")
	}
	withMystery(b, func(m *Mystery) { m.FearTick = 0 })
	if b.Validate() == nil {
		t.Fatal("fear without an onset was accepted")
	}
}

func TestFearDoorsQuietAndConfiding(t *testing.T) {
	seen, tells := map[bool]bool{}, map[bool]bool{}
	for seed := int64(0); seed < 100 && (len(seen) < 2 || len(tells) < 2); seed++ {
		c, err := (BakerySetup{Practice: true, SecondTable: true, MinuteClock: true, Workplace: lexicon.Workplace, Furnishings: lexicon.Furnishings, FoodCatalog: lexicon.Food, Town: TownVillage, Difficulty: Easy}).NewCoordinator(Scope{"bakery", "main"}, seed)
		if err != nil {
			t.Fatal(err)
		}
		b := c.bakery
		culprit := b.TownsfolkID(1)
		way := b.fearWayOf(culprit)
		if seen[way.shutsOut] && tells[way.confides] {
			continue
		}
		seen[way.shutsOut], tells[way.confides] = true, true
		h := b.homeOf(culprit)
		for _, id := range h.household() {
			moveTo(b, id, Placement{Cell: h.Outside})
		}
		moveTo(b, culprit, Placement{Cell: h.Entry})
		moveTo(b, player, Placement{Cell: h.Outside})
		b.Mystery = &Mystery{Culprit: culprit, Feared: []string{player}, Found: true, FearTick: 1}
		effect := spatialEffect{entity: b.Entities[player]}
		b.letIn(player, h.Door, &effect)
		if way.shutsOut {
			if !strings.Contains(effect.message, "shuts it again") {
				t.Fatal(effect.message)
			}
		} else if effect.entity.Placement.Cell != h.Entry {
			t.Fatal("a quiet person shut out a known visitor", effect.message)
		}
		view := Observation{ObserverID: culprit}
		x := b.answer(player, view, DialogueChoice{Line: helloLine, Words: "Hello."})
		if (x.Reply == "I don't feel like talking just now.") == way.shutsOut {
			t.Fatal("quiet response", way, x)
		}
		if b.quietWith("bakery/guest", culprit, helloLine) {
			t.Fatal("quiet with someone not feared")
		}
		// Even a willing person still needs someone they trust to be awake.
		withTraits(b, culprit, func(e *SpatialEntity) { e.Trust = map[string]int{"bakery/guest": 10} })
		if b.confiding(5*60) != way.confides {
			t.Fatal("confiding didn't follow the person", way)
		}
		withTraits(b, culprit, func(e *SpatialEntity) { e.Trust = nil })
		if b.confiding(5 * 60) {
			t.Fatal("confided without a trusted person")
		}
	}
	if len(seen) != 2 || len(tells) != 2 {
		t.Fatal("only one response tested")
	}
}

func TestOlderFearRulesStayUnchanged(t *testing.T) {
	b := &Bakery{WorldID: "bakery", ContentVersion: fearWaysVersion - 1, Entities: map[string]SpatialEntity{player: {Kind: Actor}}}
	if b.fearWayOf(player) != (fearWay{fearTonight, true, true}) || b.FearWayOf(player) != nil {
		t.Fatal("older fear rules changed")
	}
}
