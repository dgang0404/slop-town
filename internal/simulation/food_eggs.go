// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"strings"
)

// Food eggs (docs/plans/food-and-sleep.md, step 2; the owner's decisions of
// 9 December 2026, and Phase 6's Wholesome Whimsy supply). In a sized
// town the base game's food is laid, not grown or butchered: the
// street's laying coop holds a few hens, a cow and a pig, and every morning
// they lay food eggs. A hen's egg holds chicken nuggets, a cow's a hamburger,
// a pig's rashers of bacon. Food is meant to be easy: the coop fills again
// each morning up to what it holds, anyone can take from it, the player's
// pantry starts with a few, and eating an egg is cracking it open. Different
// foods doing different things is for a foodie pack, not the foundation.
// The names and what's inside come from the catalog.
const (
	layingMinute = 6 * 60 // The coop's eggs are laid by six in the morning.
)

// Seeded: each draws its own (seeded_number.go).
var (
	pantryEggs = seededNumber{"pantry eggs", 2, 4} // What the player's pantry starts with.
)

// layers are the coop's animals, each with the egg it lays: the catalog
// names the egg (“nugget egg”) and what's inside it (“chicken nuggets”).
var layers = []string{"hen", "cow", "pig"}

var foodEggPhraseIDs = []string{"coop-name", "coop-detail", "eat-egg", "egg-detail", "journal-outcome-verb-egg"}

func init() {
	for _, animal := range layers {
		foodEggPhraseIDs = append(foodEggPhraseIDs, "egg-name-"+animal, "egg-inside-"+animal)
	}
}

var eggFallback = map[string][2]string{
	"hen": {"nugget egg", "chicken nuggets"},
	"cow": {"hamburger egg", "a hamburger"},
	"pig": {"bacon egg", "rashers of bacon"},
}

func (b *Town) laysEggs() bool { return true }

func (b *Town) eggName(kind string) string {
	if name, _, ok := eggDish(kind); ok { // egg_kinds.go
		return b.phrase("egg-name-"+strings.ReplaceAll(kind, "/", "-"), name)
	}
	return b.phrase("egg-name-"+kind, eggFallback[kind][0])
}

func (b *Town) eggInside(kind string) string {
	if _, inside, ok := eggDish(kind); ok {
		return b.phrase("egg-inside-"+strings.ReplaceAll(kind, "/", "-"), inside)
	}
	return b.phrase("egg-inside-"+kind, eggFallback[kind][1])
}

func (b *Town) coopID() string { return url.PathEscape(b.WorldID) + "/laying-coop" }

// coopHolds is how many eggs the coop holds when full: enough for everyone
// in town, and a few to spare.
func (b *Town) coopHolds() int { return max(b.Population, len(tableRoles)) + 2 }

// addFood stocks a new town: the laying coop on the street, beside the food
// stand, with the first morning's eggs, and a few eggs in the player's pantry.
func (b *Town) addFood() {
	if !b.laysEggs() || b.StreetID == "" {
		return
	}
	stand := b.Entities[url.PathEscape(b.WorldID)+"/food-stand"]
	rows := int64(b.streetRows())
	if stand.Kind != Container || rows < 2 {
		return
	}
	plan := b.streetPlan(b.streetStations())
	row := int64(plan.stationOf(stand.Placement.Cell))
	for _, step := range []int64{1, -1, 2, -2} {
		r := row + step
		if r >= 0 && r < rows-1 { // Not the last row of homes, graveyard or none (graveyard.go).
			row = r
			break
		}
	}
	b.Entities[b.coopID()] = SpatialEntity{Name: b.phrase("coop-name", "laying coop"), Kind: Container, Open: true,
		Placement:   Placement{Cell: plan.stationSquare(int(row))},
		CloseDetail: b.coopDetail()} // egg_kinds.go
	b.addLarders() // meals.go
	b.layEggs(0)
	if store := b.homeLarder(); store != "" && !b.eatsMeals() { // In a sized town, stocked with the rest (meals.go).
		for n := range b.number(pantryEggs) {
			b.newEgg(fmt.Sprintf("%s/pantry-egg-%d", url.PathEscape(b.WorldID), n), layers[seededSample(b.Seed, "pantry-egg", uint64(n))%uint64(len(layers))], store)
		}
	}
}

// homeLarder is where the player's home keeps food (meals.go).
func (b *Town) homeLarder() string {
	h := b.ownHome()
	if h == nil {
		return ""
	}
	return b.larderOn(h.FloorID)
}

// layEggs fills the coop up to what it holds, once each morning.
func (b *Town) layEggs(tick int64) {
	if !b.laysEggs() || b.Entities[b.coopID()].Kind != Container {
		return
	}
	day := townDay(tick)
	if b.LaidDay >= day || (tick > 0 && b.ClockMinute(tick) < layingMinute) {
		return
	}
	b.LaidDay = day
	if b.eatsMeals() {
		b.stockLarders(day) // Every home's larder too (meals.go).
	}
	held := 0
	for _, e := range b.Entities {
		if e.Placement.HolderID == b.coopID() {
			held++
		}
	}
	if b.eggKindsOn() {
		b.layKinds(day, b.coopHolds()-held) // egg_kinds.go
		return
	}
	for n := range b.coopHolds() - held {
		animal := layers[seededSample(b.Seed, fmt.Sprintf("laid/%d", day), uint64(n))%uint64(len(layers))]
		b.newEgg(fmt.Sprintf("%s/egg-%d-%d", url.PathEscape(b.WorldID), day, n), animal, b.coopID())
	}
}

func (b *Town) newEgg(id, animal, holder string) {
	if !strings.Contains(animal, "/") {
		animal = b.eggKind(id, animal) // In a sized town, “animal/dish” (egg_kinds.go).
	}
	b.Entities[id] = SpatialEntity{Name: b.eggName(animal), Kind: Item, Portable: true, Food: true, Egg: animal,
		Placement: Placement{HolderID: holder}, CloseDetail: b.fillPhrase("egg-detail", "smooth and warm, smelling faintly of "+b.eggInside(animal),
			map[string]string{"inside": b.eggInside(animal)})}
}

// eatLine is what eating says: an egg is cracked open first.
func (b *Town) eatLine(item SpatialEntity) string {
	if item.Egg != "" && b.laysEggs() {
		inside := b.eggInside(item.Egg)
		return b.fillPhrase("eat-egg", "You crack open the "+item.Name+" and eat the "+inside+" inside.",
			map[string]string{"name": item.Name, "inside": inside})
	}
	if item.Drink {
		line := b.fillPhrase("drink-done", "You drink the "+item.Name+".", map[string]string{"name": item.Name})
		if looseningDrink(item) {
			line += " " + b.merryLine()
		}
		return line
	}
	return b.fillPhrase("eat-done", "You eat the "+item.Name+".", map[string]string{"name": item.Name})
}

// validEgg checks an egg: food, from an animal that lays, in a sized town.
func (b *Town) validEgg(id string, e SpatialEntity) error {
	if e.Egg != "" && (!b.laysEggs() || !e.Food || !b.validEggKind(e.Egg)) {
		return fmt.Errorf("invalid egg %q", id)
	}
	return nil
}
