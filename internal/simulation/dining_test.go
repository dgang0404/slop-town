// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// diningPlace is where a town eats out: its restaurant's kind, or the kind of
// dining room it has, and the place.
func diningPlace(b *Town) (string, *Business) {
	for i := range b.Businesses {
		if bz := &b.Businesses[i]; !b.isWorkplace(bz) && (bz.Kind == restaurantKind || diningRoomKind(bz.Kind)) {
			return bz.Kind, bz
		}
	}
	if b.DiningHost != "" {
		return hostedDining, b.businessOn(b.DiningHost)
	}
	return "", nil
}

// TestEveryBigTownHasSomewhereToDine: one place each, of all four sorts over
// the seeds; the pavilion only by open ground, the host a workplace with
// people enough and no food of its own; a table in each, and meals to buy.
func TestEveryBigTownHasSomewhereToDine(t *testing.T) {
	t.Parallel()
	found := map[string]int{}
	for seed := int64(1); seed <= 40; seed++ {
		c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, seed)
		if err != nil {
			t.Fatal(err)
		}
		b := c.town
		n := 0
		for i := range b.Businesses {
			if k := b.Businesses[i].Kind; !b.isWorkplace(&b.Businesses[i]) && (k == restaurantKind || diningRoomKind(k)) {
				n++
			}
		}
		if b.DiningHost != "" {
			n++
		}
		if b.InteriorKind == restaurantKind {
			n++
		}
		if n != 1 {
			t.Fatal("seed", seed, "has", n)
		}
		kind, bz := diningPlace(b)
		found[kind]++
		if bz == nil {
			continue // The player's workplace is the restaurant.
		}
		if !b.hasTable(bz.FloorID) || b.onTrail(bz.Outside) || b.notShop(bz) {
			t.Fatal("seed", seed, kind, bz)
		}
		if kind == pavilionKind && !b.StreetShape.roundOpen() {
			t.Fatal("seed", seed, "a pavilion with no open ground")
		}
		if kind == hostedDining && len(staffOf(bz)) < 3 {
			t.Fatal("seed", seed, "a dining room in a workplace of", len(staffOf(bz)))
		}
		meals := 0
		for _, w := range b.waresOf(bz) {
			if w.Food && !w.Drink {
				meals++
			}
		}
		if meals < 2 {
			t.Fatal("seed", seed, kind, "meals", meals)
		}
		if err := b.Validate(); err != nil {
			t.Fatal("seed", seed, err)
		}
	}
	t.Log(found)
	for _, kind := range []string{restaurantKind, manorKind, pavilionKind, hostedDining} {
		if found[kind] == 0 {
			t.Fatal("no town with", kind, found)
		}
	}
	if kind, _ := diningPlace(townOf(t, 42, TownVillage, 0, nil).town); diningRoomKind(kind) || kind == hostedDining {
		t.Fatal("a village has", kind)
	}
}

// TestAMealInTheDiningRoom: at each sort of dining room, food is put out at
// opening, a customer buys a plate and eats it, and the look says where they
// are. In the rain the pavilion serves nobody, and says why.
func TestAMealInTheDiningRoom(t *testing.T) {
	t.Parallel()
	for _, want := range []string{manorKind, pavilionKind, hostedDining} {
		t.Run(want, func(t *testing.T) {
			t.Parallel()
			var c *Coordinator
			var bz *Business
			for seed := int64(1); seed <= 60 && bz == nil; seed++ {
				made, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, seed)
				if err != nil {
					t.Fatal(err)
				}
				if kind, at := diningPlace(made.town); kind == want {
					c, bz = made, at
				}
			}
			if bz == nil {
				t.Fatal("no town with one")
			}
			b := c.town
			// A minute it's open and dry, on some day soon.
			open := int64(-1)
			for day := int64(1); day < 30 && open < 0; day++ {
				if tick := tickAt(day, int64(b.kindOf(bz).Opens*60)); b.shopOpen(bz, tick) {
					open = tick
				}
			}
			if open < 0 {
				t.Fatal("never open")
			}
			b.now = open
			b.shopRounds(open)
			player := b.playerID()
			for _, id := range []string{player, bz.Worker} {
				e := b.Entities[id]
				e.Placement = Placement{Cell: bz.Entry}
				e.Money = 1000
				b.Entities[id] = e
			}
			words := b.forSaleWords(bz.Entry, open)
			line := b.diningLine(bz, open)
			t.Log(b.shopName(bz), "|", line, "|", words)
			if words == "" || (line == "") != (want == manorKind) {
				t.Fatal("nothing to see")
			}
			name := b.waresOf(bz)[0].Name
			if want == hostedDining {
				wares := b.waresOf(bz) // The place's own come first.
				name = wares[slices.IndexFunc(wares, func(w catalog.Ware) bool { return w.Kind == manorKind })].Name
			}
			if !strings.Contains(words, name) || len(b.stockOf(bz)[name]) == 0 {
				t.Fatal("no", name, "in", words)
			}
			plate := b.stockOf(bz)[name][0]
			if _, failure := b.buy(player, b.Entities[player], plate); failure != nil && b.staffedNow(bz) {
				t.Fatal(failure)
			}
			if want != pavilionKind {
				return
			}
			wet := int64(-1)
			for tick := open; tick < open+30*minutesPerDay && wet < 0; tick += 30 {
				if slices.Contains([]string{"rain", "snow"}, b.weatherAt(tick)) && b.ClockMinute(tick) >= int64(b.kindOf(bz).Opens*60) && b.ClockMinute(tick) < int64(b.kindOf(bz).Closes*60) {
					wet = tick
				}
			}
			if wet < 0 || b.shopOpen(bz, wet) || b.forSaleWords(bz.Entry, wet) != "" || b.diningLine(bz, wet) == line {
				t.Fatal("served in the rain", wet)
			}
		})
	}
}

// TestTheMenuFollowsTheTown: a dining room's board has only what's in season
// or keeps, changes through the year, clears yesterday's dishes, and loses
// the fresh ones when the delivery never comes. A vegan town's has no dairy.
func TestTheMenuFollowsTheTown(t *testing.T) {
	t.Parallel()
	boards, freshCut := 0, false
	for seed := int64(1); seed <= 8; seed++ {
		c, err := fullTown(TownSetup{Town: TownLarge, Vegan: seed == 2}).NewCoordinator(Scope{"town", "main"}, seed)
		if err != nil {
			t.Fatal(err)
		}
		b := c.town
		_, bz := diningPlace(b)
		if bz == nil {
			continue
		}
		seen := map[string]bool{}
		for season := range int64(4) {
			day := season*daysPerSeason + 2
			var names []string
			for _, crop := range b.menuOf(bz, day) {
				names = append(names, crop.Dish.Name)
				if !cropInStore(crop, calendarDay(day-1).Season) {
					t.Fatal(seed, crop.Name, "out of season")
				}
			}
			if len(names) == 0 {
				t.Fatal("seed", seed, "nothing in", calendarDay(day-1).Season)
			}
			seen[strings.Join(names, ", ")] = true
			t.Log(seed, b.Setting, b.climate(), calendarDay(day-1).Season, b.shopName(bz), names)
		}
		if len(seen) > 1 {
			boards++
		}
		if seed == 2 {
			for _, w := range b.waresOf(bz) {
				for _, no := range []string{"cream", "butter", "honey"} {
					if strings.Contains(w.Name, no) {
						t.Fatal("a vegan town serves", w.Name)
					}
				}
				if strings.Contains(w.Name, "cheese") && !strings.Contains(w.Name, "nut cheese") {
					t.Fatal("a vegan town serves", w.Name)
				}
			}
		}
		// Today's board put out, then the same with nothing delivered.
		day := int64(2)
		for b.rainedOff(bz, tickAt(day, 12*60)) {
			day++
		}
		b.now = tickAt(day, 12*60)
		b.wipeMenu(bz, day)
		for _, w := range b.waresOf(bz) {
			if b.onMenu(bz, w, day) {
				b.putOut(bz, w, 1)
			}
		}
		fresh := 0
		for _, crop := range b.menuOf(bz, day) {
			if len(b.stockOf(bz)[crop.Dish.Name]) == 0 {
				t.Fatal("not put out:", crop.Dish.Name)
			}
			if crop.Keeps < cropKeepsThrough {
				fresh++
			}
		}
		b.Shortages = append(b.Shortages, Shortage{Floor: bz.FloorID, Day: day, Goods: "crate of vegetables", Other: "x"})
		b.wipeMenu(bz, day)
		for _, crop := range b.Crops {
			if crop.Keeps < cropKeepsThrough && len(b.stockOf(bz)[crop.Dish.Name]) > 0 {
				t.Fatal("still serving", crop.Dish.Name)
			}
		}
		freshCut = freshCut || fresh > 0
		if line := b.diningLine(bz, b.now); !strings.Contains(line, "crate of vegetables") {
			t.Fatal(line)
		}
		if err := b.Validate(); err != nil {
			t.Fatal(err)
		}
	}
	if boards == 0 || !freshCut {
		t.Fatal("the board never changes:", boards, freshCut)
	}
}
