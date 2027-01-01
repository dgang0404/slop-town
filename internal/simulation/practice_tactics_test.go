// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// Guard or watch so every attack, flank and magic use comes from townsfolk.
func TestPracticeTactics(t *testing.T) {
	var steps, hides, powers int
	for _, seed := range []int64{42, 1, 2, 3, 4, 5, 6, 7, 8, 9} {
		pack := brawlPack(t)
		pack.Themes = append(pack.Themes, ThemeMagic)
		town := townWith(t, seed, TownVillage, 0, -1, pack).town
		g, err := town.StartCombatSport(5, 0)
		if err != nil {
			t.Fatal(err)
		}
		cover := 0
		for _, e := range g.town.Entities {
			if e.ProvidesCover && e.Placement.Cell.FloorID == g.town.Entities[g.town.playerID()].Placement.Cell.FloorID {
				cover++
			}
		}
		for {
			move := SportMove{Action: ActionWait}
			for _, m := range g.Moves() {
				if m.Action == ActionDefend {
					move = m
					break
				}
			}
			_, done, err := g.Play(move)
			if err != nil {
				t.Fatal(err)
			}
			if done {
				break
			}
		}
		r := g.trial
		t.Logf("seed %d, cover %d, rounds %d, winner %d, refused %d, moves %v, powers %v", seed, cover, r.Rounds, r.Winner, r.Refused, r.Moves, r.Powers)
		steps += r.Moves["flank step"]
		hides += r.Moves["hid"]
		powers += r.Moves[TrialPower]
		if r.Refused != 0 {
			t.Errorf("seed %d: %d refused moves", seed, r.Refused)
		}
		if r.Winner < 0 {
			t.Errorf("seed %d ran out of rounds", seed)
		}
	}
	if steps == 0 || hides == 0 || powers == 0 {
		t.Errorf("missing tactics: %d flank steps, %d hides, %d powers", steps, hides, powers)
	}
}

func TestPracticeCover(t *testing.T) {
	pack := brawlPack(t)
	pack.Themes = append(pack.Themes, ThemeMagic)
	town := townWith(t, 42, TownVillage, 0, -1, pack).town
	g, err := town.StartCombatSport(5, 0)
	if err != nil {
		t.Fatal(err)
	}
	b := g.town
	me := b.playerID()
	var cover SportMove
	for _, m := range g.Moves() {
		if m.Action == ActionHide {
			cover = m
			break
		}
	}
	if cover.Target == "" {
		t.Fatal("no cover beside the player")
	}
	if _, found := town.Entities[cover.Target]; found {
		t.Fatal("practice crate in town")
	}
	_, effect, fail := g.plan(cover)
	if fail != nil || effect.entity.HiddenBehind != cover.Target {
		t.Fatal("can't use cover", fail)
	}
	// Put a townsperson in the same situation and empty their shield.
	id := g.sides[0][1]
	here, there := b.Entities[me].Placement, b.Entities[id].Placement
	moveTo(b, id, here)
	moveTo(b, me, there)
	foe := ""
	for _, other := range g.sides[1] {
		if !b.nearFoe(id, other) && b.seesPerson(id, other) {
			foe = other
			break
		}
	}
	if foe == "" {
		t.Fatal("missing ranged attacker")
	}
	if _, ok := g.takeCover(id, foe); ok {
		t.Fatal("hid at full strength")
	}
	e := b.Entities[id]
	e.Fighter.Shield = 0
	if _, ok := g.takeCover(id, g.sides[1][0]); ok {
		t.Fatal("hid during melee")
	}
	if _, ok := g.takeCover(id, foe); !ok || b.Entities[id].HiddenBehind == "" {
		t.Fatal("did not use cover")
	}
	if _, ok := g.takeCover(id, foe); ok {
		t.Fatal("wasted a turn hiding twice")
	}
}

// With the crate two squares away, get into position, then hide.
// The same choice is available to somebody reacting to a fight in town.
func TestPracticeReachCover(t *testing.T) {
	pack := brawlPack(t)
	pack.Themes = append(pack.Themes, ThemeMagic)
	g, err := townWith(t, 42, TownVillage, 0, -1, pack).town.StartCombatSport(5, 0)
	if err != nil {
		t.Fatal(err)
	}
	b := g.town
	id, foe := g.sides[0][1], g.sides[1][0]
	floor := b.Entities[id].Placement.Cell.FloorID
	var crate string
	for _, key := range b.containersOn(floor) {
		if b.Entities[key].ProvidesCover {
			crate = key
			break
		}
	}
	if crate == "" {
		t.Fatal("missing crate")
	}
	mask := b.opaqueCells(floor)
	for y, row := range mask {
		for x := range row {
			from := CellPosition{FloorID: floor, X: x, Y: y}
			if !b.isFloorCell(from) || !b.outdoors(from) || x+3 >= len(row) || !mask.canSee(x, y, x+3, y) {
				continue
			}
			at := from
			valid := true
			for range 3 {
				at.X++
				if !b.isFloorCell(at) || !b.outdoors(at) || b.frontDoorway(at) || b.blockedByPeople()[at] {
					valid = false
					break
				}
			}
			if !valid {
				continue
			}
			moveTo(b, id, Placement{Cell: from})
			moveTo(b, foe, Placement{Cell: at})
			at.X--
			moveTo(b, crate, Placement{Cell: at})
			b.Entities[id].Fighter.Health = 1
			event, ok := g.takeCover(id, foe)
			if !ok || event.Kind != "actor_moved" || b.Entities[id].HiddenBehind != "" {
				t.Fatal("did not spend one turn moving", event.Kind)
			}
			if _, ok = g.takeCover(id, foe); !ok || b.Entities[id].HiddenBehind != crate {
				t.Fatal("did not hide next turn")
			}
			return
		}
	}
	t.Fatal("no clear stretch of street")
}
