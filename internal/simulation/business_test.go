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
	if shopCount(b) != 4 || b.ContentVersion != latestContentVersion || len(b.Cells) != roomHeight+b.streetRows() {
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
		if kinds[k.ID] || workers[bz.Worker] || numbers[address] || door.Name != "door of the "+k.Name || door.Kind != Door ||
			b.Career(bz.Worker) != k.Job+" at the "+k.Name || !inReach(bz.Outside, door.Placement.Cell) {
			t.Fatal(bz, door, b.Career(bz.Worker))
		}
		kinds[k.ID], workers[bz.Worker], numbers[address] = true, true, true
	}
	if !restores(t, b, c) {
		t.Fatal("a town with businesses doesn't restore")
	}
	if b := townWith(t, 42, TownCustom, 9, 0, nil).town; shopCount(b) != 0 {
		t.Fatal("asked for none, got", len(b.Businesses))
	}
	if _, err := (TownSetup{Workplace: foodWorkplace, FoodCatalog: lexicon.Food, Town: TownCustom, Population: 9, Businesses: 6, BusinessesChosen: true}).NewCoordinator(Scope{"town", "main"}, 42); err == nil {
		t.Fatal("six businesses with five townsfolk to work in them")
	}
}

// Over a day, each worker gets there before opening, works until closing and
// leaves, for home or out by need (outings.go, workDone); everyone else spends their outing in the bakery or an open
// business, as the seed picks.
func TestADayAtWork(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownTown, 0, -1, nil)
	b := c.town
	atWork := map[string]int{}
	visited := map[string]bool{}
	for minute := range 11*60 + 30 {
		if r := c.Submit("town/player", spatialProposal(c, fmt.Sprint("wait-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(minute, r)
		}
		now := c.town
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
			working := (now.workplaceOf(id) != nil || now.isStaffMember(id)) && !now.offWork(id, 1) // At work, not visiting (days_off.go, staff.go).
			if !working && (now.inPlace(at, now.InteriorID) || now.businessAt(at) != nil) {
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
		if b.isWorkplace(bz) || b.offWork(bz.Worker, 1) {
			continue // Their day off (days_off.go).
		}
		// They're there for all of opening hours, except that a shop opening
		// at 7:00, when the story starts, waits on the first day's walk.
		hours := (k.Closes - k.Opens) * 60
		if k.Opens*60 <= dayStartMinute {
			hours -= manhattanDistance(b.homeOf(bz.Worker).Outside, bz.Outside) + 2
		}
		if atWork[bz.Worker] < hours || c.town.Entities[bz.Worker].Placement.Cell.FloorID == bz.FloorID {
			t.Fatal(bz.Worker, k.ID, atWork[bz.Worker], hours)
		}
	}
	// In a sized town, each chooses their outing by need (needs.go):
	// everyone who chose the bakery or a shop went in.
	chose, looked := 0, 0
	for n := 1; n <= c.town.townsfolkCount(); n++ {
		id := c.town.TownsfolkID(n)
		if o := c.town.Entities[id].Outing; strings.HasPrefix(o, seekPrefix) && visited[id] {
			looked++ // Looking for a friend where they're likely to be (seek.go).
		} else if o == b.InteriorID || c.town.businessOn(o) != nil {
			chose++
			if !visited[id] {
				t.Fatal(id, "chose", o, "but never went in")
			}
		}
	}
	if chose == 0 || len(visited) != chose+looked {
		t.Fatal(len(visited), "went in, but", chose, "chose to")
	}
	inShops := false
	for seed := range int64(10) {
		x := townWith(t, seed, TownTown, 0, -1, nil).town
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
	t.Parallel()
	const player = "town/player"
	c := townWith(t, 42, TownCustom, 9, 1, nil)
	b := c.town
	bz := &b.Businesses[0]
	name := b.kindOf(bz).Name
	if r := c.Submit(player, spatialProposal(c, "early", ActionGoInto, ActionArgs{Target: bz.FloorID})); b.kindOf(bz).Opens > 7 && (r.Status == "accepted" || !strings.Contains(r.Message, "is closed")) {
		t.Fatal(r)
	}
	for minute := 0; !c.town.openAt(&c.town.Businesses[0], c.clock.Tick()+1); minute++ {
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
	if c.town.Entities[player].Placement.Cell.FloorID != bz.FloorID {
		t.Fatal("didn't get in")
	}
	for i := range 20 {
		if c.town.Entities[bz.Worker].Placement.Cell.FloorID == bz.FloorID {
			break
		}
		c.Submit(player, spatialProposal(c, fmt.Sprint("await-", i), ActionWait, ActionArgs{}))
	}
	for i := range 20 { // Across the shop to them.
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("to-worker-", i), ActionApproach, ActionArgs{Target: bz.Worker})); r.Status != "accepted" || !r.ContinueWalk {
			break
		}
	}
	if choices, err := c.town.DialogueChoices(c.scope, player, bz.Worker); err != nil || len(choices) == 0 {
		t.Fatal("can't talk to the worker", choices, err)
	}
	if r := c.Submit(player, spatialProposal(c, "out", ActionGoOut, ActionArgs{})); r.Status != "accepted" || c.town.Entities[player].Placement.Cell != bz.Outside {
		t.Fatal(r)
	}
	if !restores(t, c.town, c) {
		t.Fatal("doesn't restore")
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
		if b.isStation(shop) || b.isWorkplace(shop) {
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
	n := len(b.Businesses)
	if b.station() != nil {
		n--
	}
	if b.workplaceEntry() != nil {
		n-- // The town's own workplace (workplace_floor.go).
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
		if !slices.ContainsFunc(b.businessList(), func(k BusinessKind) bool { return k.ID == kind }) {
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
