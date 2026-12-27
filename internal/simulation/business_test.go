// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

// The seed gives a village one or two businesses and a town more, each a
// different kind, with its own worker and a numbered door on the street; the
// player can choose how many instead.
func TestBusinessesOnTheStreet(t *testing.T) {
	t.Parallel()
	for seed := range int64(20) {
		v := townWith(t, seed, TownVillage, 0, -1, nil).town
		if n := shopCount(v); n < 1 || n > 2 {
			t.Fatal(seed, n)
		}
		tn := townWith(t, seed, TownTown, 0, -1, nil).town
		if n := shopCount(tn); n < 2 || n > max(2, tn.Population/8) {
			t.Fatal(seed, n, tn.Population)
		}
	}
	c := townWith(t, 42, TownCustom, 30, 4, nil)
	b := c.town
	if shopCount(b) != 4 || b.ContentVersion != latestContentVersion || len(b.Cells) != b.streetPlan(b.streetStations()).height {
		t.Fatal(len(b.Businesses), len(b.Cells))
	}
	if b.station() == nil {
		t.Fatal("no station")
	}
	kinds, workers, numbers := map[string]bool{}, map[string]bool{}, map[string]bool{} // A number is unique on its own street (side_streets.go).
	for _, h := range b.Homes {
		numbers[b.Address(h.Owner)] = true
	}
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		k := b.kindOf(bz)
		door := b.Entities[bz.Door]
		address := fmt.Sprint(bz.Number, " ", b.streetNameOn(bz.Outside))
		way := "door of the "
		if b.trailSite(bz) {
			way = "gate into the " // On the trail (trail_sites.go).
		}
		staffed := bz.Worker != "" // In a town this small the hall and the shelter can have nobody free to keep them.
		if kinds[k.ID] || staffed && workers[bz.Worker] || numbers[address] || door.Name != way+k.Name || door.Kind != Door ||
			staffed && b.Career(bz.Worker) != k.Job+" at the "+k.Name || !inReach(bz.Outside, door.Placement.Cell) {
			t.Fatal(bz.Kind, address, door.Name, b.Career(bz.Worker), bz.Outside, door.Placement.Cell)
		}
		kinds[k.ID], workers[bz.Worker], numbers[address] = true, true, true
	}
	if !restores(t, b, c) {
		t.Fatal("a town with businesses doesn't restore")
	}
	if b := townWith(t, 42, TownCustom, 9, 0, nil).town; shopCount(b) != 0 {
		t.Fatal("asked for none, got", len(b.Businesses))
	}
	if _, err := (TownSetup{Workplace: lexicon.Workplace, FoodCatalog: lexicon.Food, Town: TownCustom, Population: 9, Businesses: 6, BusinessesChosen: true}).NewCoordinator(Scope{"town", "main"}, 42); err == nil {
		t.Fatal("six businesses with five townsfolk to work in them")
	}
}

// A pack can change the businesses; a bad one, or a tampered town, is rejected.
func TestBrokenBusinessIsRejected(t *testing.T) {
	t.Parallel()
	lists, err := ComposeContent([]Pack{{Ref: PackRef{"shops", 1}, Businesses: &ListEdit[BusinessKind]{Mode: ListReplace, Entries: []BusinessKind{{ID: "forge", Name: "forge", Job: "smith", Opens: 7, Closes: 15}}}}})
	if err != nil {
		t.Fatal(err)
	}
	if b := townWith(t, 42, TownCustom, 9, 1, lists).town; b.kindOf(&b.Businesses[0]).Name != "forge" {
		t.Fatal(b.Businesses)
	}
	c := townWith(t, 42, TownCustom, 30, 2, lists)
	b := c.town
	for i := range b.Businesses {
		shop := &b.Businesses[i]
		alias := "town/" + strings.ReplaceAll(b.shopName(shop), " ", "-")
		if b.notShop(shop) {
			continue
		}
		if shop.Kind != "forge" || b.businessNamed(alias) != shop || b.businessNamed(shop.FloorID) != shop {
			t.Fatal(alias, shop)
		}
	}
	if b.businessNamed("town/forge") != nil || !restores(t, b, c) {
		t.Fatalf("duplicate shops: alias %v, validation %v", b.businessNamed("town/forge"), b.Validate())
	}
	for _, bad := range []BusinessKind{{"owl", "owlery", "", 9, 17, ""}, {"night", "night market", "trader", 20, 23, ""}, {"short", "kiosk", "vendor", 9, 10, ""}} {
		if _, err := ComposeContent([]Pack{{Ref: PackRef{"bad", 1}, Businesses: &ListEdit[BusinessKind]{Entries: []BusinessKind{bad}}}}); err == nil {
			t.Fatal(bad, "was accepted")
		}
	}
	for name, breakIt := range map[string]func(*Town){
		"same worker":   func(b *Town) { b.Businesses[1].Worker = b.Businesses[0].Worker },
		"same location": func(b *Town) { b.Businesses[1].FloorID = b.Businesses[0].FloorID },
		"unknown kind":  func(b *Town) { b.Businesses[0].Kind = "spaceport" },
		"worker":        func(b *Town) { b.Businesses[0].Worker = "town/nobody" },
		"door renamed": func(b *Town) {
			d := b.Entities[b.Businesses[0].Door]
			d.Name = "door"
			b.Entities[b.Businesses[0].Door] = d
		},
		"floor plan":  func(b *Town) { b.Businesses[0].Cells[1][1].Wall = true },
		"no street":   func(b *Town) { b.Street = "" },
		"same number": func(b *Town) { b.Businesses[0].Number = b.Homes[0].Number },
	} {
		b := townWith(t, 42, TownCustom, 12, 2, nil).town
		breakIt(b)
		if b.Validate() == nil {
			t.Fatal(name, "was accepted")
		}
	}
}

// shopCount is how many businesses a town has besides the law's station.
func shopCount(b *Town) int {
	n := len(b.Businesses) - b.publicRows() - b.trailSiteCount() // The sites at the edge of town (trail_sites.go).
	if b.station() != nil {
		n--
	}
	if b.workplaceEntry() != nil {
		n-- // The town's own workplace (workplace_floor.go).
	}
	if b.hall() != nil {
		n-- // The council's (council.go).
	}
	return n
}

// Shops' floors are drawn by the seed, each its own size, with its counter
// on its marked spot; a floor that isn't what the seed draws is refused
// (shop_floor.go, full-town-cleanup.md, step 3, part 4, piece 3).
func TestShopFloorsAreDrawn(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownLarge, 0, -1, nil)
	b := c.town
	sizes := map[[2]int]bool{}
	var shop *Business
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if b.notShop(bz) {
			continue
		}
		shop = bz
		sizes[[2]int{len(bz.Cells), len(bz.Cells[0])}] = true
		if at, ok := b.shopSpot(bz, "shop-front"); !ok || b.Entities[bz.FloorID+"/counter"].Placement.Cell != at || !b.isFloorCell(at) {
			t.Fatal(bz.Kind, at, b.Entities[bz.FloorID+"/counter"].Placement)
		}
	}
	if shop == nil || len(sizes) < 2 {
		t.Fatal("every shop the same size:", sizes)
	}
	if !restores(t, b, c) {
		t.Fatal("drawn shops don't restore")
	}
	shop.Cells[1][1].Wall = !shop.Cells[1][1].Wall
	if b.validBusinesses() == nil {
		t.Fatal("a changed shop floor passed")
	}
}

// Each kind of shop has its own station, supplies and tool, from the
// catalog, and its station is for its kind of work: a library's desk for
// keeping, a barber's chair for tending, a smith's anvil for making
// (full-town-cleanup.md, step 3, part 4, piece 3).
func TestShopsHaveStationsByKind(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownLarge, 0, -1, nil)
	b := c.town
	uses := map[string]bool{}
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if b.notShop(bz) {
			continue
		}
		k := b.kindOf(bz)
		station, supplies, tool := b.Entities[bz.FloorID+"/station"], b.Entities[bz.FloorID+"/supplies"], b.Entities[bz.FloorID+"/tool"]
		if k.Station == "" || station.Kind != Bench || supplies.Kind != Container || tool.Kind != Item || !tool.Portable || tool.Placement.HolderID != bz.FloorID+"/supplies" || strings.Contains(station.Name+tool.Name, "_") {
			t.Fatal(k.ID, k.Station, station, supplies, tool)
		}
		if at, _ := b.shopSpot(bz, "station"); station.Placement.Cell != at {
			t.Fatal(k.ID, "station off its spot")
		}
		uses[k.Station] = true
		if !b.equipmentInReach(k.Station, station.Placement.Cell) || !b.equipmentInReach("supplies", supplies.Placement.Cell) {
			t.Fatal(k.ID, "its station or supplies are out of reach beside them")
		}
		for _, other := range shopStations {
			if other != k.Station && other != "bench" && b.equipmentInReach(other, station.Placement.Cell) {
				t.Fatal(k.ID, "a", k.Station, "used as a", other)
			}
		}
	}
	if len(uses) != len(shopStations) {
		t.Fatal("not every kind of station in a large town:", uses)
	}
	if !restores(t, b, c) {
		t.Fatal("shops with stations don't restore")
	}
}

// The town keeps the work of its own kinds of place: each craft's making at
// its station, checked on loading (place_work.go).
func TestTownKeepsEachPlacesWork(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownLarge, 0, -1, nil)
	b := c.town
	crafts := 0
	for kind, work := range b.PlaceWork {
		if b.publicPlace(kind) == nil && !slices.ContainsFunc(b.businessList(), func(k BusinessKind) bool { return k.ID == kind }) {
			t.Fatal("work for a kind not in town:", kind)
		}
		for _, task := range work {
			if task.Duty.Kind == "making" {
				crafts++
			}
		}
	}
	if crafts < 5 {
		t.Fatal("a large town with", crafts, "crafts at work")
	}
	if !restores(t, b, c) {
		t.Fatal("a town with its places' work doesn't restore")
	}
	for kind := range b.PlaceWork {
		work := b.PlaceWork[kind]
		work[0].Words.Verb = ""
		if b.Validate() == nil {
			t.Fatal("work without words passed")
		}
		work[0].Words.Verb = "x"
		work = append(work, work[0])
		b.PlaceWork[kind] = work
		if b.Validate() == nil {
			t.Fatal("a task twice passed")
		}
		b.PlaceWork[kind] = work[:len(work)-1]
		break
	}
	for kind, work := range b.PlaceWork { // A role with two tasks (place_work.go, piece 5).
		if len(work) < 2 {
			continue
		}
		work[1].Roles = append(slices.Clone(work[1].Roles), work[0].Roles...)
		if b.Validate() == nil {
			t.Fatal("a role with two tasks passed at", kind)
		}
		break
	}
}
