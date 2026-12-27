// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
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
				name = b.waresOf(bz)[len(b.waresOf(bz))-1].Name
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
