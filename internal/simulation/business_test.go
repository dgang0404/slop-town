// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
	"strings"
	"testing"
)

// The seed gives a village one or two businesses and a town more, each a
// different kind, with its own worker and a numbered door on the street; the
// player can choose how many instead.
func TestBusinessesOnTheStreet(t *testing.T) {
	for seed := range int64(20) {
		v := townWith(t, seed, TownVillage, 0, -1, nil).bakery
		if n := len(v.Businesses); n < 1 || n > 2 {
			t.Fatal(seed, n)
		}
		tn := townWith(t, seed, TownTown, 0, -1, nil).bakery
		if n := len(tn.Businesses); n < 2 || n > max(2, tn.Population/8) {
			t.Fatal(seed, n, tn.Population)
		}
	}
	c := townWith(t, 42, TownCustom, 30, 4, nil)
	b := c.bakery
	if len(b.Businesses) != 4 || b.ContentVersion != latestContentVersion || len(b.Cells) != bakeryHeight+(len(b.Homes)+4+1)/2 {
		t.Fatal(len(b.Businesses), len(b.Cells))
	}
	kinds, workers, numbers := map[string]bool{}, map[string]bool{}, map[int]bool{}
	for _, h := range b.Homes {
		numbers[h.Number] = true
	}
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		k := b.kindOf(bz)
		door := b.Entities[bz.Door]
		if kinds[k.ID] || workers[bz.Worker] || numbers[bz.Number] || door.Name != "door of the "+k.Name || door.Kind != Door ||
			b.Career(bz.Worker) != k.Job+" at the "+k.Name || bz.Outside.Y != door.Placement.Cell.Y {
			t.Fatal(bz, door, b.Career(bz.Worker))
		}
		kinds[k.ID], workers[bz.Worker], numbers[bz.Number] = true, true, true
	}
	if !restores(t, b, c) {
		t.Fatal("a town with businesses doesn't restore")
	}
	if b := townWith(t, 42, TownCustom, 9, 0, nil).bakery; len(b.Businesses) != 0 {
		t.Fatal("asked for none, got", len(b.Businesses))
	}
	if _, err := (BakerySetup{SecondTable: true, MinuteClock: true, Workplace: lexicon.Workplace, Furnishings: lexicon.Furnishings, FoodCatalog: lexicon.Food, Town: TownCustom, Population: 9, Businesses: 6, BusinessesChosen: true}).NewCoordinator(Scope{"bakery", "main"}, 42); err == nil {
		t.Fatal("six businesses with five townsfolk to work in them")
	}
}

// Over a day, each worker gets there before opening, works until closing and
// goes home; everyone else spends their outing in the bakery or an open
// business, as the seed picks.
func TestADayAtWork(t *testing.T) {
	c := townWith(t, 42, TownTown, 0, -1, nil)
	b := c.bakery
	atWork := map[string]int{}
	visited := map[string]bool{}
	for minute := range 11*60 + 30 {
		if r := c.Submit("bakery/player", spatialProposal(c, fmt.Sprint("wait-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(minute, r)
		}
		now := c.bakery
		for i := range now.Businesses {
			bz := &now.Businesses[i]
			if now.Entities[bz.Worker].Placement.Cell.FloorID == bz.FloorID {
				atWork[bz.Worker]++
				if now.ClockMinute(c.clock.Tick()) >= int64(now.kindOf(bz).Closes*60)+1 {
					t.Fatal(bz.Worker, "is still at work after closing at minute", minute)
				}
			}
		}
		for n := 1; n <= now.townsfolkCount(); n++ {
			id := now.TownsfolkID(n)
			at := now.Entities[id].Placement.Cell
			if now.workplaceOf(id) == nil && (now.inPlace(at, now.InteriorID) || now.businessAt(at) != nil) {
				visited[id] = true
			}
		}
		if minute%60 == 0 && !restores(t, now, c) {
			t.Fatal("doesn't restore at minute", minute)
		}
	}
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		k := b.kindOf(bz)
		// They're there for all of opening hours, except that a shop opening
		// at 7:00, when the story starts, waits on the first day's walk.
		hours := (k.Closes - k.Opens) * 60
		if k.Opens*60 <= dayStartMinute {
			hours -= manhattanDistance(b.homeOf(bz.Worker).Outside, bz.Outside) + 2
		}
		if atWork[bz.Worker] < hours || !c.bakery.atHome(c.bakery.Entities[bz.Worker].Placement.Cell) {
			t.Fatal(bz.Worker, k.ID, atWork[bz.Worker], hours)
		}
	}
	// From needsVersion, each chooses their outing by need (needs.go):
	// everyone who chose the bakery or a shop went in.
	chose := 0
	for n := 1; n <= c.bakery.townsfolkCount(); n++ {
		id := c.bakery.TownsfolkID(n)
		if o := c.bakery.Entities[id].Outing; o == b.InteriorID || c.bakery.businessOn(o) != nil {
			chose++
			if !visited[id] {
				t.Fatal(id, "chose", o, "but never went in")
			}
		}
	}
	if chose == 0 || len(visited) != chose {
		t.Fatal(len(visited), "went in, but", chose, "chose to")
	}
	inShops := false
	for seed := range int64(10) {
		x := townWith(t, seed, TownTown, 0, -1, nil).bakery
		for n := 1; n <= x.townsfolkCount(); n++ {
			if place, _, _ := x.outingPlan(x.TownsfolkID(n), 1); x.workplaceOf(x.TownsfolkID(n)) == nil && place != x.InteriorID {
				inShops = true
			}
		}
	}
	if !inShops {
		t.Fatal("nobody ever visits a business")
	}
}

// The player goes into an open business by the same command as the bakery,
// meets whoever works there, and goes out again; out of hours it's closed.
func TestGoingIntoABusiness(t *testing.T) {
	const player = "bakery/player"
	c := townWith(t, 42, TownCustom, 9, 1, nil)
	b := c.bakery
	bz := &b.Businesses[0]
	name := b.kindOf(bz).Name
	if r := c.Submit(player, spatialProposal(c, "early", ActionGoInto, ActionArgs{Target: bz.FloorID})); b.kindOf(bz).Opens > 7 && (r.Status == "accepted" || !strings.Contains(r.Message, "is closed")) {
		t.Fatal(r)
	}
	for minute := 0; !c.bakery.openAt(&c.bakery.Businesses[0], c.clock.Tick()+1); minute++ {
		c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", minute), ActionWait, ActionArgs{}))
	}
	for i := range 40 {
		r := c.Submit(player, spatialProposal(c, fmt.Sprint("in-", i), ActionGoInto, ActionArgs{Target: bz.FloorID}))
		if r.Status != "accepted" {
			t.Fatal(i, r)
		}
		if r.Message == "You go into the "+name+"." {
			break
		}
	}
	if c.bakery.Entities[player].Placement.Cell.FloorID != bz.FloorID {
		t.Fatal("didn't get in")
	}
	for i := range 20 {
		if c.bakery.Entities[bz.Worker].Placement.Cell.FloorID == bz.FloorID {
			break
		}
		c.Submit(player, spatialProposal(c, fmt.Sprint("await-", i), ActionWait, ActionArgs{}))
	}
	if choices, err := c.bakery.DialogueChoices(c.scope, player, bz.Worker); err != nil || len(choices) == 0 {
		t.Fatal("can't talk to the worker", choices, err)
	}
	if r := c.Submit(player, spatialProposal(c, "out", ActionGoOut, ActionArgs{})); r.Status != "accepted" || c.bakery.Entities[player].Placement.Cell != bz.Outside {
		t.Fatal(r)
	}
	if !restores(t, c.bakery, c) {
		t.Fatal("doesn't restore")
	}
}

// A pack can change the businesses; a bad one, or a tampered town, is rejected.
func TestBrokenBusinessIsRejected(t *testing.T) {
	lists, err := ComposeContent([]Pack{{Ref: PackRef{"shops", 1}, Businesses: &ListEdit[BusinessKind]{Mode: ListReplace, Entries: []BusinessKind{{"forge", "forge", "smith", 7, 15}}}}})
	if err != nil {
		t.Fatal(err)
	}
	if b := townWith(t, 42, TownCustom, 9, 1, lists).bakery; b.kindOf(&b.Businesses[0]).Name != "forge" {
		t.Fatal(b.Businesses)
	}
	c := townWith(t, 42, TownCustom, 30, 2, lists)
	b := c.bakery
	for i := range b.Businesses {
		shop := &b.Businesses[i]
		alias := "bakery/" + strings.ReplaceAll(b.shopName(shop), " ", "-")
		if shop.Kind != "forge" || b.businessNamed(alias) != shop || b.businessNamed(shop.FloorID) != shop {
			t.Fatal(alias, shop)
		}
	}
	if b.businessNamed("bakery/forge") != nil || !restores(t, b, c) {
		t.Fatalf("duplicate shops: alias %v, validation %v", b.businessNamed("bakery/forge"), b.Validate())
	}
	for _, bad := range []BusinessKind{{"owl", "owlery", "", 9, 17}, {"night", "night market", "trader", 20, 23}, {"short", "kiosk", "vendor", 9, 10}} {
		if _, err := ComposeContent([]Pack{{Ref: PackRef{"bad", 1}, Businesses: &ListEdit[BusinessKind]{Entries: []BusinessKind{bad}}}}); err == nil {
			t.Fatal(bad, "was accepted")
		}
	}
	for name, breakIt := range map[string]func(*Bakery){
		"same worker":   func(b *Bakery) { b.Businesses[1].Worker = b.Businesses[0].Worker },
		"same location": func(b *Bakery) { b.Businesses[1].FloorID = b.Businesses[0].FloorID },
		"unknown kind":  func(b *Bakery) { b.Businesses[0].Kind = "spaceport" },
		"worker":        func(b *Bakery) { b.Businesses[0].Worker = "bakery/baker" },
		"door renamed": func(b *Bakery) {
			d := b.Entities[b.Businesses[0].Door]
			d.Name = "door"
			b.Entities[b.Businesses[0].Door] = d
		},
		"floor plan":  func(b *Bakery) { b.Businesses[0].Cells[1][1].Wall = true },
		"older town":  func(b *Bakery) { b.ContentVersion = outingVersion },
		"no street":   func(b *Bakery) { b.Street = "" },
		"same number": func(b *Bakery) { b.Businesses[0].Number = b.Homes[0].Number },
	} {
		b := townWith(t, 42, TownCustom, 12, 2, nil).bakery
		breakIt(b)
		if b.Validate() == nil {
			t.Fatal(name, "was accepted")
		}
	}
}
